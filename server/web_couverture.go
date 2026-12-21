package main

import "net/http"

// Page « couverture » d'une navigation (TODO-6.61, RG-NAV-58, D-380) : lien
// des alertes (RG-NOT-11), mêmes droits que la page de la navigation. Tracé,
// dernier point, couche de l'opérateur du téléphone de la navigation, choix
// des autres opérateurs et d'« Internet » ou « Appels et SMS », trous de
// réseau vécus (RG-NAV-60), légende, source et lien vers « Mon réseau mobile ».

type choixOperateur struct{ ID, Nom, Couleur, Texte, Zone string }

// territoires : cadre (ouest, sud, est, nord, en degrés) de chaque territoire
// où l'Arcep publie des cartes de couverture (docs/etudes/couverture-reseau.md
// § « Outre-mer en last/ »).
var territoires = map[string]string{
	"metropole":   "-5.5,41.2,9.8,51.2",
	"guadeloupe":  "-61.9,15.8,-60.9,16.6",
	"martinique":  "-61.3,14.3,-60.8,14.95",
	"guyane":      "-54.7,2.1,-51.5,5.8",
	"saintbarth":  "-62.95,17.85,-62.75,17.97",
	"saintmartin": "-63.2,18.0,-62.95,18.15",
	"lareunion":   "55.2,-21.4,55.9,-20.85",
	"mayotte":     "44.95,-13.05,45.35,-12.6",
}

// territoiresReseaux : territoires de chaque réseau. Les pastilles ne
// montrent que les réseaux de la zone affichée (D-21dec26-09:32-534).
var territoiresReseaux = map[string][]string{
	"orange": {"metropole", "lareunion", "mayotte"}, "sfr": {"metropole"}, "bouygues": {"metropole"}, "free": {"metropole"},
	"orca":  {"guadeloupe", "martinique", "guyane", "saintbarth", "saintmartin"},
	"omt":   {"guadeloupe", "martinique", "guyane"},
	"frca":  {"guadeloupe", "martinique", "guyane", "saintbarth", "saintmartin"},
	"digic": {"guadeloupe", "martinique", "guyane", "saintbarth", "saintmartin"},
	"dauph": {"saintbarth", "saintmartin"}, "uts": {"saintmartin"},
	"srr": {"lareunion", "mayotte"}, "telc": {"lareunion", "mayotte"}, "zeop": {"lareunion"}, "maor": {"mayotte"},
}

// zoneReseau : cadres des territoires d'un réseau, « o,s,e,n;o,s,e,n ».
func zoneReseau(id string) string {
	z := ""
	for i, t := range territoiresReseaux[id] {
		if i > 0 {
			z += ";"
		}
		z += territoires[t]
	}
	return z
}

// couleurTrous : « Trous de réseau » en gris foncé, pastille et cases
// (D-21dec26-09:32-534).
const couleurTrous = "#3C4043"

// couleursReseaux : couleur du calque et de la pastille de chaque opérateur
// sur la carte publique (RG-NAV-64, D-21dec26-09:02-641) ; texte de la
// pastille choisie : bleu marine sur l'orange, blanc ailleurs. Réseaux
// d'outre-mer : couleur de l'opérateur de métropole du même groupe, sinon
// gris-vert (D-21dec26-09:32-534).
var couleursReseaux = map[string]string{"orange": "#FF7900", "sfr": "#E2001A", "bouygues": "#0077C8", "free": "#5B2A86",
	"orca": "#FF7900", "frca": "#5B2A86", "srr": "#E2001A"}

func operateurCarte(id string) choixOperateur {
	c, ok := couleursReseaux[id]
	if !ok {
		c = "#2E7D6B"
	}
	tx := "#FFFFFF"
	if c == "#FF7900" {
		tx = "#0E2A47"
	}
	return choixOperateur{ID: id, Nom: nomsReseaux[id], Couleur: c, Texte: tx, Zone: zoneReseau(id)}
}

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
	for fr, en := range map[string]string{"Trous de réseau": "Network gaps", "Afficher sur la carte": "Show on the map",
		"Toucher la carte pour la passer en plein écran.":                           "Touch the map to make it full screen.",
		"Hachures \\ : Internet · hachures / : appels et SMS · croisées : les deux": "Hatching \\: Internet · hatching /: calls and SMS · crossed: both",
		"Légende de la carte": "Map legend"} {
		anglais[fr] = en
	}
}

// donneesCarteCouverture : page publique « Couverture réseau » (RG-NAV-64,
// D-21dec26-09:02-641), sans navigation : la carte se déplace, pastilles des
// opérateurs (choix multiples) et des trous de réseau. Roadlink : ouverte
// avec ?app=roadlink, la page prend le style de Roadlink (static/roadlink.css).
type donneesCarteCouverture struct {
	Choix        choixCouverture
	Roadlink     bool
	CouleurTrous string
}

func (a *app) routesWebCouverture(mux *http.ServeMux, c string) {
	// Carte publique (RG-NAV-64, D-408), ouverte par le menu de l'Application
	// web et des applications mobiles NautiLink et Roadlink, avec ou sans
	// compte. Opérateur : Orange au départ (D-391) ; dalles des routes
	// publiques …/couverture/… (couverture.go, couverture_trous.go).
	mux.HandleFunc("GET "+c+"/couverture", a.web(false, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		// Opérateur du téléphone (RG-PRM-10) donné par l'application qui
		// ouvre la page (?operateur=sfr ou MCC+MNC), sinon Orange.
		q := r.URL.Query()
		ch := choixCouverture{Operateur: reseauParDefaut(reseauDe(q.Get("operateur"))), Usage: usageInternet, Trous: true}
		if a.couv != nil {
			ch.Trimestre = a.couv.trimestre
		}
		for _, r := range reseauxCouverture {
			ch.Operateurs = append(ch.Operateurs, operateurCarte(r))
		}
		d.Titre, d.D = "Couverture du réseau mobile", donneesCarteCouverture{ch, q.Get("app") == "roadlink", couleurTrous}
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
