package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"html/template"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestTextesServeurAutresLangues : chaque texte envoyé par enLangue
// (e-mails, notifications, SMS) a sa traduction espagnole, italienne et
// allemande (D-356, TODO-6.55) : trois arguments de plus à l'appel, ou un
// texte français fixe présent dans les catalogues. Exceptions : les morceaux
// composés de la météo du début (vent, état de la mer, modèle), en anglais.
func TestTextesServeurAutresLangues(t *testing.T) {
	fichiers, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fs := token.NewFileSet()
	n := 0
	for _, f := range fichiers {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fs, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(af, func(x ast.Node) bool {
			c, ok := x.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, ok := c.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			// Noms des champs du tableau du bateau (mail_html.go).
			if id.Name == "ajout" && len(c.Args) == 3 {
				if lit, ok := c.Args[0].(*ast.BasicLit); ok {
					verifierCatalogues(t, fs.Position(c.Pos()).String(), lit)
				}
				return true
			}
			if id.Name != "enLangue" || len(c.Args) < 3 {
				return true
			}
			n++
			pos := fs.Position(c.Pos()).String()
			switch {
			case len(c.Args) == 6:
			case len(c.Args) != 3:
				t.Errorf("%s : %d arguments", pos, len(c.Args))
			default:
				switch fr := c.Args[1].(type) {
				case *ast.BasicLit:
					verifierCatalogues(t, pos, fr)
				case *ast.Ident: // ajout(fr, en, v) : vérifié plus haut
				default:
					if f != "meteo.go" {
						t.Errorf("%s : texte composé sans traduction espagnole, italienne et allemande", pos)
					}
				}
			}
			return true
		})
	}
	if n < 150 {
		t.Fatalf("%d appels de enLangue seulement", n)
	}
}

func verifierCatalogues(t *testing.T, pos string, lit *ast.BasicLit) {
	t.Helper()
	fr, err := strconv.Unquote(lit.Value)
	if err != nil {
		t.Fatalf("%s : %s", pos, lit.Value)
	}
	for _, l := range []string{"es", "it", "de"} {
		if _, ok := catalogues[l][fr]; !ok {
			t.Errorf("%s : %q sans traduction (%s)", pos, fr, l)
		}
	}
}

// TestCataloguesAutresLangues : pas de doublon, aucun texte vide, mêmes
// valeurs à remplir (%d, %s) que le texte français.
func TestCataloguesAutresLangues(t *testing.T) {
	vus := map[string]bool{}
	for _, x := range textesAutres {
		if vus[x.fr] {
			t.Errorf("%q en double", x.fr)
		}
		vus[x.fr] = true
		for _, tr := range []string{x.es, x.it, x.de} {
			if strings.TrimSpace(tr) == "" && strings.TrimSpace(x.fr) != "" {
				t.Errorf("%q : traduction vide", x.fr)
			}
			if strings.Join(verbeFormat.FindAllString(tr, -1), " ") != strings.Join(verbeFormat.FindAllString(x.fr, -1), " ") {
				t.Errorf("%q : valeurs à remplir différentes dans %q", x.fr, tr)
			}
		}
	}
}

// TestProcedureSosAutresLangues : la procédure des e-mails SOS et de
// l'alerte de retard nomme le canal 16 et les secours du pays de la langue
// (RG-SOS-17, D-356).
func TestProcedureSosAutresLangues(t *testing.T) {
	for l, attendu := range map[string][]string{
		"fr": {"canal 16", "196 (CROSS)"}, "en": {"channel 16", "196 (CROSS)"},
		"es": {"canal 16", "Salvamento Marítimo"}, "it": {"canale 16", "1530 (Guardia Costiera"},
		"de": {"Kanal 16", "MRCC Bremen"}} {
		for _, tel := range []string{"", "+33612345678"} {
			p := procedureSos(l, "Anne", tel)
			for _, a := range attendu {
				if !strings.Contains(p, a) {
					t.Errorf("%s : %q sans %q", l, p, a)
				}
			}
		}
	}
}

// TestLanguesDesPages : pages traduites par langue ; un texte absent du
// catalogue de la langue est pris en anglais.
func TestLanguesDesPages(t *testing.T) {
	for _, l := range []string{"en", "es", "it", "de"} {
		if !langueConnue(l) || pagesDe(l) == pages {
			t.Errorf("%s : pages non traduites", l)
		}
	}
	if langueConnue("pt") || pagesDe("pt") != pages {
		t.Error("pt : langue inconnue, pages en français")
	}
	if traduire("es", "Langue") != "Idioma" || traduire("de", "Langue") != "Sprache" || traduire("it", "Langue") != "Lingua" {
		t.Error("« Langue » non traduit")
	}
	// Tous les textes ont leur allemand : on en retire un pour l'essai.
	de := catalogues["de"]["Protéger mon compte"]
	delete(catalogues["de"], "Protéger mon compte")
	defer func() { catalogues["de"]["Protéger mon compte"] = de }()
	if traduire("de", "Protéger mon compte") != "Protect my account" {
		t.Error("texte absent du catalogue allemand : anglais attendu")
	}
	if enLangue("it", "Bonjour,", "Hello,") != "Buongiorno," || enLangue("de", "x", "y") != "y" || enLangue("es", "a", "b", "c", "d", "e") != "c" {
		t.Error("enLangue")
	}
	if lienDesabonnement("https://x", "de") != "https://x/desabonnement?langue=en" {
		t.Error("lien de désabonnement")
	}
}

// TestMemoDansLaLangue : le lien « Mémo sécurité en mer » des pages et des
// e-mails mène au mémo de la langue (TODO-5.86, D-356).
func TestMemoDansLaLangue(t *testing.T) {
	for l, attendu := range map[string]string{"fr": "https://nautilink.org/memo.html", "pt": "https://nautilink.org/memo.html",
		"en": "https://nautilink.org/en/memo.html", "es": "https://nautilink.org/es/memo.html",
		"it": "https://nautilink.org/it/memo.html", "de": "https://nautilink.org/de/memo.html"} {
		if a := adresseMemoDans(l); a != attendu {
			t.Errorf("%s : %s", l, a)
		}
		var b strings.Builder
		if err := template.Must(template.New("").Funcs(fonctionsLangue(l)).Parse("{{memo}}")).Execute(&b, nil); err != nil || b.String() != attendu {
			t.Errorf("gabarit %s : %q %v", l, b.String(), err)
		}
		if h := (messageNL{langue: l, gras: []string{"x"}}).html(); !strings.Contains(h, `href="`+attendu+`"`) {
			t.Errorf("e-mail %s sans %s", l, attendu)
		}
	}
	gabarit, _ := fs.ReadFile(fichiersWeb, "web/cadre.html")
	if !strings.Contains(string(gabarit), `href="{{memo}}"`) {
		t.Error("pied de page sans {{memo}}")
	}
}
