package main

import (
	"net"
	"testing"
	"time"
)

func TestLimiteConnexions(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	ll := limiteConnexions(l, 1)
	c1, _ := net.Dial("tcp", l.Addr().String())
	s1, err := ll.Accept()
	if err != nil {
		t.Fatal(err)
	}
	c2, _ := net.Dial("tcp", l.Addr().String())
	got := make(chan struct{})
	go func() {
		if s, err := ll.Accept(); err == nil {
			s.Close()
		}
		close(got)
	}()
	select {
	case <-got:
		t.Fatal("deuxième connexion acceptée au-delà de la limite")
	case <-time.After(100 * time.Millisecond):
	}
	s1.Close()
	select {
	case <-got:
	case <-time.After(2 * time.Second):
		t.Fatal("place non rendue")
	}
	c1.Close()
	c2.Close()
}
