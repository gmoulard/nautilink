#!/usr/bin/env python3
"""Lance le parcours des écrans sur l'émulateur Android démarré et prend les
captures (TODO-21dec26-12:15-827).

    python3 outils/captures/capturer.py <dossier de sortie> [options de flutter test]

L'essai app/integration_test/captures_test.dart écrit « NL-… » quand un écran
est prêt ; ce script le photographie par « adb screencap » (écran entier, vues
natives comprises), donne les autorisations et simule le GPS. Dépendance :
Pillow (JPEG).
"""

import io
import pathlib
import subprocess
import sys
import threading
import time

from PIL import Image

PAQUET = "fr.nautilink.nautilink"
APPLICATION = pathlib.Path(__file__).resolve().parents[2] / "app"
AUTORISATIONS = ("ACCESS_FINE_LOCATION", "ACCESS_COARSE_LOCATION", "SEND_SMS",
                 "RECORD_AUDIO", "POST_NOTIFICATIONS")


def adb(*args, **options):
    return subprocess.run(["adb", *args], check=False, **options)


def preparer_ecran():
    """Écran au format 9:16 (Google Play) et barre d'état sans désordre."""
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
        adb("emu", "geo", "fix", f"{-3.913 - pas * 0.00002:.5f}", f"{47.869 - pas * 0.00005:.5f}",
            stdout=subprocess.DEVNULL)
        pas += 1
        arret.wait(2)


def capturer(sortie, nom):
    png = adb("exec-out", "screencap", "-p", capture_output=True).stdout
    Image.open(io.BytesIO(png)).convert("RGB").save(sortie / f"{nom}.jpg", quality=88)
    print("capture :", nom, flush=True)


def autoriser():
    for autorisation in AUTORISATIONS:
        adb("shell", "pm", "grant", PAQUET, "android.permission." + autorisation)
    adb("shell", "dumpsys", "deviceidle", "whitelist", "+" + PAQUET, stdout=subprocess.DEVNULL)


def navigateur(sortie, nom, adresse):
    adb("shell", "am", "start", "-a", "android.intent.action.VIEW", "-d", adresse)
    time.sleep(12)
    capturer(sortie, nom)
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
