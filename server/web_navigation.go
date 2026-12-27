package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Page d'une navigation (TODO-6.2, cahier des charges 6.2) : informations
// générales et fiche du bateau (RG-NAV-16, RG-NAV-27, RG-PAR-08), carte
// (RG-NAV-29, RG-NAV-31), journal de bord chronologique avec photos et notes
// vocales (RG-JRN-02, RG-JRN-03, RG-JRN-09, RG-JRN-10), alertes SOS
// (RG-SOS-13), amis (RG-PAR-08, D-186). Page en lecture seule (RG-WEB-12,
// D-197) ; pour le navigateur, conduite d'une navigation en cours et, en
// bas, le lien « Modification » vers la page où se modifient le nom, le chef
// de bord et le journal, avec retrait d'un ami de cette navigation
// (RG-PAR-06), ajouts et « Supprimer » (RG-NAV-20). Lecture seule pour un
// ami (RG-PAR-07), sans le lien. Pendant une
// navigation en cours, static/navigation.js relit toutes les 30 secondes la
// partie « en direct » de la page avec le curseur « depuis » du journal
// (08-architecture.md §4).

// libellesEvenement : types d'événements du journal (RG-JRN-02).
var libellesEvenement = map[string]string{
	"debut": "Début de navigation", "position_automatique": "Position automatique",
	"position_manuelle": "Position manuelle", "note": "Note écrite", "photo": "Photo", "note_vocale": "Note vocale",
	"sos": "Alerte SOS", "fin": "Fin de navigation", "ajout": "Ajout complémentaire", "incident": "Incident - avarie",
	"parametres": "Paramètres navigation", "meteo": "Météo",
	typeNavigationLongue: "Navigation longue confirmée",
}

// ligneJournal : un événement du journal de bord.
type ligneJournal struct {
	E                  evenementJSON
	Libelle, Heure     string
	Lieu               string
	Photo, Vocal       bool
	Modifiable, Masque bool
	Meteo              string // vent d'un élément « Météo » (RG-NAV-57)
	// Position automatique sur une seule ligne : heure, lieu, position
	// (TODO-6.74) ; Lieu y garde seulement le nom du lieu.
	Auto        bool
	Coordonnees string
}

type ligneAlerte struct {
	A              alerteSosJSON
	Heure, Lieu    string
	HorsNavigation bool
}

type donneesNavigation struct {
	N                  navigationJSON
	L                  ligneNav
	Navigateur         bool // la page est vue par son navigateur
	Reprendre          bool // « Reprendre » : dernière navigation terminée du bateau (RG-NAV-81)
	EnCours, Corbeille bool
	Destination        string
	Frequence          string
	Carte              *carte
	Operateur          string         // réseau du téléphone de la navigation (RG-PRM-10), « orange »… ; vide : inconnu
	Couverture         bool           // couche « Couverture » affichée sur la carte (RG-NAV-58)
	CouvTelephone      choixOperateur // opérateur du téléphone sur la carte de « Instruments », Orange s'il est inconnu (RG-NAV-65)
	Journal            []ligneJournal
	Alertes            []ligneAlerte
	Curseur            int64
	Suppression        string            // date de suppression définitive, dans la corbeille
	Modifier           *modificationNav  // formulaires du navigateur (TODO-6.3), hors corbeille
	AvecTelephone      bool              // navigation rattachée à un téléphone, qui envoie ses positions (RG-WEB-06)
	Edition            bool              // page « Modification » (RG-WEB-12) ; sinon page en lecture seule
	Polaire            *donneesPolaire   // navigation terminée, navigateur et amis (RG-NAV-52, D-372)
	PolaireAnimee      *polaireAnimee    // polaire en direct, ou « Rejouer la polaire » sur la page (RG-NAV-63)
	Bord               *bordWeb          // « Moteur », « Voilure », « Vent » pendant la navigation (RG-NAV-53)
	Parametres         *parametresNav    // « Paramètres navigation » (RG-NAV-42), navigation en cours de son navigateur
	Public             bool              // page ouverte par le lien public, sans compte (RG-PAR-15)
	Liens, Fichiers    string            // début des adresses de la page (exports, direct) et des photos et notes vocales, après Base
	LienPublic         string            // lien public complet, pour son navigateur ; vide sans lien
	LienPublicFin      string            // fin de validité du lien public d'une navigation terminée
	SmsServeur         []ligneSmsServeur // SMS envoyés par le serveur (RG-SMS-14, D-313), pour son navigateur
	DernierVent        *ventRecuAffiche  // dernier vent reçu, navigation en cours (RG-NAV-56) ; nil sans vent
	VentReel           *ventReelAffiche  // vent de la flèche « Vent prévu » de « Vitesse & cap » (RG-NAV-44, D-420)
	AlluresRose        string            // noms des allures de « Rose », séparés par « | » (RG-NAV-74)
	DistanceChrono     string            // « 12,3 milles » dans le chronomètre (RG-NAV-10, TODO-6.71)
}

// ligneSmsServeur : SMS envoyé par le serveur, sur la page de la
// navigation.
type ligneSmsServeur struct {
	Heure, Type, Ami, Statut string
}

// EnNav : page d'une navigation en cours vue par son navigateur, hors
// « Modification » : « Pendant la navigation », journal de bord puis carte ;
// informations, bateau, lien public et amis sur la page « Modification »
// (RG-WEB-12, D-261).
func (d donneesNavigation) EnNav() bool { return d.Navigateur && d.EnCours && !d.Edition }

// DernierEnvoi : heure (secondes Unix) de la dernière position reçue par
// le serveur, sinon du début ; static/conduite.js en tire « Dernier envoi »
// et « prochain prévu » comme l'écran de l'application mobile (RG-NAV-10,
// D-229).
func (d donneesNavigation) DernierEnvoi() int64 {
	if p := d.N.DernierePosition; p != nil && p.Position != nil && !p.Position.HeureAcquisition.IsZero() {
		return p.Position.HeureAcquisition.Unix()
	}
	return d.N.Debut.Unix()
}

// journalPresente : lignes du journal ; modifiables : notes, photos, notes
// vocales et ajouts, par le navigateur, hors corbeille (RG-JRN-06, RG-JRN-07,
// RG-NAV-30).
func journalPresente(evts []evenementJSON, decalage *int, modifiable bool) []ligneJournal {
	return journalPresenteAvec(evts, decalage, modifiable, heureWeb, "fr")
}

// journalPresenteAvec : comme journalPresente, heures présentées par [h],
// lieux dans la langue [l] (le libellé du type reste en français : la page
// le traduit).
func journalPresenteAvec(evts []evenementJSON, decalage *int, modifiable bool, h formatHeure, lng string) []ligneJournal {
	l := []ligneJournal{}
	for _, e := range evts {
		j := ligneJournal{E: e, Libelle: libellesEvenement[e.Type], Heure: h(e.HeureAcquisition, decalage), Masque: e.Masque}
		if e.Position != nil {
			j.Lieu = lieuDans(lng, &lieuJSON{Nom: e.Lieu, Position: e.Position})
			if e.Position.ChoisieSurCarte { // RG-WEB-05, D-212
				j.Lieu += " (" + marqueChoisie(lng) + ")"
			}
			if e.Type == "position_automatique" {
				j.Auto = true
				j.Coordonnees = coordonneesDans(lng, *e.Position)
				j.Lieu = ""
				if e.Lieu != nil {
					j.Lieu = *e.Lieu
				}
			}
		}
		if e.Fichier != nil {
			j.Photo, j.Vocal = e.Fichier.TypeMedia == "image/jpeg", e.Fichier.TypeMedia == "audio/mp4"
		}
		if e.Type == "meteo" {
			j.Meteo = meteoDans(lng, e.Vent)
		}
		switch e.Type {
		case "note", "photo", "note_vocale", "ajout", "incident", "parametres":
			j.Modifiable = modifiable
		}
		l = append(l, j)
	}
	return l
}

// sansRepetitions : journal affiché (RG-JRN-13, D-448, D-22dec26-16:44-337) : une position
// automatique n'est montrée que quand le nom du lieu change ; sans nom, elle
// est cachée. Les exports, faits sur le journal entier, la gardent.
func sansRepetitions(journal []ligneJournal) []ligneJournal {
	r := []ligneJournal{}
	dernier := ""
	for _, j := range journal {
		nom := ""
		if j.E.Lieu != nil {
			nom = *j.E.Lieu
		}
		repetee := j.E.Type == "position_automatique" && (nom == "" || nom == dernier)
		if nom != "" {
			dernier = nom
		}
		if !repetee {
			r = append(r, j)
		}
	}
	return r
}

// JournalAffiche : journal montré sur la page (RG-JRN-13).
func (d donneesNavigation) JournalAffiche() []ligneJournal { return sansRepetitions(d.Journal) }

// carteDe : tracé des positions non masquées (RG-NAV-22) ; départ, arrivée
// ou dernière position ; notes, photos et notes vocales situées ; alertes
// SOS, même hors des heures affichées (RG-NAV-31). Titres des points dans
// la langue [l].
func carteDe(evts []evenementJSON, enCours bool, decalage *int, largeur, hauteur float64, avecDalles bool, l string) *carte {
	var trace, points, marques []pointCarte
	var heures []string
	for _, e := range evts {
		if e.Position == nil {
			continue
		}
		h := heureWeb(e.HeureAcquisition, decalage)
		p := pointCarte{Latitude: e.Position.Latitude, Longitude: e.Position.Longitude, Titre: traduire(l, libellesEvenement[e.Type]) + " · " + h}
		switch {
		case e.Type == "sos":
			p.Sorte = "sos"
			marques = append(marques, p)
			continue
		case e.Masque:
			continue
		case e.Type == "incident": // mis en évidence (RG-JRN-11)
			p.Sorte = "incident"
			marques = append(marques, p)
		case e.Type == "note" || e.Type == "photo" || e.Type == "note_vocale" || e.Type == "ajout":
			p.Sorte = "evenement"
			marques = append(marques, p)
		}
		trace = append(trace, pointCarte{Latitude: p.Latitude, Longitude: p.Longitude})
		points = append(points, pointCarte{Latitude: p.Latitude, Longitude: p.Longitude, Sorte: "position", Titre: p.Titre})
		heures = append(heures, h)
	}
	if len(trace) > 0 {
		dep, der := trace[0], trace[len(trace)-1]
		dep.Sorte, dep.Titre = "depart", traduire(l, "Départ")+" · "+heures[0]
		der.Sorte, der.Titre = "arrivee", traduire(l, "Arrivée")+" · "+heures[len(heures)-1]
		if enCours {
			der.Sorte, der.Titre = "derniere", traduire(l, "Dernière position")+" · "+heures[len(heures)-1]
		}
		points = append(points, dep, der)
	}
	// Les marques des événements et des SOS passent au-dessus du tracé.
	return cadrer(trace, append(points, marques...), largeur, hauteur, avecDalles)
}

// donneesDeLaNavigation : tout ce qu'affichent la page et les exports CSV et
// YAML, heures de l'Application web (heure locale seule, D-201), textes
// dans la langue [l] (« fr » pour les exports).
func (a *app) donneesDeLaNavigation(ctx context.Context, utilisateur, id, l string) (donneesNavigation, error) {
	return a.donneesDeLaNavigationAvec(ctx, utilisateur, id, heureWeb, l)
}

// donneesDeLaNavigationAvec : comme donneesDeLaNavigation, heures présentées
// par [h] (heurePDF pour le PDF : heure locale puis UTC, D-151).
func (a *app) donneesDeLaNavigationAvec(ctx context.Context, utilisateur, id string, h formatHeure, l string) (donneesNavigation, error) {
	n, role, err := a.navigationVue(ctx, utilisateur, id)
	if err != nil {
		return donneesNavigation{}, err
	}
	return a.donneesVues(ctx, n, role, utilisateur, h, l)
}

// donneesVues : données de la page de [n] vue avec le rôle [role]
// (« navigateur », « ami » ou « public », RG-PAR-15). Vue publique : ni
// navigations voisines, ni amis, ni coordonnées du navigateur.
func (a *app) donneesVues(ctx context.Context, n navLigne, role, utilisateur string, h formatHeure, l string) (donneesNavigation, error) {
	var d donneesNavigation
	var err error
	if d.N, err = a.detailler(ctx, n, role); err != nil {
		return d, err
	}
	d.Liens, d.Fichiers = "/navigations/"+n.id, "/api/v1/fichiers/"
	if role == "navigateur" && d.N.Etat == "terminee" { // RG-NAV-81
		if err = a.b.pool.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM navigations x, navigations n
			WHERE n.id = $1 AND x.bateau_id = n.bateau_id AND x.navigateur_id = n.navigateur_id
			AND x.id <> n.id AND x.fin IS NOT NULL AND x.supprimee_le IS NULL AND x.debut > n.debut)`,
			n.id).Scan(&d.Reprendre); err != nil {
			return d, err
		}
	}
	if role == "public" {
		d.Public = true
		d.N.Amis = nil
		d.N.Navigateur.Telephone, d.N.Navigateur.Email = nil, nil
		d.Liens = "/public/" + *n.jetonPublic
		d.Fichiers = d.Liens + "/fichiers/"
		utilisateur = n.navigateur // alertes SOS de la navigation
	} else if d.N.PrecedenteID, d.N.SuivanteID, err = a.voisines(ctx, utilisateur, n); err != nil {
		return d, err
	}
	if n.jetonPublic != nil && role == "navigateur" && n.supprimee == nil {
		d.LienPublic = a.cfg.AdressePublique + "/public/" + *n.jetonPublic
		if fin := finLienPublic(n); fin != nil {
			d.LienPublicFin = dateDans(l, *fin, n.decalage)
		}
	}
	d.Navigateur, d.EnCours, d.Corbeille = role == "navigateur", d.N.Etat == "en_cours", d.N.Etat == "corbeille"
	d.AvecTelephone = n.appareil != ""
	if d.AvecTelephone {
		var op string
		_ = a.b.pool.QueryRow(ctx, "SELECT operateur FROM appareils WHERE id::text = $1", n.appareil).Scan(&op)
		d.Operateur = reseauDe(op)
	}
	if d.Corbeille {
		d.Suppression = dateDans(l, *d.N.SupprimeeDefinitivementLe, n.decalage)
	}
	if d.EnCours {
		d.DernierVent = dernierVentDans(l, d.N.DernierVent, n.decalage)
		d.VentReel = ventReelDans(d.N.DernierVent)
		allures := textesPolaireDe(l).AlluresDirectes
		d.AlluresRose = strings.Join(allures[:], "|")
		d.DistanceChrono = millesChronoDans(l, d.N.DistanceMetres)
	}
	if d.L, err = a.ligneDeAvec(ctx, d.N, h, l); err != nil {
		return d, err
	}
	if n.destination != nil {
		d.Destination = n.destination.Texte
		if d.Destination == "" && n.destination.Position != nil {
			d.Destination = coordonneesDans(l, *n.destination.Position)
		}
	}
	d.Frequence = frequenceSecondesDans(l, n.frequenceSecondes)
	if d.Navigateur && d.EnCours {
		if d.Parametres, err = a.parametresNavDe(ctx, utilisateur, n, l); err != nil {
			return d, err
		}
	}
	evts, _, curseur, err := a.journalDeBord(ctx, n, 0)
	if err != nil {
		return d, err
	}
	d.Curseur = curseur
	if d.Navigateur && d.EnCours { // « Moteur », « Voilure », « Vent » (RG-NAV-53)
		if d.Bord, err = a.bordDe(ctx, n, evts, l); err != nil {
			return d, err
		}
	}
	d.Journal = journalPresenteAvec(evts, n.decalage, d.Navigateur && !d.Corbeille, h, l)
	d.Carte = carteDe(evts, d.EnCours, n.decalage, 800, 500, true, l)
	alertes, err := a.alertes(ctx, utilisateur, "", n.id)
	if err != nil {
		return d, err
	}
	for i := len(alertes) - 1; i >= 0; i-- { // ordre chronologique
		al := alertes[i]
		la := ligneAlerte{A: al, Heure: h(al.HeureDeclenchement, n.decalage), HorsNavigation: n.masque(al.HeureDeclenchement)}
		if al.Position != nil {
			la.Lieu = coordonneesDans(l, *al.Position)
			if al.Position.ChoisieSurCarte {
				la.Lieu += " (" + marqueChoisie(l) + ")"
			}
		}
		d.Alertes = append(d.Alertes, la)
	}
	if d.Navigateur && !d.Corbeille {
		if d.Modifier, err = a.modificationDe(ctx, utilisateur, n); err != nil {
			return d, err
		}
	}
	if d.Navigateur && !d.Public { // RG-SMS-14, D-313
		liste, err := a.smsServeurDeNavigation(ctx, n.id)
		if err != nil {
			return d, err
		}
		for _, x := range liste {
			ami := x.Nom
			if ami == "" {
				ami = telephoneLisible(x.Telephone)
			} else {
				ami += " (" + telephoneLisible(x.Telephone) + ")"
			}
			d.SmsServeur = append(d.SmsServeur, ligneSmsServeur{Heure: h(x.CreeLe, n.decalage), Type: libelleTypeSms(l, x.Type),
				Ami: ami, Statut: libelleStatutSms(l, x.Statut, x.Livraison)})
		}
	}
	return d, nil
}

func init() {
	messages["retire"] = "Cet ami n'a plus accès à cette navigation."
}

// origineSeulement : les serveurs de dalles d'OpenStreetMap demandent
// l'origine de la page (règles d'usage), jamais son chemin, qui contient
// l'identifiant de la navigation.
func origineSeulement(w http.ResponseWriter) {
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
}

func (a *app) routesWebNavigations(mux *http.ServeMux, c string) {
	mux.HandleFunc("GET "+c+"/navigations/{id}", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		n, err := a.donneesDeLaNavigation(r.Context(), s.utilisateur, r.PathValue("id"), d.langue())
		if err != nil {
			return err
		}
		if n.Public {
			// Pas de polaire sur le lien public.
		} else if !n.EnCours { // pas de « Polaire de la navigation » pendant la navigation (RG-NAV-52)
			pts, nl, err := a.polaireNavigation(r.Context(), s.utilisateur, n.N.ID)
			if err != nil {
				return err
			}
			base := d.Base + "/navigations/" + n.N.ID
			// Pas assez de points (aucune case) : pas de section (RG-NAV-72).
			if calculerPolaire(pts, optionsPolaire{}).maximum() > 0 {
				n.Polaire = donneesPolaireDe(pts, optionsDe(r), d.langue(), base+"#polaire", base+"/polaire.pol")
				n.PolaireAnimee = polaireAnimeeDe(d.Base, nl, pts, a.momentPolaire(r, nl), optionsDe(r))
			}
		}
		n.CouvTelephone = operateurCarte(reseauParDefaut(n.Operateur))
		n.Couverture = r.URL.Query().Get("couverture") == "1"
		if n.Couverture { // RG-NAV-58 : désactivée par défaut
			n.Carte.couvrir(d.Base, n.CouvTelephone, true)
		}
		d.Titre, d.D = n.N.Nom, n
		origineSeulement(w)
		a.rendre(w, "navigation.html", d)
		return nil
	}))
	// Page « Modification » (RG-WEB-12) : son navigateur seulement, hors
	// corbeille (RG-NAV-30).
	mux.HandleFunc("GET "+c+"/navigations/{id}/modification", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if _, err := a.navigationModifiable(r.Context(), s.utilisateur, r.PathValue("id")); err != nil {
			return err
		}
		n, err := a.donneesDeLaNavigation(r.Context(), s.utilisateur, r.PathValue("id"), d.langue())
		if err != nil {
			return err
		}
		n.Edition = true
		d.Titre, d.D = "Modification — "+n.N.Nom, n
		origineSeulement(w)
		a.rendre(w, "navigation.html", d)
		return nil
	}))
	// Partie « en direct » de la page, relue par static/navigation.js : 204
	// tant que rien n'a changé depuis le curseur et la version reçus.
	mux.HandleFunc("GET "+c+"/navigations/{id}/direct", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		n, _, err := a.navigationVue(r.Context(), s.utilisateur, r.PathValue("id"))
		if err != nil {
			return err
		}
		q := r.URL.Query()
		depuis, _ := strconv.ParseInt(q.Get("depuis"), 10, 64)
		evts, supprimes, curseur, err := a.journalDeBord(r.Context(), n, depuis)
		if err != nil {
			return err
		}
		if n.enCours() && len(evts) == 0 && len(supprimes) == 0 && q.Get("version") == strconv.Itoa(n.version) {
			w.Header().Set("X-Etat", "en_cours")
			w.Header().Set("X-Curseur", strconv.FormatInt(curseur, 10))
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
		nav, err := a.donneesDeLaNavigation(r.Context(), s.utilisateur, n.id, d.langue())
		if err != nil {
			return err
		}
		if nav.Couverture = q.Get("couverture") == "1"; nav.Couverture {
			nav.CouvTelephone = operateurCarte(reseauParDefaut(nav.Operateur))
			nav.Carte.couvrir(d.Base, nav.CouvTelephone, true)
		}
		d.D = nav
		w.Header().Set("X-Etat", nav.N.Etat)
		w.Header().Set("X-Curseur", strconv.FormatInt(nav.Curseur, 10))
		w.Header().Set("X-Version", strconv.Itoa(nav.N.Version))
		origineSeulement(w)
		a.rendre(w, "navigation-direct", d)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/navigations/{id}/amis/{ami}/retrait", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		if err := a.retirerDeLaNavigation(r.Context(), s.utilisateur, r.PathValue("id"), r.PathValue("ami")); err != nil {
			return err
		}
		http.Redirect(w, r, c+"/navigations/"+r.PathValue("id")+"/modification?ok=retire", http.StatusSeeOther)
		return nil
	}))
}

// pointsCardinaux : rose des vents à 16 directions, de N dans le sens des
// aiguilles d'une montre, abrégée dans la langue [l] (mêmes textes que
// compassPoints de l'application mobile).
func pointsCardinaux(l string) []string {
	switch l {
	case "en":
		return strings.Split("N,NNE,NE,ENE,E,ESE,SE,SSE,S,SSW,SW,WSW,W,WNW,NW,NNW", ",")
	case "de":
		return strings.Split("N,NNO,NO,ONO,O,OSO,SO,SSO,S,SSW,SW,WSW,W,WNW,NW,NNW", ",")
	}
	return strings.Split("N,NNE,NE,ENE,E,ESE,SE,SSE,S,SSO,SO,OSO,O,ONO,NO,NNO", ",")
}

// moisAbreges : mois abrégés dans la langue [l], pour « 17 déc 21:40 »
// (mêmes textes que monthsShort de l'application mobile, D-401).
func moisAbreges(l string) []string {
	switch l {
	case "en":
		return strings.Split("jan,feb,mar,apr,may,jun,jul,aug,sep,oct,nov,dec", ",")
	case "de":
		return strings.Split("Jan,Feb,Mär,Apr,Mai,Jun,Jul,Aug,Sep,Okt,Nov,Dez", ",")
	case "es":
		return strings.Split("ene,feb,mar,abr,may,jun,jul,ago,sep,oct,nov,dic", ",")
	case "it":
		return strings.Split("gen,feb,mar,apr,mag,giu,lug,ago,set,ott,nov,dic", ",")
	}
	return strings.Split("janv,févr,mars,avr,mai,juin,juil,août,sept,oct,nov,déc", ",")
}

// jourMoisHeure : « 17 déc 21:40 » à l'heure du téléphone du navigateur ;
// sans fuseau connu, en UTC avec la mention (RG-PRM-07, D-401).
func jourMoisHeure(l string, t time.Time, decalage *int) string {
	z, suffixe := time.UTC, " UTC"
	if decalage != nil {
		z, suffixe = time.FixedZone("", *decalage*60), ""
	}
	t = t.In(z)
	return fmt.Sprintf("%d %s %s%s", t.Day(), moisAbreges(l)[t.Month()-1], t.Format("15:04"), suffixe)
}

// nomModele : modèle de Météo-France tel qu'affiché, « Arome », « Arpège
// Europe » (D-401).
func nomModele(m string) string {
	return strings.NewReplacer("AROME", "Arome", "ARPEGE", "Arpège").Replace(m)
}

// ventRecuAffiche : dernier vent reçu, toujours sur deux lignes (RG-NAV-56,
// D-420) : première ligne en trois formes, de la plus longue à la plus
// courte (direction en clair, direction abrégée, puis nœuds abrégés),
// choisie par static/navigation.js d'après la place ; puis la source.
type ventRecuAffiche struct {
	Complet, Abrege, Court string
	Source                 string
}

// String : forme complète, sans JavaScript.
func (v *ventRecuAffiche) String() string {
	if v == nil {
		return ""
	}
	return v.Complet + "\n" + v.Source
}

// dernierVentDans : dernier vent reçu, sur deux lignes : « Vent 12 nœuds,
// rafales 18 nœuds, 250° (ouest-sud-ouest) » puis « Arome 17 déc 10:25 »
// ou « Mer peu agitée 0,6 m MFWAM 17 déc 10:25 » (RG-NAV-56, D-373, D-401, D-420) ; nil sans vent.
func dernierVentDans(l string, brut json.RawMessage, decalage *int) *ventRecuAffiche {
	var v ventJSON
	if len(brut) == 0 || json.Unmarshal(brut, &v) != nil || v.HeurePrevision.IsZero() {
		return nil
	}
	f := int(math.Round(v.VitesseNoeuds))
	var s, court string
	if v.RafalesNoeuds != nil {
		r := int(math.Round(*v.RafalesNoeuds))
		s = traduire(l, "Vent %d nœuds, rafales %d nœuds, %d°", f, r, v.DirectionDegres)
		court = fmt.Sprintf(ventCourt(l, true), f, r, v.DirectionDegres)
	} else {
		s = traduire(l, "Vent %d nœuds, %d°", f, v.DirectionDegres)
		court = fmt.Sprintf(ventCourt(l, false), f, v.DirectionDegres)
	}
	i := int(math.Round(float64(((v.DirectionDegres%360)+360)%360)/22.5)) % 16
	c := pointsCardinaux(l)[i]
	// Seconde ligne : état de la mer et son modèle, sinon le modèle du
	// vent, puis l'heure (D-449).
	source := nomModele(v.Modele)
	if v.HauteurVaguesMetres != nil && v.EtatMer != "" {
		source = ligneMer(l, v.EtatMer, *v.HauteurVaguesMetres) + " MFWAM"
	} else if source == "" {
		source = v.Source
	}
	return &ventRecuAffiche{
		Complet: s + " (" + pointsCardinauxComplets(l)[i] + ")",
		Abrege:  s + " (" + c + ")",
		Court:   court + " (" + c + ")",
		Source:  source + " " + jourMoisHeure(l, v.HeurePrevision, decalage),
	}
}

// ligneMer : « Mer peu agitée 0,6 m », mêmes textes que seaStateLine de
// l'application mobile (D-449).
func ligneMer(l, etat string, h float64) string {
	hauteur := strconv.FormatFloat(h, 'f', 1, 64)
	if l != "en" {
		hauteur = strings.Replace(hauteur, ".", ",", 1)
	}
	return phraseMer(l, etat) + " " + hauteur + " m"
}

// etatsMer : états de la mer rendus par etatMerDouglas.
var etatsMer = []string{"calme", "calme, ridée", "belle", "peu agitée", "agitée", "forte", "très forte", "grosse", "très grosse", "énorme"}

// phraseMer : « Mer peu agitée » dans la langue [l].
func phraseMer(l, etat string) string {
	autres := map[string][3]string{
		"calme": {"calma", "calmo", "spiegelglatte See"}, "calme, ridée": {"rizada", "quasi calmo", "ruhige See"},
		"belle": {"marejadilla", "poco mosso", "schwach bewegte See"}, "peu agitée": {"marejada", "mosso", "leicht bewegte See"},
		"agitée": {"fuerte marejada", "molto mosso", "mäßig bewegte See"}, "forte": {"gruesa", "agitato", "grobe See"},
		"très forte": {"muy gruesa", "molto agitato", "sehr grobe See"}, "grosse": {"arbolada", "grosso", "hohe See"},
		"très grosse": {"montañosa", "molto grosso", "sehr hohe See"}, "énorme": {"enorme", "tempestoso", "außergewöhnlich schwere See"},
	}[etat]
	switch l {
	case "en":
		return "Sea " + etatMerAnglais(etat)
	case "es":
		return "Mar " + autres[0]
	case "it":
		return "Mare " + autres[1]
	case "de":
		return autres[2]
	}
	return "Mer " + etat
}

// ventCourt : vent avec les nœuds abrégés, mêmes textes que
// latestWindShort de l'application mobile (D-420).
func ventCourt(l string, rafales bool) string {
	t := map[string][2]string{
		"fr": {"Vent %d nd, rafales %d nd, %d°", "Vent %d nd, %d°"},
		"en": {"Wind %d kn, gusts %d kn, %d°", "Wind %d kn, %d°"},
		"es": {"Viento %d nd, rachas %d nd, %d°", "Viento %d nd, %d°"},
		"it": {"Vento %d nd, raffiche %d nd, %d°", "Vento %d nd, %d°"},
		"de": {"Wind %d kn, Böen %d kn, %d°", "Wind %d kn, %d°"},
	}
	f, ok := t[l]
	if !ok {
		f = t["fr"]
	}
	if rafales {
		return f[0]
	}
	return f[1]
}

// pointsCardinauxComplets : directions en clair, mêmes textes que
// compassPointsFull de l'application mobile (D-420).
func pointsCardinauxComplets(l string) []string {
	switch l {
	case "en":
		return strings.Split("north,north-northeast,northeast,east-northeast,east,east-southeast,southeast,south-southeast,south,south-southwest,southwest,west-southwest,west,west-northwest,northwest,north-northwest", ",")
	case "de":
		return strings.Split("Nord,Nordnordost,Nordost,Ostnordost,Ost,Ostsüdost,Südost,Südsüdost,Süd,Südsüdwest,Südwest,Westsüdwest,West,Westnordwest,Nordwest,Nordnordwest", ",")
	case "es":
		return strings.Split("norte,nornordeste,nordeste,estenordeste,este,estesudeste,sudeste,sudsudeste,sur,sudsudoeste,sudoeste,oestesudoeste,oeste,oestenoroeste,noroeste,nornoroeste", ",")
	case "it":
		return strings.Split("nord,nord-nord-est,nord-est,est-nord-est,est,est-sud-est,sud-est,sud-sud-est,sud,sud-sud-ovest,sud-ovest,ovest-sud-ovest,ovest,ovest-nord-ovest,nord-ovest,nord-nord-ovest", ",")
	}
	return strings.Split("nord,nord-nord-est,nord-est,est-nord-est,est,est-sud-est,sud-est,sud-sud-est,sud,sud-sud-ouest,sud-ouest,ouest-sud-ouest,ouest,ouest-nord-ouest,nord-ouest,nord-nord-ouest", ",")
}

// ventReelAffiche : vent de « Vitesse & cap » (RG-NAV-44, D-420) :
// direction d'où vient le dernier vent reçu, pour la flèche « Vent prévu »
// de la boussole.
type ventReelAffiche struct {
	Direction      int
	Force, Rafales string // en nœuds, pour « Rose » (RG-NAV-74) ; vides si inconnues
}

// ventReelDans : vent de [brut] pour la flèche « Vent prévu » ; nil sans
// vent.
func ventReelDans(brut json.RawMessage) *ventReelAffiche {
	var v ventJSON
	if len(brut) == 0 || json.Unmarshal(brut, &v) != nil || v.HeurePrevision.IsZero() {
		return nil
	}
	r := &ventReelAffiche{Direction: ((v.DirectionDegres % 360) + 360) % 360,
		Force: strconv.Itoa(int(math.Round(v.VitesseNoeuds)))}
	if v.RafalesNoeuds != nil {
		r.Rafales = strconv.Itoa(int(math.Round(*v.RafalesNoeuds)))
	}
	return r
}

// meteoDans : vent d'un élément « Météo » du journal (RG-NAV-57) dans la
// langue [l] : « Vent 12 nœuds, rafales 18 nœuds, 250° — Météo-France
// (AROME) » ; vide sans vent.
func meteoDans(l string, v *ventJSON) string {
	if v == nil {
		return ""
	}
	f := int(math.Round(v.VitesseNoeuds))
	var s string
	if v.RafalesNoeuds != nil {
		s = traduire(l, "Vent %d nœuds, rafales %d nœuds, %d°", f, int(math.Round(*v.RafalesNoeuds)), v.DirectionDegres)
	} else {
		s = traduire(l, "Vent %d nœuds, %d°", f, v.DirectionDegres)
	}
	s += " — " + v.Source
	if v.Modele != "" {
		s += " (" + v.Modele + ")"
	}
	return s
}
