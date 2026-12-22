# TODO-5.15 — Rejoindre depuis un autre téléphone du compte une navigation en cours (D-177) : l'application mobile propose de rejoindre la navigation en cours d'un bateau du compte …

- **Section du TODO** : 5. Étape 2 — Android
- **Lot** : LOT-21
- **Dépend de** : TODO-4.13, TODO-4.14

## Références

Citées dans le texte de l'action : D-176, D-177, D-184, RG-NAV-33.

## Objectif

Rejoindre depuis un autre téléphone du compte une navigation en cours ([D-177](../../07-decisions.md#d-177)) : l'application mobile propose de rejoindre la navigation en cours d'un bateau du compte ; elle y ajoute positions manuelles, notes, photos, notes vocales et SOS, sans positions automatiques ni fin. Partie application mobile de TODO-4.13 ([D-176](../../07-decisions.md#d-176)) : plus de « Suiveur » ni « Contact SOS » affichés nulle part dans l'application ; fiche du contact sans ces deux cases (nom, téléphone, e-mail, périmètre) ; écran de démarrage qui liste tous les amis ; plus d'envoi des anciens champs `suiveur` et `contactSos`.

## Critères d'acceptation

essais de l'application avec le faux serveur (`app/test/faux_serveur.dart`) ; `flutter analyze` et `flutter test` réussis ; essai sur deux téléphones.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Fait (2026-11-27, vraie application) : « Reprendre la dernière navigation » sur une navigation en cours inconnue du téléphone : relue sur le serveur (`appareilId`, `telephonesRejoints`) ; si le serveur ne dit pas que ce téléphone l'a démarrée ou rejointe, question de [D-184](../../07-decisions.md#d-184) (RG-NAV-33 complétée, TS-NAV-39) ; « Non, rejoindre seulement » : opération `rejoindre` de la file d'attente, navigation gardée comme rejointe (`NavigationLocale.rejointe`), positions manuelles, notes, photos, notes vocales et SOS comme d'habitude, sans positions automatiques, proposition de fin ni « Terminer la navigation » (texte d'explication à la place) ; « Démarrer navigation » actif tant que ce téléphone n'a pas de navigation, même si une autre est en cours sur le compte ([D-177](../../07-decisions.md#d-177)). Amis ([D-176](../../07-decisions.md#d-176)) : plus de cases « Suiveur » et « Contact SOS » (liste « Contacts », fiche : nom, téléphone, e-mail, puis le périmètre à l'enregistrement) ; texte « Chaque contact est un ami… » ; démarrage, reprise, SMS et SOS sur tous les amis (cochés « E-mail » ou « SMS ») ; textes sans « suiveur » ni « contact SOS » (avertissements du démarrage, SOS, SMS, iPhone, « Ce que l'ami voit », « Comme ami », liste « Amis » de la navigation suivie) ; plus d'anciens champs `suiveur` et `contactSos` envoyés, sauf `suiveur: false` en secours quand l'adresse du navigateur n'est pas confirmée (voir question de LOT-21). Essais : rejoindre (`navigation_reel_widget_test.dart`), contacts, SMS, navigation suivie. Reste : essai sur deux téléphones.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
