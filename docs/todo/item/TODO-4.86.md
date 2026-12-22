# TODO-4.86 — PDF et exports bornés (étude, pistes d'optimisation, § 1) …

- **Section du TODO** : 4. Étape 1 — Serveur
- **Lot** : LOT-69
- **Dépend de** : aucune

## Objectif

PDF et exports bornés ([étude, pistes d'optimisation](../../etudes/banc-essai-charge.md#pistes-doptimisation-pour-résister-à-une-forte-montée-en-charge), § 1) : nombre de PDF produits en même temps limité (sémaphore dans `server/web_pdf.go`, comme les jetons de `server/dalles.go`), au-delà `503` avec `Retry-After` ; PDF d'une navigation terminée gardé une fois produit et resservi sans recomposer la carte ni relire les photos (effacé si la navigation change ou est supprimée). Valeurs de l'étude proposées, non décidées : les fixer dans une décision `D-nn` du même commit.

## Critères d'acceptation

essais Go (PDF au-delà de la limite refusés ; second PDF d'une navigation terminée servi sans appel aux dalles ni aux photos ; navigation modifiée : PDF refait) ; mémoire du serveur pendant 20 PDF simultanés relevée et notée dans l'étude.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
