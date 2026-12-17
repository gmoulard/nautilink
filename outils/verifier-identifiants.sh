#!/usr/bin/env bash
# Contrôle des identifiants RG-, Q-, D- (CLAUDE.md, TODO-3.34) : liste ceux
# qui sont cités dans docs/ et README.md sans être définis par une ancre.
# Usage : outils/verifier-identifiants.sh  (code de retour 1 s'il y en a)
set -u
cd "$(dirname "$0")/.." || exit 2
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
grep -rhIoE '\b(RG-[A-Z]+-[0-9]{2}|Q-[0-9]{2,3}|D-[0-9]{2,3})\b' docs README.md | sort -u > "$t/cites"
grep -rhIoE 'id="(rg-[a-z]+-[0-9]{2}|q-[0-9]{2,3}|d-[0-9]{2,3})"' docs | sed -E 's/id="(.*)"/\1/' | tr a-z A-Z | sort -u > "$t/definis"
comm -23 "$t/cites" "$t/definis" | tee "$t/manque"
grep -rhIoE 'id="(rg-[a-z]+-[0-9]{2}|q-[0-9]{2,3}|d-[0-9]{2,3})"' docs | sort | uniq -d | sed 's/^/défini deux fois : /' | tee -a "$t/manque"
[ ! -s "$t/manque" ]
