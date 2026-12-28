#!/usr/bin/env bash
# TODO-22dec26-06:25-86 : mise à jour des grilles de couverture, lancée une fois par mois
# SUR LA MACHINE ORACLE (cron), qui pilote ; le calcul se fait sur `tm@cyprin.eu`
# (D-22dec26-07:10-1, qui remplace le service « couverture » de D-381).
#
# Étapes : ssh vers l'autre machine -> docker run de l'image `nautilink-couverture`
# (outils/couverture/Dockerfile) qui lance outils/couverture-preparer.sh -> si le
# trimestre est nouveau, copie des grilles ici dans $GRILLES/v-<date>, puis mise en
# service d'un bloc par le lien $GRILLES/courant. $GRILLES est monté en lecture seule
# dans le serveur, qui relit les grilles sans redémarrage en moins d'une minute et
# l'écrit dans son journal (server/couverture.go). Un échec laisse les anciennes
# grilles en service et écrit « ECHEC » dans le journal (et envoie un e-mail si
# $ALERTE_EMAIL est renseigné et `mail` disponible).
#
# Réglages (variables d'environnement) :
#   CALCUL_SSH   utilisateur@machine de calcul      (défaut : tm@cyprin.eu)
#   CALCUL_CLE   clé ssh                            (défaut : ~/.ssh/gmoulardSep2025.id-rsa)
#   CALCUL_DOSSIER  dossier de travail distant      (défaut : couverture)
#   GRILLES      dossier lu par le serveur          (défaut : ~/couverture-grilles)
#   JOURNAL      fichier journal                    (défaut : ~/couverture-mensuel.log)
#   ALERTE_EMAIL adresse d'alerte (facultatif)
#   SERVEUR_CONTENEUR  conteneur du serveur (défaut : nautilink-nautilink-1)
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
  [ -n "${NOUVEAU:-}" ] && rm -rf "$NOUVEAU"
  exit 1
}

log "début"
# Calcul à distance (priorité basse, mémoire limitée) : rien ne tourne sur cette machine.
"${SSH[@]}" "mkdir -p $CALCUL_DOSSIER && docker run --rm --memory=10g --cpus=6 \
  -v \"\$HOME/$CALCUL_DOSSIER:/couv\" -v \"\$HOME/outils:/outils:ro\" \
  nautilink-couverture nice -n 19 /outils/couverture-preparer.sh /couv/grilles" >>"$JOURNAL" 2>&1 \
  || echec "calcul sur $CALCUL_SSH"

distant="$("${SSH[@]}" "cat $CALCUL_DOSSIER/grilles/trimestre.txt" 2>>"$JOURNAL")" || echec "trimestre.txt introuvable"
[ -n "$distant" ] || echec "trimestre.txt vide"
courant="$GRILLES/courant"
precedent="$(readlink "$courant" || true)" # vide : grilles encore à la racine de $GRILLES
if [ "$(cat "$GRILLES/${precedent:-.}/trimestre.txt" 2>/dev/null)" = "$distant" ]; then
  log "trimestre $distant déjà en service : rien à faire"; exit 0
fi
umask 022 # le serveur ne tourne pas sous le même utilisateur
version="v-$(date -u +%Y%m%d%H%M%S)-$$"
NOUVEAU="$GRILLES/$version"
mkdir -p "$NOUVEAU" || echec "dossier $NOUVEAU"
scp -q -i "$CALCUL_CLE" -o BatchMode=yes "$CALCUL_SSH:$CALCUL_DOSSIER/grilles/*" "$NOUVEAU/" >>"$JOURNAL" 2>&1 \
  || echec "copie des grilles"
ls "$NOUVEAU"/*.grille >/dev/null 2>&1 || echec "aucune grille copiée"
# Contrôle avant mise en service. Grilles décompressées (environ 1,1 Go) : le serveur les
# lit depuis le disque au lieu de les garder en mémoire (server/couverture.go).
for f in "$NOUVEAU"/*.grille; do
  gzip -dc "$f" >"$f.clair" 2>>"$JOURNAL" || echec "grille abîmée : $(basename "$f")"
  mv "$f.clair" "$f"
done
[ -s "$NOUVEAU/trimestre.txt" ] || echec "trimestre.txt absent des grilles copiées"

# Remplacement du lien d'un bloc (lien relatif : valable aussi dans le conteneur).
pointer() { ln -sfn "$1" "$courant.tmp" && mv -T "$courant.tmp" "$courant"; }
pointer "$version" || echec "mise en service de $version"

# Le serveur regarde le dossier chaque minute : attente de sa ligne de journal. Sans
# elle, retour aux anciennes grilles (le serveur les a encore ou les relit).
SERVEUR="${SERVEUR_CONTENEUR:-nautilink-nautilink-1}"
raison="pas de réponse du serveur $SERVEUR"
for _ in $(seq 1 36); do
  journal_serveur="$(docker logs --since 1h "$SERVEUR" 2>&1)"
  if grep -qF "en service : $distant ($version)" <<<"$journal_serveur"; then
    find "$GRILLES" -mindepth 1 -maxdepth 1 ! -name courant ! -name "$version" -exec rm -rf {} +
    log "trimestre $distant en service dans $NOUVEAU (relu par $SERVEUR sans redémarrage)"
    exit 0
  fi
  if grep -qF "relecture refusée ($version)" <<<"$journal_serveur"; then
    raison="refusées par le serveur $SERVEUR"; break
  fi
  sleep 5
done
if [ -n "$precedent" ]; then pointer "$precedent"; else rm -f "$courant"; fi
rm -rf "$GRILLES/refusee"; mv "$NOUVEAU" "$GRILLES/refusee"
echec "grilles du trimestre $distant $raison : anciennes grilles gardées (nouvelles dans $GRILLES/refusee)"
