# Étude : navigation de l'Application web au second plan

TODO-6.90, [D-414](../07-decisions.md#d-414), [RG-WEB-05](../02-regles-metier.md#rg-web-05), question ouverte [Q-122](../06-questions-ouvertes.md#q-122). Rédigée le 2026-12-18 d'après la documentation publique des navigateurs Internet ; aucun essai sur appareil encore fait.

## 1. Ce que fait la page

La page de la navigation en cours (`server/web/static/conduite.js`) envoie une position automatique à chaque échéance de la fréquence de la navigation (5 minutes par défaut) : une minuterie, puis `navigator.geolocation.getCurrentPosition`, puis un `POST` au serveur.

## 2. Ce que permettent les navigateurs Internet

| Navigateur | Minuteries d'un onglet caché | Géolocalisation d'un onglet caché | Verrou d'écran (`navigator.wakeLock`) |
|---|---|---|---|
| Chrome, Edge (ordinateur) | Retardées : au plus une par seconde, puis une par minute après 5 minutes cachées (« intensive throttling ») | Fonctionne tant que l'onglet n'est pas gelé ; un onglet caché longtemps peut être gelé (« tab freezing ») pour économiser la mémoire | Oui (Chrome 84) ; relâché dès que l'onglet est caché |
| Firefox (ordinateur) | Retardées : une par seconde, plus en arrière-plan prolongé | Fonctionne | Oui (Firefox 126) ; relâché dès que l'onglet est caché |
| Chrome sur Android | Comme sur ordinateur tant que l'application tourne ; écran éteint ou autre application au premier plan : page suspendue au bout de quelques minutes, plus de minuterie ni de position | S'arrête avec la page | Oui : garde l'écran allumé, donc la page au premier plan |
| Safari sur iPhone (et tout navigateur de l'iPhone, qui utilise WebKit) | Page suspendue dès qu'elle n'est plus au premier plan ou que l'écran s'éteint : plus rien ne part | S'arrête avec la page ; pas de géolocalisation en arrière-plan pour une page Web | Oui depuis iOS 16.4 (relâché à la mise en veille manuelle) |

Aucun navigateur ne donne à une page Web la géolocalisation en arrière-plan d'une application : pas de service en arrière-plan, la synchronisation périodique (`periodicSync`, Chrome seulement, application installée) ne donne pas la position et ne garantit aucune fréquence.

## 3. Ce qui marche et ce qui ne marche pas

- Ordinateur, onglet caché ou fenêtre réduite : les positions continuent, avec un retard d'au plus une minute sur l'échéance (minuteries retardées) ; elles s'arrêtent si l'onglet est gelé ou l'ordinateur en veille.
- Téléphone Android, page au premier plan, écran allumé : positions à l'heure. Écran éteint ou autre application : elles s'arrêtent au bout de quelques minutes et reprennent au retour sur la page.
- iPhone : positions seulement tant que la page est au premier plan, écran allumé ; elles reprennent au retour sur la page.
- Le verrou d'écran garde l'écran allumé, donc la page au premier plan d'un téléphone ; il coûte de la batterie et se perd quand la personne change d'application.

## 4. Fait dans la page (2026-12-18)

- L'envoi ne dépend plus d'une minuterie à intervalle fixe : l'échéance est vérifiée toutes les 15 secondes et la position part dès qu'elle est passée ; une minuterie retardée par le navigateur n'ajoute donc pas un intervalle entier de retard.
- Au retour de la page au premier plan (`visibilitychange`), la position part tout de suite si l'échéance est passée.

## 5. Reste à décider ([Q-122](../06-questions-ouvertes.md#q-122))

- Garder l'écran allumé (verrou d'écran) pendant toute la navigation sur un téléphone, au prix de la batterie, ou seulement sur demande.
- Ce que la page dit au démarrage et pendant la navigation sur ces limites (aujourd'hui : l'avertissement de « Démarrer navigation », [D-163](../07-decisions.md#d-163)).

## 6. Reste à constater

Positions automatiques avec l'onglet en arrière-plan sur un ordinateur, un téléphone Android et un iPhone.
