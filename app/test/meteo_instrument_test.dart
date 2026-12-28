import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/meteo_instant.dart';
import 'package:nautilink/screens/instrument_meteo.dart';
import 'package:nautilink/screens/mode_nuit.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// Instrument « Météo » (RG-NAV-83).
void main() {
  final maintenant = DateTime.utc(2026, 12, 22, 15);
  MeteoInstant releveComplet() => MeteoInstant.depuisJson({
    'releveeLe': '2026-12-22T15:00:00Z',
    'temperatureAirCelsius': 12.3,
    'pressions': const [],
    'ventVitesseNoeuds': 14.2,
    'ventRafalesNoeuds': 21.0,
    'ventDirectionDegres': 245,
    'modeleVent': 'AROME',
    'hauteurVaguesMetres': 0.8,
    'etatMer': 'peu agitée',
    'modeleVagues': 'MFWAM',
    'heurePrevision': '2026-12-22T15:00:00Z',
  });
  MeteoInstant releve(List<double> hpa) => MeteoInstant(
    releveeLe: maintenant,
    temperatureAir: 18.4,
    pressions: [
      for (final (i, p) in hpa.indexed)
        (heure: maintenant.subtract(Duration(hours: 3 - i)), hpa: p),
    ],
  );

  setUp(() {
    SharedPreferences.setMockInitialValues({});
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

  test('relevé gardé 3 heures, jamais une réponse vide (RG-NAV-83)', () async {
    SharedPreferences.setMockInitialValues({});
    await garderMeteo({
      'releveeLe': '2026-12-22T15:00:00Z',
      'temperatureAirCelsius': 12.3,
    });
    await garderMeteo({'releveeLe': '2026-12-22T15:10:00Z'});
    final m = await relireMeteo(maintenant.add(const Duration(hours: 1)));
    expect(m!.temperatureAir, 12.3);
    expect(await relireMeteo(maintenant.add(const Duration(hours: 4))), isNull);
  });

  testWidgets('eau seule, sans Météo-France : affichée et gardée', (
    tester,
  ) async {
    final reponse = <String, Object?>{
      'releveeLe': '2026-12-22T15:00:00Z',
      'pressions': const [],
      'temperatureEauCelsius': 14.2,
      'sourceEau': 'HTMNET',
      'heureEau': '2026-12-22T14:00:00Z',
    };
    await ouvrir(tester, meteo: MeteoInstant.depuisJson(reponse));
    expect(texte(tester, 'meteo-eau'), '14,2°');
    expect(texte(tester, 'meteo-air'), 'indisponible');
    expect(texte(tester, 'meteo-note'), contains('relevée il y a'));
    await garderMeteo(reponse);
    expect((await relireMeteo(maintenant))!.temperatureEau, 14.2);
  });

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

  testWidgets('température de l\'eau avec sa source (RG-NAV-83)', (
    tester,
  ) async {
    for (final (source, attendu) in const [
      ('HTMNET', 'Eau : HTMNET, données non validées, mesure du 22 déc'),
      ('Open-Meteo', 'Eau : modèle Open-Meteo.com (CC BY 4.0), 22 déc'),
    ]) {
      derniereMeteoInstant = null;
      await tester.pumpWidget(const SizedBox());
      await ouvrir(
        tester,
        meteo: MeteoInstant.depuisJson({
          'releveeLe': '2026-12-22T15:00:00Z',
          'temperatureAirCelsius': 12.0,
          'temperatureEauCelsius': 14.2,
          'sourceEau': source,
          'heureEau': '2026-12-22T14:00:00Z',
        }),
      );
      expect(texte(tester, 'meteo-eau'), '14,2°');
      expect(texte(tester, 'meteo-modeles'), startsWith(attendu));
    }
  });

  testWidgets('vent, rafales, direction et vagues', (tester) async {
    await ouvrir(tester, meteo: releveComplet());
    expect(texte(tester, 'meteo-vent'), '14');
    expect(texte(tester, 'meteo-rafales'), 'Rafales 21 nœuds');
    expect(texte(tester, 'meteo-direction'), '245° (ouest-sud-ouest)');
    expect(texte(tester, 'meteo-vagues'), '0,8 m');
    expect(texte(tester, 'meteo-mer'), 'Mer peu agitée');
    expect(
      texte(tester, 'meteo-modeles'),
      startsWith('Vent : Arome · Vagues : MFWAM · prévision du 22 déc'),
    );
  });

  testWidgets('sans vent ni vagues : indisponible', (tester) async {
    await ouvrir(tester, meteo: releve([1010, 1010, 1010, 1010]));
    expect(texte(tester, 'meteo-vent'), 'indisponible');
    expect(texte(tester, 'meteo-vagues'), 'indisponible');
    expect(find.byKey(const Key('meteo-direction')), findsNothing);
    expect(find.byKey(const Key('meteo-rafales')), findsNothing);
  });

  for (final taille in const [
    Size(320, 500),
    Size(390, 760),
    Size(640, 300),
    Size(844, 330),
  ]) {
    testWidgets('rien de coupé en $taille, jour et nuit', (tester) async {
      tester.view.physicalSize = taille;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await ouvrir(tester, meteo: releveComplet());
      final note = tester.getRect(find.byKey(const Key('meteo-note')));
      expect(note.bottom, lessThanOrEqualTo(taille.height));
      expect(
        tester.getSize(find.byKey(const Key('meteo-cadran'))).height,
        greaterThan(60),
      );
      modeNuit.value = true;
      await tester.pump();
      expect(tester.takeException(), isNull);
    });
  }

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
