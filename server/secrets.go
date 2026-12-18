package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Secrets gardés chiffrés en base (D-437, TODO-4.81) : jetons du lien
// public et des invitations, réglages SMTP, Octopush et Météo-France. Clé
// AES-256 fournie par l'environnement (NAUTILINK_CLE_SECRETS, 32 octets en
// base64) ; sans clé, les valeurs restent en clair. Les jetons sont cherchés
// par leur empreinte SHA-256 et restent remontrés (lien à copier).

const prefixeChiffre = "c1:"

type chiffreur struct{ aead cipher.AEAD }

// coffreSecrets : chiffreur de l'application ; nul sans clé.
var coffreSecrets *chiffreur

func nouveauChiffreur(cle string) (*chiffreur, error) {
	k, err := base64.StdEncoding.DecodeString(strings.TrimSpace(cle))
	if err != nil || len(k) != 32 {
		return nil, errors.New("NAUTILINK_CLE_SECRETS : 32 octets en base64 attendus")
	}
	b, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	return &chiffreur{g}, nil
}

// chiffrer : valeur chiffrée, ou en clair sans clé.
func chiffrer(v string) string {
	c := coffreSecrets
	if c == nil || v == "" || strings.HasPrefix(v, prefixeChiffre) {
		return v
	}
	nonce := octetsAleatoires(c.aead.NonceSize())
	return prefixeChiffre + base64.RawStdEncoding.EncodeToString(c.aead.Seal(nonce, nonce, []byte(v), nil))
}

// dechiffrer : valeur en clair ; une valeur sans préfixe est rendue telle
// quelle (gardée avant la clé).
func dechiffrer(v string) (string, error) {
	if !strings.HasPrefix(v, prefixeChiffre) {
		return v, nil
	}
	c := coffreSecrets
	if c == nil {
		return "", errors.New("secret chiffré, NAUTILINK_CLE_SECRETS absente")
	}
	o, err := base64.RawStdEncoding.DecodeString(v[len(prefixeChiffre):])
	n := c.aead.NonceSize()
	if err != nil || len(o) < n {
		return "", errors.New("secret chiffré illisible")
	}
	p, err := c.aead.Open(nil, o[:n], o[n:], nil)
	if err != nil {
		return "", fmt.Errorf("secret chiffré illisible : %w", err)
	}
	return string(p), nil
}

// dechiffrerNul : comme dechiffrer, pour une colonne qui peut être nulle.
func dechiffrerNul(v *string) (*string, error) {
	if v == nil {
		return nil, nil
	}
	p, err := dechiffrer(*v)
	return &p, err
}

// chiffrerExistants : valeurs gardées en clair avant la clé, chiffrées au
// démarrage.
func chiffrerExistants(ctx context.Context, pool *pgxpool.Pool) error {
	if coffreSecrets == nil {
		return nil
	}
	for _, t := range []struct{ table, cle, colonne, condition string }{
		{"invitations", "id", "jeton", "true"},
		{"navigations", "id", "jeton_public", "jeton_public IS NOT NULL"},
		{"reglages", "cle", "valeur", "cle IN ('" + cleSMTP + "', '" + cleOctopush + "', '" + cleMeteoFrance + "')"},
	} {
		lignes, err := pool.Query(ctx, "SELECT "+t.cle+"::text, "+t.colonne+" FROM "+t.table+" WHERE "+t.condition+
			" AND "+t.colonne+" NOT LIKE '"+prefixeChiffre+"%'")
		if err != nil {
			return err
		}
		var cles, valeurs []string
		for lignes.Next() {
			var k, v string
			if err := lignes.Scan(&k, &v); err != nil {
				lignes.Close()
				return err
			}
			cles, valeurs = append(cles, k), append(valeurs, v)
		}
		lignes.Close()
		for i, k := range cles {
			if _, err := pool.Exec(ctx, "UPDATE "+t.table+" SET "+t.colonne+" = $2 WHERE "+t.cle+"::text = $1 AND "+t.colonne+" = $3",
				k, chiffrer(valeurs[i]), valeurs[i]); err != nil {
				return err
			}
		}
		if len(cles) > 0 {
			log.Printf("secrets : %d valeur(s) de %s chiffrée(s)", len(cles), t.table)
		}
	}
	return nil
}
