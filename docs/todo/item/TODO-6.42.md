# TODO-6.42 — Demande du 2026-12-10 (conversation, D-306) : accueil hors session et « Se connecter » sur une seule page ; « Continuer avec Google » du Web en échec …

- **Section du TODO** : 6. Étape 3 — Application web
- **Lot** : LOT-78
- **Dépend de** : aucune

## Références

Citées dans le texte de l'action : D-306.

## Objectif

Demande du 2026-12-10 (conversation, [D-306](../../07-decisions.md#d-306)) : accueil hors session et « Se connecter » sur une seule page ; « Continuer avec Google » du Web en échec (« La connexion par Google n'a pas abouti »).

## Critères d'acceptation

`<chemin>/` hors session montre la présentation, « Démarrer navigation », « SOS - Mayday », les boutons Google et Apple configurés et le formulaire de connexion ; la connexion Google du Web aboutit sur pi-appliance.

## Notes de l'ancien format

- Fait (2026-12-10) : serveur 0.2.82 (`server/web.go`, `server/web/connexion.html`, `accueil.html` supprimé, essai `TestAccueilEstConnexion`) ; motif de l'échec Google ou Apple écrit dans le journal (`server/web_identites.go`). Serveur 0.2.83 : départ vers Google ou Apple par l'adresse publique (`NAUTILINK_ADRESSE_PUBLIQUE` vaut `https://app.nautilink.org/nautilink` sur le Pi, l'utilisateur passait par `nautilink.vdl.pi-appliance.com`), essai `TestDepartFournisseurAdressePublique`. Reste : constater la connexion Google sur le Pi ; si l'échange répond encore 401, recopier le secret du client OAuth Web dans `.env`.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
