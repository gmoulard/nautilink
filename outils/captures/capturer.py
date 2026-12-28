#!/usr/bin/env python3
"""Lance le parcours des écrans sur l'émulateur Android ou le simulateur
d'iPhone démarré et prend les captures (TODO-21dec26-12:15-827,
TODO-21dec26-12:15-274).

    python3 outils/captures/capturer.py <dossier de sortie> [options de flutter test]

L'essai app/integration_test/captures_test.dart écrit « NL-… » quand un écran
est prêt ; ce script le photographie par « adb screencap » (écran entier, vues
natives comprises), donne les autorisations et simule le GPS. Avec la
variable NAUTILINK_SIMULATEUR (identifiant du simulateur d'iPhone), tout passe
par « xcrun simctl » ; l'application doit déjà y être installée. Dépendance :
Pillow (JPEG).
"""

import io
import os
import pathlib
import subprocess
import sys
import tempfile
import threading
import time

from PIL import Image

PAQUET = "fr.nautilink.nautilink"
PAQUET_IPHONE = "org.moulard.nautilink"
SIMULATEUR = os.environ.get("NAUTILINK_SIMULATEUR", "")
APPLICATION = pathlib.Path(__file__).resolve().parents[2] / "app"
AUTORISATIONS = ("ACCESS_FINE_LOCATION", "ACCESS_COARSE_LOCATION", "SEND_SMS",
                 "RECORD_AUDIO", "POST_NOTIFICATIONS")


def adb(*args, **options):
    return subprocess.run(["adb", *args], check=False, **options)


def simctl(commande, *args, **options):
    return subprocess.run(["xcrun", "simctl", commande, SIMULATEUR, *args], check=False, **options)


def preparer_ecran():
    """Barre d'état sans désordre ; sur Android, écran au format 9:16 (Google Play)."""
    if SIMULATEUR:
        simctl("status_bar", "override", "--time", "10:00", "--batteryState", "charged",
               "--batteryLevel", "100", "--wifiBars", "3", "--cellularBars", "4")
        # Avant l'ouverture : « simctl privacy » peut fermer une application ouverte.
        # « Toujours » : ni demande du système, ni explication à l'écran.
        for service in ("location-always", "microphone", "motion"):
            simctl("privacy", "grant", service, PAQUET_IPHONE)
        return
    adb("shell", "wm", "size", "1080x1920")
    adb("shell", "wm", "density", "420")
    adb("shell", "settings", "put", "global", "sysui_demo_allowed", "1")
    for commande in (["enter"], ["clock", "-e", "hhmm", "1000"],
                     ["notifications", "-e", "visible", "false"],
                     ["battery", "-e", "level", "100", "-e", "plugged", "false"]):
        adb("shell", "am", "broadcast", "-a", "com.android.systemui.demo", "-e", "command", *commande,
            stdout=subprocess.DEVNULL)
    # Chrome sans écran d'accueil, pour la page de couverture réseau.
    adb("shell", "echo 'chrome --disable-fre --no-first-run --no-default-browser-check' "
        "> /data/local/tmp/chrome-command-line")
    adb("shell", "am", "set-debug-app", "--persistent", "com.android.chrome")


def gps(arret):
    """Bateau qui descend de Concarneau vers les Glénan."""
    pas = 0
    while not arret.is_set():
        latitude, longitude = f"{47.869 - pas * 0.00005:.5f}", f"{-3.913 - pas * 0.00002:.5f}"
        if SIMULATEUR:
            simctl("location", "set", f"{latitude},{longitude}", stdout=subprocess.DEVNULL)
        else:
            adb("emu", "geo", "fix", longitude, latitude, stdout=subprocess.DEVNULL)
        pas += 1
        arret.wait(2)


def capturer(sortie, nom):
    if SIMULATEUR:
        with tempfile.TemporaryDirectory() as dossier:
            fichier = pathlib.Path(dossier) / "ecran.png"
            simctl("io", "screenshot", "--type=png", str(fichier), stdout=subprocess.DEVNULL)
            png = fichier.read_bytes()
    else:
        png = adb("exec-out", "screencap", "-p", capture_output=True).stdout
    image = Image.open(io.BytesIO(png)).convert("RGB")
    image.save(sortie / f"{nom}.jpg", quality=88)
    print("capture :", nom, f"{image.width} × {image.height}", flush=True)


def autoriser():
    if SIMULATEUR:  # fait avant l'ouverture
        return
    for autorisation in AUTORISATIONS:
        adb("shell", "pm", "grant", PAQUET, "android.permission." + autorisation)
    adb("shell", "dumpsys", "deviceidle", "whitelist", "+" + PAQUET, stdout=subprocess.DEVNULL)


def navigateur(sortie, nom, adresse):
    if SIMULATEUR:
        simctl("openurl", adresse)
    else:
        adb("shell", "am", "start", "-a", "android.intent.action.VIEW", "-d", adresse)
    time.sleep(12)
    capturer(sortie, nom)
    if SIMULATEUR:
        simctl("launch", PAQUET_IPHONE)  # repasse devant sans la relancer
    else:
        adb("shell", "am", "start", "-n", PAQUET + "/.MainActivity")


def main():
    sortie = pathlib.Path(sys.argv[1]).resolve()
    sortie.mkdir(parents=True, exist_ok=True)
    preparer_ecran()
    arret = threading.Event()
    threading.Thread(target=gps, args=(arret,), daemon=True).start()
    essai = subprocess.Popen(["flutter", "test", "integration_test/captures_test.dart", *sys.argv[2:]],
                             cwd=APPLICATION, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    for ligne in essai.stdout:
        print(ligne, end="", flush=True)
        mots = ligne[ligne.find("NL-"):].split() if "NL-" in ligne else []
        if mots[:1] == ["NL-PRET"]:
            autoriser()
        elif mots[:1] == ["NL-CAPTURE"]:
            capturer(sortie, mots[1])
        elif mots[:1] == ["NL-NAVIGATEUR"]:
            navigateur(sortie, mots[1], mots[2])
    arret.set()
    sys.exit(essai.wait())


if __name__ == "__main__":
    main()
