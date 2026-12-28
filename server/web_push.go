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
		// dernier connecté (RG-BAT-08). Seule sa fiche est écrite. Des
		// notifications désactivées le restent jusqu'à « Activer ».
		var desactive bool
		if err := a.b.pool.QueryRow(r.Context(), `INSERT INTO abonnements_web_push AS w (endpoint, utilisateur_id, p256dh, auth) VALUES ($1, $2, $3, $4)
			ON CONFLICT (endpoint, utilisateur_id) DO UPDATE SET p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth,
				connecte_le = now(), quitte = false, desactive = w.desactive AND NOT $5
			RETURNING desactive`, ab.Endpoint, s.utilisateur, ab.Keys.P256dh, ab.Keys.Auth,
			r.URL.Query().Get("activer") == "1").Scan(&desactive); err != nil {
			return err
		}
		if _, err := a.b.pool.Exec(r.Context(), "UPDATE sessions SET abonnement_web = $2 WHERE id = $1", s.id, ab.Endpoint); err != nil {
			return err
		}
		if desactive { // 200 : désactivées pour ce compte ; 204 : actives
			w.WriteHeader(http.StatusOK)
			return nil
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.HandleFunc("POST "+c+"/notifications-navigateur/retrait", a.web(true, func(w http.ResponseWriter, r *http.Request, s *session, d *donneesPage) error {
		var ab abonnementWeb
		b, _ := io.ReadAll(io.LimitReader(r.Body, 8<<10))
		_ = json.Unmarshal(b, &ab)
		// 200 : un autre compte reste sur cet abonnement, le navigateur
		// Internet reste abonné ; 204 : il peut se désabonner (RG-BAT-08).
		var autres bool
		if err := a.b.pool.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM abonnements_web_push
			WHERE endpoint = $1 AND utilisateur_id <> $2 AND NOT desactive)`, ab.Endpoint, s.utilisateur).Scan(&autres); err != nil {
			return err
		}
		requete, code := "DELETE FROM abonnements_web_push WHERE endpoint = $1 AND (utilisateur_id = $2 OR desactive)", http.StatusNoContent
		if autres {
			requete, code = "UPDATE abonnements_web_push SET desactive = true WHERE endpoint = $1 AND utilisateur_id = $2", http.StatusOK
		}
		if _, err := a.b.pool.Exec(r.Context(), requete, ab.Endpoint, s.utilisateur); err != nil {
			return err
		}
		w.WriteHeader(code)
		return nil
	}))
}
