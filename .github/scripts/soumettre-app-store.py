#!/usr/bin/env python3
"""Soumet une version de l'application iPhone à la vérification d'Apple (D-269).

Appelé par le workflow « AppStoreSoumission ». Par l'API App Store Connect,
avec la clé d'API déjà utilisée pour envoyer les builds (rôle « App Manager »
ou « Admin » : le rôle « Developer » ne peut ni créer ni soumettre une version) :

1. attend que le build voulu soit traité par Apple (état VALID) ;
2. crée la version de l'App Store (numéro de app/pubspec.yaml), ou reprend
   celle en préparation ou refusée ;
3. écrit « Nouveautés de cette version » dans chaque langue de la fiche, à
   partir de docs/textes/app-store-nouveautes/<langue>.txt ;
4. joint le build, choisit la publication automatique après acceptation ;
5. soumet à la vérification (sauf SOUMETTRE=0 : tout est préparé, rien n'est
   soumis).

Variables d'environnement :
  ASC_KEY_ID, ASC_ISSUER_ID, ASC_KEY_P8  clé d'API (P8 en texte ou en base64)
  BUNDLE_ID          identifiant de l'application (org.moulard.nautilink)
  VERSION            numéro de version (0.5.52)
  BUILD              numéro de build attendu ; vide : le dernier build de VERSION
  NOUVEAUTES         dossier des textes « Nouveautés »
  SOUMETTRE          1 (défaut) pour soumettre, 0 pour tout préparer sans soumettre
  ATTENTE_MINUTES    durée maximale d'attente du build (défaut 90)
"""

import base64
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

import jwt  # PyJWT, avec cryptography pour ES256

API = "https://api.appstoreconnect.apple.com"

# États d'une version qu'on peut encore modifier et soumettre.
MODIFIABLES = {
    "PREPARE_FOR_SUBMISSION",
    "DEVELOPER_REJECTED",
    "REJECTED",
    "METADATA_REJECTED",
    "INVALID_BINARY",
}
# États d'une version déjà publiée (rien à faire si c'est la même version).
PUBLIEES = {"READY_FOR_SALE", "READY_FOR_DISTRIBUTION"}
# États où une autre version est en cours chez Apple : on ne touche à rien.
EN_COURS = {
    "WAITING_FOR_REVIEW",
    "IN_REVIEW",
    "PENDING_DEVELOPER_RELEASE",
    "PENDING_APPLE_RELEASE",
    "PROCESSING_FOR_APP_STORE",
    "PROCESSING_FOR_DISTRIBUTION",
    "ACCEPTED",
    "READY_FOR_REVIEW",
}


def note(titre, message):
    print(f"::notice title={titre}::{message}", flush=True)


def erreur(message):
    print(f"::error title=App Store::{message}", flush=True)
    sys.exit(1)


def cle_privee():
    brut = os.environ["ASC_KEY_P8"]
    if "BEGIN PRIVATE KEY" not in brut:
        brut = base64.b64decode(brut).decode()
    if "BEGIN PRIVATE KEY" not in brut:
        erreur("APP_STORE_CONNECT_KEY_P8 n'est pas le contenu d'un fichier .p8")
    return brut


class Api:
    def __init__(self):
        self.cle = cle_privee()
        self.jeton = None
        self.fin_jeton = 0

    def entete(self):
        # Jeton de 20 minutes au plus (limite d'Apple), renouvelé avant la fin.
        maintenant = int(time.time())
        if not self.jeton or maintenant > self.fin_jeton - 60:
            self.fin_jeton = maintenant + 19 * 60
            self.jeton = jwt.encode(
                {
                    "iss": os.environ["ASC_ISSUER_ID"],
                    "iat": maintenant,
                    "exp": self.fin_jeton,
                    "aud": "appstoreconnect-v1",
                },
                self.cle,
                algorithm="ES256",
                headers={"kid": os.environ["ASC_KEY_ID"], "typ": "JWT"},
            )
        return {"Authorization": f"Bearer {self.jeton}", "Content-Type": "application/json"}

    def appel(self, methode, chemin, params=None, corps=None):
        url = API + chemin
        if params:
            url += "?" + urllib.parse.urlencode(params)
        donnees = json.dumps(corps).encode() if corps is not None else None
        requete = urllib.request.Request(url, data=donnees, method=methode, headers=self.entete())
        try:
            with urllib.request.urlopen(requete, timeout=60) as reponse:
                texte = reponse.read().decode()
                return json.loads(texte) if texte else {}
        except urllib.error.HTTPError as e:
            detail = e.read().decode(errors="replace")
            try:
                erreurs = json.loads(detail).get("errors", [])
                detail = " ; ".join(f"{x.get('title')} : {x.get('detail')}" for x in erreurs) or detail
            except ValueError:
                pass
            if e.code in (401, 403):
                detail += (
                    " (clé d'API refusée : vérifier les secrets et le rôle de la clé, "
                    "« App Manager » ou « Admin » nécessaire pour créer et soumettre une version)"
                )
            erreur(f"{methode} {chemin} : HTTP {e.code} : {detail}")

    def get(self, chemin, **params):
        return self.appel("GET", chemin, params)

    def post(self, chemin, corps):
        return self.appel("POST", chemin, corps=corps)

    def patch(self, chemin, corps):
        return self.appel("PATCH", chemin, corps=corps)


def etat(version):
    a = version["attributes"]
    return a.get("appVersionState") or a.get("appStoreState") or ""


def trouver_app(api, bundle_id):
    apps = api.get("/v1/apps", **{"filter[bundleId]": bundle_id})["data"]
    if not apps:
        erreur(f"aucune application {bundle_id} dans App Store Connect")
    return apps[0]["id"]


def attendre_build(api, app_id, version, numero, minutes):
    params = {
        "filter[app]": app_id,
        "filter[preReleaseVersion.version]": version,
        "sort": "-uploadedDate",
        "limit": 10,
    }
    if numero:
        params["filter[version]"] = numero
    fin = time.time() + minutes * 60
    while True:
        builds = api.get("/v1/builds", **params)["data"]
        if builds:
            b = builds[0]
            a = b["attributes"]
            numero_vu = a.get("version")
            traitement = a.get("processingState")
            if traitement == "VALID":
                if a.get("expired"):
                    erreur(f"build {numero_vu} de la version {version} expiré")
                print(f"Build {numero_vu} de la version {version} prêt", flush=True)
                return b["id"], numero_vu
            if traitement in ("FAILED", "INVALID"):
                erreur(f"build {numero_vu} de la version {version} refusé par Apple ({traitement})")
            print(f"Build {numero_vu} : {traitement}, nouvel essai dans 1 minute", flush=True)
        else:
            quoi = f"build {numero}" if numero else "build"
            print(f"{quoi} de la version {version} pas encore reçu, nouvel essai dans 1 minute", flush=True)
        if time.time() > fin:
            erreur(
                f"build {numero or ''} de la version {version} pas prêt après {minutes} minutes "
                "(vérifier le workflow AppIphoneIPA, puis relancer celui-ci)"
            )
        time.sleep(60)


def preparer_version(api, app_id, version):
    versions = api.get(
        f"/v1/apps/{app_id}/appStoreVersions", **{"filter[platform]": "IOS", "limit": 50}
    )["data"]
    for v in versions:
        if v["attributes"]["versionString"] == version and etat(v) in PUBLIEES:
            note("App Store", f"version {version} déjà publiée sur l'App Store : rien à faire")
            sys.exit(0)
    for v in versions:
        if etat(v) in EN_COURS:
            erreur(
                f"version {v['attributes']['versionString']} en cours chez Apple ({etat(v)}) : "
                "attendre la fin de la vérification, ou la retirer dans App Store Connect"
            )
    modifiable = next((v for v in versions if etat(v) in MODIFIABLES), None)
    attributs = {"versionString": version, "releaseType": "AFTER_APPROVAL"}
    if modifiable:
        ancienne = modifiable["attributes"]["versionString"]
        print(f"Version en préparation reprise : {ancienne} ({etat(modifiable)}) -> {version}", flush=True)
        api.patch(
            f"/v1/appStoreVersions/{modifiable['id']}",
            {"data": {"type": "appStoreVersions", "id": modifiable["id"], "attributes": attributs}},
        )
        return modifiable["id"]
    print(f"Création de la version {version}", flush=True)
    cree = api.post(
        "/v1/appStoreVersions",
        {
            "data": {
                "type": "appStoreVersions",
                "attributes": {"platform": "IOS", **attributs},
                "relationships": {"app": {"data": {"type": "apps", "id": app_id}}},
            }
        },
    )
    return cree["data"]["id"]


def texte_nouveautes(dossier, langue):
    """Fichier <langue>.txt (fr-FR.txt), sinon <langue courte>.txt (fr.txt)."""
    for nom in (langue, langue.split("-")[0]):
        f = Path(dossier) / f"{nom}.txt"
        if f.is_file():
            texte = "\n".join(
                l for l in f.read_text(encoding="utf-8").splitlines() if not l.startswith("#")
            ).strip()
            if len(texte) > 4000:
                erreur(f"{f} : {len(texte)} caractères, 4000 au plus pour l'App Store")
            return f, texte
    return None, ""


def ecrire_nouveautes(api, version_id, dossier):
    locs = api.get(f"/v1/appStoreVersions/{version_id}/appStoreVersionLocalizations", limit=50)["data"]
    manquantes = []
    for loc in locs:
        langue = loc["attributes"]["locale"]
        fichier, texte = texte_nouveautes(dossier, langue)
        if not texte:
            manquantes.append(langue)
            continue
        api.patch(
            f"/v1/appStoreVersionLocalizations/{loc['id']}",
            {"data": {"type": "appStoreVersionLocalizations", "id": loc["id"], "attributes": {"whatsNew": texte}}},
        )
        print(f"Nouveautés {langue} : {fichier}", flush=True)
    if manquantes:
        erreur(
            "pas de texte « Nouveautés » pour : " + ", ".join(manquantes)
            + f" (fichiers attendus dans {dossier}, par exemple {manquantes[0].split('-')[0]}.txt)"
        )


def joindre_build(api, version_id, build_id):
    api.patch(
        f"/v1/appStoreVersions/{version_id}/relationships/build",
        {"data": {"type": "builds", "id": build_id}},
    )


def soumettre(api, app_id, version_id):
    ouvertes = api.get(
        "/v1/reviewSubmissions",
        **{
            "filter[app]": app_id,
            "filter[platform]": "IOS",
            "filter[state]": "READY_FOR_REVIEW,UNRESOLVED_ISSUES",
        },
    )["data"]
    if ouvertes:
        soumission_id = ouvertes[0]["id"]
    else:
        soumission_id = api.post(
            "/v1/reviewSubmissions",
            {
                "data": {
                    "type": "reviewSubmissions",
                    "attributes": {"platform": "IOS"},
                    "relationships": {"app": {"data": {"type": "apps", "id": app_id}}},
                }
            },
        )["data"]["id"]
    elements = api.get(f"/v1/reviewSubmissions/{soumission_id}/items", include="appStoreVersion")["data"]
    deja = any(
        (e.get("relationships", {}).get("appStoreVersion", {}).get("data") or {}).get("id") == version_id
        for e in elements
    )
    if not deja:
        api.post(
            "/v1/reviewSubmissionItems",
            {
                "data": {
                    "type": "reviewSubmissionItems",
                    "relationships": {
                        "reviewSubmission": {"data": {"type": "reviewSubmissions", "id": soumission_id}},
                        "appStoreVersion": {"data": {"type": "appStoreVersions", "id": version_id}},
                    },
                }
            },
        )
    api.patch(
        f"/v1/reviewSubmissions/{soumission_id}",
        {"data": {"type": "reviewSubmissions", "id": soumission_id, "attributes": {"submitted": True}}},
    )


def main():
    for nom in ("ASC_KEY_ID", "ASC_ISSUER_ID", "ASC_KEY_P8", "VERSION", "BUNDLE_ID", "NOUVEAUTES"):
        if not os.environ.get(nom):
            erreur(f"variable {nom} absente")
    version = os.environ["VERSION"]
    numero = os.environ.get("BUILD", "").strip()
    a_soumettre = os.environ.get("SOUMETTRE", "1") != "0"
    minutes = int(os.environ.get("ATTENTE_MINUTES", "90"))

    api = Api()
    app_id = trouver_app(api, os.environ["BUNDLE_ID"])
    build_id, numero_vu = attendre_build(api, app_id, version, numero, minutes)
    version_id = preparer_version(api, app_id, version)
    ecrire_nouveautes(api, version_id, os.environ["NOUVEAUTES"])
    joindre_build(api, version_id, build_id)
    if not a_soumettre:
        note(
            "App Store",
            f"version {version}, build {numero_vu} prête dans App Store Connect, non soumise (SOUMETTRE=0)",
        )
        return
    soumettre(api, app_id, version_id)
    note(
        "App Store",
        f"version {version}, build {numero_vu} soumise à la vérification d'Apple "
        "(publication automatique après acceptation ; réponse en 48 heures au plus, par e-mail)",
    )


if __name__ == "__main__":
    main()
