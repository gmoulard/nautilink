package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestJetonDesabonnement : lien signé propre à l'adresse, falsification
// refusée (RG-NOT-12).
func TestJetonDesabonnement(t *testing.T) {
	cle := []byte("cle-essai-cle-essai-cle-essai-32")
	j := jetonDesabonnement(cle, "Lea@Exemple.org")
	if adresseDuJeton(cle, j) != "lea@exemple.org" {
		t.Fatalf("jeton non reconnu : %s", j)
	}
	autre := jetonDesabonnement(cle, "marc@exemple.org")
	faux := strings.Split(autre, ".")[0] + "." + strings.Split(j, ".")[1]
	for _, x := range []string{faux, "", "abc", j + "x", jetonDesabonnement([]byte("autre"), "lea@exemple.org")} {
		if adresseDuJeton(cle, x) != "" {
			t.Fatalf("jeton accepté à tort : %q", x)
		}
	}
	m := messageMail("nautilink@exemple.org", "lea@exemple.org", nil, "Essai", "Bonjour\n", "", "https://exemple.org/desabonnement/x.y")
	if !strings.Contains(m, "List-Unsubscribe: <https://exemple.org/desabonnement/x.y>\r\n") ||
		!strings.Contains(m, "List-Unsubscribe-Post: List-Unsubscribe=One-Click\r\n") {
		t.Fatal("en-têtes List-Unsubscribe absents")
	}
	if strings.Contains(messageMail("nautilink@exemple.org", "lea@exemple.org", nil, "Essai", "Bonjour\n", "", ""), "List-Unsubscribe") {
		t.Fatal("en-tête List-Unsubscribe sur un e-mail essentiel")
	}
}

// TestDesabonnement : un clic bloque tous les e-mails sauf les essentiels ;
// réabonnement depuis « Mon compte » (RG-NOT-12, D-440).
func TestDesabonnement(t *testing.T) {
	e := nouvelEssai(t)
	lea := e.compte("lea@exemple.org", "Léa")
	n0 := len(e.courrier.recus)
	e.a.courriel("lea@exemple.org", "fr", "Essai", "Bonjour")
	recu := e.courrier.recus[len(e.courrier.recus)-1]
	if len(e.courrier.recus) != n0+1 || !strings.Contains(recu.Desab, "/desabonnement/") || !strings.Contains(recu.Texte, recu.Desab) {
		t.Fatalf("lien signé absent : %+v", recu)
	}
	chemin := strings.TrimPrefix(recu.Desab, "https://exemple.org")
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, httptest.NewRequest("GET", chemin, nil))
	if rec.Code != http.StatusOK || e.a.desabonne(t.Context(), "lea@exemple.org") {
		t.Fatalf("page du lien : %d", rec.Code)
	}
	// Un clic de la messagerie (RFC 8058).
	req := httptest.NewRequest("POST", chemin, strings.NewReader("List-Unsubscribe=One-Click"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !e.a.desabonne(t.Context(), "LEA@exemple.org") {
		t.Fatalf("désabonnement : %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	e.h.ServeHTTP(rec, httptest.NewRequest("POST", chemin+"x", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("lien falsifié : %d", rec.Code)
	}
	n1 := len(e.courrier.recus)
	e.a.courriel("lea@exemple.org", "fr", "Essai", "Bonjour")
	if len(e.courrier.recus) != n1 {
		t.Fatal("e-mail envoyé à une adresse désabonnée")
	}
	e.a.courrielEssentiel("lea@exemple.org", "fr", "Mot de passe", "Bonjour")
	if len(e.courrier.recus) != n1+1 || e.courrier.recus[n1].Desab != "" {
		t.Fatal("e-mail essentiel non envoyé ou avec un lien de désabonnement")
	}
	if _, p := e.appel("GET", "/compte", lea, nil); p["desabonne"] != true {
		t.Fatalf("profil : %v", p)
	}
	if code, p := e.appel("DELETE", "/compte/desabonnement", lea, nil); code != 200 || p["desabonne"] != false {
		t.Fatalf("réabonnement : %d %v", code, p)
	}
	e.a.courriel("lea@exemple.org", "fr", "Essai", "Bonjour")
	if len(e.courrier.recus) != n1+2 {
		t.Fatal("e-mail non envoyé après le réabonnement")
	}
}
