#!/bin/sh
# Fabrique le mémo sécurité en mer de l'application (RG-SOS-22, D-125, D-192) :
# le texte est rédigé une seule fois, dans la section #securite de site/index.html.
# Le script en tire les sections placées entre les commentaires « memo:debut » et
# « memo:fin » (le mémo, puis l'avertissement) et leurs styles (site/memo.css),
# pour une page autonome lisible hors connexion, sans style.css ni images du site.
# La même page est la copie hors ligne de l'application (assets/memo/securite.html)
# et la page du site ouverte par le lien « Mémo sécurité en mer » des applications
# et de l'Application web (site/memo.html, D-193) ; les deux sont versionnées.
# Lancé par les workflows « AppAndroidAPK », « AppIphoneIPA » et « vitrine » avant chaque construction ;
# l'essai test/memo_test.dart échoue si une copie n'est plus à jour.
# Sans argument, fabrique aussi site/en/memo.html depuis site/en/index.html (RG-PRM-09, D-231)
# et sa copie hors ligne pour l'application en anglais (assets/memo/securite-en.html, TODO-5.35).
# Usage : outils/copier-memo.sh [fichier de sortie [fr|en|es|it|de]]   (par défaut toutes les copies ;
# avec un fichier, la seule copie de la langue donnée, français par défaut)
set -eu
ici=$(cd "$(dirname "$0")/.." && pwd)
site="$ici/../site"
sortie=${1:-"$ici/assets/memo/securite.html"}
langue=${2:-fr}
mkdir -p "$(dirname "$sortie")"
# fabriquer <page source> <fichier de sortie> <langue> <titre>
fabriquer() {
  if ! grep -q '<!-- memo:debut -->' "$1"; then
    echo "copier-memo.sh : aucun commentaire memo:debut dans $1" >&2
    exit 1
  fi
  {
    cat <<FIN
<!doctype html>
<html lang="$3" class="hors-site">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>$4</title>
FIN
    cat <<'FIN'
<!-- Fichier fabriqué par app/outils/copier-memo.sh à partir de site/index.html et site/memo.css : ne pas le modifier. -->
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:ital,wght@0,400;0,500;0,600;0,700;0,800;1,500&family=JetBrains+Mono:wght@500&display=swap">
<style>
FIN
    cat "$site/memo.css"
    cat <<'FIN'
</style>
</head>
<body>
<main>
FIN
    sed -n '/<!-- memo:debut -->/,/<!-- memo:fin -->/p' "$1"
    cat <<'FIN'
</main>
</body>
</html>
FIN
  } > "$2"
}
# titre <langue> : titre de la page du mémo dans cette langue.
titre() {
  case $1 in
    en) echo "Safety at sea memo · NautiLink" ;;
    es) echo "Memo de seguridad en el mar · NautiLink" ;;
    it) echo "Promemoria sicurezza in mare · NautiLink" ;;
    de) echo "Merkblatt Sicherheit auf See · NautiLink" ;;
  esac
}
if [ "$langue" != fr ]; then
  fabriquer "$site/$langue/index.html" "$sortie" "$langue" "$(titre "$langue")"
  exit 0
fi
fabriquer "$site/index.html" "$sortie" fr "Mémo sécurité en mer · NautiLink"
if [ $# -eq 0 ]; then
  cp "$sortie" "$site/memo.html"
  # Version anglaise du site (RG-PRM-09, D-231) : site/en/memo.html, tirée de site/en/index.html,
  # et sa copie hors ligne pour l'application en anglais (TODO-5.35).
  # Espagnol, italien et allemand (D-356, TODO-5.86) : site/<langue>/memo.html et
  # assets/memo/securite-<langue>.html, de la même façon.
  for l in en es it de; do
    fabriquer "$site/$l/index.html" "$site/$l/memo.html" "$l" "$(titre "$l")"
    cp "$site/$l/memo.html" "$ici/assets/memo/securite-$l.html"
  done
fi
