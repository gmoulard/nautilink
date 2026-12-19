package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRouteLourde(t *testing.T) {
	for chemin, v := range map[string]bool{"/nautilink/v1/navigations/x/pdf": true, "/nautilink/v1/evenements/x/fichier": true,
		"/nautilink/v1/alertes-sos": false, "/nautilink/api/sante": false} {
		if routeLourde(chemin) != v {
			t.Errorf("%s : %v attendu", chemin, v)
		}
	}
}

// TestConnexionLenteCoupee : D-455 : une requête qui n'arrive pas dans le
// délai de lecture est coupée.
func TestConnexionLenteCoupee(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.Copy(io.Discard, r.Body) }))
	reglerServeurHTTP(srv.Config)
	srv.Config.ReadTimeout = 150 * time.Millisecond
	srv.Config.ReadHeaderTimeout = 150 * time.Millisecond
	srv.Start()
	defer srv.Close()
	c, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = c.Write([]byte("POST / HTTP/1.1\r\nHost: x\r\nContent-Length: 10\r\n\r\nab")) // la suite n'arrive pas
	debut := time.Now()
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, _ = io.ReadAll(c)
	if time.Since(debut) > 2*time.Second {
		t.Fatal("connexion lente non coupée par le délai de lecture")
	}
}

func TestLimiteConnexions(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ll := limiteConnexions(l, 1)
	defer ll.Close()
	var cs []net.Conn
	for i := 0; i < 2; i++ {
		c, err := net.Dial("tcp", l.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		cs = append(cs, c)
		defer c.Close()
	}
	premiere, err := ll.Accept()
	if err != nil {
		t.Fatal(err)
	}
	pris := make(chan net.Conn, 1)
	go func() { c, _ := ll.Accept(); pris <- c }()
	select {
	case <-pris:
		t.Fatal("seconde connexion acceptée au-delà de la limite")
	case <-time.After(150 * time.Millisecond):
	}
	premiere.Close()
	select {
	case c := <-pris:
		if c == nil {
			t.Fatal("accept échoué")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("place non rendue")
	}
}
