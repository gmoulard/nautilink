package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// PDF bornés (TODO-4.86, D-457) : au plus pdfSimultanes PDF composés en
// même temps (la carte est une image RGBA et les photos de 1 Mo sont
// chargées en mémoire), un PDF de plus attend pdfAttenteMax puis reçoit
// 503 avec Retry-After ; le PDF d'une navigation terminée est gardé en
// mémoire (pdfGardesMax PDF, pdfGardesOctets au plus) et resservi tant que
// la navigation, son journal et sa fiche ne changent pas.
const (
	pdfSimultanes   = 2
	pdfAttenteMax   = 10 * time.Second
	pdfRetryApres   = 30 * time.Second
	pdfGardesMax    = 20
	pdfGardesOctets = 20 << 20
)

type limitePDF struct {
	places  chan struct{}
	attente time.Duration
}

var pdfLimite = &limitePDF{places: make(chan struct{}, pdfSimultanes), attente: pdfAttenteMax}

func errServeurOccupe() error {
	return &erreurAPI{http.StatusServiceUnavailable, "serveur_occupe", "Serveur très chargé, nouvel essai dans 30 s.", pdfRetryApres}
}

func (l *limitePDF) prendre(ctx context.Context) error {
	select {
	case l.places <- struct{}{}:
		return nil
	default:
	}
	t := time.NewTimer(l.attente)
	defer t.Stop()
	select {
	case l.places <- struct{}{}:
		return nil
	case <-t.C:
		return errServeurOccupe()
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *limitePDF) rendre() { <-l.places }

type pdfGarde struct {
	cle string
	doc []byte
}

type gardePDF struct {
	mu     sync.Mutex
	ordre  []string // plus ancien d'abord
	entree map[string]pdfGarde
	octets int
}

var pdfGardes = &gardePDF{entree: map[string]pdfGarde{}}

func (g *gardePDF) lire(nav, cle string) ([]byte, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.entree[nav]
	if !ok || e.cle != cle {
		return nil, false
	}
	return e.doc, true
}

func (g *gardePDF) oter(nav string) {
	if e, ok := g.entree[nav]; ok {
		g.octets -= len(e.doc)
		delete(g.entree, nav)
		for i, id := range g.ordre {
			if id == nav {
				g.ordre = append(g.ordre[:i], g.ordre[i+1:]...)
				break
			}
		}
	}
}

func (g *gardePDF) ecrire(nav, cle string, doc []byte) {
	if len(doc) > pdfGardesOctets {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.oter(nav)
	for len(g.ordre) > 0 && (len(g.ordre) >= pdfGardesMax || g.octets+len(doc) > pdfGardesOctets) {
		g.oter(g.ordre[0])
	}
	g.entree[nav] = pdfGarde{cle, doc}
	g.ordre = append(g.ordre, nav)
	g.octets += len(doc)
}

// signaturePDF : change dès que la navigation (version), son journal ou sa
// fiche changent ; navigation supprimée ou rendue : autre signature.
func signaturePDF(n navLigne, nav donneesNavigation, evts []evenementJSON) string {
	h := sha256.New()
	fmt.Fprintf(h, "%d|%v|%v|%v|%v|", n.version, n.supprimee, nav.Corbeille, nav.L, nav.Destination)
	_ = json.NewEncoder(h).Encode(evts)
	_ = json.NewEncoder(h).Encode(nav.N)
	return hex.EncodeToString(h.Sum(nil))
}
