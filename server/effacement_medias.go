package main

import (
	"context"
	"log"
)

// Effacement des photos et des notes vocales quand le disque se remplit
// (RG-ECO-14, D-367) : celles des comptes sans abonnement actif, reçues il y
// a plus de 7 jours, les plus anciennes d'abord. L'événement du journal, son
// texte et sa position restent. Les fichiers déjà là à la mise en service de
// la règle (colonne a_garder) ne sont jamais effacés.

const (
	joursMediasGratuits = 7
	seuilDisqueMedias   = 85.0 // part du disque occupée, en %
)

// margeMedias : place que l'effacement garde libre dans la table, en octets.
// PostgreSQL réutilise la place effacée sans la rendre au disque : sans cette
// borne, le disque restant au-dessus du seuil, tout serait effacé.
var margeMedias int64 = 200 << 20

// effacerMedias : tâche de chaque minute.
func (a *app) effacerMedias(ctx context.Context) error {
	part, err := a.systeme.disque(a.systeme.cheminDisque)
	if err != nil || part < seuilDisqueMedias {
		return err
	}
	// Place déjà libre dans la table : taille sur le disque moins le contenu,
	// compté avec 5 % de plus pour le rangement de PostgreSQL.
	var libre int64
	if err := a.b.pool.QueryRow(ctx, `SELECT pg_total_relation_size('fichiers')
		- (coalesce(sum(octet_length(contenu)), 0) * 1.05)::bigint FROM fichiers`).Scan(&libre); err != nil {
		return err
	}
	if libre >= margeMedias {
		return nil
	}
	var nombre, octets int64
	if err := a.b.pool.QueryRow(ctx, `WITH candidats AS (
			SELECT f.evenement_id, octet_length(f.contenu) AS taille,
				sum(octet_length(f.contenu)) OVER (ORDER BY f.recu_le, f.evenement_id) AS cumul
			FROM fichiers f JOIN evenements e ON e.id = f.evenement_id JOIN navigations n ON n.id = e.navigation_id
			WHERE NOT f.a_garder AND f.recu_le < $1::timestamptz - make_interval(days => $2)
			AND NOT EXISTS (SELECT 1 FROM abonnements b WHERE b.utilisateur_id = n.navigateur_id AND b.debut <= $1 AND b.fin > $1)
		), effaces AS (
			DELETE FROM fichiers WHERE evenement_id IN (SELECT evenement_id FROM candidats WHERE cumul - taille < $3)
			RETURNING evenement_id, octet_length(contenu) AS taille
		), marques AS (
			UPDATE evenements SET fichier_efface_le = $1, modification = nextval('modifications')
			WHERE id IN (SELECT evenement_id FROM effaces)
		) SELECT count(*), coalesce(sum(taille), 0) FROM effaces`,
		a.maintenant(), joursMediasGratuits, margeMedias-max(0, libre)).Scan(&nombre, &octets); err != nil || nombre == 0 {
		return err
	}
	log.Printf("disque occupé à %.0f %% : %d photos et notes vocales de plus de %d jours effacées (%d Mo)",
		part, nombre, joursMediasGratuits, octets>>20)
	_, err = a.b.pool.Exec(ctx, "VACUUM (TRUNCATE false) fichiers") // place réutilisable tout de suite
	return err
}
