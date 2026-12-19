package main

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Délais et plafonds du serveur HTTP (D-454, RG-DON-05, TODO-4.87) : une
// connexion lente ou abandonnée ne garde pas de mémoire indéfiniment.
const (
	delaiLecture       = 30 * time.Second
	delaiEcriture      = 30 * time.Second
	delaiEcritureLong  = 2 * time.Minute // fichiers, photos, PDF
	delaiInactivite    = 120 * time.Second
	enTetesMaxOctets   = 64 << 10
	connexionsOuvertes = 1024
)

// limiteEcritureLongue : prolonge le délai d'écriture des routes de fichiers
// et de PDF, plus longues que les autres.
func limiteEcritureLongue(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if routeLongue(r.URL.Path) {
			_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(delaiEcritureLong))
		}
		h.ServeHTTP(w, r)
	})
}

// limiteConnexions : au plus n connexions ouvertes ; les suivantes attendent
// dans le noyau (équivalent de netutil.LimitListener).
func limiteConnexions(l net.Listener, n int) net.Listener {
	return &ecouteLimitee{Listener: l, sem: make(chan struct{}, n), fini: make(chan struct{})}
}

type ecouteLimitee struct {
	net.Listener
	sem  chan struct{}
	once sync.Once
	fini chan struct{}
}

func (l *ecouteLimitee) Accept() (net.Conn, error) {
	select {
	case l.sem <- struct{}{}:
	case <-l.fini:
		return nil, net.ErrClosed
	}
	c, err := l.Listener.Accept()
	if err != nil {
		<-l.sem
		return nil, err
	}
	return &connLimitee{Conn: c, liberer: func() { <-l.sem }}, nil
}

func (l *ecouteLimitee) Close() error {
	l.once.Do(func() { close(l.fini) })
	return l.Listener.Close()
}

type connLimitee struct {
	net.Conn
	once    sync.Once
	liberer func()
}

func (c *connLimitee) Close() error {
	err := c.Conn.Close()
	c.once.Do(c.liberer)
	return err
}

// routeLongue : fichiers, photos, PDF et exports.
func routeLongue(p string) bool {
	return strings.Contains(p, "pdf") || strings.Contains(p, "export") ||
		strings.Contains(p, "photo") || strings.Contains(p, "fichier") ||
		strings.Contains(p, "dalle") || strings.Contains(p, "sauvegarde")
}
