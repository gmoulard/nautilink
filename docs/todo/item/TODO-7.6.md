# TODO-7.6 — Demande du 2026-12-01 : envoyer les e-mails par une boîte OVH de `nautilink.org`, réglée dans l'espace administrateur comme le code Météo-France (D-205) …

- **Section du TODO** : 7. Étape 4 — Administration
- **Lot** : LOT-29
- **Dépend de** : TODO-8.7

## Références

Citées dans le texte de l'action : D-205, RG-ADM-11.

## Objectif

Demande du 2026-12-01 : envoyer les e-mails par une boîte OVH de `nautilink.org`, réglée dans l'espace administrateur comme le code Météo-France ([D-205](../../07-decisions.md#d-205), [RG-ADM-11](../../02-regles-metier.md#rg-adm-11)).

## Critères d'acceptation

carte « Envoi des e-mails » de l'écran « Réglages » ; serveur vérifié avant l'enregistrement ; mot de passe jamais réaffiché ni tracé ; e-mail d'essai reçu depuis `nautilink@nautilink.org`, hors des indésirables ; essais Go.

## Notes de l'ancien format

- Fait (2026-12-01, serveur 0.2.33) : envoi en TLS (465) ou STARTTLS avec identification (`server/mail.go`), réglage dans la table `reglages` qui l'emporte sur les variables (`server/web_reglages_mail.go`), carte de l'écran « Réglages », variables `NAUTILINK_SMTP_UTILISATEUR` et `NAUTILINK_SMTP_MOT_DE_PASSE`, scénario TS-ADM-10, essais Go (avec PostgreSQL). Reste (utilisateur) : boîte `nautilink@nautilink.org` et DKIM chez OVH, réglage dans l'espace administrateur, e-mail d'essai reçu ([domaine-nautilink.md](../../etudes/domaine-nautilink.md) § 6).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
