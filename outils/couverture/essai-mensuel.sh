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
# Seul « logs » est permis (aucun redémarrage). Le faux serveur relit le lien « courant » ;
# FAUX_SERVEUR=refus : grilles refusées ; muet : aucune réponse.
[ "$1" = logs ] || { echo "$*" >> "$INTERDIT"; exit 1; }
v="$(readlink "$GRILLES/courant")"
case "${FAUX_SERVEUR:-}" in
  muet) ;;
  refus) echo "couverture du réseau mobile : relecture refusée ($v) : essai" ;;
  *) echo "couverture du réseau mobile en service : $(cat "$GRILLES/courant/trimestre.txt") ($v)" ;;
esac
F
printf '#!/usr/bin/env bash\ncat >> "$COURRIER"\n' > "$T/bin/mail"
printf '#!/usr/bin/env bash\n:\n' > "$T/bin/sleep"
chmod +x "$T/bin/"*

export PATH="$T/bin:$PATH" GRILLES="$T/grilles" JOURNAL="$T/journal" DISTANT="$T/distant" COURRIER="$T/courrier" INTERDIT="$T/interdit" ALERTE_EMAIL=essai@example.org
echecs=0
verifier() { if eval "$2"; then echo "ok    $1"; else echo "ECHEC $1"; echecs=1; fi; }
jeu() { rm -rf "$1"; mkdir -p "$1"; echo "$2" | gzip > "$1/orange_internet_essai.grille"; echo "$2" > "$1/trimestre.txt"; }
lancer() { : > "$COURRIER"; bash "$ICI/couverture-mensuel.sh" >/dev/null 2>&1; code=$?; }
servi() { cat "$GRILLES/courant/trimestre.txt" 2>/dev/null || cat "$GRILLES/trimestre.txt"; }
versions() { find "$GRILLES" -maxdepth 1 -name 'v-*' | wc -l; }
ancien() { [ "$(servi)" = "2026 T3" ] && [ "$(versions)" -eq 0 ] && [ ! -e "$INTERDIT" ]; }

# Départ : ancienne disposition, grilles à la racine du dossier.
jeu "$GRILLES" "2026 T3"; jeu "$DISTANT" "2026 T3"; lancer
verifier "même trimestre : rien à faire" '[ $code = 0 ] && ancien && grep -q "rien à faire" "$JOURNAL" && [ ! -s "$COURRIER" ]'

jeu "$DISTANT" "2026 T4"
FAUX_CALCUL_KO=1 lancer
verifier "échec du calcul ou du téléchargement : alerte, anciennes grilles" '[ $code != 0 ] && ancien && grep -q ECHEC "$JOURNAL" && [ -s "$COURRIER" ]'

echo abime > "$DISTANT/orange_internet_essai.grille"; lancer
verifier "grille abîmée : alerte, anciennes grilles" '[ $code != 0 ] && ancien && [ -s "$COURRIER" ]'

jeu "$DISTANT" "2026 T4"
for cas in refus muet; do
  FAUX_SERVEUR=$cas lancer
  verifier "serveur ($cas) : retour aux anciennes grilles, alerte" '[ $code != 0 ] && ancien && [ -s "$COURRIER" ] && [ ! -e "$GRILLES/courant" ] && [ -d "$GRILLES/refusee" ]'
done

lancer
verifier "nouveau trimestre : grilles en service sans redémarrage" '[ $code = 0 ] && [ "$(servi)" = "2026 T4" ] && [ ! -s "$COURRIER" ] && [ ! -e "$INTERDIT" ] && [ "$(cat "$GRILLES/courant/orange_internet_essai.grille")" = "2026 T4" ] && [ "$(ls "$GRILLES" | wc -l)" -eq 2 ]'

version_t4="$(readlink "$GRILLES/courant")"
jeu "$DISTANT" "2027 T1"
FAUX_SERVEUR=refus lancer
verifier "trimestre suivant refusé : lien précédent remis" '[ $code != 0 ] && [ "$(readlink "$GRILLES/courant")" = "$version_t4" ] && [ -s "$COURRIER" ]'
lancer
verifier "trimestre suivant : ancienne version effacée" '[ $code = 0 ] && [ "$(servi)" = "2027 T1" ] && [ "$(versions)" -eq 1 ]'
exit $echecs
