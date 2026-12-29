import 'dart:async';

import 'package:flutter/foundation.dart' show Uint8List;
import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:latlong2/latlong.dart' show LatLng;
import 'package:nautilink/reel/cap_boussole.dart';
import 'package:nautilink/reel/point_destination.dart';
import 'package:nautilink/reel/unite_vitesse.dart';
import 'package:nautilink/screens/carte_cap.dart';
import 'package:nautilink/screens/couverture_calque.dart';
import 'package:nautilink/screens/dashboard.dart' show SeaMap;

import 'faux_serveur.dart';

/// Carte plein écran du bouton « Carte » (RG-NAV-65, D-421).
void main() {
  setUp(() {
    SeaMap.tilesEnabled = false;
    pointDestination.value = null;
  });

  testWidgets('« Carte » : trait du cap d’après la boussole à l’arrêt '
      '(RG-NAV-90, TS-NAV-104)', (tester) async {
    final gps = FauxGps();
    final compas = StreamController<MesureBoussole>.broadcast();
    final boussole = CapBoussole(gps, boussole: compas.stream);
    addTearDown(boussole.dispose);
    await tester.pumpWidget(
      MaterialApp(
        locale: const Locale('fr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: CarteCapScreen(positions: gps, boussole: boussole),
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
    compas.add(MesureBoussole(DateTime.now(), 52, (0, 0, 9.81)));
    await tester.pump();
    await tester.pump();
    expect(find.byKey(const Key('carte-trait')), findsOneWidget);
    expect(find.text('Compas non recalé'), findsOneWidget);
    await tester.pumpWidget(const SizedBox());
  });

  test('RG-NAV-82 : cap et distance par le grand cercle', () {
    final n = capEtDistance(const LatLng(47, -3), const LatLng(48, -3));
    expect(n.cap, closeTo(0, 0.01));
    expect(n.milles, closeTo(60.04, 0.05));
    final e = capEtDistance(const LatLng(0, 0), const LatLng(0, 1));
    expect(e.cap, closeTo(90, 0.01));
    final o = capEtDistance(const LatLng(0, 0), const LatLng(0, -1));
    expect(o.cap, closeTo(270, 0.01));
    expect(etiquetteCapDistance(25.2, 3.3, UniteVitesse.noeuds), '25° · 3,3 M');
    expect(etiquetteCapDistance(359.8, 10, UniteVitesse.kmh), '0° · 18,5 km');
  });

  testWidgets('RG-NAV-82 : point posé, déplacé, gardé et retiré', (
    tester,
  ) async {
    final gps = FauxGps();
    Widget appli() => const MaterialApp(
      locale: Locale('fr'),
      localizationsDelegates: [
        AppLocalizations.delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
      ],
      supportedLocales: AppLocalizations.supportedLocales,
      home: SizedBox(),
    );
    var t = DateTime.now();
    Future<void> position(double lat) async {
      t = t.add(const Duration(seconds: 1));
      gps.vitesses.add(
        MesureVitesse(
          heure: t,
          metresParSeconde: 3,
          degres: 0,
          latitude: lat,
          longitude: -2.95,
        ),
      );
      await tester.pump();
      await tester.pump();
    }

    Future<void> ouvrir() async {
      await tester.pumpWidget(appli());
      tester
          .state<NavigatorState>(find.byType(Navigator))
          .push(
            MaterialPageRoute(builder: (_) => CarteCapScreen(positions: gps)),
          );
      await tester.pumpAndSettle();
      await position(47.38);
    }

    String etiquette() => tester
        .widget<Text>(find.byKey(const Key('carte-destination-etiquette')))
        .data!;

    await ouvrir();
    expect(find.byKey(const Key('carte-destination')), findsNothing);
    final carte = tester.getCenter(find.byKey(const Key('carte-cap')));
    // Toucher prolongé au-dessus du bateau : cap au nord.
    await tester.longPressAt(carte - const Offset(0, 200));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('carte-destination')), findsOneWidget);
    expect(etiquette(), startsWith('0° · '));
    final avant = etiquette();
    // La position avance : la distance suit.
    await position(47.40);
    expect(etiquette(), isNot(avant));
    // Glissé : le point change.
    final ancien = pointDestination.value!;
    await tester.drag(
      find.byKey(const Key('carte-destination')),
      const Offset(80, 0),
    );
    await tester.pumpAndSettle();
    expect(pointDestination.value!.longitude, greaterThan(ancien.longitude));
    // Gardé après avoir quitté la carte.
    final garde = pointDestination.value;
    tester.state<NavigatorState>(find.byType(Navigator)).pop();
    await tester.pumpAndSettle();
    await ouvrir();
    expect(pointDestination.value, garde);
    expect(find.byKey(const Key('carte-destination')), findsOneWidget);
    // Retiré, puis reposé au centre par le bouton drapeau.
    await tester.tap(find.byKey(const Key('carte-drapeau')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('carte-destination')), findsNothing);
    await tester.tap(find.byKey(const Key('carte-drapeau')));
    await tester.pumpAndSettle();
    expect(pointDestination.value, isNotNull);
  });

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
    'RG-NAV-65 : bouton de la couverture au-dessus de « Recentrer »',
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
