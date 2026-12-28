#!/usr/bin/env python3
"""Pose le compte d'exemple des captures sur un serveur NautiLink local
(TODO-21dec26-12:15-827) : Marin Le Goff et son voilier Albatros, deux
navigations terminées, son amie Sophie Kerdel en mer.

    python3 outils/captures/compte-exemple.py http://127.0.0.1:8081/nautilink/api \
        postgres://nautilink:essai@127.0.0.1:5432/nautilink

La base (psql) ne sert qu'à confirmer les adresses e-mail. Refuse tout
serveur qui n'est pas local : rien ne va à la production.
"""

import datetime
import json
import subprocess
import sys
import urllib.parse
import urllib.request
import uuid

MOT_DE_PASSE = "capture-nautilink"
MARIN = "marin@example.org"
SOPHIE = "sophie@example.org"
# Numéros réservés à la fiction par l'ARCEP.
TEL_MARIN = "+33639980001"
TEL_SOPHIE = "+33639980002"

api, base = sys.argv[1].rstrip("/"), sys.argv[2]
if urllib.parse.urlsplit(api).hostname not in ("127.0.0.1", "localhost"):
    sys.exit("Serveur local seulement.")


def appel(methode, chemin, corps=None, jeton=None):
    r = urllib.request.Request(api + "/v1" + chemin, method=methode)
    if jeton:
        r.add_header("Authorization", "Bearer " + jeton)
    if corps is not None:
        r.add_header("Content-Type", "application/json")
        r.data = json.dumps(corps).encode()
    try:
        with urllib.request.urlopen(r, timeout=30) as rep:
            texte = rep.read()
    except urllib.error.HTTPError as e:
        sys.exit(f"{methode} {chemin} : {e.code} {e.read().decode()}")
    return json.loads(texte) if texte else None


def maintenant():
    return datetime.datetime.now(datetime.timezone.utc)


def heure(t):
    return t.strftime("%Y-%m-%dT%H:%M:%SZ")


def compte(nom, email, telephone):
    version = appel("GET", "/avertissement")["version"]
    appel("POST", "/comptes", {"email": email, "motDePasse": MOT_DE_PASSE, "nom": nom,
                               "langue": "fr", "avertissementVersion": version})
    subprocess.run(["psql", base, "-qc",
                    f"UPDATE utilisateurs SET email_verifie_le = now() WHERE email = '{email}'"], check=True)
    jeton = appel("POST", "/sessions", {"email": email, "motDePasse": MOT_DE_PASSE,
                                        "avertissementVersion": version})["jetonAcces"]
    appel("PATCH", "/compte", {"telephone": telephone}, jeton)
    appareil = str(uuid.uuid4())
    appel("PUT", f"/appareils/{appareil}", {"plateforme": "android", "nom": "Exemple"}, jeton)
    return jeton, appareil


def bateau(jeton, **champs):
    return appel("POST", "/bateaux", champs, jeton)["id"]


def amitie(navigateur, ami, nom, email, telephone):
    """Contact chez « navigateur », invitation acceptée par « ami »."""
    contact = appel("POST", "/contacts", {"nom": nom, "email": email, "telephone": telephone,
                                          "perimetre": "navigateur"}, navigateur)["id"]
    lien = next(i["lien"] for i in appel("GET", "/invitations", jeton=navigateur) if i["contactId"] == contact)
    jeton = urllib.parse.parse_qs(urllib.parse.urlsplit(lien).query)["jeton"][0]
    appel("POST", "/invitations/acceptation", {"jetonInvitation": jeton}, ami)
    return contact


def evenement(genre, t, lat, lon, **champs):
    return {"id": str(uuid.uuid4()), "type": genre, "heureAcquisition": heure(t), "gpsDisponible": True,
            "origine": "android", "position": {"latitude": lat, "longitude": lon, "precisionMetres": 8,
                                               "heureAcquisition": heure(t), "vitesseNoeuds": 5.4,
                                               "routeDegres": 190}, **champs}


def navigation(jeton, appareil, bateau_id, debut, trace, destination, amis, chef, finie):
    nav = str(uuid.uuid4())
    pas = datetime.timedelta(minutes=10)
    appel("PUT", f"/navigations/{nav}", {
        "bateauId": bateau_id, "appareilId": appareil, "personnesABord": 3, "chefDeBord": chef,
        "destination": {"texte": destination}, "frequenceMinutes": 5, "frequenceSecondes": 300,
        "personnesAlertees": amis, "debut": evenement("debut", debut, *trace[0])}, jeton)
    for i, point in enumerate(trace[1:-1] if finie else trace[1:], 1):
        e = evenement("position_automatique", debut + i * pas, *point)
        appel("PUT", f"/navigations/{nav}/evenements/{e['id']}", e, jeton)
    if finie:
        fin = evenement("fin", debut + (len(trace) - 1) * pas, *trace[-1])
        appel("PUT", f"/navigations/{nav}/fin", fin, jeton)
    return nav


marin, tel_marin = compte("Marin Le Goff", MARIN, TEL_MARIN)
sophie, tel_sophie = compte("Sophie Kerdel", SOPHIE, TEL_SOPHIE)
albatros = bateau(marin, nom="Albatros", type="voilier", longueurPieds=32, largeurMetres=3.2,
                  immatriculation="BR 123456", portAttache="Concarneau")
mouette = bateau(sophie, nom="Mouette", type="voilier")
sophie_chez_marin = amitie(marin, sophie, "Sophie Kerdel", SOPHIE, TEL_SOPHIE)
marin_chez_sophie = amitie(sophie, marin, "Marin Le Goff", MARIN, TEL_MARIN)

VERS_GLENAN = [(47.8690, -3.9130), (47.8500, -3.9250), (47.8300, -3.9400), (47.8050, -3.9550),
               (47.7800, -3.9700), (47.7550, -3.9850), (47.7300, -3.9950)]
for jours in (9, 3):
    navigation(marin, tel_marin, albatros, maintenant() - datetime.timedelta(days=jours), VERS_GLENAN,
               "Les Glénan", [sophie_chez_marin], "Marin Le Goff", finie=True)
navigation(sophie, tel_sophie, mouette, maintenant() - datetime.timedelta(minutes=45), VERS_GLENAN[:5],
           "Les Glénan", [marin_chez_sophie], "Sophie Kerdel", finie=False)
print("Compte d'exemple prêt :", MARIN)
