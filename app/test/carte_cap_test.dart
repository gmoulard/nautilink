import 'package:flutter/foundation.dart' show Uint8List;
import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/screens/carte_cap.dart';
import 'package:nautilink/screens/couverture_calque.dart';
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

  testWidgets(
    'RG-NAV-65 : bouton vert de la couverture au-dessus de « Recentrer »',
    (tester) async {
      final gps = FauxGps();
      final dalles = _DallesVides();
      await tester.pumpWidget(
        MaterialApp(
          locale: const Locale('fr'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: CarteCapScreen(
            positions: gps,
            couverture: CouvertureCarte(
              internet: dalles,
              sms: dalles,
              couleur: couleurOperateur('sfr'),
            ),
          ),
        ),
      );
      gps.vitesses.add(
        MesureVitesse(
          heure: DateTime.now(),
          metresParSeconde: 0,
          degres: 0,
          latitude: 47.38,
          longitude: -2.95,
        ),
      );
      await tester.pump();
      await tester.pump();
      final bouton = find.byKey(const Key('carte-couverture'));
      expect(bouton, findsOneWidget);
      expect(find.byTooltip('Couverture du réseau'), findsOneWidget);
      expect(
        tester.getSize(bouton).width,
        tester.getSize(find.byKey(const Key('carte-recentrer'))).width,
      );
      expect(
        tester.getCenter(bouton).dy,
        lessThan(tester.getCenter(find.byKey(const Key('carte-recentrer'))).dy),
      );
      // Masquée à l'ouverture, puis affichée et masquée par le bouton.
      expect(find.byKey(const Key('carte-couverture-internet')), findsNothing);
      await tester.tap(bouton);
      await tester.pump();
      expect(
        find.byKey(const Key('carte-couverture-internet')),
        findsOneWidget,
      );
      expect(find.byKey(const Key('carte-couverture-sms')), findsOneWidget);
      await tester.tap(bouton);
      await tester.pump();
      expect(find.byKey(const Key('carte-couverture-internet')), findsNothing);
      expect(couleurOperateur('inconnu'), isNot(couleurOperateur('orange')));
    },
  );
}

/// Dalles vides : pas de réseau pendant les essais.
class _DallesVides extends TileProvider {
  @override
  ImageProvider getImage(TileCoordinates coordinates, TileLayer options) =>
      MemoryImage(_png);
}

final _png = Uint8List.fromList(const [
  0x89,
  0x50,
  0x4E,
  0x47,
  0x0D,
  0x0A,
  0x1A,
  0x0A,
  0x00,
  0x00,
  0x00,
  0x0D,
  0x49,
  0x48,
  0x44,
  0x52,
  0x00,
  0x00,
  0x00,
  0x01,
  0x00,
  0x00,
  0x00,
  0x01,
  0x08,
  0x06,
  0x00,
  0x00,
  0x00,
  0x1F,
  0x15,
  0xC4,
  0x89,
  0x00,
  0x00,
  0x00,
  0x0D,
  0x49,
  0x44,
  0x41,
  0x54,
  0x78,
  0x9C,
  0x63,
  0x00,
  0x01,
  0x00,
  0x00,
  0x05,
  0x00,
  0x01,
  0x0D,
  0x0A,
  0x2D,
  0xB4,
  0x00,
  0x00,
  0x00,
  0x00,
  0x49,
  0x45,
  0x4E,
  0x44,
  0xAE,
  0x42,
  0x60,
  0x82,
]);
