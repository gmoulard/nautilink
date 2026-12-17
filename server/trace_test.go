package main

import (
	"strings"
	"testing"
	"time"
)

// Trace au navigateur (RG-NOT-06, D-159) : un e-mail par élément reçu, et
// un récapitulatif du journal à la fin de la navigation, avec le lien public
// de la navigation (D-247).
func TestTraceNavigateur(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Yann", "Mistral")
	e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false})
	id := uuid(t)
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	d := demarrage(bateau, tel, t0, 47.8, -3.9)
	d["debut"].(map[string]any)["id"] = uuid(t)
	if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
		t.Fatalf("démarrage : %d %v", code, r)
	}
	avant := e.courrier.nombre()
	p := position(uuid(t), t0.Add(30*time.Minute), 2, 47.75, -3.95)
	p["type"] = "position_manuelle"
	if code, _ := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
		t.Fatalf("position : %d", code)
	}
	// Renvoi du même élément : pas de nouvel e-mail.
	e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p)
	if e.courrier.nombre() != avant+1 {
		t.Fatalf("e-mails de trace : %d", e.courrier.nombre()-avant)
	}
	trace := e.courrier.dernier(t, "nav@exemple.org")
	if !strings.Contains(trace, "Position envoyée") || !strings.Contains(trace, "47.75000, -3.95000") ||
		!strings.Contains(trace, e.lienPublicDe(id)) { // lien public (D-247)
		t.Fatalf("e-mail de trace : %s", trace)
	}
	note := map[string]any{"id": uuid(t), "type": "note", "heureAcquisition": heure(t0.Add(40 * time.Minute)),
		"numeroOrdre": 3, "origine": "android", "texte": "Cap au 270"}
	e.appel("PUT", "/navigations/"+id+"/evenements/"+note["id"].(string), nav, note)
	fin := map[string]any{"id": uuid(t), "type": "fin", "heureAcquisition": heure(time.Now()), "numeroOrdre": 4, "origine": "android"}
	if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, fin); code != 200 {
		t.Fatalf("fin : %d %v", code, r)
	}
	recap := e.courrier.dernier(t, "nav@exemple.org")
	for _, attendu := range []string{"Journal de bord", "Début de navigation", "Position envoyée", "Cap au 270", "Fin de navigation", e.lienPublicDe(id)} {
		if !strings.Contains(recap, attendu) {
			t.Fatalf("récapitulatif sans « %s » : %s", attendu, recap)
		}
	}
}

// TestAucunAmiCocheEmail : RG-NOT-03, RG-NOT-06, D-361 (TS-NOT-18) : amis
// décochés « E-mail » : aucun e-mail du début à la fin, ni à eux ni au
// navigateur, incident compris ; le SOS part quand même, copie comprise.
func TestAucunAmiCocheEmail(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Yann", "Mistral")
	_, lea := e.appel("POST", "/contacts", nav, map[string]any{"nom": "Léa", "email": "lea@exemple.org", "inviter": false})
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	// naviguer avec la case « E-mail » de Léa ; rend les e-mails reçus par
	// chacun avant le SOS.
	naviguer := func(email bool) (aLea, aNav int) {
		t.Helper()
		avantLea, avantNav := e.courrier.nombrePour("lea@exemple.org"), e.courrier.nombrePour("nav@exemple.org")
		id := uuid(t)
		d := demarrage(bateau, tel, t0, 47.8, -3.9)
		d["debut"].(map[string]any)["id"] = uuid(t)
		d["casesAmis"] = []map[string]any{{"contactId": lea["id"], "email": email, "sms": false}}
		if code, r := e.appel("PUT", "/navigations/"+id, nav, d); code != 201 {
			t.Fatalf("démarrage : %d %v", code, r)
		}
		for i, typ := range []string{"position_manuelle", "note", "incident"} {
			p := position(uuid(t), t0.Add(time.Duration(10*i+10)*time.Minute), i+2, 47.75, -3.95)
			p["type"] = typ
			if typ != "position_manuelle" {
				p["texte"] = "Voile déchirée"
			}
			if code, r := e.appel("PUT", "/navigations/"+id+"/evenements/"+p["id"].(string), nav, p); code != 201 {
				t.Fatalf("%s : %d %v", typ, code, r)
			}
		}
		aLea, aNav = e.courrier.nombrePour("lea@exemple.org")-avantLea, e.courrier.nombrePour("nav@exemple.org")-avantNav
		al := alerteSos(bateau, id, t0.Add(45*time.Minute), true)
		al["appareilId"] = tel
		if code, r := e.appel("PUT", "/alertes-sos/"+uuid(t), nav, al); code != 201 {
			t.Fatalf("SOS : %d %v", code, r)
		}
		if l, n := e.courrier.nombrePour("lea@exemple.org")-avantLea, e.courrier.nombrePour("nav@exemple.org")-avantNav; l != aLea+1 || n != aNav+1 {
			t.Fatalf("SOS, case %v : %d e-mail à l'ami et %d copie, 1 et 1 attendus", email, l-aLea, n-aNav)
		}
		avantFin := e.courrier.nombrePour("nav@exemple.org")
		if code, r := e.appel("PUT", "/navigations/"+id+"/fin", nav, map[string]any{"id": uuid(t), "type": "fin",
			"heureAcquisition": heure(t0.Add(50 * time.Minute))}); code != 200 {
			t.Fatalf("fin : %d %v", code, r)
		}
		return aLea, aNav + e.courrier.nombrePour("nav@exemple.org") - avantFin
	}
	if l, n := naviguer(false); l != 0 || n != 0 {
		t.Fatalf("« E-mail » décochée : %d e-mails à l'ami, %d au navigateur, aucun attendu", l, n)
	}
	// Cochée : début et incident à l'ami ; leurs copies, la position, la
	// note, la copie de l'e-mail de fin (D-366) et le récapitulatif au
	// navigateur.
	if l, n := naviguer(true); l != 2 || n != 6 {
		t.Fatalf("« E-mail » cochée : %d e-mails à l'ami, %d au navigateur, 2 et 6 attendus", l, n)
	}
}

// nombrePour : nombre d'e-mails reçus à cette adresse.
func (c *courrierEssai) nombrePour(adresse string) (n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, r := range c.recus {
		if r.A == adresse {
			n++
		}
	}
	return n
}
