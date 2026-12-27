#!/usr/bin/env bash
# TODO-22dec26-06:25-86 : essai de outils/couverture-mensuel.sh sans machine de calcul ni
# serveur : ssh, scp, docker, mail et sleep sont remplacés par de faux programmes.
# Usage : outils/couverture/essai-mensuel.sh   (code 0 : tous les cas passent)
set -u
ICI="$(cd "$(dirname "$0")/.." && pwd)"
T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
mkdir -p "$T/bin"
cat > "$T/bin/ssh" <<'F'
#!/usr/bin/env bash
case "${!#}" in
  *"docker run"*) [ -z "${FAUX_CALCUL_KO:-}" ] ;;
  "cat "*) cat "$DISTANT/trimestre.txt" ;;
esac
F
printf '#!/usr/bin/env bash\ncp "$DISTANT"/* "${!#}"\n' > "$T/bin/scp"
cat > "$T/bin/docker" <<'F'
#!/usr/bin/env bash
# « inspect » : le serveur est malade tant que la grille « neuve » refusée est en service.
if [ "$1" = inspect ]; then
  if [ -n "${FAUX_SERVEUR_KO:-}" ] && [ "$(cat "$GRILLES/trimestre.txt")" = "$FAUX_SERVEUR_KO" ]; then echo unhealthy; else echo healthy; fi
fi
F
printf '#!/usr/bin/env bash\ncat >> "$COURRIER"\n' > "$T/bin/mail"
printf '#!/usr/bin/env bash\n:\n' > "$T/bin/sleep"
chmod +x "$T/bin/"*

export PATH="$T/bin:$PATH" GRILLES="$T/grilles" JOURNAL="$T/journal" DISTANT="$T/distant" COURRIER="$T/courrier" ALERTE_EMAIL=essai@example.org
echecs=0
verifier() { if eval "$2"; then echo "ok    $1"; else echo "ECHEC $1"; echecs=1; fi; }
jeu() { rm -rf "$1"; mkdir -p "$1"; echo "$2" | gzip > "$1/orange_internet_essai.grille"; echo "$2" > "$1/trimestre.txt"; }
lancer() { : > "$COURRIER"; bash "$ICI/couverture-mensuel.sh" >/dev/null 2>&1; code=$?; }
ancien() { [ "$(cat "$GRILLES/trimestre.txt")" = "2026 T3" ] && [ ! -e "$GRILLES.nouveau" ]; }

jeu "$GRILLES" "2026 T3"; jeu "$DISTANT" "2026 T3"; lancer
verifier "même trimestre : rien à faire" '[ $code = 0 ] && ancien && grep -q "rien à faire" "$JOURNAL" && [ ! -s "$COURRIER" ]'

jeu "$DISTANT" "2026 T4"
FAUX_CALCUL_KO=1 lancer
verifier "échec du calcul ou du téléchargement : alerte, anciennes grilles" '[ $code != 0 ] && ancien && grep -q ECHEC "$JOURNAL" && [ -s "$COURRIER" ]'

echo abime > "$DISTANT/orange_internet_essai.grille"; lancer
verifier "grille abîmée : alerte, anciennes grilles" '[ $code != 0 ] && ancien && [ -s "$COURRIER" ]'

jeu "$DISTANT" "2026 T4"
FAUX_SERVEUR_KO="2026 T4" lancer
verifier "serveur malade : retour aux anciennes grilles, alerte" '[ $code != 0 ] && ancien && [ -s "$COURRIER" ] && [ -d "$GRILLES.refusee" ]'

lancer
verifier "nouveau trimestre : grilles mises en service" '[ $code = 0 ] && [ "$(cat "$GRILLES/trimestre.txt")" = "2026 T4" ] && [ ! -e "$GRILLES.ancien" ] && [ ! -s "$COURRIER" ] && [ "$(cat "$GRILLES/orange_internet_essai.grille")" = "2026 T4" ] && [ "$(ls "$GRILLES" | wc -l)" -eq 2 ]'
exit $echecs
