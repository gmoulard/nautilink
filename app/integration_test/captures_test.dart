// Captures de tous les écrans sur un émulateur Android ou un simulateur
// d'iPhone (TODO-21dec26-12:15-827, TODO-21dec26-12:15-274). La capture est
// prise par l'ordinateur qui lance l'essai (outils/captures/capturer.py,
// « adb screencap » ou « simctl io screenshot ») : écran entier,
// vues natives comprises (mémo, cartes, clavier). Voir outils/captures/.

import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:nautilink/config.dart';
import 'package:nautilink/main.dart' as app;

import 'parcours.dart';

void main() {
  final binding = IntegrationTestWidgetsFlutterBinding.ensureInitialized();
  binding.framePolicy = LiveTestWidgetsFlutterBindingFramePolicy.fullyLive;

  testWidgets('tous les écrans de la galerie', (t) async {
    // Rien à la production : serveur local seulement.
    expect(kMode, ModeApplication.reel);
    expect(kApiUrl, isNot(contains('nautilink.org')));
    expect(kWebUrl, isNot(contains('nautilink.org')));

    Future<void> signal(String ligne, int secondes) async {
      debugPrint(ligne);
      final fin = DateTime.now().add(Duration(seconds: secondes));
      while (DateTime.now().isBefore(fin)) {
        await t.pump(const Duration(milliseconds: 100));
        await Future<void>.delayed(const Duration(milliseconds: 100));
      }
    }

    // Autorisations données par l'ordinateur avant l'ouverture.
    await signal('NL-PRET', 8);
    await app.main();
    final echecs = await parcourir(
      t,
      (nom) => signal('NL-CAPTURE $nom', 3),
      navigateur: () =>
          signal('NL-NAVIGATEUR 32-couverture-reseau $kWebUrl/couverture', 25),
    );
    expect(echecs, isEmpty);
  }, timeout: const Timeout(Duration(minutes: 20)));
}
