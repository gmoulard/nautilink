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
	ll := limiteConnexions(l, 1)
	defer ll.Close()
	go func() {
		for i := 0; i < 2; i++ {
			c, e := net.Dial("tcp", l.Addr().String())
			if e == nil {
				defer c.Close()
			}
		}
		time.Sleep(time.Second)
	}()
	c1, err := ll.Accept()
	if err != nil {
		t.Fatal(err)
	}
	fait := make(chan struct{})
	go func() {
		c2, e := ll.Accept()
		if e == nil {
			c2.Close()
		}
		close(fait)
	}()
	select {
	case <-fait:
		t.Fatal("la deuxième connexion devait attendre")
	case <-time.After(150 * time.Millisecond):
	}
	c1.Close()
	select {
	case <-fait:
	case <-time.After(2 * time.Second):
		t.Fatal("la deuxième connexion devait passer après la fermeture")
	}
}
