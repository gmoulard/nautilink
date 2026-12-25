#!/usr/bin/env bash
# TODO-22dec26-06:25-67 : prépare en une commande les grilles de couverture de l'Arcep
# (télécharge, décompresse, calcule, nomme, écrit le dossier lu par le serveur).
# À lancer dans l'image `nautilink-couverture` (outils/couverture/Dockerfile) ou sur une
# machine Linux avec 7z, curl, python3 et les bibliothèques de couverture-grille.py :
#   docker run --rm -v "$PWD/couv:/couv" -v "$PWD/outils:/outils:ro" \
#     nautilink-couverture /outils/couverture-preparer.sh /couv/grilles
# (monter le dossier PARENT : le dossier de sortie est remplacé par renommage.)
# Sortie : <réseau>_<internet|sms>_<zone>.grille (noms lus par server/couverture.go) et
# trimestre.txt (« 2026 T3 »). Le dossier n'est remplacé qu'à la fin (écriture dans
# <sortie>.nouveau puis renommage) ; si le trimestre de last/ est déjà celui de
# <sortie>/trimestre.txt, rien n'est refait. Code de sortie 0 : fait ou rien à faire.
set -eu
SORTIE="${1:?dossier de sortie}"; SORTIE="${SORTIE%/}"
ICI="$(cd "$(dirname "$0")" && pwd)"
BASE="https://data.arcep.fr/mobile/couvertures_theoriques"
NOUVEAU="$SORTIE.nouveau"; TRAVAIL="$SORTIE.travail"

liste="$("$ICI/couverture-arcep.sh" 2>"$TRAVAIL.err" || { cat "$TRAVAIL.err" >&2; exit 1; })"
t="$(sed -n 's/^Trimestre de last\/ : //p' "$TRAVAIL.err" | head -1)"; rm -f "$TRAVAIL.err"
[ -n "$t" ] || { echo "Trimestre introuvable." >&2; exit 1; }
libelle="${t%_T*} T${t#*_T}"
if [ -f "$SORTIE/trimestre.txt" ] && [ "$(cat "$SORTIE/trimestre.txt")" = "$libelle" ]; then
  echo "Trimestre $libelle déjà préparé : rien à faire."; exit 0
fi

rm -rf "$NOUVEAU" "$TRAVAIL"; mkdir -p "$NOUVEAU" "$TRAVAIL"
trap 'rm -rf "$TRAVAIL"' EXIT
echo "$liste" | awk '{print $2}' | while read -r chemin; do
  nom="$(basename "$chemin" .gpkg.7z)"      # 2026_T3_couv_Metropole_OF_4G_data
  zone="$(basename "$(dirname "$chemin")")" # 00_Metropole, 974_LaReunion…
  code="$(echo "$nom" | sed -E 's/^[0-9]{4}_T[0-9]_couv_.*_([A-Za-z0-9]+)_(2G3G|2G|3G|4G)_(data|voix)$/\1/')"
  usage="$(echo "$nom" | sed -E 's/.*_(data|voix)$/\1/')"
  case "$code" in OF) r=orange;; SFR0) r=sfr;; BOUY) r=bouygues;; FREE) r=free;; *) r="$(echo "$code" | tr A-Z a-z)";; esac
  case "$usage" in data) u=internet;; voix) u=sms;; *) echo "usage inconnu : $nom" >&2; exit 1;; esac
  cible="$NOUVEAU/${r}_${u}_$(echo "${zone#*_}" | tr A-Z a-z).grille"
  echo "== $nom -> $(basename "$cible")"
  curl -fsSL --retry 3 -o "$TRAVAIL/$nom.7z" "$BASE/$chemin"
  7z x -y -bso0 -o"$TRAVAIL" "$TRAVAIL/$nom.7z"
  python3 -I "$ICI/couverture-grille.py" "$TRAVAIL/$nom.gpkg" "$cible"
  rm -f "$TRAVAIL/$nom".*
done
echo "$libelle" > "$NOUVEAU/trimestre.txt"
# Remplacement d'un bloc : l'ancien dossier n'est supprimé qu'une fois le nouveau en place.
[ -d "$SORTIE" ] && mv "$SORTIE" "$SORTIE.ancien"
mv "$NOUVEAU" "$SORTIE"; rm -rf "$SORTIE.ancien"
echo "Grilles du trimestre $libelle écrites dans $SORTIE."
