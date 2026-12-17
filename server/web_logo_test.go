package main

import (
	"strings"
	"testing"
)

// TestLogoVersSiteVitrine : le logo de l'en-tête ouvre le site vitrine,
// en anglais pour une page en anglais ; « NautiLink » mène à l'accueil
// (D-405).
func TestLogoVersSiteVitrine(t *testing.T) {
	s := rendu(t, "message.html", &donneesPage{Base: "/nautilink", Connecte: true})
	if !strings.Contains(s, `<a class="vers-site" href="https://nautilink.org/" title="nautilink.org"><img class="logo"`) ||
		!strings.Contains(s, `<a href="/nautilink/">NautiLink</a>`) {
		t.Errorf("en-tête : %s", s)
	}
	if s := rendu(t, "message.html", &donneesPage{Base: "/nautilink", Langue: "en"}); !strings.Contains(s, `href="https://nautilink.org/en/"`) {
		t.Error("page en anglais : logo pas vers le site en anglais")
	}
}
