package main

import (
	"strings"
	"testing"
	"time"
)

// TestPositionGpsSos : D-411 : alerte SOS de l'application mobile partie
// avec la dernière position connue, puis position du GPS : second e-mail
// « Position du SOS » aux amis alertés (copie au navigateur), marquée GPS et
// non « choisie sur la carte », SMS du serveur pour un abonné ; un envoi
// répété ne refait rien.
func TestPositionGpsSos(t *testing.T) {
	e := nouvelEssai(t)
	o := avecOctopush(t, e)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	e.abonner("nav@exemple.org")
	if code, r := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "telephone": "06 11 11 11 11",
		"email": "lea@exemple.org", "inviter": false}); code != 201 {
		t.Fatalf("ami : %d %v", code, r)
	}
	t0 := time.Now()
	sos := uuid(t)
	al := alerteSos(bateau, nil, t0, true)
	al["naturePosition"], al["appareilId"], al["declareSms"] = "derniere_connue", tel, true
	if code, r := e.appel("PUT", "/alertes-sos/"+sos, nav, al); code != 201 {
		t.Fatalf("SOS : %d %v", code, r)
	}
	if err := e.a.smsDuServeur(t.Context()); err != nil {
		t.Fatal(err)
	}
	avant, sms := e.courrier.nombre(), len(o.pour("+33611111111"))
	p := map[string]any{"latitude": 47.5, "longitude": -3.25, "precisionMetres": 8, "heureAcquisition": heure(t0.Add(30 * time.Second))}
	if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t)+"/position", nav, p); code != 404 {
		t.Fatalf("alerte inconnue : %d %v", code, r)
	}
	for i := 0; i < 2; i++ {
		if code, r := e.appelBrut("PUT", "/alertes-sos/"+sos+"/position", nav, p); code != 204 {
			t.Fatalf("position %d : %d %s", i, code, r)
		}
	}
	if err := e.a.smsDuServeur(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.courrier.mu.Lock()
	var lea, copie []string
	for _, m := range e.courrier.recus[avant:] {
		if strings.Contains(m.Texte, "Position GPS du téléphone de Navigateur") {
			switch m.A {
			case "lea@exemple.org":
				lea = append(lea, m.Texte)
			case "nav@exemple.org":
				copie = append(copie, m.Texte)
			}
		}
	}
	e.courrier.mu.Unlock()
	if len(lea) != 1 || strings.Contains(lea[0], "choisie sur la carte") || !strings.Contains(lea[0], "47") {
		t.Errorf("e-mail « Position du SOS » à Léa : %q", lea)
	}
	if len(copie) != 1 {
		t.Errorf("copie au navigateur : %d", len(copie))
	}
	l := o.pour("+33611111111")
	if len(l) != sms+1 || !strings.HasPrefix(l[len(l)-1], "SOS Alizé : position GPS ") {
		t.Errorf("SMS « Position du SOS » : %q", l)
	}
	if n := e.compter("SELECT count(*) FROM alertes_sos WHERE nature_position = 'actuelle' AND NOT position_choisie AND latitude = 47.5"); n != 1 {
		t.Errorf("alerte : position GPS non gardée (%d)", n)
	}
}
