package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// PDF bornés (TODO-4.86, D-459) : au plus [pdfSimultanes] PDF produits en
// même temps (comme les jetons de dalles.go), au-delà 503 avec Retry-After ;
// le PDF d'une navigation terminée est gardé une fois produit et resservi
// sans recomposer la carte ni relire les photos.
var (
	pdfSimultanes  = 2
	pdfReessai     = 30 * time.Second
	pdfGardeOctets = 32 << 20 // total gardé en mémoire
	pdfGardeDuree  = time.Hour
)

var errPDFOccupe = &erreurAPI{http.StatusServiceUnavailable, "service_charge",
	"Serveur très chargé : le PDF sera possible dans quelques secondes. Réessayez.", pdfReessai}

type pdfGarde struct {
	mu      sync.Mutex
	jetons  chan struct{}
	entrees map[string]pdfEntree // clé : navigation + état
	total   int
}

type pdfEntree struct {
	navigation string
	octets     []byte
	le         time.Time
}

func nouveauPDFGarde() *pdfGarde {
	return &pdfGarde{jetons: make(chan struct{}, pdfSimultanes), entrees: map[string]pdfEntree{}}
}

func (g *pdfGarde) lire(cle string) ([]byte, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.entrees[cle]
	if !ok || time.Since(e.le) > pdfGardeDuree {
		return nil, false
	}
	return e.octets, true
}

// garder : efface les PDF plus anciens de la même navigation (elle a changé)
// et ceux qui dépassent la place.
func (g *pdfGarde) garder(navigation, cle string, octets []byte) {
	if len(octets) > pdfGardeOctets/2 {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for k, e := range g.entrees {
		if e.navigation == navigation && k != cle || time.Since(e.le) > pdfGardeDuree {
			g.total -= len(e.octets)
			delete(g.entrees, k)
		}
	}
	for g.total+len(octets) > pdfGardeOctets {
		var plusVieux string
		for k, e := range g.entrees {
			if plusVieux == "" || e.le.Before(g.entrees[plusVieux].le) {
				plusVieux = k
			}
		}
		g.total -= len(g.entrees[plusVieux].octets)
		delete(g.entrees, plusVieux)
	}
	if old, ok := g.entrees[cle]; ok {
		g.total -= len(old.octets)
	}
	g.entrees[cle] = pdfEntree{navigation, octets, time.Now()}
	g.total += len(octets)
}

// effacer : navigation supprimée.
func (g *pdfGarde) effacer(navigation string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for k, e := range g.entrees {
		if e.navigation == navigation {
			g.total -= len(e.octets)
			delete(g.entrees, k)
		}
	}
}

// pdfDe : PDF de la navigation [n], données de la page [nav].
func (a *app) pdfDe(ctx context.Context, n navLigne, nav donneesNavigation) ([]byte, error) {
	cle := ""
	if n.fin != nil { // terminée : ne change plus, sauf modification des événements
		var dernier int64
		if err := a.b.pool.QueryRow(ctx, "SELECT coalesce(max(modification), 0) FROM evenements WHERE navigation_id = $1", n.id).Scan(&dernier); err == nil {
			cle = fmt.Sprintf("%s|%d|%d|%t|%t|%t|%s", n.id, n.version, dernier, nav.Navigateur, nav.Public, nav.Corbeille, nav.Destination)
			if doc, ok := a.pdfs.lire(cle); ok {
				return doc, nil
			}
		}
	}
	select {
	case a.pdfs.jetons <- struct{}{}:
	default:
		return nil, errPDFOccupe
	}
	defer func() { <-a.pdfs.jetons }()
	doc, err := a.composerPDF(ctx, n, nav)
	if err == nil && cle != "" {
		a.pdfs.garder(n.id, cle, doc)
	}
	return doc, err
}
