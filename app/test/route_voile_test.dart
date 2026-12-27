import 'dart:math';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:latlong2/latlong.dart' show LatLng;
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/point_destination.dart';
import 'package:nautilink/reel/route_voile.dart';
import 'package:nautilink/screens/carte_cap.dart';
import 'package:nautilink/screens/dashboard.dart' show SeaMap;

import 'faux_serveur.dart';

/// Route à la voile (RG-NAV-89) : calcul du téléphone et affichage.

/// Mer partout, sauf là où [terre] le dit.
class _Plan implements Obstacles {
  _Plan(this.terre);
  final bool Function(Vec) terre;
  @override
  bool libre(Vec a, Vec b) {
    final d = b - a;
    final n = (d.magnitude / 0.01).ceil() + 1;
    for (var i = 0; i <= n; i++) {
      if (terre(a + Point(d.x * i / n, d.y * i / n))) return false;
    }
    return true;
  }
}

const _de = LatLng(47.6, -3.40), _vers = LatLng(47.6, -3.34);
final _vent = (noeuds: 12.0, direction: 0, releveLe: DateTime(2026, 12, 27));

/// Dalles de zoom 11 autour de la zone, toutes d'eau ([eau]) ou de terre.
Masques _masques(int eau) {
  final (x0, y0) = pixelMonde(const LatLng(47.8, -3.6), 11);
  final (x1, y1) = pixelMonde(const LatLng(47.4, -3.1), 11);
  return {
    for (var x = x0 ~/ 256; x <= x1 ~/ 256; x++)
      for (var y = y0 ~/ 256; y <= y1 ~/ 256; y++)
        (11, x, y): Uint8List(65536)..fillRange(0, 65536, eau),
  };
}

RouteVoile _horsLigne(Masques masques) => routeHorsLigne((
  de: _de,
  vers: _vers,
  masques: masques,
  vent: _vent,
  polaire: 'type',
  vitesses: const <double?>[],
));

void main() {
  final m = Manoeuvre(vitessesPolaireType(12), 0);
  const mini = Point(-3.0, -3.0), maxi = Point(8.0, 8.0);

  test('RG-NAV-89 : travers direct, près en deux bords', () {
    final rien = _Plan((_) => false);
    expect(
      calculerRoute(m, rien, const Point(5.0, 0.0), mini, maxi),
      hasLength(2),
    );
    final r = calculerRoute(m, rien, const Point(0.0, 5.0), mini, maxi)!;
    expect(r, hasLength(3));
    expect(r.last.distanceTo(const Point(0.0, 5.0)), lessThan(1e-6));
    expect(bilanRoute(m, r).virements, 1);
  });

  test('RG-NAV-89 : la terre est contournée, ou pas de route', () {
    const but = Point(5.0, 0.0);
    final mur = _Plan((p) => p.x > 2.4 && p.x < 2.6 && p.y > -1.5 && p.y < 1.5);
    final r = calculerRoute(m, mur, but, mini, maxi)!;
    expect(r.length, greaterThan(2));
    for (var i = 1; i < r.length; i++) {
      expect(mur.libre(r[i - 1], r[i]), isTrue);
    }
    final enferme = _Plan((p) => (p.distanceTo(but) - 1).abs() < 0.2);
    expect(calculerRoute(m, enferme, but, mini, maxi), isNull);
  });

  test('RG-NAV-89 : hors ligne, d\'après les images gardées', () {
    final r = _horsLigne(_masques(1));
    expect(r.statut, 'ok');
    expect(r.horsLigne, isTrue);
    expect(r.polaire, 'type');
    expect(r.points.length, greaterThan(1));
    expect(_horsLigne(_masques(0)).statut, 'depart_a_terre');
    // Sans image, rien n'est supposé être de l'eau.
    expect(_horsLigne({}).statut, 'sans_cotes');
  });

  test('RG-NAV-89 : couleur de l\'eau des cartes', () {
    expect(
      masqueEau(Uint8List.fromList([170, 211, 223, 255, 242, 239, 233, 255])),
      [1, 0],
    );
  });

  testWidgets('RG-NAV-89 : pointillés et informations sur la carte', (
    tester,
  ) async {
    SeaMap.tilesEnabled = false;
    pointDestination.value = null;
    var reponse = const RouteVoile(statut: 'sans_vent');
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
        home: CarteCapScreen(positions: gps, route: (_, _) async => reponse),
      ),
    );
    gps.vitesses.add(
      MesureVitesse(
        heure: DateTime.now(),
        metresParSeconde: 3,
        degres: 0,
        latitude: _de.latitude,
        longitude: _de.longitude,
      ),
    );
    await tester.pump();
    Future<void> poser(LatLng p) async {
      pointDestination.value = p;
      await tester.pump(const Duration(seconds: 1));
      await tester.pump();
    }

    String infos() =>
        tester.widget<Text>(find.byKey(const Key('carte-route-infos'))).data!;
    await poser(_vers);
    expect(infos(), 'Pas de vent connu : pas de route proposée.');
    expect(find.byKey(const Key('carte-route')), findsNothing);
    reponse = RouteVoile(
      statut: 'ok',
      points: const [_de, LatLng(47.62, -3.37), _vers],
      milles: 3.2,
      minutes: 65,
      virements: 1,
      polaire: 'type',
      vent: _vent,
      horsLigne: true,
    );
    await poser(const LatLng(47.6, -3.35));
    expect(find.byKey(const Key('carte-route')), findsOneWidget);
    final trait = tester.widget<PolylineLayer>(
      find.byKey(const Key('carte-route')),
    );
    expect(trait.polylines.single.pattern.segments, isNotNull);
    expect(infos(), contains('3,2 M · 1 h 05'));
    expect(infos(), contains('Polaire type'));
    expect(infos(), contains('route moins sûre'));
    expect(infos(), contains('Fonds et dangers non pris en compte.'));
    pointDestination.value = null;
    await tester.pump();
    expect(find.byKey(const Key('carte-route')), findsNothing);
    expect(find.byKey(const Key('carte-route-infos')), findsNothing);
  });
}
