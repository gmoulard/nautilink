#!/usr/bin/env python3
"""Captures de la fiche App Store au format iPhone avec Dynamic Island (1206 × 2622).

App Store Connect demande des captures de 1206 × 2622 (portrait) pour
l'iPhone avec Dynamic Island (6,3 pouces). Les captures de docs/assets/play-store/ (923 × 1795,
même application Flutter) sont agrandies à 1206 pixels de large, puis
complétées en haut et en bas par la couleur du bord de l'image : rien
n'est coupé. La capture du SOS (4-confirmer-sos.jpg) est écartée :
elle montre un clavier Android. Dépendance : Pillow.
Lancement depuis la racine du dépôt :
    python3 docs/assets/app-store/generer-captures-iphone.py
"""

import glob
import os

from PIL import Image

ICI = os.path.dirname(os.path.abspath(__file__))
SOURCE = os.path.join(ICI, "..", "play-store")
L, H = 1206, 2622
ECARTEES = {"4-confirmer-sos.jpg"}

for chemin in sorted(glob.glob(os.path.join(SOURCE, "[0-9]-*.jpg"))):
    if os.path.basename(chemin) in ECARTEES:
        continue
    capture = Image.open(chemin).convert("RGB")
    hauteur = round(capture.height * L / capture.width)
    capture = capture.resize((L, hauteur), Image.LANCZOS)
    haut = (H - hauteur) // 2
    image = Image.new("RGB", (L, H), capture.getpixel((L // 2, 2)))
    bas = Image.new("RGB", (L, H - haut - hauteur), capture.getpixel((L // 2, hauteur - 3)))
    image.paste(bas, (0, haut + hauteur))
    image.paste(capture, (0, haut))
    nom = os.path.join(ICI, os.path.basename(chemin))
    image.save(nom, "JPEG", quality=92)
    print(nom, image.size)
