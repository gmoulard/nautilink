package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Ligne du journal d'une connexion par Google refusée depuis l'application
// mobile : canal, raison détaillée et contenu du jeton.
func TestJournalConnexionExterne(t *testing.T) {
	var sortie bytes.Buffer
	log.SetOutput(&sortie)
	defer log.SetOutput(os.Stderr)
	charge := base64.RawURLEncoding.EncodeToString([]byte(`{"iss":"https://accounts.google.com","aud":"client-android","sub":"123","email":"tom@example.org","email_verified":true,"iat":1,"exp":2}`))
	r := httptest.NewRequest("POST", "/v1/sessions", nil)
	v := &verificateurIdentite{clients: []string{"client-web"}}
	cause := fmt.Errorf("%w : destinataire \"client-android\" absent des clients attendus", errJetonIdentite)
	journalConnexionExterne(r, "google", "e."+charge+".s", "", v, "", cause, errNonAuthentifie())
	ligne := sortie.String()
	for _, attendu := range []string{"connexion google depuis application mobile", "refusée", "absent des clients attendus",
		"destinataire \"client-android\"", "adresse tom@example.org", "clients attendus [client-web]"} {
		if !strings.Contains(ligne, attendu) {
			t.Errorf("journal sans %q : %s", attendu, ligne)
		}
	}
	sortie.Reset()
	journalConnexionExterne(httptest.NewRequest("GET", "/connexion/google/retour", nil), "google", "", "", nil, "", nil, errAvertissement)
	if l := sortie.String(); !strings.Contains(l, "depuis Web") || !strings.Contains(l, "avertissement bêta à accepter") || !strings.Contains(l, "jeton : absent") {
		t.Errorf("journal inattendu : %s", l)
	}
}
