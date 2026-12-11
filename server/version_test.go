package main

import (
	"strings"
	"testing"
)

func TestConstruction(t *testing.T) {
	c := construction{Numero: "0.0.1", Build: "12", Commit: "93b0f974518eacd5a3357763ed9eae4e437f1d33"}
	if c.CommitCourt() != "93b0f97" || c.String() != "0.0.1 (build 12, commit 93b0f97)" {
		t.Fatalf("construction : %q %q", c.CommitCourt(), c.String())
	}
	if (construction{}).CommitCourt() != "local" {
		t.Fatal("sans commit : « local » attendu")
	}
}

// Pied de page de toutes les pages Web : licence, lien « NautiLink » vers le
// site pour l'Application web (D-149), dépôt pour l'espace administrateur
// (D-128), version, build, commit.
func TestPiedDePage(t *testing.T) {
	ancienV, ancienB, ancienC := version, build, commit
	version, build, commit = "0.0.1", "12", "93b0f974518eacd5a3357763ed9eae4e437f1d33"
	t.Cleanup(func() { version, build, commit = ancienV, ancienB, ancienC })

	h := nouveauRouteur(config{Chemin: "/nautilink"}, &base{})
	for chemin, lien := range map[string]string{
		"/nautilink/":       `<p><a href="https://nautilink.org">NautiLink</a> · <a href=`,
		"/nautilink-admin/": `<a href="https://github.com/gmoulard/NautiLink">https://github.com/gmoulard/NautiLink</a>`,
	} {
		corps := requete(t, h, chemin).Body.String()
		for _, attendu := range []string{
			"Tous droits réservés", lien,
			"V0.0.1", "build 12", `commit <a href="https://github.com/gmoulard/NautiLink/commit/93b0f974518eacd5a3357763ed9eae4e437f1d33">93b0f97</a>`,
		} {
			if !strings.Contains(corps, attendu) {
				t.Errorf("%s : %q absent du pied de page", chemin, attendu)
			}
		}
	}
	// D-178 : plus de bandeau bêta, un lien « Version bêta » dans le pied de page.
	corps := requete(t, h, "/nautilink/").Body.String()
	if strings.Contains(corps, `class="beta"`) {
		t.Error("bandeau bêta encore affiché")
	}
	if !strings.Contains(corps, `<a href="`+adresseAvertissement+`">Version bêta</a>`) {
		t.Error("lien « Version bêta » absent du pied de page")
	}
	// D-215 : un seul « NautiLink » dans le pied de page, le premier.
	if pied := corps[strings.Index(corps, "<footer>"):]; strings.Count(pied, ">NautiLink<") != 1 || strings.Contains(pied, "NautiLink ·") {
		t.Errorf("pied de page : %d « NautiLink »", strings.Count(pied, ">NautiLink<"))
	}
}
