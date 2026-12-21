package main

import (
	"context"
	"html/template"
	"log"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Charge du serveur (TODO-4.84, D-456) : au plus [chargeSimultanees]
// requêtes traitées en même temps ; les suivantes attendent dans une file
// bornée ([chargeFile] places, [chargeAttente] au plus) ; file pleine ou
// attente trop longue : 503 avec Retry-After. La mémoire reste bornée et le
// refus est rapide et propre au lieu d'un arrêt du conteneur. Le point de
// santé n'y passe pas (healthcheck de Docker).
var (
	chargeSimultanees = 32
	chargeFile        = 500
	chargeAttente     = 20 * time.Second
	chargeReessai     = 30 // secondes, Retry-After

	// Durée donnée à une requête admise, connexion à la base comprise.
	delaiRequete       = 15 * time.Second
	delaiRequeteLourde = 60 * time.Second
)

// Priorités (TODO-4.85, D-458) : quatre classes, servies dans cet ordre,
// chacune avec sa part des places et sa file ; les dernières sont refusées
// les premières, la première garde une réserve.
const (
	classeSecurite     = iota // SOS, alertes, positions et événements d'une navigation
	classeNavigation          // démarrage et fin de navigation
	classeConsultation        // pages de l'Application web, log de nav
	classeLourde              // PDF, exports, création de compte par défaut
	nbClasses
)

var (
	// places en cours au-delà desquelles la classe attend (la sécurité peut tout prendre).
	chargePlaces = [nbClasses]int{32, 28, 20, 12}
	// taille de la file de chaque classe.
	chargeFiles = [nbClasses]int{500, 300, 150, 50}
)

// classeDe : classe d'une requête d'après son chemin (sans le préfixe).
func classeDe(methode, chemin string) int {
	switch {
	case strings.Contains(chemin, "/alertes-sos") || strings.HasSuffix(chemin, "/sos"),
		methode != "GET" && strings.Contains(chemin, "/evenements"):
		return classeSecurite
	case strings.HasSuffix(chemin, "/pdf"), strings.Contains(chemin, "/export"), strings.Contains(chemin, "par-defaut"):
		return classeLourde
	case methode != "GET" && (strings.HasSuffix(chemin, "/fin") || strings.HasSuffix(chemin, "/demarrer") || strings.Contains(chemin, "/navigations/")):
		return classeNavigation
	}
	return classeConsultation
}

type portillon struct {
	mu       sync.Mutex
	enCours  int
	refusees int
	dernier  time.Time
	files    [nbClasses][]chan struct{}
	chemin   string
}

func nouveauPortillon(chemin string) *portillon { return &portillon{chemin: chemin} }

func (l *portillon) attendent() int {
	n := 0
	for _, f := range l.files {
		n += len(f)
	}
	return n
}

func (l *portillon) places(k int) int {
	if chargePlaces[k] > chargeSimultanees {
		return chargeSimultanees
	}
	return chargePlaces[k]
}

// entrer rend vrai quand la requête de la classe k peut être traitée
// (appeler sortir ensuite), faux si elle est refusée.
func (l *portillon) entrer(k int) bool {
	l.mu.Lock()
	if l.enCours < l.places(k) {
		l.enCours++
		l.mu.Unlock()
		return true
	}
	if len(l.files[k]) >= chargeFiles[k] || l.attendent() >= chargeFile {
		l.refuser()
		l.mu.Unlock()
		return false
	}
	c := make(chan struct{}, 1)
	l.files[k] = append(l.files[k], c)
	l.noter()
	l.mu.Unlock()
	t := time.NewTimer(chargeAttente)
	defer t.Stop()
	select {
	case <-c:
		return true
	case <-t.C:
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, x := range l.files[k] {
		if x == c {
			l.files[k] = append(l.files[k][:i], l.files[k][i+1:]...)
			l.refuser()
			return false
		}
	}
	// Servie entre-temps : la place est à nous.
	return true
}

func (l *portillon) sortir() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.enCours--
	// La place va à la première file non vide, dans l'ordre des classes,
	// dont la part n'est pas atteinte.
	for k := range l.files {
		for len(l.files[k]) > 0 && l.enCours < l.places(k) {
			c := l.files[k][0]
			l.files[k] = l.files[k][1:]
			l.enCours++
			c <- struct{}{}
		}
	}
}

// refuser, noter : verrou pris. Une ligne de journal au plus toutes les 5 s.
func (l *portillon) refuser() { l.refusees++; l.noter() }
func (l *portillon) noter() {
	if time.Since(l.dernier) < 5*time.Second {
		return
	}
	l.dernier = time.Now()
	log.Printf("charge : %d requêtes en cours, %d en attente (par classe %d/%d/%d/%d), %d refusées (503) depuis la dernière ligne", l.enCours, l.attendent(), len(l.files[0]), len(l.files[1]), len(l.files[2]), len(l.files[3]), l.refusees)
	l.refusees = 0
}

// limite entoure le routeur.
func (l *portillon) limite(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/api/sante") {
			h.ServeHTTP(w, r)
			return
		}
		if !l.entrer(classeDe(r.Method, strings.TrimPrefix(r.URL.Path, l.chemin))) {
			w.Header().Set("Retry-After", strconv.Itoa(chargeReessai))
			w.Header().Set("Cache-Control", "no-store")
			if strings.Contains(r.Header.Get("Accept"), "text/html") {
				pageAttente(w, r)
				return
			}
			http.Error(w, "Serveur très chargé, réessayez dans quelques secondes.", http.StatusServiceUnavailable)
			return
		}
		defer l.sortir()
		// Connexion à la base obtenue en quelques secondes ou 503 (TODO-4.88).
		delai := delaiRequete
		if classeDe(r.Method, strings.TrimPrefix(r.URL.Path, l.chemin)) == classeLourde {
			delai = delaiRequeteLourde
		}
		ctx, annuler := context.WithTimeout(r.Context(), delai)
		defer annuler()
		h.ServeHTTP(w, r.WithContext(ctx))
	})
}

// pageAttente : page servie avec le 503 à un navigateur Internet (TODO-6.98,
// D-456), dans la langue de la page (sans lire la base, chargée) : une page
// demandée (GET) se recharge seule après Retry-After plus 0 à 25 % de
// hasard ; un envoi (formulaire) n'est pas parti, le bouton ramène à la page
// pour le renvoyer. Styles dans la page : les fichiers statiques passent
// aussi par la file.
func pageAttente(w http.ResponseWriter, r *http.Request) {
	l := langueDePage(r)
	attente := chargeReessai + rand.IntN(chargeReessai/4+1)
	envoi := r.Method != http.MethodGet && r.Method != http.MethodHead
	d := struct {
		Langue, Titre, Message, Bouton string
		Recharger                      int
		Envoi                          bool
	}{Langue: l, Titre: traduire(l, "Serveur très chargé"), Recharger: attente, Envoi: envoi}
	if envoi {
		d.Message = traduire(l, "Votre envoi n'est pas parti : revenez à la page et renvoyez-le dans quelques secondes.")
		d.Bouton = traduire(l, "Revenir à la page")
	} else {
		d.Message = traduire(l, "Serveur très chargé, nouvel essai dans %d secondes.", attente)
		d.Bouton = traduire(l, "Réessayer maintenant")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	if err := modelePageAttente.Execute(w, d); err != nil {
		log.Printf("page d'attente : %v", err)
	}
}

var modelePageAttente = template.Must(template.New("attente").Parse(`<!DOCTYPE html>
<html lang="{{.Langue}}"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
{{if not .Envoi}}<meta http-equiv="refresh" content="{{.Recharger}}">{{end}}
<title>{{.Titre}} · NautiLink</title>
<style>body{font-family:system-ui,sans-serif;background:#0B1F33;color:#F4F7FA;display:flex;min-height:100vh;margin:0;align-items:center;justify-content:center;text-align:center}
main{max-width:28rem;padding:1.5rem}h1{font-size:1.4rem}button,a{display:inline-block;margin-top:1rem;padding:.8rem 1.4rem;border-radius:.5rem;border:0;background:#14B8A6;color:#0B1F33;font:inherit;font-weight:600;text-decoration:none;cursor:pointer}</style>
</head><body><main id="attente">
<h1>{{.Titre}}</h1>
<p>{{.Message}}</p>
{{if .Envoi}}<button type="button" onclick="history.back()">{{.Bouton}}</button>{{else}}<a href="">{{.Bouton}}</a>{{end}}
</main></body></html>
`))
