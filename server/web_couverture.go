package main

import "net/http"

// Page « couverture » d'une navigation (TODO-6.61, RG-NAV-58, D-380) : lien
// des alertes (RG-NOT-11), mêmes droits que la page de la navigation. Tracé,
// dernier point, couche de l'opérateur du téléphone de la navigation, choix
// des autres opérateurs et d'« Internet » ou « Appels et SMS », trous de
// réseau vécus (RG-NAV-60), légende, source et lien vers « Mon réseau mobile ».

type choixOperateur struct{ ID, Nom string }

type choixCouverture struct {
	Operateur  string // réseau affiché ; vide : aucun
	Usage      string
	Trous      bool
	Inconnu    bool // opérateur du téléphone inconnu : Orange montré (D-391)
	Trimestre  string
	Operateurs []choixOperateur
}

type donneesCouverture struct {
	donneesNavigation
	Choix choixCouverture
}

func init() {
	for fr, en := range map[string]string{
		"Couverture du réseau mobile : %s": "Mobile network coverage: %s",
		"Couverture du réseau mobile":      "Mobile network coverage",
		"Carte de couverture":              "Coverage map",
		"Opérateur":                        "Operator",
		"Aucun opérateur":                  "No operator",
		"Usage":                            "Use",
		"Internet":                         "Internet",
		"Appels et SMS":                    "Calls and SMS",
		"Trous de réseau vécus":            "Network gaps experienced",
		"Afficher":                         "Show",
		"L'opérateur du téléphone de cette navigation n'est pas connu : la couverture d'Orange est affichée, choisissez-en un autre si besoin.": "The operator of this navigation's phone is not known: Orange coverage is shown, pick another if needed.",
		"très bonne couverture":                              "very good coverage",
		"bonne couverture":                                   "good coverage",
		"couverture limitée":                                 "limited coverage",
		"transparent : zone inconnue de l'Arcep":             "transparent: area unknown to Arcep",
		"Réseau souvent absent (positions des utilisateurs)": "Network often missing (users' positions)",
		"Source : Arcep, Mon réseau mobile, %s":              "Source: Arcep, Mon réseau mobile, %s",
		"Source : Arcep, Mon réseau mobile":                  "Source: Arcep, Mon réseau mobile",
		"Mon réseau mobile":                                  "Mon réseau mobile",
		"Carte théorique de l'Arcep, qui ne garantit rien.":  "Theoretical Arcep map, which guarantees nothing.",
		"Masquer la couverture":                              "Hide coverage",
		"Couverture":                                         "Coverage",
		"Page de couverture du réseau mobile":                "Mobile network coverage page",
		"Réseau mobile":                                      "Mobile network",
		"Contribuer à la carte des trous de réseau":          "Contribute to the network gaps map",
		"Quand c'est coché, les positions de vos navigations arrivées en retard (pas de réseau) servent à la carte des trous de réseau, sans votre nom : le serveur ne garde que des comptes par case de 100 m. Décoché, elles ne comptent plus.": "When ticked, the positions of your navigations that arrived late (no network) feed the network gaps map, without your name: the server only keeps counts per 100 m square. Unticked, they no longer count.",
	} {
		if _, ok := anglais[fr]; !ok {
			anglais[fr] = en
		}
	}
	// Carte publique « Couverture réseau » (RG-NAV-64, D-408).
	anglais["Couverture réseau"] = "Network coverage"
	anglais["Cartes de couverture de l'Arcep par opérateur, et trous de réseau vécus par les utilisateurs de NautiLink et de Roadlink."] = "Arcep coverage maps by operator, and network gaps experienced by NautiLink and Roadlink users."
	anglais["Faites glisser la carte pour la déplacer ; + et − pour zoomer."] = "Drag the map to move it; + and − to zoom."
	anglais["La carte a besoin de JavaScript."] = "The map needs JavaScript."
	for fr, en := range map[string]string{"aucune": "none", "limitée": "limited", "bonne": "good", "très bonne": "very good",
		"pas de carte": "no map", "Aucune carte de couverture pour ce point.": "No coverage map for this point.",
		"Point posé": "Point set", "Couverture indisponible.": "Coverage unavailable.", "Cliquez sur la carte pour poser un point.": "Click the map to set a point."} {
		anglais[fr] = en
	}
	anglais["Retour"] = "Back"
	anglais["Zoomer"] = "Zoom in"
	anglais["Dézoomer"] = "Zoom out"
	anglais["Ma position"] = "My position"
	anglais["Position indisponible."] = "Position unavailable."
}

// donneesCarteCouverture : page publique « Couverture réseau » (RG-NAV-64,
// D-408), sans navigation : la carte se déplace, choix de l'opérateur, de
// l'usage et des trous de réseau vécus.
type donneesCarteCouverture struct {
	Choix choixCouverture
}

func (a *app) routesWebCouverture(mux *http.ServeMux, c string) {
	// Carte publique (RG-NAV-64, D-408), ouverte par le menu de l'Application
	// web et des applications mobiles NautiLink et Roadlink, avec ou sans
	// compte. Opérateur : Orange au départ (D-391) ; dalles des routes
	// publiques …/couverture/… (couverture.go, couverture_trous.go).
	mux.HandleFunc("GET "+c+"/couverture", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		ch := choixCouverture{Operateur: reseauParDefaut(""), Usage: usageInternet, Trous: true}
		if a.couv != nil {
			ch.Trimestre = a.couv.trimestre
		}
		for _, r := range reseauxCouverture {
			ch.Operateurs = append(ch.Operateurs, choixOperateur{ID: r, Nom: nomsReseaux[r]})
		}
		d.Titre, d.D = "Couverture du réseau mobile", donneesCarteCouverture{ch}
		origineSeulement(w)
		a.rendre(w, "couverture-carte.html", d)
		return nil
	}))
	mux.HandleFunc("GET "+c+"/navigations/{id}/couverture", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		n, err := a.donneesDeLaNavigation(r.Context(), s.utilisateur, r.PathValue("id"), d.langue())
		if err != nil {
			return err
		}
		q := r.URL.Query()
		ch := choixCouverture{Usage: usageInternet, Trous: true}
		if q.Get("vue") == "" { // ouverture : l'opérateur du téléphone, Orange s'il est inconnu (D-391)
			ch.Operateur = reseauParDefaut(n.Operateur)
		} else {
			ch.Operateur, ch.Trous = reseauDe(q.Get("operateur")), q.Get("trous") != ""
		}
		if q.Get("usage") == usageSms {
			ch.Usage = usageSms
		}
		ch.Inconnu = n.Operateur == ""
		if a.couv != nil {
			ch.Trimestre = a.couv.trimestre
		}
		for _, r := range reseauxCouverture {
			ch.Operateurs = append(ch.Operateurs, choixOperateur{ID: r, Nom: nomsReseaux[r]})
		}
		n.Carte.couvrir(d.Base, ch.Operateur, ch.Usage, ch.Trous)
		d.Titre, d.D = "Couverture du réseau mobile", donneesCouverture{n, ch}
		origineSeulement(w)
		a.rendre(w, "couverture.html", d)
		return nil
	}))
}
