package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"mime/quotedprintable"
	"strings"
	"time"
)

// Présentation commune des e-mails du serveur (RG-NOT-10, D-224, D-227,
// TODO-4.31) : HTML, avec le texte brut joint ; logo NautiLink en tête, en
// image jointe au message (cid, D-215, TODO-4.29), pied de page de
// l'application (RG-CPT-07) ; fond bleu pour les messages, rouge pour le
// SOS, l'incident et l'alerte de retard ; corps : texte du message en
// gras, tableau du bateau sans bordures, lien vers la navigation, lien
// « Comment se désabonner ».

// cidLogo : Content-ID du logo joint.
const cidLogo = "logo@nautilink.org"

// piedMailTexte : pied de page du texte brut.
const piedMailTexte = "\n--\nNautiLink · https://nautilink.org\n"

// Couleurs des e-mails (docs/05-identite-marque.md).
const (
	fondBleuMail  = "#0E6BA8"
	fondRougeMail = "#D94343"
	encreMail     = "#082B46"
)

// logoMail : logo de l'Application web (web/static/logo-nautilink.png).
func logoMail() []byte {
	b, _ := fichiersWeb.ReadFile("web/static/logo-nautilink.png")
	return b
}

func frontiereMail() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "nautilink-" + hex.EncodeToString(b)
}

// champMail : une ligne du tableau du bateau ; lien : adresse ouverte par
// la valeur (Google Maps pour la position).
type champMail struct{ nom, valeur, lien string }

// messageNL : contenu d'un e-mail du serveur (RG-NOT-10).
type messageNL struct {
	langue        string
	rouge         bool        // SOS, incident, alerte de retard
	gras          []string    // texte du message, en gras, un paragraphe par élément
	champs        []champMail // tableau du bateau
	suite         []string    // lignes après le tableau (journal de bord)
	lien          string      // page de la navigation dans NautiLink
	desabonnement string      // lien « Se désabonner » (RG-NOT-12)
	essentiel     bool        // SOS, confirmation d'adresse, mot de passe oublié : ni lien ni blocage (RG-NOT-12)
	copie         []string    // adresses en copie (Cc), qui reçoivent aussi les réponses
	marque        string      // application : « Roadlink » pour une sortie, sinon NautiLink (RG-APP-04 de Roadlink)
}

// nomMarque : nom de l'application de l'e-mail.
func (m messageNL) nomMarque() string {
	if m.marque != "" {
		return m.marque
	}
	return "NautiLink"
}

// marqueSortie : e-mail d'une sortie de Roadlink : titre, logo, pied et
// bouton aux couleurs et au nom de Roadlink (TODO-4.5 de Roadlink) ; sans
// effet pour une navigation.
func marqueSortie(sortie bool, sujet string, m messageNL) (string, messageNL) {
	if !sortie {
		return sujet, m
	}
	m.marque = "Roadlink"
	return strings.Replace(sujet, "Nautilink", "Roadlink", 1), m
}

// lienTexte et lienBouton : lien vers la page de la navigation ou de la sortie.
func (m messageNL) lienTexte(l string) string {
	if m.marque == "Roadlink" {
		return enLangue(l, "Sortie dans Roadlink : ", "Outing in Roadlink: ", "Salida en Roadlink: ", "Uscita in Roadlink: ", "Ausflug in Roadlink: ")
	}
	return enLangue(l, "Navigation dans NautiLink : ", "Trip in NautiLink: ")
}

func (m messageNL) lienBouton(l string) string {
	if m.marque == "Roadlink" {
		return enLangue(l, "Voir la sortie dans Roadlink", "See the outing in Roadlink", "Ver la salida en Roadlink", "Vedi l'uscita in Roadlink", "Ausflug in Roadlink ansehen")
	}
	return enLangue(l, "Voir la navigation dans NautiLink", "See the trip in NautiLink")
}

// texte : version en texte brut, toujours jointe.
func (m messageNL) texte() string {
	l := m.langue
	var s strings.Builder
	s.WriteString(strings.Join(m.gras, "\n\n") + "\n")
	if len(m.champs) > 0 {
		s.WriteString("\n")
		for _, c := range m.champs {
			s.WriteString(c.nom + " : " + c.valeur + "\n")
			if c.lien != "" && c.lien != c.valeur {
				s.WriteString(c.lien + "\n")
			}
		}
	}
	if len(m.suite) > 0 {
		s.WriteString("\n" + strings.Join(m.suite, "\n") + "\n")
	}
	if m.lien != "" {
		s.WriteString("\n" + m.lienTexte(l) + m.lien + "\n")
	}
	if m.desabonnement != "" {
		s.WriteString("\n" + enLangue(l, "Se désabonner : ", "Unsubscribe: ", "Darse de baja: ", "Annulla l'iscrizione: ", "Abmelden: ") + m.desabonnement + "\n")
	}
	s.WriteString("\n" + m.nomMarque() + " — " + enLangue(l, "Version bêta", "Beta version") + "\n")
	return s.String()
}

// html : version HTML : fond bleu ou rouge, carte blanche, logo, texte en
// gras, tableau sans bordures, liens, pied de page.
func (m messageNL) html() string {
	l := m.langue
	fond := fondBleuMail
	if m.rouge {
		fond = fondRougeMail
	}
	var c strings.Builder
	for _, p := range m.gras {
		c.WriteString(`<p style="margin:0 0 14px 0"><strong>` + avecLiens(p) + "</strong></p>\n")
	}
	if len(m.champs) > 0 {
		c.WriteString(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border:none;border-collapse:collapse;margin:6px 0 16px 0">` + "\n")
		for _, x := range m.champs {
			v := html.EscapeString(x.valeur)
			if x.lien != "" {
				v = `<a href="` + html.EscapeString(x.lien) + `" style="color:` + fondBleuMail + `">` + v + `</a>`
			}
			c.WriteString(`<tr><td style="border:none;padding:3px 16px 3px 0;color:#556677;vertical-align:top;white-space:nowrap">` +
				html.EscapeString(x.nom) + `</td><td style="border:none;padding:3px 0;vertical-align:top">` + v + "</td></tr>\n")
		}
		c.WriteString("</table>\n")
	}
	for _, x := range m.suite {
		c.WriteString(`<p style="margin:0 0 6px 0">` + avecLiens(x) + "</p>\n")
	}
	if m.lien != "" {
		c.WriteString(`<p style="margin:18px 0 14px 0"><a href="` + html.EscapeString(m.lien) + `" style="display:inline-block;background:` + fond +
			`;color:#ffffff;text-decoration:none;font-weight:bold;padding:10px 18px;border-radius:6px">` +
			m.lienBouton(l) + "</a></p>\n")
	}
	if m.desabonnement != "" {
		c.WriteString(`<p style="margin:14px 0 0 0;font-size:13px"><a href="` + html.EscapeString(m.desabonnement) + `" style="color:#556677">` +
			enLangue(l, "Se désabonner", "Unsubscribe", "Darse de baja", "Annulla l'iscrizione", "Abmelden") + "</a></p>\n")
	}
	return `<!DOCTYPE html>
<html lang="` + enLangue(l, "fr", "en", "es", "it", "de") + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"></head>
<body style="margin:0;padding:0;background:` + fond + `">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" bgcolor="` + fond + `" style="background:` + fond + `">
<tr><td align="center" style="padding:20px 10px">
<table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" bgcolor="#ffffff" style="max-width:600px;width:100%;background:#ffffff;border-radius:8px;font-family:Arial,Helvetica,sans-serif;font-size:15px;line-height:1.45;color:` + encreMail + `">
<tr><td style="padding:16px 20px 8px 20px"><img src="cid:` + cidLogo + `" alt="` + m.nomMarque() + `" width="48" height="48" style="vertical-align:middle;border:0"> <strong style="font-size:20px;vertical-align:middle">` + m.nomMarque() + `</strong></td></tr>
<tr><td style="padding:8px 20px 16px 20px">
` + c.String() + `</td></tr>
<tr><td style="padding:12px 20px;border-top:1px solid #dde3e8;font-size:13px;color:#556677"><a href="https://nautilink.org" style="color:#556677">` + m.nomMarque() + `</a> · <a href="` + adresseAvertissement + `" style="color:#556677">` +
		enLangue(l, "Version bêta", "Beta version") + `</a> · <a href="` + adresseMemoDans(l) + `" style="color:#556677">` +
		enLangue(l, "Mémo sécurité en mer", "Safety at sea memo") + `</a></td></tr>
</table>
</td></tr></table>
</body></html>
`
}

// avecLiens : texte échappé, retours à la ligne gardés, adresses en liens.
func avecLiens(texte string) string {
	var corps strings.Builder
	for i, ligne := range strings.Split(strings.TrimRight(texte, "\n"), "\n") {
		if i > 0 {
			corps.WriteString("<br>\n")
		}
		for j, mot := range strings.Split(ligne, " ") {
			if j > 0 {
				corps.WriteString(" ")
			}
			e := html.EscapeString(mot)
			if strings.HasPrefix(mot, "https://") || strings.HasPrefix(mot, "http://") {
				corps.WriteString(`<a href="` + e + `" style="color:` + fondBleuMail + `">` + e + `</a>`)
			} else {
				corps.WriteString(e)
			}
		}
	}
	return corps.String()
}

// htmlMail : version HTML d'un texte seul (e-mail d'essai, envoi sans
// présentation) : fond bleu, texte en gras.
func htmlMail(texte string) string {
	return messageNL{gras: []string{strings.TrimRight(texte, "\n")}}.html()
}

// moisFr, moisEn : noms des mois des titres (RG-NOT-10).
var (
	moisFr = [...]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}
	moisEn = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
)

// dateTitre : date du titre, « 2 décembre 2026 - 14:20 » (en anglais
// « 2 December 2026 - 14:20 »), dans le fuseau du navigateur ([decalage]
// en minutes, RG-PRM-07) ; sans décalage connu, en UTC.
func dateTitre(l string, t time.Time, decalage *int) string {
	t = t.UTC()
	if decalage != nil {
		t = t.In(time.FixedZone("", *decalage*60))
	}
	mois := moisFr[t.Month()-1]
	if l != "fr" && langueConnue(l) {
		mois = moisEn[t.Month()-1]
	}
	return fmt.Sprintf("%d %s %d - %s", t.Day(), mois, t.Year(), t.Format("15:04"))
}

// titreMail : titre d'un e-mail (RG-NOT-10) : « Nautilink - <bateau> -
// <date de début> », « COPIE » (« COPY » en anglais) après « Nautilink »
// pour la copie au navigateur et la trace, suivi de « - SOS SOS SOS » ou
// « - PAN PAN PAN ». Sans date (SOS depuis l'accueil) : « Nautilink -
// <bateau> - SOS SOS SOS » ; sans bateau : « Nautilink - <objet> ».
func titreMail(l string, copie bool, parties ...string) string {
	t := "Nautilink"
	if copie {
		t += enLangue(l, " COPIE", " COPY")
	}
	for _, p := range parties {
		if p != "" {
			t += " - " + p
		}
	}
	return t
}

// titreNavigation : titre d'un e-mail d'une navigation ; debut nul : sans
// date (SOS depuis l'accueil).
func titreNavigation(l string, copie bool, bateau string, debut *time.Time, decalage *int, fin string) string {
	date := ""
	if debut != nil {
		date = dateTitre(l, *debut, decalage)
	}
	return titreMail(l, copie, bateau, date, fin)
}

// positionMail : position du tableau du bateau.
type positionMail struct {
	lat, lon float64
	heure    time.Time
	choisie  bool // choisie sur la carte (RG-WEB-05, D-212)
}

// champsBateau : tableau du bateau des e-mails, avec les champs des SMS SOS
// (RG-SOS-07, RG-SOS-08, RG-NOT-10) : nom, type, longueur, largeur, immatriculation,
// personnes à bord, chef de bord, dernière position avec son heure et son
// lien Google Maps, puis les autres informations de la fiche bateau. Les
// champs vides sont omis.
func champsBateau(l string, b bateauJSON, personnes *int, chef string, pos *positionMail, nomPosition string, decalage *int) []champMail {
	var c []champMail
	ajout := func(fr, en, v string) {
		if strings.TrimSpace(v) != "" {
			c = append(c, champMail{nom: enLangue(l, fr, en), valeur: v})
		}
	}
	ajout("Bateau", "Boat", b.Nom)
	ajout("Type", "Type", b.Type)
	ajout("Longueur", "Length", nombreTexte(b.LongueurPieds, enLangue(l, "pieds", "ft")))
	ajout("Largeur", "Beam", nombreTexte(b.LargeurMetres, "m"))
	ajout("Immatriculation", "Registration", b.Immatriculation)
	if personnes != nil {
		ajout("Personnes à bord", "People on board", fmt.Sprint(*personnes))
	}
	ajout("Chef de bord", "Skipper", chef)
	if pos != nil {
		if nomPosition == "" {
			nomPosition = enLangue(l, "Dernière position", "Last position")
		}
		v := fmt.Sprintf("%.5f, %.5f", pos.lat, pos.lon) + " (" + heureEnvoyee(pos.heure, decalage, true) + ")" + suffixeChoisie(l, pos.choisie)
		c = append(c, champMail{nom: nomPosition, valeur: v, lien: fmt.Sprintf("https://www.google.com/maps?q=%.5f,%.5f", pos.lat, pos.lon)})
	}
	ajout("Port d'attache", "Home port", b.PortAttache)
	ajout("Moteur", "Engine", b.Moteur)
	ajout("Autonomie", "Range", b.Autonomie)
	ajout("Capacité en carburant", "Fuel capacity", nombreTexte(b.CapaciteCarburantLitres, "l"))
	ajout("Vitesse", "Speed", nombreTexte(b.VitesseNoeuds, enLangue(l, "nœuds", "knots")))
	ajout("Tirant d'eau", "Draught", nombreTexte(b.TirantEauMetres, "m"))
	return c
}

// lienDesabonnement : page « Comment se désabonner » de l'Application web
// (RG-NOT-10), dans la langue de l'e-mail.
func lienDesabonnement(base, l string) string {
	if base == "" {
		return ""
	}
	if l != "fr" && langueConnue(l) {
		return base + "/desabonnement?langue=en" // page en français et en anglais seulement
	}
	return base + "/desabonnement"
}

// langueCompte : langue de l'e-mail (D-227) : celle du compte du
// destinataire s'il en a un, sinon [defaut] (celle du navigateur,
// RG-PRM-04).
func (a *app) langueCompte(ctx context.Context, email, defaut string) string {
	if a.b == nil || !a.b.prete() {
		return defaut
	}
	var l string
	if err := a.b.pool.QueryRow(ctx, "SELECT langue FROM utilisateurs WHERE lower(email) = lower($1)", email).Scan(&l); err != nil || l == "" {
		return defaut
	}
	return l
}

// envoyerMessage : met l'e-mail dans la file (RG-NOT-08), avec le lien
// signé « Se désabonner » sauf pour un e-mail essentiel (RG-NOT-12).
func (a *app) envoyerSortie(sortie bool, dest, sujet string, m messageNL) {
	sujet, m = marqueSortie(sortie, sujet, m)
	a.envoyerMessage(dest, sujet, m)
}

func (a *app) envoyerMessage(dest, sujet string, m messageNL) {
	if m.essentiel {
		m.desabonnement = ""
		a.mettreEnFile(dest, m.copie, sujet, m.texte(), m.html(), nil, "")
		return
	}
	m.desabonnement = a.lienDesabonnementSigne(context.Background(), dest, m.langue)
	a.mettreEnFile(dest, m.copie, sujet, m.texte(), m.html(), nil, m.desabonnement)
}

// enQuotedPrintable : partie codée en quoted-printable (lignes courtes,
// accents gardés), fins de ligne CRLF.
func enQuotedPrintable(s string) string {
	var b strings.Builder
	w := quotedprintable.NewWriter(&b)
	_, _ = w.Write([]byte(strings.ReplaceAll(s, "\n", "\r\n")))
	_ = w.Close()
	return b.String()
}
