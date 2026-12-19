package main

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Délais et connexions du serveur HTTP (TODO-4.87, D-458) : une connexion
// lente ou abandonnée ne garde pas de mémoire indéfiniment.
const (
	delaiLecture      = 30 * time.Second
	delaiEcriture     = 60 * time.Second  // file d'attente comprise (charge.go)
	delaiEcritureLong = 180 * time.Second // fichiers, PDF et exports
	delaiInactivite   = 2 * time.Minute
	entetesMax        = 32 << 10
	connexionsMax     = 600 // 32 en cours + 500 en attente + marge
)

// serveurHTTP : serveur réglé, sans la limite de connexions (voir
// limiteConnexions pour le listener).
func serveurHTTP(adresse string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              adresse,
		Handler:           allongerEcriture(h),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       delaiLecture,
		WriteTimeout:      delaiEcriture,
		IdleTimeout:       delaiInactivite,
		MaxHeaderBytes:    entetesMax,
	}
}

// allongerEcriture : délai d'écriture plus long pour les fichiers, le PDF
// et les exports.
func allongerEcriture(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if strings.HasSuffix(p, "/pdf") || strings.Contains(p, "/fichiers/") || strings.Contains(p, "/export") {
			_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(delaiEcritureLong))
		}
		h.ServeHTTP(w, r)
	})
}

// limiteConnexions : au plus [n] connexions ouvertes ; les suivantes
// attendent dans le système (backlog) jusqu'à la fermeture d'une autre.
func limiteConnexions(l net.Listener, n int) net.Listener {
	return &ecouteLimitee{Listener: l, places: make(chan struct{}, n)}
}

type ecouteLimitee struct {
	net.Listener
	places chan struct{}
}

func (l *ecouteLimitee) Accept() (net.Conn, error) {
	l.places <- struct{}{}
	c, err := l.Listener.Accept()
	if err != nil {
		<-l.places
		return nil, err
	}
	return &connLimitee{Conn: c, liberer: func() { <-l.places }}, nil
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
