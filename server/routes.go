package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
)

//go:embed web
var fichiersWeb embed.FS

// nouveauRouteur : tout est servi sous cfg.Chemin (ex. /nautilink), car
// pi-appliance publie le service sous https://vdl.moulard.org/nautilink/
// et Traefik garde le chemin (D-62). Les liens des pages sont relatifs.
func nouveauRouteur(cfg config, b *base) http.Handler {
	return nouvelleApp(cfg, b).routeur()
}

func (a *app) routeur() http.Handler {
	cfg := a.cfg
	c := cfg.Chemin
	mux := http.NewServeMux()

	statiques, _ := fs.Sub(fichiersWeb, "web/static")
	mux.Handle("GET "+c+"/static/", http.StripPrefix(c+"/static/", http.FileServerFS(statiques)))

	mux.HandleFunc("GET "+c+"/api/sante", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		// Lecture publique depuis une autre page (onglet « Versions » de la
		// documentation technique) : rien de personnel, pas de cookie,
		// pas l'état de la base (TODO-4.83).
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"etat":    "ok",
			"version": version,
			"build":   build,
			"commit":  commit,
		})
	})

	a.routesComptes(mux, c+"/api/v1")
	a.routesComptesParDefaut(mux, c+"/api/v1")
	a.routesWebComptes(mux, c)
	a.routesWebComptesParDefaut(mux, c)
	a.routesDesabonnement(mux, c, c+"/api/v1")
	a.routesWebIdentites(mux, c)
	a.routesBateaux(mux, c+"/api/v1")
	a.routesCouverture(mux, c+"/api/v1", c)
	a.routesMeteoInstruments(mux, c+"/api/v1")
	a.routesDalles(mux, c)
	a.routesRouteVoile(mux, c+"/api/v1", c)
	a.routesTrousReseau(mux, c)
	a.routesWebBateaux(mux, c)
	a.routesContacts(mux, c+"/api/v1")
	a.routesWebContacts(mux, c)
	a.routesParametres(mux, c+"/api/v1")
	a.routesWebParametres(mux, c)
	a.routesFondEcran(mux, c+"/api/v1")
	a.routesWebFondEcran(mux, c)
	a.routesLieux(mux, c+"/api/v1")
	a.routesWebLieux(mux, c)
	a.routesSitesMeteo(mux, c+"/api/v1")
	a.routesWebSitesMeteo(mux, c)
	a.routesNavigations(mux, c+"/api/v1")
	a.routesCorbeille(mux, c+"/api/v1")
	a.routesWebCorbeille(mux, c)
	a.routesWebAlertes(mux, c)
	a.routesWebNavigations(mux, c)
	a.routesWebCouverture(mux, c)
	a.routesWebJournal(mux, c)
	a.routesWebConduite(mux, c)
	a.routesWebDemarrage(mux, c)
	a.routesWebSms(mux, c)
	a.routesWebPush(mux, c)
	a.routesWebPDF(mux, c)
	a.routesWebPublic(mux, c)
	a.routesWebExports(mux, c)
	a.routesWebExportsLog(mux, c)
	a.routesExportsCompte(mux, c+"/api/v1", c)
	a.routesExportsLog(mux, c+"/api/v1", c)
	a.routesPolaire(mux, c+"/api/v1", c)
	a.routesPolaireDirecte(mux, c+"/api/v1", c)
	a.routesWebPolaire(mux, c)
	a.routesQuota(mux, c+"/api/v1")
	a.routesAchats(mux, c+"/api/v1")
	a.routesStripe(mux, c+"/api/v1")
	a.routesWebQuota(mux, c)
	a.routesWebForum(mux, c)
	a.routesWebPhotosForum(mux, c)
	a.routesSos(mux, c+"/api/v1")

	ca := cfg.cheminAdmin() // espace administrateur à part (D-312)
	a.routesAdmin(mux, c+"/api/v1", ca+"/api/v1")
	a.routesWebAdmin(mux, ca)
	if ca != c+"/admin" {
		// Anciennes adresses <chemin>/admin/… : vers le nouveau chemin.
		mux.HandleFunc("GET "+c+"/admin/{reste...}", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, ca+"/"+r.PathValue("reste"), http.StatusMovedPermanently)
		})
		mux.HandleFunc("GET "+c+"/admin", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, ca+"/", http.StatusMovedPermanently)
		})
	}

	// Fichiers attendus à la racine du domaine (app.nautilink.org), hors du
	// chemin du service : robots.txt et security.txt (RFC 9116), contact
	// contact@nautilink.org. Traefik les envoie au serveur (compose.yaml).
	racine, _ := fs.Sub(fichiersWeb, "web/racine")
	texte := func(nom string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Cache-Control", "public, max-age=86400")
			http.ServeFileFS(w, r, racine, nom)
		}
	}
	mux.HandleFunc("GET /robots.txt", texte("robots.txt"))
	mux.HandleFunc("GET /.well-known/security.txt", texte("security.txt"))

	if c != "" {
		// Adresse sans chemin (à la maison, ou sans la barre finale) : renvoi
		// vers la page d'accueil.
		mux.HandleFunc("GET /{$}", rediriger(c+"/"))
		mux.HandleFunc("GET "+c, rediriger(c+"/"))
	}
	return entetes(mux)
}

func rediriger(vers string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, vers, http.StatusFound)
	}
}

// entetes : en-têtes de sécurité communs à toutes les réponses.
func entetes(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Origine seule (jamais le chemin) envoyée aux autres sites : les
		// serveurs de dalles d'OpenStreetMap exigent un Referer (D-424).
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; form-action 'self'; base-uri 'none'")
		h.ServeHTTP(w, r)
	})
}
