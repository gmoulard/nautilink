package main

import (
	"encoding/json"
	"io"
	"net/http"
)

// Abonnement du navigateur Internet aux notifications Web Push
// (TODO-6.81, D-414) : service worker sw.js à la racine de l'Application
// web (portée de toutes ses pages), abonnement envoyé par static/push.js
// depuis « Mon compte », renvoyé à chaque page d'un compte connecté, gardé par le serveur (webpush.go).
func (a *app) routesWebPush(mux *http.ServeMux, c string) {
	mux.HandleFunc("GET "+c+"/sw.js", func(w http.ResponseWriter, r *http.Request) {
		b, err := fichiersWeb.ReadFile("web/sw.js")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Service-Worker-Allowed", c+"/")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("POST "+c+"/notifications-navigateur", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		var ab abonnementWeb
		b, _ := io.ReadAll(io.LimitReader(r.Body, 8<<10))
		if a.push == nil || a.push.vapid == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return nil
		}
		if json.Unmarshal(b, &ab) != nil || !ab.valide() {
			w.WriteHeader(http.StatusBadRequest)
			return nil
		}
		// Une fiche par navigateur Internet et compte ; ce compte devient le
		// dernier connecté (RG-BAT-08). Les clés sont celles du navigateur.
		if _, err := a.b.pool.Exec(r.Context(), `INSERT INTO abonnements_web_push (endpoint, utilisateur_id, p256dh, auth) VALUES ($1, $2, $3, $4)
			ON CONFLICT (endpoint, utilisateur_id) DO UPDATE SET connecte_le = now()`,
			ab.Endpoint, s.utilisateur, ab.Keys.P256dh, ab.Keys.Auth); err != nil {
			return err
		}
		if _, err := a.b.pool.Exec(r.Context(), "UPDATE abonnements_web_push SET p256dh = $2, auth = $3 WHERE endpoint = $1",
			ab.Endpoint, ab.Keys.P256dh, ab.Keys.Auth); err != nil {
			return err
		}
		if _, err := a.b.pool.Exec(r.Context(), "UPDATE sessions SET abonnement_web = $2 WHERE id = $1", s.id, ab.Endpoint); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/notifications-navigateur/retrait", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		var ab abonnementWeb
		b, _ := io.ReadAll(io.LimitReader(r.Body, 8<<10))
		_ = json.Unmarshal(b, &ab)
		if _, err := a.b.pool.Exec(r.Context(), "DELETE FROM abonnements_web_push WHERE endpoint = $1 AND utilisateur_id = $2", ab.Endpoint, s.utilisateur); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
}
