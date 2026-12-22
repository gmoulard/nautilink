#!/usr/bin/env bash
# Essai de TODO-22dec26-06:25-67 : télécharge UN fichier de l'Arcep (motif en argument),
# le décompresse et mesure le calcul de sa grille (temps, mémoire maximale).
# À lancer dans l'image : docker run --rm -v "$PWD/travail:/travail" \
#   -v "$PWD/outils:/outils:ro" nautilink-couverture /outils/couverture/essai.sh 'OF.*4G_data'
set -eu
MOTIF="${1:?motif du fichier, par exemple OF.*4G_data}"
T=/travail; mkdir -p "$T/telecharge" "$T/grilles"
BASE="https://data.arcep.fr/mobile/couvertures_theoriques"
chemin="$(/outils/couverture-arcep.sh 2>/dev/null | awk '{print $2}' | grep -E "Metropole.*$MOTIF" | head -1)"
[ -n "$chemin" ] || { echo "Aucun fichier ne correspond à $MOTIF" >&2; exit 1; }
echo "Fichier : $chemin"
f="$T/telecharge/$(basename "$chemin")"
[ -s "$f" ] || { /usr/bin/time -f "téléchargement : %e s" curl -fsSL -o "$f" "$BASE/$chemin"; }
ls -l "$f"
( cd "$T/telecharge" && /usr/bin/time -f "décompression : %e s" 7z x -y -bso0 "$f" )
nom="$(basename "$f" .gpkg.7z)"; gpkg="$T/telecharge/$nom.gpkg"; ls -l "$gpkg"
/usr/bin/time -f "calcul de la grille : %e s, mémoire maximale %M Ko" \
  python3 -I /outils/couverture-grille.py "$gpkg" "$T/grilles/$nom.grille"
ls -l "$T/grilles"
