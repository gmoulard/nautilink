package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func evenementEssai(id, typ string, h time.Time, lat, lon float64) evenementJSON {
	e := evenementJSON{ID: id, Type: typ, HeureAcquisition: h}
	if lat != 0 {
		e.Position = &positionJSON{Latitude: lat, Longitude: lon, HeureAcquisition: h}
	}
	return e
}

// journalEssai : début, positions, note située, photo, note vocale, SOS
// hors des heures affichées, position masquée, fin.
func journalEssai() []evenementJSON {
	t0 := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	texte := "Dauphins par le travers"
	note := evenementEssai("e3", "note", t0.Add(40*time.Minute), 47.66, -3.43)
	note.Texte = &texte
	photo := evenementEssai("e4", "photo", t0.Add(50*time.Minute), 0, 0)
	photo.Fichier = &fichierJSON{TypeMedia: "image/jpeg", Recu: true}
	vocal := evenementEssai("e5", "note_vocale", t0.Add(55*time.Minute), 0, 0)
	vocal.Fichier = &fichierJSON{TypeMedia: "audio/mp4"}
	masquee := evenementEssai("e8", "position_automatique", t0.Add(5*time.Hour), 48.5, -5.0)
	masquee.Masque = true
	lieu := "Port-Tudy"
	masquee.Lieu = &lieu // montrée sur la page (RG-JRN-13)
	sos := evenementEssai("e9", "sos", t0.Add(6*time.Hour), 47.50, -3.20)
	return []evenementJSON{
		evenementEssai("e1", "debut", t0, 47.70, -3.40),
		evenementEssai("e2", "position_automatique", t0.Add(30*time.Minute), 47.68, -3.42),
		note, photo, vocal,
		evenementEssai("e6", "fin", t0.Add(2*time.Hour), 47.64, -3.45),
		masquee, sos,
	}
}

// TestCarteDe : tracé sans les positions masquées (RG-NAV-22), SOS toujours
// marqué (RG-NAV-31), note située marquée, arrivée ou dernière position.
func TestCarteDe(t *testing.T) {
	c := carteDe(journalEssai(), false, nil, 800, 500, true, "fr")
	if n := strings.Count(c.Trace, ","); n != 4 {
		t.Fatalf("tracé de %d points : %q", n, c.Trace)
	}
	sortes := map[string]int{}
	for _, p := range c.Points {
		sortes[p.Sorte]++
		if p.Sorte == "sos" && !strings.HasPrefix(p.Titre, "Alerte SOS · 2026-11-20 15:00") {
			t.Errorf("titre du SOS : %q", p.Titre)
		}
	}
	if sortes["sos"] != 1 || sortes["evenement"] != 1 || sortes["depart"] != 1 || sortes["arrivee"] != 1 || sortes["position"] != 4 || sortes["derniere"] != 0 {
		t.Fatalf("points : %v", sortes)
	}
	if en := carteDe(journalEssai(), true, nil, 800, 500, false, "fr"); en.Points[5].Sorte != "derniere" || len(en.Dalles) != 0 {
		t.Fatalf("navigation en cours : %+v", en.Points)
	}
	if carteDe(nil, false, nil, 800, 500, true, "fr") != nil {
		t.Fatal("sans position : pas de carte")
	}
}

// TestJournalPresente : libellés (RG-JRN-02), lieu ou coordonnées
// (RG-JRN-10), seuls notes, photos, notes vocales et ajouts modifiables, et
// seulement par le navigateur (RG-JRN-06, RG-JRN-07).
func TestJournalPresente(t *testing.T) {
	l := journalPresente(journalEssai(), nil, true)
	if l[0].Libelle != "Début de navigation" || l[0].Lieu != "47,7000 N, 3,4000 O" || l[0].Modifiable {
		t.Fatalf("début : %+v", l[0])
	}
	modifiables := ""
	for _, j := range l {
		if j.Modifiable {
			modifiables += j.E.Type + " "
		}
	}
	if modifiables != "note photo note_vocale " || !l[3].Photo || !l[4].Vocal || !l[6].Masque {
		t.Fatalf("modifiables : %q", modifiables)
	}
	for _, j := range journalPresente(journalEssai(), nil, false) {
		if j.Modifiable {
			t.Fatal("ami : rien de modifiable")
		}
	}
}

func donneesNavEssai(navigateur, enCours bool) *donneesPage {
	n := navEssai("Alizé — Glénan", "terminee", "navigateur")
	if enCours {
		n = navEssai("Alizé — Glénan", "en_cours", "navigateur")
	}
	n.Navigateur = &personneJSON{Nom: "Paul"}
	n.Fiche = &bateauJSON{ID: "22222222-0000-4000-8000-000000000002", Nom: "Alizé", Type: "voilier", PortAttache: "Lorient", AUnePhoto: true}
	n.Amis = []amiJSON{{personneJSON: personneJSON{ID: "33333333-0000-4000-8000-000000000003", Nom: "Léa"}, Suit: true}, {personneJSON: personneJSON{Nom: "Secours"}}}
	n.PersonnesABord, n.Version = 3, 2
	evts := journalEssai()
	d := donneesNavigation{N: n, Navigateur: navigateur, EnCours: enCours, Destination: "Glénan", Frequence: libelleFrequence(60),
		Liens: "/navigations/" + n.ID, Fichiers: "/api/v1/fichiers/",
		Journal: journalPresente(evts, nil, navigateur), Carte: carteDe(evts, enCours, nil, 800, 500, true, "fr"), Curseur: 42,
		L: ligneNav{Depart: "2026-11-20 09:00 UTC", Duree: "2 h 05", Distance: distanceTexte(9260)}}
	probleme := "Voie d'eau"
	d.Alertes = []ligneAlerte{{A: alerteSosJSON{ProblemeRencontre: &probleme}, Heure: "2026-11-20 15:00 UTC", Lieu: "47,5000 N, 3,2000 O", HorsNavigation: true}}
	return &donneesPage{Base: "/nautilink", Connecte: true, Titre: n.Nom, D: d}
}

// TestRenduNavigation : cahier des charges 6.2 ; RG-NAV-29 (mentions de
// source), RG-JRN-09 (photo en grand, note vocale à écouter), RG-PAR-07
// (ami en lecture seule), RG-NAV-20 (suppression confirmée).
func TestRenduNavigation(t *testing.T) {
	page := rendu(t, "navigation.html", donneesNavEssai(true, false))
	for _, attendu := range []string{"<h1>Alizé — Glénan</h1>", "Navigation terminée", "Personnes à bord</dt><dd>3",
		"Fréquence des positions</dt><dd>1 heure", "Destination</dt><dd>Glénan", "/dalles/osm/",
		"/dalles/seamark/", "les contributeurs d'OpenStreetMap", "OpenSeaMap", "<polyline",
		`class="point sos"`, "Alerte SOS", "Voie d&#39;eau", "en dehors des heures de la navigation",
		"Dauphins par le travers", `<a href="/nautilink/api/v1/fichiers/e4"><img class="photo" src="/nautilink/api/v1/fichiers/e4"`,
		"Note vocale en cours d'envoi", "en dehors des heures affichées", `id="evenement-e3"`,
		"Port d'attache</dt><dd>Lorient", "/nautilink/api/v1/bateaux/22222222-0000-4000-8000-000000000002/photo",
		"Léa", "Secours", `href="/nautilink/navigations/11111111-0000-4000-8000-000000000001/modification">Modification</a>`,
		`data-curseur="42"`, `data-version="2"`, `data-etat="terminee"`} {
		if !strings.Contains(page, attendu) {
			t.Errorf("%q absent de la page du navigateur", attendu)
		}
	}
	if strings.Contains(page, "navigation.js") {
		t.Error("navigation terminée : pas de mise à jour en direct")
	}
	// Page « Modification » (RG-WEB-12) : retrait d'un ami, suppression.
	d := donneesNavEssai(true, false)
	nav := d.D.(donneesNavigation)
	nav.Edition = true
	d.D = nav
	edition := rendu(t, "navigation.html", d)
	for _, attendu := range []string{"Retirer de cette navigation", "Je confirme la suppression",
		`action="/nautilink/navigations/11111111-0000-4000-8000-000000000001/suppression"`} {
		if !strings.Contains(edition, attendu) {
			t.Errorf("%q absent de la page « Modification »", attendu)
		}
	}
	if strings.Contains(page, "Retirer de cette navigation") || strings.Contains(page, "Je confirme la suppression") {
		t.Error("page en lecture seule : retrait ou suppression affichés")
	}
	// Ordre chronologique du journal (RG-JRN-03).
	journal := page[strings.Index(page, "Journal de bord"):]
	if strings.Index(journal, "Début de navigation") > strings.Index(journal, "Dauphins") || strings.Index(journal, "Dauphins") > strings.Index(journal, "Fin de navigation") {
		t.Error("journal hors de l'ordre chronologique")
	}

	ami := rendu(t, "navigation.html", donneesNavEssai(false, true))
	if strings.Contains(ami, "/suppression") || strings.Contains(ami, "/retrait") || strings.Contains(ami, "/modification") {
		t.Error("ami : formulaires du navigateur ou lien « Modification » affichés")
	}
	for _, attendu := range []string{"Navigation en cours", "/nautilink/static/navigation.js", `data-etat="en_cours"`,
		`aria-live="polite"`, "Dernière position"} {
		if !strings.Contains(ami, attendu) {
			t.Errorf("%q absent de la page en cours", attendu)
		}
	}

	// « Instruments », en vert, sur la ligne de « Météo » et « Windy », pour
	// le navigateur d'une navigation en cours seulement : « Rose »,
	// « Courbes », « Vitesse & cap », « Polaire en direct » et « Carte »
	// (RG-NAV-73, D-20dec26-17:58-54).
	conduite := rendu(t, "navigation.html", donneesNavEssai(true, true))
	for _, attendu := range []string{"Position", `<a class="bouton compact" id="ouvrir-instruments"`, `id="instruments"`, `id="instrument-precedent"`,
		`id="instrument-suivant"`, `id="instruments-retour"`, `data-instrument="rose-courbes"`, `id="rose"`, `id="courbes"`, `id="courbe-cap"`, `id="courbes-direct"`,
		`data-instrument="polaire"`, `data-instrument="meteo"`, "/meteo-instant", "/polaire-direct?instrument=1", `id="vitesse-cap"`, `id="carte-cap"`,
		"Instruments", "Vitesse &amp; cap", "Retour", "Mode nuit", "nœuds", `id="vitesse-unite"`, `value="km/h"`,
		"/nautilink/static/conduite.js", "/nautilink/static/instruments.js"} {
		if !strings.Contains(conduite, attendu) {
			t.Errorf("%q absent de la page de conduite", attendu)
		}
	}
	for _, ancien := range []string{`id="ouvrir-vitesse-cap"`, `id="ouvrir-carte-cap"`, `id="ouvrir-polaire-direct"`} {
		if strings.Contains(conduite, ancien) {
			t.Errorf("%q encore sur la page de conduite (RG-NAV-73)", ancien)
		}
	}
	if i, j := strings.Index(conduite, "/meteo"), strings.Index(conduite, `id="ouvrir-instruments"`); i < 0 || j < i || strings.Contains(conduite[i:j], "</div>") {
		t.Error("« Instruments » hors de la ligne de « Météo » et « Windy »")
	}
	if strings.Contains(ami, "vitesse-cap") || strings.Contains(page, "vitesse-cap") {
		t.Error("« Vitesse & cap » hors de la conduite d'une navigation en cours")
	}

	// Partie « en direct » seule, pour static/navigation.js.
	var b bytes.Buffer
	if err := pages.ExecuteTemplate(&b, "navigation-direct", donneesNavEssai(false, true)); err != nil {
		t.Fatal(err)
	}
	if f := b.String(); strings.Contains(f, "<html") || !strings.Contains(f, "Journal de bord") || !strings.Contains(f, "<svg") {
		t.Fatalf("partie en direct : %s", f)
	}
}

// TestSecuriteCarte : les dalles de la carte sont permises par la politique
// de sécurité du contenu, rien d'autre hors du site.
func TestSecuriteCarte(t *testing.T) {
	h := nouveauRouteur(config{Chemin: "/nautilink"}, &base{})
	csp := requete(t, h, "/nautilink/").Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "img-src 'self' data:;") || !strings.Contains(csp, "default-src 'self'") {
		t.Fatalf("CSP : %q", csp)
	}
	if rec := requete(t, h, "/nautilink/static/navigation.js"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "X-Curseur") {
		t.Fatalf("navigation.js : %d", rec.Code)
	}
}

// TestPageNavigationWeb : avec PostgreSQL : page du navigateur et du
// ami, mise à jour en direct (une position envoyée par le téléphone
// apparaît), retrait d'un ami, accès refusé sans accès.
func TestPageNavigationWeb(t *testing.T) {
	e := nouvelEssai(t)
	nav, bateau, tel := e.marin("nav@exemple.org", "Navigateur", "Alizé")
	t0 := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	id, _, _ := e.naviguer(nav, bateau, tel, t0, nil)
	lea := e.compte("lea@exemple.org", "Léa")
	e.suivre(nav, lea, "lea@exemple.org", "navigateur", "")
	photo := uuid(t)
	if code, _ := e.appel("PUT", "/navigations/"+id+"/evenements/"+photo, nav, map[string]any{"id": photo, "type": "photo",
		"heureAcquisition": heure(t0.Add(time.Hour)), "fichier": map[string]any{"typeMedia": "image/jpeg"}}); code != 201 {
		t.Fatal("photo")
	}
	if code := e.fichier("PUT", photo, nav, "image/jpeg", append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{1}, 100)...)); code != 204 {
		t.Fatal("fichier de la photo")
	}

	web := e.webConnecte("nav@exemple.org")
	rec := web.envoyer("GET", "/nautilink/navigations/"+id, nil)
	page := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(page, "Alizé — Glénan") || !strings.Contains(page, "/api/v1/fichiers/"+photo) ||
		!strings.Contains(page, "navigation.js") || strings.Contains(page, "Retirer de cette navigation") ||
		!strings.Contains(page, ">Position</button>") || !strings.Contains(page, "/navigations/"+id+"/modification") {
		t.Fatalf("page du navigateur : %d %s", rec.Code, page)
	}
	// Page « Modification » (RG-WEB-12) : nom, chef de bord, journal, retrait
	// d'un ami ; pas de conduite ni de mise à jour en direct.
	rec = web.envoyer("GET", "/nautilink/navigations/"+id+"/modification", nil)
	if m := rec.Body.String(); rec.Code != 200 || !strings.Contains(m, "Modifier la navigation") || !strings.Contains(m, "Retirer de cette navigation") ||
		!strings.Contains(m, "Modifier ou supprimer") || strings.Contains(m, ">Position</button>") || strings.Contains(m, "navigation.js") {
		t.Fatalf("page « Modification » : %d %s", rec.Code, m)
	}
	if rec.Header().Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
		t.Fatal("origine à transmettre aux serveurs de dalles")
	}
	curseur := entre(page, `data-curseur="`, `"`)
	version := entre(page, `data-version="`, `"`)

	// Rien de nouveau : 204 ; une position reçue : la partie en direct la montre.
	direct := "/nautilink/navigations/" + id + "/direct?depuis=" + curseur + "&version=" + version
	if rec := web.envoyer("GET", direct, nil); rec.Code != 204 || rec.Header().Get("X-Etat") != "en_cours" {
		t.Fatalf("rien de nouveau : %d", rec.Code)
	}
	if code, _ := e.appel("PUT", "/navigations/"+id+"/evenements/"+uuid(t), nav, position("", t0.Add(90*time.Minute), 5, 47.5, -3.1)); code != 201 {
		t.Fatal("position")
	}
	// Montrée dans le journal seulement avec un nouveau nom de lieu (RG-JRN-13).
	if _, err := e.a.b.pool.Exec(context.Background(), `UPDATE evenements SET lieu = 'Port-Tudy', lieu_cherche = true
		WHERE latitude = 47.5`); err != nil {
		t.Fatal(err)
	}
	rec = web.envoyer("GET", direct, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "47,5000 N, 3,1000 O") || rec.Header().Get("X-Curseur") == curseur ||
		strings.Contains(rec.Body.String(), "<html") {
		t.Fatalf("nouvelle position : %d %s", rec.Code, rec.Body.String())
	}

	// Ami : lecture seule.
	webLea := e.webConnecte("lea@exemple.org")
	p := webLea.envoyer("GET", "/nautilink/navigations/"+id, nil).Body.String()
	if !strings.Contains(p, "Alizé — Glénan") || strings.Contains(p, "/retrait") || strings.Contains(p, "/suppression") {
		t.Fatalf("page de l'ami : %s", p)
	}
	if rec := webLea.envoyer("GET", "/nautilink/navigations/"+id+"/modification", nil); rec.Code == 200 {
		t.Fatalf("page « Modification » ouverte à un ami : %d", rec.Code)
	}
	if rec := webLea.envoyer("POST", "/nautilink/navigations/"+id+"/amis/"+e.id(lea)+"/retrait", map[string]string{}); rec.Code != 403 {
		t.Fatalf("retrait par un ami : %d", rec.Code)
	}
	// Retrait de cette navigation (RG-PAR-06) : plus d'accès.
	if rec := web.envoyer("POST", "/nautilink/navigations/"+id+"/amis/"+e.id(lea)+"/retrait", map[string]string{}); rec.Code != 303 ||
		rec.Header().Get("Location") != "/nautilink/navigations/"+id+"/modification?ok=retire" {
		t.Fatalf("retrait : %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := webLea.envoyer("GET", "/nautilink/navigations/"+id, nil); rec.Code != 404 {
		t.Fatalf("après le retrait : %d", rec.Code)
	}
	if rec := webLea.envoyer("GET", "/nautilink/navigations/"+id+"/direct", nil); rec.Code != 404 {
		t.Fatalf("partie en direct après le retrait : %d", rec.Code)
	}
}

// entre : texte entre debut et fin.
func entre(s, debut, fin string) string {
	i := strings.Index(s, debut)
	if i < 0 {
		return ""
	}
	s = s[i+len(debut):]
	return s[:strings.Index(s, fin)]
}

// TestNavigateurChefDeBord : la ligne « Navigateur » n'est donnée que si le
// chef de bord est quelqu'un d'autre (RG-WEB-12, D-202), sur la page et dans
// le PDF.
func TestNavigateurChefDeBord(t *testing.T) {
	for _, c := range []struct {
		chef    string
		affiche bool
	}{{"Paul", false}, {" paul ", false}, {"Marie", true}} {
		d := donneesNavEssai(true, false)
		nav := d.D.(donneesNavigation)
		nav.N.ChefDeBord = c.chef
		d.D = nav
		page := rendu(t, "navigation.html", d)
		if strings.Contains(page, "<dt>Navigateur</dt>") != c.affiche || !strings.Contains(page, "<dt>Chef de bord</dt><dd>"+c.chef) {
			t.Errorf("chef de bord %q : ligne « Navigateur » affichée %v attendue", c.chef, c.affiche)
		}
		if nav.N.NavigateurAffiche() != c.affiche {
			t.Errorf("chef de bord %q : NavigateurAffiche", c.chef)
		}
	}
}

// TestOrdreSectionsNavigation : TS-WEB-12 : journal de bord en dernier,
// après « Amis », puis les boutons « Modification » (navigateur seulement)
// et « Retour au log de nav » (RG-WEB-12, D-215) ; navigation en cours,
// pour son navigateur : journal de bord, carte, « Modification » (D-261).
func TestOrdreSectionsNavigation(t *testing.T) {
	for _, cas := range []struct{ navigateur, enCours bool }{{true, true}, {true, false}, {false, true}, {false, false}} {
		s := rendu(t, "navigation.html", donneesNavEssai(cas.navigateur, cas.enCours))
		amis, journal := strings.Index(s, `id="titre-personnes"`), strings.Index(s, `id="titre-journal"`)
		retour := strings.Index(s, `<a class="bouton secondaire" href="/nautilink/">Retour au log de nav</a>`)
		modif := strings.Index(s, `/modification">Modification</a>`)
		if cas.navigateur && cas.enCours { // D-261 : ni amis ni retour, carte après le journal
			carte := strings.Index(s, `id="titre-carte"`)
			if amis >= 0 || retour >= 0 || journal < 0 || carte < journal || modif < carte {
				t.Errorf("%+v : amis %d, journal %d, carte %d, modification %d, retour %d", cas, amis, journal, carte, modif, retour)
			}
			continue
		}
		if amis < 0 || journal < amis || retour < journal || strings.Count(s, `id="titre-journal"`) != 1 {
			t.Errorf("%+v : ordre amis %d, journal %d, retour %d", cas, amis, journal, retour)
		}
		if cas.navigateur && (modif < journal || modif > retour) || !cas.navigateur && strings.Contains(s, "/modification") {
			t.Errorf("%+v : bouton « Modification » à %d", cas, modif)
		}
		if cas.enCours && !strings.Contains(s, `<div id="direct-journal">`) {
			t.Errorf("%+v : journal hors de la partie en direct", cas)
		}
	}
}

// TestBoutonCouvertureCarteNavigation : petit bouton vert de la couverture
// du réseau du téléphone au-dessus de « Recentrer » sur la carte de
// « Instruments », calque partagé avec la carte publique (RG-NAV-65).
func TestBoutonCouvertureCarteNavigation(t *testing.T) {
	d := donneesNavEssai(true, true)
	n := d.D.(donneesNavigation)
	n.CouvTelephone = operateurCarte(reseauParDefaut("sfr"))
	d.D = n
	page := rendu(t, "navigation.html", d)
	i, j := strings.Index(page, `id="carte-cap-couverture"`), strings.Index(page, `id="carte-cap-recentrer"`)
	if i < 0 || j < i {
		t.Error("bouton de la couverture absent ou pas au-dessus de « Recentrer »")
	}
	for _, attendu := range []string{`id="carte-cap-couverture" aria-pressed="false"`, `id="carte-cap-point-destination"`, `id="carte-cap-drapeau"`, `aria-label="Couverture du réseau"`,
		`data-op="sfr"`, `data-couleur="#E2001A"`, "/nautilink/static/couverture-calque.js"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("%q absent de la carte de navigation", attendu)
		}
	}
	if operateurCarte(reseauParDefaut("")).ID != "orange" {
		t.Error("opérateur inconnu : Orange attendu")
	}
}

// TestNavigationBoutonCouverture : petit bouton vert de la couverture sur la
// carte de la navigation, décoché à l'ouverture, sans choix d'opérateur ni
// d'usage (RG-NAV-58, D-21dec26-12:06-873).
func TestNavigationBoutonCouverture(t *testing.T) {
	d := donneesNavEssai(true, false)
	n := d.D.(donneesNavigation)
	n.CouvTelephone = operateurCarte(reseauParDefaut("sfr"))
	d.D = n
	page := rendu(t, "navigation.html", d)
	for _, attendu := range []string{`class="bouton vert petit" role="button" aria-pressed="false"`, `?couverture=1"`, `aria-label="Couverture du réseau"`, "/static/couverture-carte.js"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("%q absent de la page décochée", attendu)
		}
	}
	for _, interdit := range []string{"data-couv-op", ">Couverture</a>", "Masquer la couverture"} {
		if strings.Contains(page, interdit) {
			t.Errorf("%q présent alors que la couverture est masquée", interdit)
		}
	}
	n.Couverture = true
	n.Carte.couvrir("/nautilink", n.CouvTelephone, true)
	d.D = n
	page = rendu(t, "navigation.html", d)
	for _, attendu := range []string{`aria-pressed="true"`, `data-couv-op="sfr"`, `data-couv-couleur="#E2001A"`, `data-couv-zoom="`, `class="trous"`, "Hachures \\ : Internet"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("%q absent de la page cochée", attendu)
		}
	}
}
