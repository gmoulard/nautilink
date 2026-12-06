#!/usr/bin/env python3
"""Image de présentation de la fiche Google Play (1024 × 500, PNG 24 bits).

Logo « signature sombre » de la charte (docs/05-identite-marque.md) sur fond
bleu marine, avec l'accroche de la fiche. Dépendance : Pillow.
Lancement depuis la racine du dépôt :
    python3 docs/assets/play-store/generer-presentation.py
"""

import os

from PIL import Image, ImageDraw, ImageFont

ICI = os.path.dirname(os.path.abspath(__file__))
LOGO = os.path.join(ICI, "..", "logo", "png", "nautilink-logo-signature-sombre.png")
POLICE = os.path.join(ICI, "..", "logo", "polices", "montserrat-latin-800-italic.woff")
SORTIE = os.path.join(ICI, "presentation-1024x500.png")

MARINE = (8, 43, 70)
BLANC = (255, 255, 255)
AQUA = (126, 221, 228)

L, H = 1024, 500
image = Image.new("RGB", (L, H), MARINE)

# Léger dégradé vertical vers un bleu plus clair en bas.
dessin = ImageDraw.Draw(image)
for y in range(H):
    t = y / (H - 1)
    couleur = tuple(int(c + (d - c) * t * 0.45) for c, d in zip(MARINE, (14, 107, 168)))
    dessin.line([(0, y), (L, y)], fill=couleur)

logo = Image.open(LOGO).convert("RGBA")
hauteur_logo = 440
logo = logo.resize((round(logo.width * hauteur_logo / logo.height), hauteur_logo), Image.LANCZOS)
image.paste(logo, (40, (H - hauteur_logo) // 2), logo)

police = ImageFont.truetype(POLICE, 44)
police_petite = ImageFont.truetype(POLICE, 30)
x = 530
lignes = [("Partagez votre", police, BLANC), ("navigation,", police, BLANC),
          ("alertez vos amis", police, BLANC), ("Sécurité en mer et journal de bord", police_petite, AQUA)]
y = 140
for texte, p, couleur in lignes:
    if p is police_petite:
        y += 24
        p = ImageFont.truetype(POLICE, 25)
    dessin.text((x, y), texte, font=p, fill=couleur)
    y += p.size + 14

image.save(SORTIE, "PNG")
print(SORTIE, image.size, image.mode)
