package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Langue de l'Application web (RG-PRM-03, D-93, D-231, TODO-6.35) : pages
// en français, anglais, espagnol, italien ou allemand (D-356, TODO-6.55) ; par défaut la langue du navigateur Internet
// (en-tête Accept-Language), puis, une fois connecté, celle du compte,
// choisie dans « Paramètres » ou « Mon compte ». L'espace administrateur
// reste en français (RG-ADM-04).
//
// Les textes sont écrits en français dans les gabarits et le code ; la
// fonction de gabarit « t » et traduire() les cherchent dans le catalogue
// anglais (langue_textes.go), dont la clé est le texte français ; une clé
// avec %s ou %d y est un format, rempli par les arguments de « t » ou de
// traduire(). Les textes composés par le serveur (messages d'erreur avec
// une valeur, « Trop d'essais. Réessayez dans 3 minutes. ») sont dans
// anglaisComposes : chaque clé y est un modèle qui reconnaît le texte
// composé ; ses parties variables sont traduites à leur tour. Seuls ces
// modèles s'appliquent à un texte libre (titre, message, erreur), jamais
// les formats d'anglais, pour ne pas traduire un nom saisi par
// l'utilisateur. Un texte absent du catalogue reste en français.

// languesConnues : langues des pages, e-mails, notifications et SMS
// (RG-PRM-03, D-356) ; le français est la langue d'origine des textes.
var languesConnues = []string{"fr", "en", "es", "it", "de"}

// langueConnue : [l] est l'une des languesConnues.
func langueConnue(l string) bool {
	for _, c := range languesConnues {
		if l == c {
			return true
		}
	}
	return false
}

// Espagnol, italien et allemand (D-356, TODO-6.55) : catalogues
// (langue_textes_autres.go) dont la clé est aussi le texte français ; un
// texte absent y est pris dans le catalogue anglais, en attendant sa
// traduction.

// drapeauLangue : un drapeau du choix de la langue (RG-PRM-03, D-413).
type drapeauLangue struct{ Code, Drapeau, Nom string }

var drapeauxLangues = []drapeauLangue{{"fr", "🇫🇷", "Français"}, {"en", "🇬🇧", "English"},
	{"es", "🇪🇸", "Español"}, {"it", "🇮🇹", "Italiano"}, {"de", "🇩🇪", "Deutsch"}}

// cookieLangue : langue choisie par les drapeaux de l'Application web
// (RG-PRM-03, D-413), gardée dans le navigateur Internet.
const cookieLangue = "nautilink_langue"

// langueDePage : langue des pages hors session (celle du compte la remplace
// une fois connecté) : celle choisie par les drapeaux, sinon celle du
// navigateur Internet.
func langueDePage(r *http.Request) string {
	if k, err := r.Cookie(cookieLangue); err == nil && langueConnue(k.Value) {
		return k.Value
	}
	return langueNavigateur(r)
}

// langueNavigateur : la langue préférée du navigateur Internet parmi les
// languesConnues (poids q de l'en-tête Accept-Language), sinon le
// français.
func langueNavigateur(r *http.Request) string {
	choisie, meilleur := "fr", 0.0
	for _, partie := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		etiquette, param, _ := strings.Cut(partie, ";")
		primaire, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(etiquette)), "-")
		if !langueConnue(primaire) {
			continue
		}
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(param), "q="); ok {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				q = f
			}
		}
		if q > meilleur {
			choisie, meilleur = primaire, q
		}
	}
	return choisie
}

// modeleAnglais : clé du catalogue avec des parties variables.
type modeleAnglais struct {
	re *regexp.Regexp
	en string
	n  int // longueur du texte fixe : les modèles les plus précis d'abord
}

var (
	modelesAnglais []modeleAnglais
	verbeFormat    = regexp.MustCompile(`%(\[\d+\])?[-+# 0-9.]*[a-zA-Z]`)
)

func init() {
	for fr, en := range anglaisComposes {
		morceaux := verbeFormat.Split(fr, -1)
		var b strings.Builder
		b.WriteString("^")
		n := 0
		for i, m := range morceaux {
			if i > 0 {
				b.WriteString("(.+?)")
			}
			b.WriteString(regexp.QuoteMeta(m))
			n += len(m)
		}
		b.WriteString("$")
		modelesAnglais = append(modelesAnglais, modeleAnglais{regexp.MustCompile(b.String()),
			verbeFormat.ReplaceAllString(en, "%${1}s"), n})
	}
	sort.Slice(modelesAnglais, func(i, j int) bool {
		if modelesAnglais[i].n != modelesAnglais[j].n {
			return modelesAnglais[i].n > modelesAnglais[j].n
		}
		return modelesAnglais[i].re.String() < modelesAnglais[j].re.String()
	})
}

// traduire : [texte] dans la langue [l] ; avec [args], [texte] est un
// format (fmt.Sprintf) traduit avant d'être rempli.
func traduire(l, texte string, args ...any) string {
	if len(args) > 0 {
		if tr, ok := catalogues[l][texte]; ok && l != "fr" && l != "en" {
			texte = tr
		} else if l != "fr" && langueConnue(l) {
			if en, ok := anglais[texte]; ok {
				texte = en
			} else if en, ok := anglaisComposes[texte]; ok {
				texte = en
			}
		}
		return fmt.Sprintf(texte, args...)
	}
	if l == "en" {
		return enAnglais(texte)
	}
	if l == "fr" || !langueConnue(l) {
		return texte
	}
	if tr, ok := catalogues[l][texte]; ok {
		return tr
	}
	return enAnglais(texte)
}

// enAnglais : texte français déjà composé, traduit par le catalogue :
// clé exacte, sinon premier modèle qui le reconnaît.
func enAnglais(texte string) string {
	if strings.TrimSpace(texte) == "" {
		return texte
	}
	if en, ok := anglais[texte]; ok && !verbeFormat.MatchString(texte) {
		return en
	}
	if en, ok := anglaisComposes[texte]; ok && !verbeFormat.MatchString(texte) {
		return en
	}
	for _, m := range modelesAnglais {
		if p := m.re.FindStringSubmatch(texte); p != nil {
			args := make([]any, len(p)-1)
			for i, v := range p[1:] {
				args[i] = enAnglais(v)
			}
			return fmt.Sprintf(m.en, args...)
		}
	}
	return texte
}

// echapperTexte : texte sûr dans le corps d'une page : &, <, > et "
// échappés ; l'apostrophe reste telle quelle, comme dans le texte des
// gabarits.
var echapperTexte = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;")

// fonctionsLangue : fonctions de gabarit propres à une langue : « t »
// traduit un texte, valeurs comprises, échappé par echapperTexte (dans un
// attribut, html/template échappe encore) ; « langue » donne « fr » ou
// « en » ; « nombre » écrit un nombre décimal.
func fonctionsLangue(l string) template.FuncMap {
	return template.FuncMap{
		"t": func(texte string, args ...any) template.HTML {
			return template.HTML(echapperTexte.Replace(traduire(l, texte, args...)))
		},
		"langue": func() string { return l },
		// memo : page du mémo sécurité dans la langue (TODO-5.86).
		"memo": func() string { return adresseMemoDans(l) },
		// voiles : voiles du bateau ou voilure par défaut (RG-BAT-01).
		"voiles": func(v []string) []string { return voilesOuDefaut(l, v) },
		// instrument « Météo » (RG-NAV-83) : mots écrits par
		// static/instruments.js.
		"etatsMer": func() string {
			m := map[string]string{}
			for _, e := range etatsMer {
				m[e] = phraseMer(l, e)
			}
			b, _ := json.Marshal(m)
			return string(b)
		},
		"cardinaux":    func() string { return strings.Join(pointsCardinauxComplets(l), ",") },
		"lettresRose":  func() []string { c := pointsCardinaux(l); return []string{c[0], c[4], c[8], c[12]} },
		"moisDeLangue": func() string { return strings.Join(moisAbreges(l), ",") },
		// dateCourte : « 25/12/2026 » (« 25 Dec 2026 »).
		"dateCourte": func(t time.Time) string { return t.Format(traduire(l, "02/01/2006")) },
		"nombre":     func(n *float64) string { return nombreDans(l, n) },
	}
}

// adresseMemoDans : page du mémo sécurité en mer du site dans la langue
// (`/en/memo.html`, `/es/memo.html`…), la page française sinon (D-356,
// TODO-5.86).
func adresseMemoDans(l string) string {
	switch l {
	case "en", "es", "it", "de":
		return "https://nautilink.org/" + l + "/memo.html"
	}
	return adresseMemo
}

func parserPages(l string) *template.Template {
	return template.Must(template.New("").Funcs(fonctionsPages).Funcs(fonctionsLangue(l)).
		ParseFS(fichiersWeb, "web/*.html", "web/admin/*.html"))
}

// pages : gabarits en français (espace administrateur compris) ;
// pagesTraduites : les mêmes, textes traduits, par langue.
var (
	pages          = parserPages("fr")
	pagesTraduites = map[string]*template.Template{"en": parserPages("en"),
		"es": parserPages("es"), "it": parserPages("it"), "de": parserPages("de")}
)

func pagesDe(l string) *template.Template {
	if p, ok := pagesTraduites[l]; ok {
		return p
	}
	return pages
}

// Présentation des nombres, dates et durées dans une langue.

// decimalDans : 12.34 → « 12,3 » en français, « 12.3 » en anglais.
func decimalDans(l string, v float64, chiffres int) string {
	s := strconv.FormatFloat(v, 'f', chiffres, 64)
	if l == "en" {
		return s
	}
	return strings.Replace(s, ".", ",", 1)
}

// nombreDans : 12.5 → « 12,5 » (« 12.5 » en anglais) ; absent → vide.
func nombreDans(l string, n *float64) string {
	if n == nil {
		return ""
	}
	return decimalDans(l, *n, -1)
}

var moisAnglais = [...]string{"January", "February", "March", "April", "May", "June", "July", "August",
	"September", "October", "November", "December"}

var moisCourtsAnglais = [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

// dateDans : « 25 décembre 2026 » (« 25 December 2026 »), dans le fuseau
// du téléphone au début de la navigation (RG-PRM-07, D-151), UTC sans
// décalage connu.
func dateDans(l string, t time.Time, decalage *int) string {
	if l == "fr" || !langueConnue(l) {
		return dateFrancaise(t, decalage)
	}
	t = t.In(zoneDe(decalage))
	return strconv.Itoa(t.Day()) + " " + moisAnglais[t.Month()-1] + " " + strconv.Itoa(t.Year())
}

// dureeDans : « 45 min », « 3 h 05 », « 2 j 4 h 05 » (« 2 d 4 h 05 »).
func dureeDans(l string, minutes int) string {
	if l == "fr" || !langueConnue(l) {
		return dureeTexte(minutes)
	}
	return strings.Replace(dureeTexte(minutes), " j ", " d ", 1)
}

// distanceDans : distance en kilomètres et en milles marins.
func distanceDans(l string, metres float64) string {
	if l == "fr" || !langueConnue(l) {
		return distanceTexte(metres)
	}
	return decimalDans(l, metres/1000, 1) + " km (" + decimalDans(l, metres/1852, 1) + " NM)"
}

// coordonneesDans : « 47,3456 N, 3,1234 O » (« 47.3456 N, 3.1234 W »).
func coordonneesDans(l string, p positionJSON) string {
	if l == "fr" || !langueConnue(l) {
		return coordonnees(p)
	}
	ns, ew := "N", "E"
	if p.Latitude < 0 {
		ns = "S"
	}
	if p.Longitude < 0 {
		ew = "W"
	}
	return decimalDans(l, math.Abs(p.Latitude), 4) + " " + ns + ", " + decimalDans(l, math.Abs(p.Longitude), 4) + " " + ew
}

// lieuDans : nom du lieu le plus proche, sinon ses coordonnées (RG-NAV-16).
func lieuDans(l string, x *lieuJSON) string {
	if x != nil && (x.Nom == nil || *x.Nom == "") && x.Position != nil {
		return coordonneesDans(l, *x.Position)
	}
	return lieuTexte(x)
}

// millesDans : « 7 milles » (« 7 miles »), « 0,4 mille » (« 0.4 mile »).
func millesDans(l string, metres float64) string {
	if l == "fr" || !langueConnue(l) {
		return millesTexte(metres)
	}
	m := metres / 1852
	if m < 1 {
		return decimalDans(l, m, 1) + " mile"
	}
	n := int(math.Round(m))
	if n == 1 {
		return "1 mile"
	}
	return strconv.Itoa(n) + " miles"
}

// millesChronoDans : « 12,3 milles » (« 12.3 nautical miles »), toujours
// avec une décimale, pour le chronomètre (RG-NAV-10, TODO-6.71).
func millesChronoDans(l string, metres float64) string {
	// D-441 : sans décimale nulle (« 0 mille », « 2 milles », « 1,5 mille ») ;
	// singulier sous 2 en français, pour 1 dans les autres langues.
	v := math.Round(metres/1852*10) / 10
	n := decimalDans(l, v, 1)
	if v == math.Trunc(v) {
		n = strconv.FormatFloat(v, 'f', 0, 64)
	}
	if (l == "fr" || !langueConnue(l)) && v < 2 || v == 1 {
		return n + " " + enLangue(l, "mille", "nautical mile", "milla náutica", "miglio nautico", "Seemeile")
	}
	return n + " " + traduire(l, "milles")
}

// frequenceSecondesDans : 30 → « 30 secondes », 120 → « 2 minutes »
// (RG-NAV-05, D-372).
func frequenceSecondesDans(l string, s int) string {
	if s%60 == 0 {
		return frequenceDans(l, s/60)
	}
	n := strconv.Itoa(s)
	if s == 1 {
		return enLangue(l, "1 seconde", "1 second", "1 segundo", "1 secondo", "1 Sekunde")
	}
	return enLangue(l, n+" secondes", n+" seconds", n+" segundos", n+" secondi", n+" Sekunden")
}

// frequenceDans : 15 → « 15 minutes », 120 → « 2 heures » (« 2 hours »).
func frequenceDans(l string, m int) string {
	if l == "fr" || !langueConnue(l) {
		return libelleFrequence(m)
	}
	pluriel := func(n int, un, plusieurs string) string {
		if n > 1 {
			return strconv.Itoa(n) + " " + plusieurs
		}
		return "1 " + un
	}
	switch {
	case m%1440 == 0:
		return pluriel(m/1440, "day", "days")
	case m%60 == 0:
		return pluriel(m/60, "hour", "hours")
	}
	return pluriel(m, "minute", "minutes")
}
