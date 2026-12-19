package main

import (
	"net"
	"net/http"
	"strings"
	"time"
)

// Délais et connexions du serveur HTTP (TODO-4.87, D-455) : une connexion
// lente ou abandonnée ne garde ni mémoire ni place indéfiniment.
const (
	delaiEnTetes        = 10 * time.Second
	delaiLecture        = 60 * time.Second  // requête entière
	delaiEcriture       = 30 * time.Second  // réponse ordinaire
	delaiInactivite     = 120 * time.Second // connexion gardée en attente
	delaiLectureLourde  = 300 * time.Second // envoi d'une photo ou d'un fichier par une liaison lente
	delaiEcritureLourde = 120 * time.Second // PDF, exports, fichiers
	tailleEnTetesMax    = 32 << 10
	connexionsMax       = 1000
)

func reglerServeurHTTP(srv *http.Server) {
	srv.ReadHeaderTimeout = delaiEnTetes
	srv.ReadTimeout = delaiLecture
	srv.WriteTimeout = delaiEcriture
	srv.IdleTimeout = delaiInactivite
	srv.MaxHeaderBytes = tailleEnTetesMax
}

// routeLourde : routes de fichiers, de photos, d'exports et de PDF.
func routeLourde(chemin string) bool {
	for _, m := range []string{"pdf", "export", "fichier", "photo", "media", "gpx", "sauvegarde", "fond"} {
		if strings.Contains(chemin, m) {
			return true
		}
	}
	return false
}

// delaisParRoute : délais plus longs pour les routes lourdes.
func delaisParRoute(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if routeLourde(r.URL.Path) {
			rc := http.NewResponseController(w)
			_ = rc.SetReadDeadline(time.Now().Add(delaiLectureLourde))
			_ = rc.SetWriteDeadline(time.Now().Add(delaiEcritureLourde))
		}
		h.ServeHTTP(w, r)
	})
}

func servirBorne(srv *http.Server) error {
	adresse := srv.Addr
	if adresse == "" {
		adresse = ":http"
	}
	l, err := net.Listen("tcp", adresse)
	if err != nil {
		return err
	}
	return srv.Serve(limiteConnexions(l, connexionsMax))
}

// limiteConnexions : au plus n connexions ouvertes ; les suivantes attendent
// dans le noyau (file d'écoute) jusqu'à la fermeture d'une connexion.
func limiteConnexions(l net.Listener, n int) net.Listener {
	return &ecouteLimitee{Listener: l, places: make(chan struct{}, n), fini: make(chan struct{})}
}

type ecouteLimitee struct {
	net.Listener
	places chan struct{}
	fini   chan struct{}
}

func (l *ecouteLimitee) Accept() (net.Conn, error) {
	select {
	case l.places <- struct{}{}:
	case <-l.fini:
		return nil, net.ErrClosed
	}
	c, err := l.Listener.Accept()
	if err != nil {
		<-l.places
		return nil, err
	}
	return &connLimitee{Conn: c, rendre: func() { <-l.places }}, nil
}

func (l *ecouteLimitee) Close() error {
	select {
	case <-l.fini:
	default:
		close(l.fini)
	}
	return l.Listener.Close()
}

type connLimitee struct {
	net.Conn
	rendu  bool
	rendre func()
}

func (c *connLimitee) Close() error {
	err := c.Conn.Close()
	if !c.rendu {
		c.rendu = true
		c.rendre()
	}
	return err
}
