package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// File d'attente à l'entrée du serveur (TODO-4.84, D-454) : au plus
// `limites[0]` requêtes traitées en même temps ; les suivantes attendent
// dans une file bornée ; file pleine ou attente trop longue : 503 avec
// Retry-After. La mémoire reste bornée et les refus sont rapides.

type reglageAdmission struct {
	limites    []int         // requêtes en cours au plus, par classe
	files      []int         // places d'attente, par classe
	attenteMax time.Duration // attente au plus
	retryApres int           // secondes, en-tête Retry-After
}

func reglageParDefaut() reglageAdmission {
	return reglageAdmission{
		limites:    []int{32, 28, 24, 12},
		files:      []int{500, 300, 150, 30},
		attenteMax: 20 * time.Second,
		retryApres: 30,
	}
}

type attenteAdmission struct {
	canal chan struct{}
}

type admission struct {
	r          reglageAdmission
	classer    func(*http.Request) int
	mu         sync.Mutex
	enCours    int
	attente    [][]*attenteAdmission
	refus      int
	dernierLog time.Time
}

func nouvelleAdmission(r reglageAdmission, classer func(*http.Request) int) *admission {
	return &admission{r: r, classer: classer, attente: make([][]*attenteAdmission, len(r.limites))}
}

// admettre : true si la requête peut être traitée (à libérer ensuite).
func (ad *admission) admettre(classe int, annule <-chan struct{}) bool {
	ad.mu.Lock()
	if ad.enCours < ad.r.limites[classe] && len(ad.attente[classe]) == 0 {
		ad.enCours++
		ad.mu.Unlock()
		return true
	}
	if len(ad.attente[classe]) >= ad.r.files[classe] {
		ad.refus++
		ad.journaliser()
		ad.mu.Unlock()
		return false
	}
	w := &attenteAdmission{canal: make(chan struct{})}
	ad.attente[classe] = append(ad.attente[classe], w)
	ad.journaliser()
	ad.mu.Unlock()

	minuteur := time.NewTimer(ad.r.attenteMax)
	defer minuteur.Stop()
	select {
	case <-w.canal:
		return true
	case <-minuteur.C:
	case <-annule:
	}
	ad.mu.Lock()
	defer ad.mu.Unlock()
	select {
	case <-w.canal: // admise entre-temps : rendre la place
		ad.enCours--
		ad.distribuer()
		return false
	default:
	}
	for i, x := range ad.attente[classe] {
		if x == w {
			ad.attente[classe] = append(ad.attente[classe][:i], ad.attente[classe][i+1:]...)
			break
		}
	}
	ad.refus++
	ad.journaliser()
	return false
}

func (ad *admission) liberer() {
	ad.mu.Lock()
	ad.enCours--
	ad.distribuer()
	ad.mu.Unlock()
}

// distribuer : la place libérée va à la première classe qui attend et dont
// la limite le permet. Appelé verrou pris.
func (ad *admission) distribuer() {
	for c := range ad.attente {
		for len(ad.attente[c]) > 0 && ad.enCours < ad.r.limites[c] {
			w := ad.attente[c][0]
			ad.attente[c] = ad.attente[c][1:]
			ad.enCours++
			close(w.canal)
		}
	}
}

// journaliser : requêtes en cours et en attente, au plus une ligne par
// 10 secondes. Appelé verrou pris.
func (ad *admission) journaliser() {
	now := time.Now()
	if now.Sub(ad.dernierLog) < 10*time.Second {
		return
	}
	ad.dernierLog = now
	n := 0
	for _, f := range ad.attente {
		n += len(f)
	}
	log.Printf("file d'entrée : %d en cours, %d en attente, %d refus", ad.enCours, n, ad.refus)
}

func (ad *admission) intergiciel(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		classe := ad.classer(r)
		if classe < 0 {
			h.ServeHTTP(w, r)
			return
		}
		if !ad.admettre(classe, r.Context().Done()) {
			if r.Context().Err() != nil {
				return
			}
			w.Header().Set("Retry-After", strconv.Itoa(ad.r.retryApres))
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, "Serveur très chargé, nouvel essai dans quelques instants.", http.StatusServiceUnavailable)
			return
		}
		defer ad.liberer()
		h.ServeHTTP(w, r)
	})
}

// Classes (TODO-4.85, D-455), de la plus urgente à la moins urgente. Une
// classe ne dépasse jamais sa limite de requêtes en cours : les dernières
// classes laissent donc des places aux premières, et la file de chacune est
// plus petite, si bien que les dernières sont refusées d'abord.
const (
	classeSecurite     = 0 // SOS, alertes, positions et événements d'une navigation
	classeNavigation   = 1 // démarrage, fin et modification d'une navigation
	classeConsultation = 2 // pages, listes, journal de bord
	classeLourd        = 3 // PDF, exports, création d'un compte par défaut
)

func (a *app) classeRequete(r *http.Request) int {
	return classerChemin(r.Method, strings.TrimPrefix(r.URL.Path, a.cfg.Chemin))
}

func classerChemin(methode, chemin string) int {
	lecture := methode == http.MethodGet || methode == http.MethodHead
	switch {
	case chemin == "/api/sante":
		return -1 // jamais retenu : le healthcheck de Docker en dépend
	case strings.Contains(chemin, "/alertes-sos"), strings.HasSuffix(chemin, "/sos"):
		return classeSecurite
	case !lecture && strings.Contains(chemin, "/evenements"):
		return classeSecurite
	case strings.HasSuffix(chemin, "/pdf"), strings.Contains(chemin, "/export"),
		strings.HasSuffix(chemin, ".gpx"), strings.HasSuffix(chemin, ".geojson"),
		strings.Contains(chemin, "/log."), strings.Contains(chemin, "/log/"):
		return classeLourd
	case !lecture && strings.HasSuffix(chemin, "/par-defaut"):
		return classeLourd
	case !lecture && strings.Contains(chemin, "/navigations"):
		return classeNavigation
	}
	return classeConsultation
}

// fileChargee : la file d'entrée travaille à plus des trois quarts de sa
// capacité ou des requêtes y attendent (D-456).
func (a *app) fileChargee() bool {
	if a.adm == nil {
		return false
	}
	a.adm.mu.Lock()
	defer a.adm.mu.Unlock()
	for _, f := range a.adm.attente {
		if len(f) > 0 {
			return true
		}
	}
	return a.adm.enCours*4 >= a.adm.r.limites[0]*3
}
