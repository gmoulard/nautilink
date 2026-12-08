#!/usr/bin/env python3
"""Envoie l'AAB de l'application Android à Google Play (D-274, D-277, TODO-8.4).

Appelé par le workflow « GooglePlaySoumission », avec le dernier AAB généré :
celui de la dernière exécution réussie de « AppAndroidAPK » sur main, signé
avec la clé d'importation (clé fixe, D-145) (D-277, D-278 : lancement manuel). Par l'API Google Play Developer
(androidpublisher v3), avec un compte de service invité dans la Play Console :
ouvre une modification (« edit »), envoie l'AAB (ou reprend celui de ce code de
version s'il est déjà chez Google), crée sur la piste demandée la version de ce
code de version avec ses notes de version, puis valide la modification.

Notes de version, sans fichier à écrire (comme D-273 pour l'App Store) : la
première entrée de la colonne « Modifications majeures » de la ligne
« Application mobile » du tableau « Versions » du README.md, renvois retirés,
500 caractères au plus (limite de Google Play) ; en anglais, si la fiche a
l'anglais, un texte court.

Variables d'environnement :
  GOOGLE_PLAY_COMPTE  contenu JSON de la clé du compte de service (secret)
  PAQUET              nom du paquet (fr.nautilink.nautilink)
  AAB                 chemin de l'AAB à envoyer
  VERSION             version de l'AAB (tirée de son nom)
  BUILD               code de version (versionCode) de l'AAB
  PISTE               internal, alpha (test fermé), beta (test ouvert), production
  SOUMETTRE           1 : version « completed » (déployée et envoyée à l'examen) ;
                      0 : version « draft » (brouillon à finir dans la Play Console)
  README              README.md (défaut)
"""

import json
import os
import re
import sys
from pathlib import Path

from google.auth.transport.requests import AuthorizedSession
from google.oauth2 import service_account

API = "https://androidpublisher.googleapis.com/androidpublisher/v3/applications"
ENVOI = "https://androidpublisher.googleapis.com/upload/androidpublisher/v3/applications"
PORTEE = "https://www.googleapis.com/auth/androidpublisher"
PISTES = {"internal", "alpha", "beta", "production"}


def note(titre, message):
    print(f"::notice title={titre}::{message}")


def erreur(message):
    print(f"::error title=Google Play::{message}")
    sys.exit(1)


def nettoyer(segment):
    """Retire les renvois (D-262, RG-IOS-02, TODO-5.46), le code et les liens Markdown."""
    s = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", segment)
    s = s.replace("`", "")
    ref = r"(?:D-\d+|RG-[A-Z]+-\d+|TODO-[\d.]+|Q-\d+)"
    s = re.sub(r"\s*\((?:[^()]*?\b" + ref + r"\b[^()]*?)\)", "", s)
    s = re.sub(r"\b" + ref + r"\b", "", s)
    s = re.sub(r"\s+([,;.])", r"\1", s)
    s = re.sub(r"\s{2,}", " ", s).strip(" ;,")
    return s[:1].upper() + s[1:] if s else s


def couper(texte, limite=500):
    if len(texte) <= limite:
        return texte
    coupe = texte[: limite - 1]
    if " " in coupe:
        coupe = coupe[: coupe.rindex(" ")]
    return coupe.rstrip(" ,;:") + "…"


def notes_de_version(readme, version):
    """{"fr-FR": ..., "en-US": ...} tirées de la ligne « Application mobile »."""
    ligne = next(
        (l for l in Path(readme).read_text(encoding="utf-8").splitlines()
         if l.startswith("| Application mobile")),
        None,
    )
    if not ligne:
        erreur(f"{readme} : ligne « Application mobile » du tableau « Versions » introuvable")
    cases = [c.strip() for c in ligne.strip().strip("|").split("|")]
    if len(cases) < 3:
        erreur(f"{readme} : ligne « Application mobile » sans colonne « Modifications majeures »")
    if cases[1] != version:
        note("Notes de version", f"le README.md donne la version {cases[1]}, l'application {version}")
    premier = re.split(r"\s*;\s*avant\s*:\s*", cases[2])[0]
    fr = nettoyer(premier) or "Corrections et améliorations."
    return {
        "fr-FR": couper(f"Version {version} : {fr}"),
        "en-US": f"Version {version}: improvements and fixes.",
    }


class Play:
    def __init__(self, compte, paquet):
        try:
            info = json.loads(compte)
        except json.JSONDecodeError:
            erreur("secret GOOGLE_PLAY_COMPTE_SERVICE : ce n'est pas le fichier JSON de la clé du compte de service")
        cred = service_account.Credentials.from_service_account_info(info, scopes=[PORTEE])
        self.session = AuthorizedSession(cred)
        self.paquet = paquet
        self.compte = info.get("client_email", "?")

    def appel(self, methode, url, **kw):
        r = self.session.request(methode, url, timeout=kw.pop("timeout", 120), **kw)
        if r.status_code >= 400:
            try:
                detail = r.json().get("error", {}).get("message", r.text)
            except ValueError:
                detail = r.text
            return None, r.status_code, detail
        return (r.json() if r.content else {}), r.status_code, None

    def ou_erreur(self, methode, chemin, **kw):
        corps, code, detail = self.appel(methode, f"{API}/{self.paquet}{chemin}", **kw)
        if detail is not None:
            if code in (401, 403):
                detail += (f" (compte de service {self.compte} : l'inviter dans la Play Console,"
                           " « Utilisateurs et autorisations », avec le droit de publier)")
            erreur(f"{methode} {chemin} : {code} {detail}")
        return corps


def main():
    compte = os.environ.get("GOOGLE_PLAY_COMPTE", "")
    if not compte.strip():
        erreur("secret GOOGLE_PLAY_COMPTE_SERVICE absent (docs/etudes/app-store.md § 18.4)")
    paquet = os.environ["PAQUET"]
    aab = Path(os.environ["AAB"])
    version = os.environ["VERSION"]
    build = int(os.environ["BUILD"])
    piste = os.environ.get("PISTE", "alpha").strip()
    soumettre = os.environ.get("SOUMETTRE", "1") == "1"
    if piste not in PISTES:
        erreur(f"piste « {piste} » inconnue ({', '.join(sorted(PISTES))})")
    if not aab.is_file():
        erreur(f"AAB introuvable : {aab}")

    notes = notes_de_version(os.environ.get("README", "README.md"), version)
    play = Play(compte, paquet)

    edit = play.ou_erreur("POST", "/edits", json={})["id"]
    print(f"Modification {edit} ouverte pour {paquet}")

    # Code de version déjà envoyé (relance) : on le reprend sans le renvoyer.
    bundles = play.ou_erreur("GET", f"/edits/{edit}/bundles").get("bundles", [])
    if any(b.get("versionCode") == build for b in bundles):
        note("Google Play", f"AAB {build} déjà chez Google : repris sans nouvel envoi")
    else:
        print(f"Envoi de {aab.name} ({aab.stat().st_size // 1024} Kio)")
        with aab.open("rb") as f:
            corps, code, detail = play.appel(
                "POST", f"{ENVOI}/{paquet}/edits/{edit}/bundles",
                params={"uploadType": "media"},
                headers={"Content-Type": "application/octet-stream"},
                data=f, timeout=900,
            )
        if detail is not None:
            if "version code" in detail.lower():
                detail += f" (code de version {build} déjà pris : il faut un commit de plus sur main, D-217)"
            erreur(f"envoi de l'AAB : {code} {detail}")
        print(f"AAB reçu, code de version {corps.get('versionCode')}")

    # Langues de la fiche : notes en français, et en anglais si la fiche l'a.
    langues = {l.get("language") for l in
               play.ou_erreur("GET", f"/edits/{edit}/listings").get("listings", [])}
    textes = [{"language": "fr-FR", "text": notes["fr-FR"]}]
    if "en-US" in langues:
        textes.append({"language": "en-US", "text": notes["en-US"]})

    statut = "completed" if soumettre else "draft"
    play.ou_erreur("PUT", f"/edits/{edit}/tracks/{piste}", json={
        "track": piste,
        "releases": [{
            "name": f"{build} ({version})",
            "versionCodes": [str(build)],
            "status": statut,
            "releaseNotes": textes,
        }],
    })
    print(f"Piste {piste} : version {build} ({version}), statut {statut}")

    corps, code, detail = play.appel("POST", f"{API}/{paquet}/edits/{edit}:commit")
    if detail is not None and "changesNotSentForReview" in detail:
        # Publication gérée, ou modifications en attente dans la Play Console :
        # Google refuse l'envoi automatique à l'examen.
        corps, code, detail = play.appel(
            "POST", f"{API}/{paquet}/edits/{edit}:commit",
            params={"changesNotSentForReview": "true"},
        )
        if detail is None:
            note("Google Play", "modifications enregistrées sans envoi à l'examen : "
                 "les envoyer depuis « Vue d'ensemble de la publication » de la Play Console")
    if detail is not None:
        erreur(f"validation de la modification : {code} {detail}")

    print("Notes de version :")
    for t in textes:
        print(f"  [{t['language']}] {t['text']}")
    if soumettre:
        note("Google Play", f"version {version} (build {build}) envoyée sur la piste {piste}")
    else:
        note("Google Play", f"brouillon {version} (build {build}) sur la piste {piste} : "
             "à déployer depuis la Play Console")


if __name__ == "__main__":
    main()
