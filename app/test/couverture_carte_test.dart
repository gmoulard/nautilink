import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:latlong2/latlong.dart' show LatLng;
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/api.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/couverture_tuiles.dart';
import 'package:nautilink/reel/reseau_telephone.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/reel/suivi.dart';
import 'package:nautilink/screens/dashboard.dart' show SeaMap;
import 'package:nautilink/screens/suivi_reel.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';

/// Couverture du réseau mobile sur les cartes de l'application (RG-NAV-58),
/// tronçons en retard en pointillé (RG-NAV-59) : TS-NAV-66, TS-NAV-67.
void main() {
  late FauxServeurNautiLink serveur;
  late StockageSession session;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    FlutterSecureStorage.setMockInitialValues({});
    session = await StockageSession.ouvrir();
    serveur = FauxServeurNautiLink();
    SeaMap.tilesEnabled = false; // aucun accès réseau pendant les essais
  });

  test('profil : « Contribuer à la carte des trous de réseau » coché par défaut (RG-PRM-11)', () {
    expect(ProfilNl.depuisJson(const {})!.contribuerTrousReseau, isTrue);
    expect(
      ProfilNl.depuisJson(const {'contribuerTrousReseau': false})!
          .contribuerTrousReseau,
      isFalse,
    );
  });

  group('dalles autour du départ', () {
    test('numéros de dalle', () {
      expect(colonneDalle(-180, 0), 0);
      expect(colonneDalle(179.99, 1), 1);
      expect(colonneDalle(10, 1), 1);
      expect(colonneDalle(-10, 1), 0);
      expect(ligneDalle(80, 1), 0);
      expect(ligneDalle(-80, 1), 1);
      expect(ligneDalle(0, 0), 0);
      // Toulon : Mercator, comme OpenStreetMap.
      expect(colonneDalle(5.93, 13), 4230);
      expect(ligneDalle(43.12, 13), 3006);
    });

    test('30 km autour du départ, zooms 5 à 13, point central compris', () {
      const lat = 43.1, lon = 5.9;
      final d = dallesAutour(lat, lon, rayonGardeKm);
      expect(d.map((e) => e.$1).toSet(), {for (var z = 5; z <= 13; z++) z});
      expect(d.toSet().length, d.length, reason: 'aucune dalle en double');
      for (var z = 5; z <= 13; z++) {
        expect(d, contains((z, colonneDalle(lon, z), ligneDalle(lat, z))));
        final x = d.where((e) => e.$1 == z);
        final n = 1 << z;
        expect(
          x.every((e) => e.$2 >= 0 && e.$2 < n && e.$3 >= 0 && e.$3 < n),
          isTrue,
        );
      }
      // Quelques centaines de dalles, pas des milliers.
      expect(d.length, inInclusiveRange(200, 900));
      // Plus loin du départ, rien n'est gardé : 40 km à l'est, à z13.
      final loin = (13, colonneDalle(lon + 0.55, 13), ligneDalle(lat, 13));
      expect(d, isNot(contains(loin)));
    });

    test('rayon nul : une dalle par zoom', () {
      final d = dallesAutour(47.0, -3.0, 0);
      expect(d.length, 9);
    });
  });

  group('tronçons en retard (RG-NAV-59)', () {
    final pts = [for (var i = 0; i < 5; i++) LatLng(47 + i / 100, -3.0)];

    test('aucun retard : un seul trait plein', () {
      final t = traitsDuTrace(pts, const {});
      expect(t.length, 1);
      expect(t.single.enRetard, isFalse);
      expect(t.single.points, pts);
    });

    test(
      'la position en retard est jointe à la précédente par un pointillé',
      () {
        final t = traitsDuTrace(pts, {2});
        expect(t.map((e) => e.enRetard), [false, true, false]);
        expect(t[0].points, pts.sublist(0, 2));
        expect(t[1].points, pts.sublist(1, 3));
        expect(t[2].points, pts.sublist(2));
      },
    );

    test('retards consécutifs réunis ; tout en retard', () {
      final t = traitsDuTrace(pts, {1, 2});
      expect(t.map((e) => e.enRetard), [true, false]);
      expect(t[0].points, pts.sublist(0, 3));
      final tout = traitsDuTrace(pts, {1, 2, 3, 4});
      expect(tout.length, 1);
      expect(tout.single.enRetard, isTrue);
    });

    test('une seule position : aucun tronçon', () {
      expect(traitsDuTrace([pts.first], const {1}), isEmpty);
    });

    test(
      'événement marqué par le serveur, rangs relus dans le journal',
      () async {
        expect(
          EvenementSuivi.depuisJson({
            'id': 'x',
            'type': 'position_automatique',
            'heureAcquisition': '2026-11-26T10:00:00+01:00',
            'enRetard': true,
          })!.enRetard,
          isTrue,
        );
        expect(
          EvenementSuivi.depuisJson({
            'id': 'y',
            'type': 'position_automatique',
            'heureAcquisition': '2026-11-26T10:00:00+01:00',
          })!.enRetard,
          isFalse,
        );

        await session.enregistrer({
          'jetonAcces': 'A1',
          'jetonRenouvellement': 'R1',
          'expireLe': '2027-02-23T10:00:00Z',
        });
        for (final (i, h, retard) in [
          (3, '10:00', false),
          (4, '10:40', true),
          (5, '11:00', false),
        ]) {
          serveur.journalSuivi.add({
            '_rang': i,
            'id': 'e$i',
            'type': 'position_automatique',
            'heureAcquisition': '2026-11-26T$h:00+01:00',
            'position': {
              'latitude': 47.7 + i / 100,
              'longitude': -3.9,
              'heureAcquisition': '2026-11-26T$h:00+01:00',
            },
            if (retard) 'enRetard': true,
          });
        }
        final suivi = SuiviNavigation(
          api: ClientApi(
            base: 'https://essai.example/nautilink/api',
            session: session,
            client: serveur.client,
          ),
          navigationId: 's1',
          pas: null,
        );
        await suivi.charger();
        // Le début (rang 0), puis les trois positions : seule la deuxième est
        // arrivée en retard.
        expect(suivi.trace.length, 4);
        expect(suivi.indicesEnRetard, {2});
        suivi.dispose();
      },
    );
  });

  group('carte', () {
    final trace = [
      for (var i = 0; i < 4; i++)
        PositionGps(
          latitude: 47.8 + i / 100,
          longitude: -3.9,
          heureAcquisition: DateTime(2026, 11, 26, 8 + i),
        ),
    ];

    Widget app(Widget carte, {Depot? depot}) {
      Widget corps = Scaffold(
        body: SizedBox(height: 320, width: 360, child: carte),
      );
      if (depot != null) corps = DepotScope(depot: depot, child: corps);
      return MaterialApp(
        locale: const Locale('fr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: corps,
      );
    }

    testWidgets('sans retard, sans dépôt : ni bouton ni légende', (
      tester,
    ) async {
      await tester.pumpWidget(app(CarteSuivi(trace: trace, enCours: false)));
      expect(find.byKey(const Key('follow-map')), findsOneWidget);
      expect(find.byKey(const Key('coverage-toggle')), findsNothing);
      expect(find.byKey(const Key('map-legend')), findsNothing);
    });

    testWidgets('petite carte : ni boutons ni légende, plein écran au '
        'toucher avec boutons, légende et « Retour » (D-422)', (tester) async {
      final d = serveur.depot(session, BaseMemoire());
      await tester.pumpWidget(
        app(
          SizedBox(
            height: 260,
            child: CarteSuivi(
              trace: trace,
              enCours: true,
              retards: const {2},
              reduite: true,
            ),
          ),
          depot: d,
        ),
      );
      expect(find.byKey(const Key('coverage-toggle')), findsNothing);
      expect(find.byKey(const Key('my-position')), findsNothing);
      expect(find.byKey(const Key('late-legend')), findsNothing);
      await tester.tap(find.byKey(const Key('follow-map')));
      await tester.pump(const Duration(milliseconds: 500));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('follow-map-full')), findsOneWidget);
      expect(find.byKey(const Key('coverage-toggle')), findsOneWidget);
      expect(find.byKey(const Key('my-position')), findsOneWidget);
      expect(find.byKey(const Key('late-legend')), findsOneWidget);
      await tester.tap(find.byKey(const Key('follow-map-back')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('follow-map-full')), findsNothing);
    });

    testWidgets('positions en retard : légende du pointillé', (tester) async {
      await tester.pumpWidget(
        app(CarteSuivi(trace: trace, enCours: false, retards: const {2})),
      );
      expect(find.byKey(const Key('late-legend')), findsOneWidget);
      expect(
        find.textContaining('Positions arrivées en retard (pas de réseau ?)'),
        findsOneWidget,
      );
    });

    testWidgets(
      '« Couverture » : masquée à l\'ouverture, légende et source au toucher, sans opérateur Orange et un message',
      (tester) async {
        final d = serveur.depot(session, BaseMemoire());
        await tester.pumpWidget(
          app(CarteSuivi(trace: trace, enCours: true), depot: d),
        );
        // RG-NAV-58 : petit bouton vert décoché, sans texte ni choix.
        expect(find.byKey(const Key('coverage-toggle')), findsOneWidget);
        expect(find.text('Couverture'), findsNothing);
        expect(find.byKey(const Key('carte-couverture-voile')), findsNothing);
        expect(find.byKey(const Key('map-legend')), findsNothing);

        await tester.runAsync(() async {
          await tester.tap(find.byKey(const Key('coverage-toggle')));
          await Future<void>.delayed(const Duration(milliseconds: 50));
        });
        await tester.pump();
        expect(find.byKey(const Key('carte-couverture-voile')), findsOneWidget);
        expect(find.byKey(const Key('coverage-no-operator')), findsOneWidget);
        expect(find.byKey(const Key('coverage-hatching')), findsOneWidget);

        await tester.runAsync(
          () => d.choisirReseauTelephone(ReseauTelephone.orange),
        );
        await tester.pump();
        expect(find.byKey(const Key('coverage-no-operator')), findsNothing);
        expect(find.byKey(const Key('coverage-hatching')), findsOneWidget);
        expect(
          find.text('transparent : zone inconnue de l\'Arcep'),
          findsOneWidget,
        );
        expect(
          find.textContaining('Source : Arcep, Mon réseau mobile'),
          findsOneWidget,
        );
        expect(
          find.text('Carte théorique de l\'Arcep, qui ne garantit rien.'),
          findsOneWidget,
        );
        // RG-NAV-60 : cases « Réseau souvent absent » avec la couche.
        expect(find.byKey(const Key('gaps-legend')), findsOneWidget);
        expect(
          find.text('Réseau souvent absent (positions des utilisateurs)'),
          findsOneWidget,
        );

        await tester.tap(find.byKey(const Key('coverage-toggle')));
        await tester.pump();
        expect(find.byKey(const Key('carte-couverture-voile')), findsNothing);
        expect(find.byKey(const Key('map-legend')), findsNothing);
      },
    );
  });
}
