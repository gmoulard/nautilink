#!/usr/bin/env python3
"""Deuxième étape de TODO-4.57 : d'un GeoPackage de l'Arcep à une grille NLCV1 et à des
dalles PNG (docs/etudes/couverture-reseau.md § 8.1).

Usage : outils/couverture-grille.py FICHIER.gpkg SORTIE.grille [--dalles DOSSIER]
        [--zmin 5] [--zmax 13] [--sans-niveau 1]

Dépendances : pyogrio, shapely, pyproj, numpy, Pillow (pip), ou GDAL à la place des
trois premières (la méthode est la même : reprojection, rasterisation, dalles).
Format de la grille : celui de server/couverture.go (NLCV1, gzip, cases de ~100 m,
0 rien, 1 CL, 2 BC, 3 TBC). Un fichier sans champ « niveau » rempli (4G d'outre-mer
selon la documentation, 3G) : valeur de --sans-niveau, 1 (« couverture limitée ») par défaut (D-395).
Les fichiers de zones voisines d'un même réseau se fondent en prenant le niveau le plus haut :
passer plusieurs fichiers n'est pas géré ici, une grille par fichier (le serveur lit
toutes les grilles <réseau>_<usage>*.grille).
"""
import argparse, gzip, math, os, struct, sys
import numpy as np
import pyogrio, shapely
from PIL import Image, ImageDraw
from pyproj import Transformer

NIVEAUX = {"CL": 1, "BC": 2, "TBC": 3}
COULEURS = {1: (255, 193, 7, 150), 2: (76, 175, 80, 150), 3: (27, 94, 32, 170)}
PAS_LAT = 0.0009  # ~100 m


def grille(fichier, sans_niveau):
    info = pyogrio.read_info(fichier)
    meta, _, geo, champs = pyogrio.raw.read(fichier)
    noms = list(meta["fields"])
    niveaux = champs[noms.index("niveau")]
    vers = Transformer.from_crs(info["crs"], 4326, always_xy=True)
    formes = []
    for g, n in zip(geo, niveaux):
        s = shapely.from_wkb(g)
        s = shapely.transform(s, lambda c: np.column_stack(vers.transform(c[:, 0], c[:, 1])))
        formes.append((NIVEAUX.get(n, sans_niveau), s))
    minx, miny, maxx, maxy = shapely.unary_union([s for _, s in formes]).bounds
    pas_lon = PAS_LAT / math.cos(math.radians((miny + maxy) / 2))
    lat0, lon0 = maxy + PAS_LAT, minx - pas_lon
    lignes, colonnes = int((lat0 - miny) / PAS_LAT) + 2, int((maxx - lon0) / pas_lon) + 2
    cases = np.zeros((lignes, colonnes), np.uint8)
    for niv in sorted({n for n, _ in formes}):
        img = Image.new("L", (colonnes, lignes), 0)
        d = ImageDraw.Draw(img)
        for n, s in formes:
            if n != niv:
                continue
            for p in getattr(s, "geoms", [s]):
                px = lambda ring: [((x - lon0) / pas_lon, (lat0 - y) / PAS_LAT) for x, y in ring.coords]
                d.polygon(px(p.exterior), fill=255)
                for t in p.interiors:
                    d.polygon(px(t), fill=0)
        cases = np.maximum(cases, (np.asarray(img) > 0) * np.uint8(niv))
    return lat0, lon0, PAS_LAT, pas_lon, cases


def ecrire(chemin, lat0, lon0, pas_lat, pas_lon, cases):
    with gzip.open(chemin, "wb") as z:
        z.write(b"NLCV1" + struct.pack(">4d", lat0, lon0, pas_lat, pas_lon))
        z.write(struct.pack(">II", *cases.shape) + cases.tobytes())


def dalles(dossier, lat0, lon0, pas_lat, pas_lon, cases, zmin, zmax):
    n = 0
    lat1, lon1 = lat0 - cases.shape[0] * pas_lat, lon0 + cases.shape[1] * pas_lon
    for z in range(zmin, zmax + 1):
        f = 2 ** z
        tx = lambda lon: int((lon + 180) / 360 * f)
        ty = lambda lat: int((1 - math.asinh(math.tan(math.radians(lat))) / math.pi) / 2 * f)
        for x in range(tx(lon0), tx(lon1) + 1):
            for y in range(ty(lat0), ty(lat1) + 1):
                px = (x + (np.arange(256) + .5) / 256) / f * 360 - 180
                py = np.degrees(np.arctan(np.sinh(math.pi * (1 - 2 * (y + (np.arange(256) + .5) / 256) / f))))
                i = np.floor((lat0 - py) / pas_lat).astype(int)[:, None]
                j = np.floor((px - lon0) / pas_lon).astype(int)[None, :]
                ok = (i >= 0) & (i < cases.shape[0]) & (j >= 0) & (j < cases.shape[1])
                niv = np.where(ok, cases[np.clip(i, 0, cases.shape[0] - 1), np.clip(j, 0, cases.shape[1] - 1)], 0)
                if not niv.any():
                    continue
                rgba = np.zeros((256, 256, 4), np.uint8)
                for v, c in COULEURS.items():
                    rgba[niv == v] = c
                d = os.path.join(dossier, str(z), str(x))
                os.makedirs(d, exist_ok=True)
                Image.fromarray(rgba).save(os.path.join(d, f"{y}.png"), optimize=True)
                n += 1
    return n


if __name__ == "__main__":
    a = argparse.ArgumentParser()
    a.add_argument("fichier"); a.add_argument("sortie")
    a.add_argument("--dalles"); a.add_argument("--zmin", type=int, default=5)
    a.add_argument("--zmax", type=int, default=13); a.add_argument("--sans-niveau", type=int, default=1)
    o = a.parse_args()
    g = grille(o.fichier, o.sans_niveau)
    ecrire(o.sortie, *g)
    print(f"grille {g[4].shape[1]}x{g[4].shape[0]} cases, {os.path.getsize(o.sortie)} octets", file=sys.stderr)
    if o.dalles:
        print(f"{dalles(o.dalles, *g, o.zmin, o.zmax)} dalles", file=sys.stderr)
