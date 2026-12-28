package main

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
)

// ligneUtilisateurAdmin : ligne de la page « Utilisateurs » (RG-ADM-12).
type ligneUtilisateurAdmin struct {
	utilisateurAdminJSON
	Espace       int64  // octets pris en base, index non compris
	Applications string // applications dont le compte a des données
}

// usageAdmin : par compte, la place prise en base (navigations comme
// placeDeNavigation, bateaux et leurs photos, fond d'écran, photos du forum)
// et les applications (appareils, bateaux, navigations).
func (a *app) usageAdmin(ctx context.Context, comptes []utilisateurAdminJSON) ([]ligneUtilisateurAdmin, error) {
	places := map[string]int64{}
	rows, err := a.b.pool.Query(ctx, `SELECT u::text, sum(t)::bigint FROM (
		SELECT n.navigateur_id AS u, pg_column_size(n.*)::bigint AS t FROM navigations n
		UNION ALL SELECT n.navigateur_id, pg_column_size(e.*) FROM evenements e JOIN navigations n ON n.id = e.navigation_id
		UNION ALL SELECT n.navigateur_id, pg_column_size(f.contenu) FROM fichiers f
			JOIN evenements e ON e.id = f.evenement_id JOIN navigations n ON n.id = e.navigation_id
		UNION ALL SELECT n.navigateur_id, pg_column_size(s.*) FROM alertes_sos s JOIN navigations n ON n.id = s.navigation_id
		UNION ALL SELECT n.navigateur_id, pg_column_size(d.*) FROM sms_declares d JOIN navigations n ON n.id = d.navigation_id
		UNION ALL SELECT n.navigateur_id, pg_column_size(m.*) FROM sms_serveur m JOIN navigations n ON n.id = m.navigation_id
		UNION ALL SELECT b.proprietaire_id, pg_column_size(b.*) FROM bateaux b
		UNION ALL SELECT w.utilisateur_id, pg_column_size(w.contenu) FROM fonds_ecran w
		UNION ALL SELECT m.auteur_id, pg_column_size(p.contenu) FROM forum_photos p JOIN forum_messages m ON m.id = p.message_id
		) x WHERE u IS NOT NULL GROUP BY u`)
	if err != nil {
		return nil, err
	}
	var id string
	var n int64
	if _, err := pgx.ForEachRow(rows, []any{&id, &n}, func() error { places[id] = n; return nil }); err != nil {
		return nil, err
	}
	applications := map[string]string{}
	rows, err = a.b.pool.Query(ctx, `SELECT u::text, string_agg(DISTINCT app, ',' ORDER BY app) FROM (
		SELECT utilisateur_id AS u, application AS app FROM appareils
		UNION ALL SELECT proprietaire_id, application FROM bateaux
		UNION ALL SELECT navigateur_id, application FROM navigations
		) x GROUP BY u`)
	if err != nil {
		return nil, err
	}
	var liste string
	if _, err := pgx.ForEachRow(rows, []any{&id, &liste}, func() error { applications[id] = nomsApplications(liste); return nil }); err != nil {
		return nil, err
	}
	l := make([]ligneUtilisateurAdmin, len(comptes))
	for i, u := range comptes {
		l[i] = ligneUtilisateurAdmin{u, places[u.ID], applications[u.ID]}
		if l[i].Applications == "" {
			l[i].Applications = "—"
		}
	}
	return l, nil
}

// nomsApplications : « nautilink,roadlink » → « NautiLink et Roadlink ».
func nomsApplications(liste string) string {
	noms := []string{}
	for _, x := range strings.Split(liste, ",") {
		switch x {
		case "nautilink":
			noms = append(noms, "NautiLink")
		case "roadlink":
			noms = append(noms, "Roadlink")
		case "":
		default:
			noms = append(noms, x)
		}
	}
	return strings.Join(noms, " et ")
}
