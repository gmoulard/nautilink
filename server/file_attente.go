package main

import (
	"context"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// File d'attente à l'entrée du serveur (D-454, RG-DON-05, TODO-4.84) : au
// plus 32 requêtes traitées en même temps ; les suivantes attendent dans une
// file de 500 places, 20 s au plus, puis reçoivent `503` avec
// `Retry-After: 30`. Quatre classes (TODO-4.85) : plus la classe est basse,
// plus elle est servie tôt et plus elle garde de places en réserve.
const (
	fileSimultanees = 32
	filePlaces      = 500
	fileAttenteMax  = 20 * time.Second
	fileRetryApres  = "30"
)

// Classes : 0 SOS, alertes et positions ; 1 démarrage et fin de navigation ;
// 2 consultation ; 3 PDF, exports et compte par défaut.
const nbClasses = 4

var (
	// Requêtes traitées en même temps au plus, par classe : la classe 0 garde
	// une réserve de places, la dernière est refusée la première.
	plafondEnCours = [nbClasses]int{fileSimultanees, 28, 24, 16}
	// Places de la file, par classe (attente de toutes les classes comprise).
	plafondAttente = [nbClasses]int{filePlaces, 450, 350, 150}
)

type serveurAttente struct {
	mu            sync.Mutex
	enCours       int
	attentes      [nbClasses][]*attenteRequete
	maintenant    func() time.Time
	derniereLigne time.Time

	simultanees int
	places      int
	delai       time.Duration
	enCoursMax  [nbClasses]int
	attenteMax  [nbClasses]int
}

type attenteRequete struct {
	pret chan struct{}
	ok   bool
}

func nouvelleFileAttente() *serveurAttente {
	return &serveurAttente{
		simultanees: fileSimultanees, places: filePlaces, delai: fileAttenteMax,
		enCoursMax: plafondEnCours, attenteMax: plafondAttente,
		maintenant: time.Now,
	}
}

func (f *serveurAttente) totalAttente() int {
	n := 0
	for _, l := range f.attentes {
		n += len(l)
	}
	return n
}

// entrer : vrai quand la requête peut être traitée (appeler sortir ensuite).
func (f *serveurAttente) entrer(ctx context.Context, classe int) bool {
	f.mu.Lock()
	if f.enCours < f.enCoursMax[classe] && f.totalAttente() == 0 {
		f.enCours++
		f.mu.Unlock()
		return true
	}
	if f.totalAttente() >= f.attenteMax[classe] {
		f.journal()
		f.mu.Unlock()
		return false
	}
	w := &attenteRequete{pret: make(chan struct{})}
	f.attentes[classe] = append(f.attentes[classe], w)
	f.journal()
	f.mu.Unlock()

	minuteur := time.NewTimer(f.delai)
	defer minuteur.Stop()
	select {
	case <-w.pret:
		return true
	case <-minuteur.C:
	case <-ctx.Done():
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if w.ok {
		if ctx.Err() != nil {
			f.enCours--
			f.repartir()
			return false
		}
		return true
	}
	for i, x := range f.attentes[classe] {
		if x == w {
			f.attentes[classe] = append(f.attentes[classe][:i], f.attentes[classe][i+1:]...)
			break
		}
	}
	return false
}

func (f *serveurAttente) sortir() {
	f.mu.Lock()
	f.enCours--
	f.repartir()
	f.mu.Unlock()
}

// repartir : sert les files dans l'ordre des classes (verrou pris).
func (f *serveurAttente) repartir() {
	for c := 0; c < nbClasses; c++ {
		for len(f.attentes[c]) > 0 && f.enCours < f.enCoursMax[c] {
			w := f.attentes[c][0]
			f.attentes[c] = f.attentes[c][1:]
			f.enCours++
			w.ok = true
			close(w.pret)
		}
	}
}

// journal : requêtes en cours et en attente, au plus une ligne par seconde
// (verrou pris).
func (f *serveurAttente) journal() {
	t := f.maintenant()
	if t.Sub(f.derniereLigne) < time.Second {
		return
	}
	f.derniereLigne = t
	log.Printf("file d'attente : %d en cours, %d en attente", f.enCours, f.totalAttente())
}

// classeRequete : classe de priorité d'une requête (TODO-4.85), chemin du
// service [c] retiré.
func classeRequete(methode, chemin string) int {
	p := strings.TrimPrefix(chemin, "/api/v1")
	switch {
	case strings.HasPrefix(p, "/alertes-sos"), strings.HasPrefix(p, "/sos"):
		return 0
	case strings.Contains(p, "/evenements"):
		return 0
	case strings.HasSuffix(p, "/pdf"), strings.Contains(p, "/pdf/"), strings.Contains(p, "/export"),
		strings.HasPrefix(p, "/comptes/par-defaut"), strings.HasPrefix(p, "/compte/par-defaut"),
		strings.HasPrefix(p, "/compte-par-defaut"), strings.HasPrefix(p, "/comptes-par-defaut"):
		return 3
	case methode == http.MethodPost && p == "/navigations",
		methode == http.MethodPatch && strings.HasPrefix(p, "/navigations/") && strings.Count(p, "/") == 2,
		strings.HasSuffix(p, "/fin"), strings.HasSuffix(p, "/demarrage"),
		strings.HasSuffix(p, "/terminer"), strings.HasSuffix(p, "/demarrer"):
		return 1
	}
	return 2
}

// entreeAvecFile : intergiciel ; la santé n'attend jamais.
func (a *app) entreeAvecFile(h http.Handler) http.Handler {
	c := a.cfg.Chemin
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, c)
		if a.file == nil || p == "/api/sante" {
			h.ServeHTTP(w, r)
			return
		}
		if !a.file.entrer(r.Context(), classeRequete(r.Method, p)) {
			if r.Context().Err() != nil {
				return
			}
			w.Header().Set("Retry-After", fileRetryApres)
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodGet && strings.Contains(r.Header.Get("Accept"), "text/html") {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(pageAttente(r.Header.Get("Accept-Language"))))
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":"serveur_charge","message":"Serveur très chargé : réessayez dans 30 secondes."}` + "\n"))
			return
		}
		defer a.file.sortir()
		// Délai de la base (TODO-4.88) : sauf PDF, exports et fichiers, une
		// requête qui attend trop une connexion échoue vite en `503`.
		if !routeLongue(p) {
			ctx, annuler := context.WithTimeout(r.Context(), delaiBase)
			defer annuler()
			r = r.WithContext(ctx)
		}
		h.ServeHTTP(w, r)
	})
}

// chargee : des requêtes attendent à l'entrée (les tâches de fond non
// urgentes se mettent en retrait, TODO-4.88).
func (f *serveurAttente) chargee() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.totalAttente() > 0
}

// siCalme : tâche non urgente, sautée tant que la file d'attente est chargée.
func (a *app) siCalme(t func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		if a.file != nil && a.file.chargee() {
			return nil
		}
		return t(ctx)
	}
}

// messagesAttente : « Serveur très chargé, nouvel essai dans <durée> » dans les
// cinq langues (TODO-6.98, D-454) ; les boutons de la page sont ceux de
// l'application mobile : « Réessayer maintenant ».
var messagesAttente = map[string][3]string{
	"fr": {"Serveur très chargé, nouvel essai dans", "30 secondes", "Réessayer maintenant"},
	"en": {"Server very busy, trying again in", "30 seconds", "Try again now"},
	"de": {"Server stark ausgelastet, neuer Versuch in", "30 Sekunden", "Jetzt erneut versuchen"},
	"es": {"Servidor muy cargado, nuevo intento en", "30 segundos", "Reintentar ahora"},
	"it": {"Server molto carico, nuovo tentativo tra", "30 secondi", "Riprova ora"},
}

// pageAttente : page servie avec le 503 à un navigateur ; elle se recharge
// seule au bout de fileRetryApres secondes.
func pageAttente(acceptLangue string) string {
	l := "fr"
	for _, c := range []string{"fr", "en", "de", "es", "it"} {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(acceptLangue)), c) {
			l = c
			break
		}
	}
	m := messagesAttente[l]
	return `<!doctype html><html lang="` + l + `"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width,initial-scale=1">` +
		`<meta http-equiv="refresh" content="` + fileRetryApres + `"><title>NautiLink</title></head>` +
		`<body style="font-family:sans-serif;text-align:center;margin:3em 1em"><h1>NautiLink</h1>` +
		`<p>` + m[0] + ` ` + m[1] + `.</p>` +
		`<p><a href="" onclick="location.reload();return false" style="padding:.6em 1.2em;border:1px solid #0a4a7a;border-radius:.4em">` + m[2] + `</a></p></body></html>` + "\n"
}
