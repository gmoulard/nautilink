#!/usr/bin/env bash
# Première étape de TODO-4.57 : liste (et, sur demande, télécharge) les cartes de
# couverture théorique de l'Arcep (docs/etudes/couverture-reseau.md § 8.1 et § 9.1).
#
# Usage : outils/couverture-arcep.sh [--telecharger DOSSIER]
# Sans option : ne télécharge rien ; affiche le trimestre de last/ et la taille de
# chaque fichier (HEAD suivi des redirections). Demande l'accès à data.arcep.fr et
# à arcep.s3.rbx.io.cloud.ovh.net. 4G « data » : trimestre de last/ ; voix (2G,
# 2G3G) : dernier trimestre qui en a, last/ n'en ayant pas toujours.
# Reprojection, grille et dalles : outils/couverture-grille.py (essayé sur un fichier
# d'outre-mer le 2026-12-17 ; la métropole, de 120 à 349 Mo par fichier, n'a pas été essayée).
set -eu
BASE="https://data.arcep.fr/mobile/couvertures_theoriques"
DEST=""
[ "${1:-}" = "--telecharger" ] && DEST="${2:?dossier de destination}"

lister() { # lister <trimestre> <motif de fichier>
  local t="$1" motif="$2" zone
  for zone in Metropole/00_Metropole Outremer/971_Guadeloupe Outremer/972_Martinique \
    Outremer/973_Guyane Outremer/974_LaReunion Outremer/976_Mayotte \
    Outremer/977_SaintBarthelemy Outremer/978_SaintMartin; do
    curl -fsS "$BASE/$t/$zone/index.html" | grep -oE 'href="[^"]*\.gpkg\.7z"' |
      sed 's/href="//;s/"$//' | grep -E "$motif" | sed "s#^#$t/$zone/#"
  done
}

trimestre="$(curl -fsS "$BASE/last/Metropole/00_Metropole/index.html" |
  grep -oE '[0-9]{4}_T[1-4]_couv' | head -1 | sed 's/_couv//')"
[ -n "$trimestre" ] || { echo "Trimestre de last/ introuvable." >&2; exit 1; }
echo "Trimestre de last/ : $trimestre" >&2

# La voix : essai du trimestre de last/, puis des précédents.
voix_t="$trimestre"
while [ -z "$(lister "$voix_t" '_2G3G_voix' | head -1)" ]; do
  a="${voix_t%_T*}"; n="${voix_t#*_T}"
  if [ "$n" = 1 ]; then voix_t="$((a - 1))_T4"; else voix_t="${a}_T$((n - 1))"; fi
  [ "${voix_t%_T*}" -ge 2022 ] || { echo "Pas de voix trouvée." >&2; exit 1; }
done
echo "Trimestre de la voix : $voix_t" >&2

{ lister "$trimestre" '_4G_data'; lister "$voix_t" '_2G3G_voix'; } | while read -r chemin; do
  if [ -n "$DEST" ]; then
    mkdir -p "$DEST/$(dirname "$chemin")"
    curl -fsSL -C - -o "$DEST/$chemin" "$BASE/$chemin"
    echo "$chemin"
  else
    if entetes="$(curl -fsSLI "$BASE/$chemin" 2>/dev/null)"; then
      taille="$(printf '%s' "$entetes" | tr -d '\r' | awk 'tolower($1)=="content-length:"{t=$2} END{print t}')"
    else
      taille="?"
    fi
    echo "${taille:-?} $chemin"
  fi
done
