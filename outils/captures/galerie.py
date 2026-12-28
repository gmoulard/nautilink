#!/usr/bin/env python3
"""Refait la galerie du kit de communication avec des captures
(TODO-21dec26-12:15-827).

    python3 outils/captures/galerie.py <captures> <dossier de la galerie> <version> <plateforme>

Écrit <galerie>/index.html (modèle galerie.html), <galerie>/img/ et, pour
Android, <galerie>/google-play/ : les captures retenues pour la fiche (9:16).
"""

import datetime
import pathlib
import re
import shutil
import sys

RETENUES = ("02-accueil", "60-demarrer-navigation", "67-navigation-en-cours",
            "73-instruments-rose-courbes", "53-navigation-ami-en-cours",
            "83-que-faire-maintenant", "86-recapitulatif", "50-log-de-nav")

captures, galerie = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
version, plateforme = sys.argv[3], sys.argv[4]
modele = (pathlib.Path(__file__).parent / "galerie.html").read_text(encoding="utf-8")
(galerie / "img").mkdir(parents=True, exist_ok=True)
presentes = set()
for image in sorted(captures.glob("*.jpg")):
    shutil.copy(image, galerie / "img" / image.name)
    presentes.add(image.stem)
if not presentes:
    sys.exit("Aucune capture dans " + str(captures))
attendues = re.findall(r"\['(\d\d\w?-[a-z0-9-]+)'", modele)
manquantes = [n for n in attendues if n not in presentes]
page = (modele.replace("__VERSION__", version).replace("__PLATEFORME__", plateforme)
        .replace("__DATE__", datetime.date.today().isoformat())
        .replace("__PRESENTES__", ",".join(f"'{n}'" for n in sorted(presentes))))
(galerie / "index.html").write_text(page, encoding="utf-8")
if plateforme == "Android":
    (galerie / "google-play").mkdir(exist_ok=True)
    for nom in RETENUES:
        if nom in presentes:
            shutil.copy(captures / f"{nom}.jpg", galerie / "google-play" / f"{nom}.jpg")
print(f"{len(presentes)} captures, manquantes : {', '.join(manquantes) or 'aucune'}")
