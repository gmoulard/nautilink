import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/meteo_instant.dart';
import 'package:nautilink/screens/instrument_meteo.dart';
import 'package:nautilink/screens/mode_nuit.dart';

/// Instrument « Météo » (RG-NAV-83).
void main() {
  final maintenant = DateTime.utc(2026, 12, 22, 15);
  MeteoInstant releve(List<double> hpa) => MeteoInstant(
    releveeLe: maintenant,
    temperatureAir: 18.4,
    pressions: [
      for (final (i, p) in hpa.indexed)
        (heure: maintenant.subtract(Duration(hours: 3 - i)), hpa: p),
    ],
  );

  setUp(() {
    historiquePression.clear();
    derniereMeteoInstant = null;
  });
  tearDown(() => modeNuit.value = false);

  Future<void> ouvrir(
    WidgetTester tester, {
    MeteoInstant? meteo,
    Stream<double> Function()? capteur,
  }) async {
    await tester.pumpWidget(
      MaterialApp(
        locale: const Locale('fr'),
        localizationsDelegates: const [
          AppLocalizations.delegate,
          GlobalMaterialLocalizations.delegate,
          GlobalWidgetsLocalizations.delegate,
          GlobalCupertinoLocalizations.delegate,
        ],
        supportedLocales: AppLocalizations.supportedLocales,
        home: Scaffold(
          body: InstrumentMeteo(
            relever: () async => meteo,
            capteur: capteur ?? () => Stream.error('aucun'),
            maintenant: () => maintenant,
          ),
        ),
      ),
    );
    await tester.pump();
    await tester.pump();
  }

  String texte(WidgetTester tester, String cle) =>
      tester.widget<Text>(find.byKey(Key(cle))).data!;

  test('tendance : seuils de 1 et 4 hPa', () {
    expect(tendanceDe(0.9), Tendance.stable);
    expect(tendanceDe(1), Tendance.hausseLente);
    expect(tendanceDe(4), Tendance.hausseRapide);
    expect(tendanceDe(-3.9), Tendance.baisseLente);
    expect(tendanceDe(-4), Tendance.baisseRapide);
  });

  testWidgets('sans baromètre : pression de la météo, eau indisponible', (
    tester,
  ) async {
    await ouvrir(tester, meteo: releve([1016, 1014, 1012, 1010]));
    expect(texte(tester, 'meteo-tendance'), contains('Baisse rapide'));
    expect(texte(tester, 'meteo-tendance'), contains('−6,0 hPa / 3 h'));
    expect(texte(tester, 'meteo-source'), endsWith('météo'));
    expect(texte(tester, 'meteo-air'), '18,4°');
    expect(texte(tester, 'meteo-eau'), 'indisponible');
    modeNuit.value = true;
    await tester.pump();
    expect(tester.takeException(), isNull);
  });

  testWidgets('hors ligne et sans baromètre : tout indisponible', (
    tester,
  ) async {
    await ouvrir(tester);
    expect(texte(tester, 'meteo-tendance'), 'Pression indisponible');
    expect(texte(tester, 'meteo-air'), 'indisponible');
    expect(texte(tester, 'meteo-note'), contains("n'a pas pu être relevée"));
  });

  testWidgets('baromètre du téléphone, hors ligne : sans tendance avant 3 h', (
    tester,
  ) async {
    await ouvrir(tester, capteur: () => Stream.value(1008.2));
    expect(texte(tester, 'meteo-tendance'), 'Tendance indisponible');
    expect(texte(tester, 'meteo-source'), endsWith('capteur du téléphone'));
  });
}
