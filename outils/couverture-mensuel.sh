#!/usr/bin/env bash
# TODO-22dec26-06:25-86 : mise à jour des grilles de couverture, lancée une fois par mois
# SUR LA MACHINE ORACLE (cron), qui pilote ; le calcul se fait sur `tm@cyprin.eu`
# (D-22dec26-07:10-1, qui remplace le service « couverture » de D-381).
#
# Étapes : ssh vers l'autre machine -> docker run de l'image `nautilink-couverture`
# (outils/couverture/Dockerfile) qui lance outils/couverture-preparer.sh -> si le
# trimestre est nouveau, copie des grilles ici dans un dossier temporaire, puis
# renommage d'un bloc vers $GRILLES (monté en lecture seule dans le serveur).
# Un échec laisse les anciennes grilles en place et écrit « ECHEC » dans le journal
# (et envoie un e-mail si $ALERTE_EMAIL est renseigné et `mail` disponible).
#
# Réglages (variables d'environnement) :
#   CALCUL_SSH   utilisateur@machine de calcul      (défaut : tm@cyprin.eu)
#   CALCUL_CLE   clé ssh                            (défaut : ~/.ssh/gmoulardSep2025.id-rsa)
#   CALCUL_DOSSIER  dossier de travail distant      (défaut : couverture)
#   GRILLES      dossier lu par le serveur          (défaut : ~/couverture-grilles)
#   JOURNAL      fichier journal                    (défaut : ~/couverture-mensuel.log)
#   ALERTE_EMAIL adresse d'alerte (facultatif)
#   SERVEUR_CONTENEUR  conteneur du serveur à redémarrer (défaut : nautilink-nautilink-1)
# cron (machine Oracle, UTC) : 0 4 1 * *  /home/ubuntu/outils/couverture-mensuel.sh
set -u
CALCUL_SSH="${CALCUL_SSH:-tm@cyprin.eu}"
CALCUL_CLE="${CALCUL_CLE:-$HOME/.ssh/gmoulardSep2025.id-rsa}"
CALCUL_DOSSIER="${CALCUL_DOSSIER:-couverture}"
GRILLES="${GRILLES:-$HOME/couverture-grilles}"; GRILLES="${GRILLES%/}"
JOURNAL="${JOURNAL:-$HOME/couverture-mensuel.log}"
SSH=(ssh -i "$CALCUL_CLE" -o BatchMode=yes -o ConnectTimeout=20 "$CALCUL_SSH")
log() { echo "$(date '+%F %T') $*" | tee -a "$JOURNAL"; }
echec() {
  log "ECHEC : $*"
  [ -n "${ALERTE_EMAIL:-}" ] && command -v mail >/dev/null && echo "$*" | mail -s "NautiLink : échec de la mise à jour des grilles de couverture" "$ALERTE_EMAIL"
  rm -rf "$GRILLES.nouveau"; exit 1
}

log "début"
# Calcul à distance (priorité basse, mémoire limitée) : rien ne tourne sur cette machine.
"${SSH[@]}" "mkdir -p $CALCUL_DOSSIER && docker run --rm --memory=10g --cpus=6 \
  -v \"\$HOME/$CALCUL_DOSSIER:/couv\" -v \"\$HOME/outils:/outils:ro\" \
  nautilink-couverture nice -n 19 /outils/couverture-preparer.sh /couv/grilles" >>"$JOURNAL" 2>&1 \
  || echec "calcul sur $CALCUL_SSH"

distant="$("${SSH[@]}" "cat $CALCUL_DOSSIER/grilles/trimestre.txt" 2>>"$JOURNAL")" || echec "trimestre.txt introuvable"
[ -n "$distant" ] || echec "trimestre.txt vide"
if [ -f "$GRILLES/trimestre.txt" ] && [ "$(cat "$GRILLES/trimestre.txt")" = "$distant" ]; then
  log "trimestre $distant déjà en service : rien à faire"; exit 0
fi
rm -rf "$GRILLES.nouveau"; mkdir -p "$GRILLES.nouveau"
scp -q -i "$CALCUL_CLE" -o BatchMode=yes "$CALCUL_SSH:$CALCUL_DOSSIER/grilles/*" "$GRILLES.nouveau/" >>"$JOURNAL" 2>&1 \
  || echec "copie des grilles"
ls "$GRILLES.nouveau"/*.grille >/dev/null 2>&1 || echec "aucune grille copiée"
# Contrôle avant mise en service : un fichier abîmé empêcherait le serveur de démarrer.
# Grilles décompressées (environ 1,1 Go) : le serveur les lit depuis le disque au lieu de
# les garder en mémoire (server/couverture.go).
for f in "$GRILLES.nouveau"/*.grille; do
  gzip -dc "$f" >"$f.clair" 2>>"$JOURNAL" || echec "grille abîmée : $(basename "$f")"
  mv "$f.clair" "$f"
done
[ -s "$GRILLES.nouveau/trimestre.txt" ] || echec "trimestre.txt absent des grilles copiées"
[ -d "$GRILLES" ] && mv "$GRILLES" "$GRILLES.ancien"
mv "$GRILLES.nouveau" "$GRILLES"

# Le serveur lit les grilles au démarrage (et son dossier monté est remplacé par renommage) :
# redémarrage, puis attente de « healthy ». Sans succès, retour aux anciennes grilles.
SERVEUR="${SERVEUR_CONTENEUR:-nautilink-nautilink-1}"
attendre_serveur() {
  local i
  for i in $(seq 1 30); do
    [ "$(docker inspect -f '{{.State.Health.Status}}' "$SERVEUR" 2>/dev/null)" = healthy ] && return 0
    sleep 3
  done
  return 1
}
if docker restart "$SERVEUR" >>"$JOURNAL" 2>&1 && attendre_serveur; then
  rm -rf "$GRILLES.ancien"
  log "trimestre $distant en service dans $GRILLES (serveur $SERVEUR redémarré)"
else
  if [ -d "$GRILLES.ancien" ]; then
    rm -rf "$GRILLES.refusee"; mv "$GRILLES" "$GRILLES.refusee"; mv "$GRILLES.ancien" "$GRILLES"
    docker restart "$SERVEUR" >>"$JOURNAL" 2>&1 && attendre_serveur
  fi
  echec "le serveur ne démarre pas avec les grilles du trimestre $distant : anciennes grilles remises (nouvelles dans $GRILLES.refusee)"
fi
