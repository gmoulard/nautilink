package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Charge du serveur (TODO-4.84, D-454) : au plus [chargeSimultanees]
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
)

type portillon struct {
	mu       sync.Mutex
	enCours  int
	attente  int
	refusees int
	dernier  time.Time
	file     []chan struct{}
	chemin   string
}

func nouveauPortillon(chemin string) *portillon { return &portillon{chemin: chemin} }

// entrer rend vrai quand la requête peut être traitée (appeler sortir
// ensuite), faux si elle est refusée.
func (l *portillon) entrer() bool {
	l.mu.Lock()
	if l.enCours < chargeSimultanees {
		l.enCours++
		l.mu.Unlock()
		return true
	}
	if l.attente >= chargeFile {
		l.refuser()
		l.mu.Unlock()
		return false
	}
	c := make(chan struct{}, 1)
	l.file = append(l.file, c)
	l.attente++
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
	for i, x := range l.file {
		if x == c {
			l.file = append(l.file[:i], l.file[i+1:]...)
			l.attente--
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
	if len(l.file) > 0 {
		c := l.file[0]
		l.file = l.file[1:]
		l.attente--
		c <- struct{}{} // la place passe à la première en attente
		return
	}
	l.enCours--
}

// refuser, noter : verrou pris. Une ligne de journal au plus toutes les 5 s.
func (l *portillon) refuser() { l.refusees++; l.noter() }
func (l *portillon) noter() {
	if time.Since(l.dernier) < 5*time.Second {
		return
	}
	l.dernier = time.Now()
	log.Printf("charge : %d requêtes en cours, %d en attente, %d refusées (503) depuis la dernière ligne", l.enCours, l.attente, l.refusees)
	l.refusees = 0
}

// limite entoure le routeur.
func (l *portillon) limite(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/api/sante") {
			h.ServeHTTP(w, r)
			return
		}
		if !l.entrer() {
			w.Header().Set("Retry-After", strconv.Itoa(chargeReessai))
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, "Serveur très chargé, réessayez dans quelques secondes.", http.StatusServiceUnavailable)
			return
		}
		defer l.sortir()
		h.ServeHTTP(w, r)
	})
}
