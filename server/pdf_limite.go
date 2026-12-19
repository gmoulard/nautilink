package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// PDF en même temps : 2 au plus (D-454, RG-DON-05, TODO-4.86).
const (
	pdfSimultanes     = 2
	pdfCacheMax       = 16
	pdfAttenteRefus   = 30 * time.Second
	pdfCacheOctetsMax = 64 << 20
)

var errPDFOccupe = &erreurAPI{http.StatusServiceUnavailable, "serveur_charge",
	"Serveur très chargé : réessayez plus tard.", pdfAttenteRefus}

// cachePDF : PDF de navigations terminées, resservis sans recomposer la
// carte ni relire les photos tant que la navigation ne change pas.
type cachePDF struct {
	mu      sync.Mutex
	entrees map[string]entreePDF
	ordre   []string
	octets  int
}

type entreePDF struct {
	signature string
	doc       []byte
}

func (c *cachePDF) lire(id, signature string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entrees[id]
	if !ok || e.signature != signature {
		return nil, false
	}
	return e.doc, true
}

func (c *cachePDF) oublier(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.retirer(id)
}

func (c *cachePDF) retirer(id string) {
	e, ok := c.entrees[id]
	if !ok {
		return
	}
	c.octets -= len(e.doc)
	delete(c.entrees, id)
	for i, x := range c.ordre {
		if x == id {
			c.ordre = append(c.ordre[:i], c.ordre[i+1:]...)
			break
		}
	}
}

func (c *cachePDF) garder(id, signature string, doc []byte) {
	if len(doc) > pdfCacheOctetsMax {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entrees == nil {
		c.entrees = map[string]entreePDF{}
	}
	c.retirer(id)
	for len(c.ordre) > 0 && (len(c.ordre) >= pdfCacheMax || c.octets+len(doc) > pdfCacheOctetsMax) {
		c.retirer(c.ordre[0])
	}
	c.entrees[id] = entreePDF{signature, doc}
	c.ordre = append(c.ordre, id)
	c.octets += len(doc)
}

// signaturePDF : change dès que la navigation ou son journal change.
func signaturePDF(n navLigne, evts []evenementJSON) string {
	h := sha256.New()
	corps, _ := json.Marshal(evts)
	h.Write(corps)
	fin := ""
	if n.finEnr != nil {
		fin = n.finEnr.UTC().Format(time.RFC3339Nano)
	}
	fmt.Fprintf(h, "|%d|%s|%s|%s", n.version, n.nom, fin, constructionServeur())
	return fmt.Sprintf("%x", h.Sum(nil))
}
