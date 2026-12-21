package main

import (
	"strings"
	"testing"
)

// TestExportsUneLigne : libellé de chaque bouton d'export sur une ligne,
// jamais coupé au milieu d'un mot ; la rangée passe à la ligne et le texte
// se réduit à sa largeur en grands caractères (TODO-20dec26-15:55-529).
func TestExportsUneLigne(t *testing.T) {
	feuille, err := fichiersWeb.ReadFile("web/static/style.css")
	if err != nil {
		t.Fatal(err)
	}
	f := string(feuille)
	for _, attendu := range []string{
		".exports-log { container-type: inline-size; display: flex; flex-wrap: wrap;",
		".exports-log .bouton { flex: 0 0 66px; min-width: max-content; white-space: nowrap;",
		".exports { container-type: inline-size; display: flex; flex-wrap: wrap;",
		".exports .bouton { flex: 1 1 0; min-width: max-content; white-space: nowrap;",
	} {
		if !strings.Contains(f, attendu) {
			t.Errorf("feuille de style sans %q", attendu)
		}
	}
}
