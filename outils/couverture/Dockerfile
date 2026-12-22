# Image de calcul des grilles de couverture de l'Arcep (TODO-22dec26-06:25-67) :
# Python, les bibliothèques de outils/couverture-grille.py, 7z, curl et time.
# Pas de GDAL à installer : les roues de pyogrio, shapely et pyproj l'embarquent.
#
# Construire (depuis la racine du dépôt) :
#   docker build -t nautilink-couverture outils/couverture
# Utiliser : voir outils/couverture/essai.sh
FROM python:3.12-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends p7zip-full curl ca-certificates time bash \
 && rm -rf /var/lib/apt/lists/* \
 && pip install --no-cache-dir numpy pyogrio shapely pyproj Pillow
WORKDIR /outils
