import 'dart:async';
import 'dart:math';

import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/screens/instrument_tangage.dart';
import 'package:nautilink/screens/mode_nuit.dart';

/// Instrument « Tangage & roulis » de « Instruments » (RG-NAV-73, RG-NAV-80).
var _heure = DateTime(2026, 12, 27, 12);

/// Ouvre l'instrument, téléphone à plat pendant la prise du zéro.
Future<void> zeroAPlat(
  WidgetTester tester,
  StreamController<MesureMouvement> capteur,
) async {
  capteur.add(mesureAPlat);
  await tester.pump(Duration.zero);
  await tester.pump(Duration.zero);
  _heure = _heure.add(const Duration(seconds: 2));
}

void main() {
  Widget appli(Widget corps) => MaterialApp(
    locale: const Locale('fr'),
    localizationsDelegates: const [
      AppLocalizations.delegate,
      GlobalMaterialLocalizations.delegate,
      GlobalWidgetsLocalizations.delegate,
      GlobalCupertinoLocalizations.delegate,
    ],
    supportedLocales: AppLocalizations.supportedLocales,
    home: Scaffold(body: corps),
  );

  String texte(WidgetTester tester, String cle) =>
      tester.widget<Text>(find.byKey(Key(cle))).data!;

  test('angles : à plat, gîte sur tribord, avant haut (RG-NAV-80)', () {
    final plat = anglesDepuisMesure(const MesureMouvement(0, 0, 9.81));
    expect(plat.roulis, closeTo(0, 0.01));
    expect(plat.tangage, closeTo(0, 0.01));
    // Le côté droit du téléphone descend de 10° : x mesuré = −g·sin(10°).
    final tribord = anglesDepuisMesure(const MesureMouvement(-1.70, 0, 9.66));
    expect(tribord.roulis, closeTo(10, 0.1));
    expect(tribord.tangage, closeTo(0, 0.01));
    // Le haut du téléphone monte de 5° : y mesuré = +g·sin(5°).
    final haut = anglesDepuisMesure(const MesureMouvement(0, 0.85, 9.77));
    expect(haut.tangage, closeTo(5, 0.1));
    expect(haut.roulis, closeTo(0, 0.01));
    // Sans pesanteur mesurable : 0 et 0.
    final chute = anglesDepuisMesure(const MesureMouvement(0, 0, 0));
    expect(chute.roulis, 0);
    expect(chute.tangage, 0);
  });

  test('sur un socle : axes justes, à plat, debout ou incliné, portrait ou '
      'paysage (RG-NAV-80)', () {
    MesureMouvement v(double x, double y, double z) =>
        MesureMouvement(9.81 * x, 9.81 * y, 9.81 * z);
    final s = sin(10 * pi / 180), c = cos(10 * pi / 180);
    // Debout en portrait, écran vers l'arrière : y vers le ciel.
    final debout = v(0, 1, 0);
    final gite = anglesDepuisMesure(v(-s, c, 0), zero: debout);
    expect(gite.roulis, closeTo(10, 0.01));
    expect(gite.tangage, closeTo(0, 0.01));
    final avant = anglesDepuisMesure(v(0, c, -s), zero: debout);
    expect(avant.tangage, closeTo(10, 0.01));
    expect(avant.roulis, closeTo(0, 0.01));
    // Incliné à 45° : même résultat.
    final k = sqrt(0.5);
    final penche = v(0, k, k);
    expect(anglesDepuisMesure(penche, zero: penche).roulis, closeTo(0, 0.01));
    expect(
      anglesDepuisMesure(v(-s, c * k, c * k), zero: penche).roulis,
      closeTo(10, 0.01),
    );
    // Paysage, x vers le ciel : tribord est vers le bas du téléphone (-y).
    final paysage = v(1, 0, 0);
    final g = anglesDepuisMesure(v(c, s, 0), zero: paysage);
    expect(g.roulis, closeTo(10, 0.01));
    expect(g.tangage, closeTo(0, 0.01));
  });

  testWidgets('angles et sens affichés, en paysage (RG-NAV-80)', (
    tester,
  ) async {
    final capteur = StreamController<MesureMouvement>.broadcast();
    addTearDown(capteur.close);
    await tester.pumpWidget(
      appli(
        InstrumentTangage(
          mesures: () => capteur.stream,
          maintenant: () => _heure,
        ),
      ),
    );
    await zeroAPlat(tester, capteur);
    // Le lissage rejoint la mesure.
    for (var i = 0; i < 60; i++) {
      capteur.add(const MesureMouvement(-1.70, -0.85, 9.66));
    }
    await tester.pump(Duration.zero);
    await tester.pump(Duration.zero);
    // Un point de plus sur la courbe, une fois le lissage arrivé.
    _heure = _heure.add(const Duration(seconds: 1));
    capteur.add(const MesureMouvement(-1.70, -0.85, 9.66));
    await tester.pump(Duration.zero);
    await tester.pump(Duration.zero);
    expect(texte(tester, 'tangage-roulis'), '10°');
    expect(texte(tester, 'tangage-cote-roulis'), 'tribord');
    expect(texte(tester, 'tangage-tangage'), '5°');
    expect(texte(tester, 'tangage-cote-tangage'), 'avant bas');
    expect(find.byKey(const Key('tangage-horizon')), findsOneWidget);
    expect(find.byKey(const Key('tangage-courbe')), findsOneWidget);
    expect(texte(tester, 'tangage-max'), 'Gîte maximale récente : 10°');
    expect(find.byKey(const Key('tangage-indispo')), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('bâbord, avant haut et à plat, en portrait', (tester) async {
    await tester.binding.setSurfaceSize(const Size(400, 800));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    final capteur = StreamController<MesureMouvement>.broadcast();
    addTearDown(capteur.close);
    await tester.pumpWidget(
      appli(
        InstrumentTangage(
          mesures: () => capteur.stream,
          maintenant: () => _heure,
        ),
      ),
    );
    await zeroAPlat(tester, capteur);
    // Le lissage rejoint la mesure.
    for (var i = 0; i < 60; i++) {
      capteur.add(const MesureMouvement(1.70, 0.85, 9.66));
    }
    await tester.pump(Duration.zero);
    await tester.pump(Duration.zero);
    expect(texte(tester, 'tangage-cote-roulis'), 'bâbord');
    expect(texte(tester, 'tangage-cote-tangage'), 'avant haut');
    expect(tester.takeException(), isNull);

    final plat = StreamController<MesureMouvement>.broadcast();
    addTearDown(plat.close);
    await tester.pumpWidget(
      appli(
        InstrumentTangage(key: const Key('plat'), mesures: () => plat.stream),
      ),
    );
    plat.add(const MesureMouvement(0, 0, 9.81));
    await tester.pump();
    expect(texte(tester, 'tangage-roulis'), '0°');
    expect(texte(tester, 'tangage-cote-roulis'), 'à plat');
    expect(texte(tester, 'tangage-cote-tangage'), 'à plat');
  });

  testWidgets('sans mesure : capteur indisponible, rien ne plante', (
    tester,
  ) async {
    final capteur = StreamController<MesureMouvement>.broadcast();
    addTearDown(capteur.close);
    await tester.pumpWidget(
      appli(
        InstrumentTangage(
          mesures: () => capteur.stream,
          maintenant: () => _heure,
        ),
      ),
    );
    expect(find.byKey(const Key('tangage-indispo')), findsNothing);
    await tester.pump(const Duration(seconds: 4));
    expect(
      texte(tester, 'tangage-indispo'),
      'Capteur de mouvement indisponible sur cet appareil.',
    );
    expect(texte(tester, 'tangage-roulis'), '—');
    expect(find.byKey(const Key('tangage-max')), findsNothing);
    // Une mesure revenue : l'instrument reprend.
    capteur.add(const MesureMouvement(0, 0, 9.81));
    await tester.pump();
    expect(find.byKey(const Key('tangage-indispo')), findsNothing);
    expect(texte(tester, 'tangage-roulis'), '0°');
    expect(tester.takeException(), isNull);
  });

  testWidgets('erreur du capteur : indisponible', (tester) async {
    final capteur = StreamController<MesureMouvement>.broadcast();
    addTearDown(capteur.close);
    await tester.pumpWidget(
      appli(
        InstrumentTangage(
          mesures: () => capteur.stream,
          maintenant: () => _heure,
        ),
      ),
    );
    capteur.addError(StateError('pas de capteur'));
    await tester.pump();
    expect(find.byKey(const Key('tangage-indispo')), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('mode nuit : rouge sur noir, sans erreur (RG-NAV-46)', (
    tester,
  ) async {
    final capteur = StreamController<MesureMouvement>.broadcast();
    addTearDown(capteur.close);
    modeNuit.value = true;
    addTearDown(() => modeNuit.value = false);
    await tester.pumpWidget(
      appli(
        InstrumentTangage(
          mesures: () => capteur.stream,
          maintenant: () => _heure,
        ),
      ),
    );
    await zeroAPlat(tester, capteur);
    // Le lissage rejoint la mesure.
    for (var i = 0; i < 60; i++) {
      capteur.add(const MesureMouvement(-1.70, 0, 9.66));
    }
    await tester.pump(Duration.zero);
    await tester.pump(Duration.zero);
    final t = tester.widget<Text>(find.byKey(const Key('tangage-roulis')));
    expect(t.style!.color, const Color(0xFFE00000));
    expect(tester.takeException(), isNull);
  });
}
