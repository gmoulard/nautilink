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
from concurrent.futures import ProcessPoolExecutor
import numpy as np
import pyogrio, shapely
from PIL import Image, ImageDraw
from pyproj import Transformer

NIVEAUX = {"CL": 1, "BC": 2, "TBC": 3}
COULEURS = {1: (255, 193, 7, 150), 2: (76, 175, 80, 150), 3: (27, 94, 32, 170)}
PAS_LAT = 0.0009  # ~100 m


def _entites(fichier, fids, sans_niveau, crs, lat0, lon0, pas_lon, lignes, colonnes):
    """Dessine les entités `fids` (une à la fois, dans une petite image de leur cadre) et
    rend la grille partielle : niveau le plus haut par case."""
    meta, _, geo, champs = pyogrio.raw.read(fichier, fids=list(fids))
    noms = list(meta["fields"])
    niveaux = champs[noms.index("niveau")] if "niveau" in noms else [None] * len(geo)
    vers = Transformer.from_crs(crs, 4326, always_xy=True)
    sortie = np.zeros((lignes, colonnes), np.uint8)
    f = lambda c: np.column_stack(vers.transform(c[:, 0], c[:, 1]))
    for wkb, n in zip(geo, niveaux):
        niv = NIVEAUX.get(n, sans_niveau)
        g = shapely.transform(shapely.from_wkb(wkb), f)
        minx, miny, maxx, maxy = shapely.bounds(g)
        x0, x1 = int(math.floor((minx - lon0) / pas_lon)) - 1, int(math.ceil((maxx - lon0) / pas_lon)) + 1
        y0, y1 = int(math.floor((lat0 - maxy) / PAS_LAT)) - 1, int(math.ceil((lat0 - miny) / PAS_LAT)) + 1
        img = Image.new("L", (x1 - x0, y1 - y0), 0)
        d = ImageDraw.Draw(img)
        px = lambda ring: np.column_stack(((ring[:, 0] - lon0) / pas_lon - x0, (lat0 - ring[:, 1]) / PAS_LAT - y0)).ravel().tolist()
        for p in shapely.get_parts(g):
            d.polygon(px(np.asarray(p.exterior.coords)), fill=255)
            for t in p.interiors:
                d.polygon(px(np.asarray(t.coords)), fill=0)
        a = np.asarray(img)
        cx0, cy0, cx1, cy1 = max(x0, 0), max(y0, 0), min(x1, colonnes), min(y1, lignes)
        if cx1 > cx0 and cy1 > cy0:
            zone = sortie[cy0:cy1, cx0:cx1]
            np.maximum(zone, (a[cy0 - y0:cy1 - y0, cx0 - x0:cx1 - x0] > 0) * np.uint8(niv), out=zone)
    return sortie


def grille(fichier, sans_niveau, processus=1):
    """Grille d'un fichier de l'Arcep. Les entités (une par département en métropole) sont
    réparties entre `processus` processus ; chacune est dessinée dans une petite image de
    son cadre. Les bornes viennent du fichier (pas d'union de toutes les formes)."""
    info = pyogrio.read_info(fichier)
    vers = Transformer.from_crs(info["crs"], 4326, always_xy=True)
    x0, y0, x1, y1 = info["total_bounds"]
    # Pourtour densifié : une projection peut courber les bords.
    t = np.linspace(0, 1, 201)
    bord = np.concatenate([np.column_stack((x0 + (x1 - x0) * t, np.full_like(t, y0))),
                           np.column_stack((x0 + (x1 - x0) * t, np.full_like(t, y1))),
                           np.column_stack((np.full_like(t, x0), y0 + (y1 - y0) * t)),
                           np.column_stack((np.full_like(t, x1), y0 + (y1 - y0) * t))])
    lon, lat = vers.transform(bord[:, 0], bord[:, 1])
    minx, miny, maxx, maxy = min(lon), min(lat), max(lon), max(lat)
    pas_lon = PAS_LAT / math.cos(math.radians((miny + maxy) / 2))
    lat0, lon0 = maxy + PAS_LAT, minx - pas_lon
    lignes, colonnes = int((lat0 - miny) / PAS_LAT) + 2, int((maxx - lon0) / pas_lon) + 2
    _, fids, _, _ = pyogrio.raw.read(fichier, columns=[], read_geometry=False, return_fids=True)
    fids = [int(i) for i in fids]
    args = (fichier, None, sans_niveau, info["crs"], lat0, lon0, pas_lon, lignes, colonnes)
    morceaux = [fids[i::processus] for i in range(processus) if fids[i::processus]]
    cases = np.zeros((lignes, colonnes), np.uint8)
    if len(morceaux) <= 1:
        parties = [_entites(*(args[:1] + (m,) + args[2:])) for m in morceaux]
    else:
        with ProcessPoolExecutor(len(morceaux)) as ex:
            parties = list(ex.map(_entites, *zip(*[args[:1] + (m,) + args[2:] for m in morceaux])))
    for p in parties:
        np.maximum(cases, p, out=cases)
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
    a.add_argument("--processus", type=int, default=min(6, os.cpu_count() or 1), help="processus en parallèle (une entité = un département)")
    o = a.parse_args()
    g = grille(o.fichier, o.sans_niveau, o.processus)
    ecrire(o.sortie, *g)
    print(f"grille {g[4].shape[1]}x{g[4].shape[0]} cases, {os.path.getsize(o.sortie)} octets", file=sys.stderr)
    if o.dalles:
        print(f"{dalles(o.dalles, *g, o.zmin, o.zmax)} dalles", file=sys.stderr)
