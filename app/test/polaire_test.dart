import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/modeles.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/conduite.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/gps.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/zoom_polaire.dart';
import 'package:nautilink/screens/bord.dart';
import 'package:nautilink/screens/polaire.dart';
import 'package:nautilink/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';

/// Polaire des vitesses, « Moteur », « Voilure », « Vent » et fréquence des
/// positions dans l'application (RG-NAV-42, RG-NAV-52 à 54, D-372).
void main() {
  group('calculs', () {
    test('vitesse et route du GPS : nœuds au centième, cap entier', () {
      expect(vitesseEtRoute(5.144, 359.6), (10.0, 0));
      expect(vitesseEtRoute(2.5, 92.3), (4.86, 92));
      expect(vitesseEtRoute(-1, 90), isNull);
      expect(vitesseEtRoute(3, -1), isNull);
      expect(vitesseEtRoute(double.nan, 90), isNull);
      expect(vitesseEtRoute(60, 90), isNull); // plus de 100 nœuds
    });

    test('fréquence des positions lue des paramètres, 5 min par défaut', () {
      expect(
        ParametresGeneraux.depuisJson({'frequenceSecondes': 120})!
            .frequenceSecondes,
        120,
      );
      for (final (recu, lu) in [(1, 1), (3600, 3600), (0, 300), (3601, 300)]) {
        expect(
          ParametresGeneraux.depuisJson({'frequenceSecondes': recu})!
              .frequenceSecondes,
          lu,
        );
      }
    });

    test('position : vitesse et route envoyées seulement si connues', () {
      final p = PositionGps(
        latitude: 47,
        longitude: -3,
        precisionMetres: 5,
        heureAcquisition: DateTime.utc(2026, 12, 1),
        vitesseNoeuds: 6.2,
        routeDegres: 250,
      );
      final j = p.versJson();
      expect(j['vitesseNoeuds'], 6.2);
      expect(j['routeDegres'], 250);
      expect(PositionGps.depuisJson(j)!.routeDegres, 250);
      final sans = PositionGps(
        latitude: 47,
        longitude: -3,
        precisionMetres: 5,
        heureAcquisition: DateTime.utc(2026, 12, 1),
      ).versJson();
      expect(sans.containsKey('vitesseNoeuds'), isFalse);
    });

    test('voiles de la fiche du bateau', () {
      final b = BateauNl.depuisJson({
        'id': 'b1',
        'nom': 'Alizé',
        'type': 'voilier',
        'voiles': ['GV', 'Génois', 3],
      })!;
      expect(b.voiles, ['GV', 'Génois']);
      expect(b.versJson()['voiles'], ['GV', 'Génois']);
    });

    test('vent saisi : lecture, durée d\'une heure, texte', () async {
      expect(lireVent('14,5', '250'), (14.5, 250.0));
      expect(lireVent('14', '360'), isNull);
      expect(lireVent('120', '10'), isNull);
      expect(lireVent('', '10'), isNull);
      final v = VentSaisi(
        vitesseNoeuds: 14.5,
        directionDegres: 5,
        heure: DateTime(2026, 12, 1, 10),
      );
      expect(v.valableA(DateTime(2026, 12, 1, 10, 59)), isTrue);
      expect(v.valableA(DateTime(2026, 12, 1, 11, 1)), isFalse);
      expect(VentSaisi.depuisJson(v.versJson())?.vitesseNoeuds, 14.5);
      final fr = await AppLocalizations.delegate.load(const Locale('fr'));
      final en = await AppLocalizations.delegate.load(const Locale('en'));
      expect(texteVent(fr, v), contains('14,5'));
      expect(texteVent(fr, v), contains('005'));
      expect(texteVent(en, v), contains('14.5'));
    });

    test('polaire : lecture, maximum, graduations, morceaux', () {
      final p = DonneesPolaire.depuisJson({
        'unite': 'noeuds',
        'points': 12,
        'voilures': ['GV'],
        'courbes': [
          {
            'forceNoeuds': 8,
            'tribord': [null, null, null, 4.2, 5, null, 6.1],
            'babord': [for (var i = 0; i < 18; i++) null],
          },
        ],
      });
      expect(p.pourcentage, isFalse);
      expect(p.maximum, 6.1);
      expect(p.courbes.single.tribord, hasLength(18));
      expect(morceaux(p.courbes.single.tribord), [
        [3, 4],
        [6],
      ]);
      expect(pasGraduation(6.1, false), 2);
      expect(pasGraduation(80, true), 20);
      expect(couleurForce(8, 5, false), couleursPolaire[1]);
      expect(couleurForce(9, 5, true), couleursPolaire[5]);
    });
  });

  group('écran', () {
    late FauxServeurNautiLink serveur;
    late DepotReel depot;

    setUp(() async {
      SharedPreferences.setMockInitialValues({});
      FlutterSecureStorage.setMockInitialValues({});
      final session = await StockageSession.ouvrir();
      serveur = FauxServeurNautiLink()..navigationEnCours = false;
      depot = serveur.depot(
        session,
        BaseMemoire(),
        positions: FauxGps(positionEssai()),
      );
      await depot.ouvrir();
      await depot.connexion('marin@example.org', 'secret123');
    });

    Future<void> afficher(WidgetTester tester, Widget w, {bool nuit = false}) =>
        tester.pumpWidget(
          MaterialApp(
            theme: nuit ? themeNuit : null,
            locale: const Locale('fr'),
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(body: SingleChildScrollView(child: w)),
          ),
        );

    testWidgets('polaire du bateau : dessin, unité, forces, voilure', (
      tester,
    ) async {
      await afficher(
        tester,
        PolaireVitesses(
          depot: depot,
          chemin: '/v1/bateaux/b1/polaire',
          titre: 'Polaire du bateau',
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('polaire-dessin')), findsOneWidget);
      expect(find.text('8 nds'), findsOneWidget);
      expect(serveur.polairesDemandees.single, isEmpty);

      await tester.tap(find.text('% du vent'));
      await tester.pumpAndSettle();
      expect(serveur.polairesDemandees.last, {'unite': 'pourcentage'});

      await tester.tap(find.text('Forces de la navigation'));
      await tester.pumpAndSettle();
      expect(serveur.polairesDemandees.last, {
        'unite': 'pourcentage',
        'forces': 'navigation',
      });

      await tester.tap(find.byKey(const Key('polaire-voilure')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Génois').last);
      await tester.pumpAndSettle();
      expect(serveur.polairesDemandees.last['voilure'], 'Génois');
      expect(tester.takeException(), isNull);
    });

    testWidgets('zoom : double toucher, déplacement sans défiler, retour '
        '(RG-NAV-88)', (tester) async {
      await afficher(
        tester,
        const Column(
          children: [
            ZoomPolaire(
              child: AspectRatio(
                aspectRatio: 1,
                child: ColoredBox(color: Color(0xFF000000)),
              ),
            ),
            SizedBox(height: 2000),
          ],
        ),
      );
      await tester.pumpAndSettle();
      final zoom = find.byKey(const Key('polaire-zoom'));
      final vue = tester
          .widget<InteractiveViewer>(zoom)
          .transformationController!;
      double echelle() => vue.value.getMaxScaleOnAxis();
      Future<void> doubleToucher() async {
        await tester.tap(zoom);
        await tester.pump(const Duration(milliseconds: 80));
        await tester.tap(zoom);
        await tester.pumpAndSettle();
      }

      await doubleToucher();
      expect(echelle(), 2);
      final avant = vue.value.getTranslation().y;
      final haut = tester.getTopLeft(zoom).dy;
      await tester.drag(zoom, const Offset(0, -60));
      await tester.pumpAndSettle();
      expect(vue.value.getTranslation().y, lessThan(avant));
      expect(tester.getTopLeft(zoom).dy, haut, reason: 'la page ne défile pas');
      await doubleToucher();
      expect(echelle(), 1);
    });

    testWidgets('polaire vide : un texte, pas de dessin ; mode nuit', (
      tester,
    ) async {
      serveur.polaireVide = true;
      await afficher(
        tester,
        PolaireVitesses(
          depot: depot,
          chemin: '/v1/navigations/n0/polaire',
          titre: 'Polaire de la navigation',
        ),
        nuit: true,
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('polaire-vide')), findsOneWidget);
      expect(find.byKey(const Key('polaire-dessin')), findsNothing);
    });

    testWidgets('« Moteur », « Voilure », « Vent » envoyés au serveur', (
      tester,
    ) async {
      final n = (await tester.runAsync(
        () async => depot.demarrer(
          bateau: depot.bateaux.first,
          personnesABord: 2,
          personnesAlertees: const [],
          parametres: depot.parametres,
        ),
      ))!;
      await afficher(tester, BoutonsBord(depot: depot, n: n));
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('bord-moteur')));
      await tester.pumpAndSettle();
      expect(serveur.parametresRecus.last['moteur'], isTrue);
      expect(n.moteur, isTrue);

      await tester.tap(find.byKey(const Key('bord-voilure')));
      await tester.pumpAndSettle();
      await tester.enterText(find.byKey(const Key('voile-autre')), 'Spi');
      await tester.tap(find.byKey(const Key('voilure-enregistrer')));
      await tester.pumpAndSettle();
      expect(serveur.parametresRecus.last['voilure'], ['Spi']);

      await tester.tap(find.byKey(const Key('bord-vent')));
      await tester.pumpAndSettle();
      await tester.enterText(find.byKey(const Key('vent-vitesse')), '14,5');
      await tester.enterText(find.byKey(const Key('vent-direction')), '250');
      await tester.pump();
      await tester.tap(find.byKey(const Key('vent-enregistrer')));
      await tester.pumpAndSettle();
      expect(serveur.parametresRecus.last['vent'], {
        'vitesseNoeuds': 14.5,
        'directionDegres': 250.0,
      });
      expect(n.ventSaisi?.vitesseNoeuds, 14.5);
      // Fin du suivi des positions, hors du temps simulé de l'essai.
      await tester.runAsync(() => depot.conduite.terminer());
    });
  });
}
