import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/screens/polaire.dart';

/// Polaire des vitesses du log de nav (RG-NAV-52, TODO-5.91) : lecture du
/// schéma `Polaire` de l'API et dessin, avec ses textes et sa mention.
void main() {
  const json = <String, Object?>{
    'bateauId': 'b1',
    'nombrePoints': 6,
    'courbes': [
      {
        'forceNoeuds': 12,
        'points': [
          {'angleDegres': 55, 'vitesseNoeuds': 6.0, 'nombre': 3},
          {'angleDegres': 45, 'vitesseNoeuds': 5.0, 'nombre': 3},
        ],
      },
      {'forceNoeuds': 'x'},
    ],
  };

  test('lecture de l\'API et échelle', () {
    expect(cheminPolaire('b1'), '/v1/bateaux/b1/polaire');
    final p = Polaire.depuisJson(json);
    expect(p.courbes, hasLength(1));
    expect(p.courbes.first.forceNoeuds, 12);
    expect(p.courbes.first.points.map((x) => x.angleDegres), [45, 55]);
    expect(echellePolaire(p), (1, 6));
    expect(echellePolaire(const Polaire([])), (1, 4));
    expect(
      echellePolaire(const Polaire([
        CourbePolaire(16, [PointPolaire(90, 13)]),
      ])),
      (5, 15),
    );
  });

  for (final (langue, titre, legende) in [
    ('fr', 'Polaire des vitesses', '12 nœuds'),
    ('en', 'Speed polar', '12 knots'),
    ('es', 'Polar de velocidades', '12 nudos'),
    ('it', 'Polare delle velocità', '12 nodi'),
    ('de', 'Polardiagramm', '12 Knoten'),
  ]) {
    testWidgets('dessin en $langue', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          locale: Locale(langue),
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates: const [
            AppLocalizations.delegate,
            GlobalMaterialLocalizations.delegate,
            GlobalWidgetsLocalizations.delegate,
            GlobalCupertinoLocalizations.delegate,
          ],
          home: Scaffold(
            body: SingleChildScrollView(
              child: DessinPolaire(polaire: Polaire.depuisJson(json)),
            ),
          ),
        ),
      );
      expect(find.text(titre), findsOneWidget);
      expect(find.text(legende), findsOneWidget);
      expect(find.byKey(const Key('polaire')), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }
}
