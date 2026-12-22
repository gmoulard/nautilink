package main

import (
	"strings"
	"testing"
)

// TestRenduAcces : écrans d'accès au style de l'étude (D-157) : décor,
// logo, nom et signature, champs nommés pour les lecteurs d'écran, bouton
// « œil » caché sans JavaScript, libellés des règles (RG-CPT-02, RG-CPT-10,
// RG-PRM-05) ; pas de bouton Google ou Apple tant qu'ils ne sont pas configurés (le rappel de RG-CPT-10 cite pourtant les deux).
func TestRenduAcces(t *testing.T) {
	d := &donneesPage{Base: "/nautilink", F: map[string]string{"email": "lea@exemple.org"}}
	page := rendu(t, "connexion.html", d)
	for _, attendu := range []string{`class="acces-decor"`, "/nautilink/static/logo-nautilink.png", "Your sea, your safety, your story.",
		`<h1 id="titre-acces">Se connecter</h1>`, "Accédez à votre compte NautiLink", `<label class="masque" for="email">E-mail ou nom</label>`, `type="text" autocomplete="username"`,
		`value="lea@exemple.org"`, `<label class="masque" for="motdepasse">Mot de passe</label>`, `autocomplete="current-password"`,
		`class="oeil" type="button" data-cible="motdepasse" aria-label="Afficher le mot de passe" aria-pressed="false" hidden`,
		"Rester connecté", `class="pleine" type="submit">Se connecter</button>`, "Mot de passe oublié ?", "Pas encore de compte ?",
		"/nautilink/static/acces.js", `class="acces-vagues"`,
		`<img src="/nautilink/static/badge-app-store-fr.svg" alt="NautiLink pour iPhone sur l&#39;App Store" height="40">`} {
		if !strings.Contains(page, attendu) {
			t.Errorf("connexion : %q absent", attendu)
		}
	}
	for _, interdit := range []string{"/connexion/google", "/connexion/apple", "style="} {
		if strings.Contains(page, interdit) {
			t.Errorf("connexion : %q présent", interdit)
		}
	}
	page = rendu(t, "inscription.html", d)
	for _, attendu := range []string{`<h1 id="titre-acces">Créer un compte</h1>`, `autocomplete="new-password"`, `minlength="8"`, "Créer mon compte", "Déjà inscrit ?"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("inscription : %q absent", attendu)
		}
	}
	if page := rendu(t, "mot-de-passe-oublie.html", d); !strings.Contains(page, "Recevoir le lien") || !strings.Contains(page, `class="acces-decor"`) {
		t.Error("mot de passe oublié : écran d'accès absent")
	}
}

// TestAccueilEstConnexion : hors session, l'accueil est la page « Se
// connecter », avec la présentation, « Démarrer navigation », « SOS - Mayday »
// et les boutons Google et Apple configurés (D-306) ; après le lien de
// confirmation, sans « Créer un compte » (D-285).
func TestAccueilEstConnexion(t *testing.T) {
	d := &donneesPage{Base: "/nautilink", F: map[string]string{"rester": "oui"}, D: "accueil", ConnexionGoogle: true, ConnexionApple: true}
	page := rendu(t, "connexion.html", d)
	for _, attendu := range []string{`<h1 id="titre-acces">Bienvenue sur NautiLink</h1>`, "Suivez vos navigations",
		`href="/nautilink/demarrer">Démarrer navigation</a>`, `href="/nautilink/sos">SOS - Mayday</a>`,
		`href="/nautilink/connexion/google"`, `href="/nautilink/connexion/apple"`, `action="/nautilink/connexion"`,
		`autocomplete="current-password"`, "Pas encore de compte ?"} {
		if !strings.Contains(page, attendu) {
			t.Errorf("accueil : %q absent", attendu)
		}
	}
	d.D = "verifie"
	page = rendu(t, "connexion.html", d)
	if !strings.Contains(page, "Revenez dans l'application NautiLink") || strings.Contains(page, "Pas encore de compte ?") || strings.Contains(page, "SOS - Mayday</a>") {
		t.Error("accueil après le lien de confirmation : message absent ou « Créer un compte » présent")
	}
}
