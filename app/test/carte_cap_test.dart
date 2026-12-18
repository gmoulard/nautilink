import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_map/flutter_map.dart' show PolylineLayer;
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/screens/carte_cap.dart';
import 'package:nautilink/screens/dashboard.dart' show SeaMap;

import 'faux_serveur.dart';

/// Carte plein écran du bouton « Carte » (RG-NAV-65, D-421).
void main() {
  setUp(() => SeaMap.tilesEnabled = false);

  testWidgets('attente, point bleu, trait du cap, zoom et « Retour »', (
    tester,
  ) async {
    final gps = FauxGps();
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
        home: Builder(
          builder: (c) => TextButton(
            onPressed: () => Navigator.of(c).push(
              MaterialPageRoute(builder: (_) => CarteCapScreen(positions: gps)),
            ),
            child: const Text('ouvrir'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('ouvrir'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('carte-attente')), findsOneWidget);
    final t0 = DateTime.now();
    for (var i = 0; i < 5; i++) {
      gps.vitesses.add(
        MesureVitesse(
          heure: t0.add(Duration(seconds: i)),
          metresParSeconde: 3,
          degres: 90,
          latitude: 47.38,
          longitude: -2.95 + i * 0.0001,
        ),
      );
      await tester.pump();
    }
    await tester.pump();
    expect(find.byKey(const Key('carte-cap')), findsOneWidget);
    expect(find.byKey(const Key('carte-point')), findsOneWidget);
    expect(find.byKey(const Key('carte-trait')), findsOneWidget);
    // D-442 : « Recentrer » avec + et −, même largeur.
    expect(
      tester.getSize(find.byKey(const Key('carte-recentrer'))).width,
      tester.getSize(find.byKey(const Key('carte-plus'))).width,
    );
    await tester.tap(find.byKey(const Key('carte-recentrer')));
    await tester.tap(find.byKey(const Key('carte-plus')));
    await tester.tap(find.byKey(const Key('carte-moins')));
    await tester.pump();
    final retour = tester.getCenter(find.byKey(const Key('carte-retour')));
    final ecran = tester.view.physicalSize / tester.view.devicePixelRatio;
    expect(retour.dx, greaterThan(ecran.width / 2));
    expect(retour.dy, greaterThan(ecran.height / 2));
    await tester.tap(find.byKey(const Key('carte-retour')));
    await tester.pumpAndSettle();
    expect(find.text('ouvrir'), findsOneWidget);
  });

  testWidgets('RG-NAV-68 : trajet de la navigation tracé', (tester) async {
    final gps = FauxGps();
    final t0 = DateTime.now().subtract(const Duration(minutes: 5));
    final journal = [
      for (var i = 0; i < 3; i++)
        MesureVitesse(
          heure: t0.add(Duration(seconds: i)),
          metresParSeconde: 3,
          degres: 90,
          latitude: 47.38,
          longitude: -2.96 + i * 0.001,
        ),
    ];
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: CarteCapScreen(positions: gps, journal: () => journal),
      ),
    );
    expect(find.byType(PolylineLayer), findsNothing);
    gps.vitesses.add(
      MesureVitesse(
        heure: DateTime.now(),
        metresParSeconde: 3,
        degres: 90,
        latitude: 47.38,
        longitude: -2.95,
      ),
    );
    await tester.pump();
    await tester.pump();
    final couche = tester.widget<PolylineLayer>(find.byType(PolylineLayer));
    expect(couche.polylines.single.points, hasLength(4));
  });
}
