#!/usr/bin/env python3
"""Captures de la fiche Google Play au format 9:16 (1080 × 1920).

La Play Console n'accepte que des captures de téléphone en 16:9 ou 9:16.
Les captures de docs/assets/play-store/ (923 × 1795) sont agrandies à
1920 pixels de haut, puis complétées à gauche et à droite par la couleur
du bord de l'image : rien n'est coupé. Dépendance : Pillow.
Lancement depuis la racine du dépôt :
    python3 docs/assets/play-store/generer-captures-9x16.py
"""

import glob
import os

from PIL import Image

ICI = os.path.dirname(os.path.abspath(__file__))
SORTIE = os.path.join(ICI, "9x16")
L, H = 1080, 1920

os.makedirs(SORTIE, exist_ok=True)
for chemin in sorted(glob.glob(os.path.join(ICI, "[0-9]-*.jpg"))):
    capture = Image.open(chemin).convert("RGB")
    largeur = round(capture.width * H / capture.height)
    capture = capture.resize((largeur, H), Image.LANCZOS)
    fond = capture.getpixel((2, H // 2))
    image = Image.new("RGB", (L, H), fond)
    image.paste(capture, ((L - largeur) // 2, 0))
    nom = os.path.join(SORTIE, os.path.basename(chemin))
    image.save(nom, "JPEG", quality=92)
    print(nom, image.size)
