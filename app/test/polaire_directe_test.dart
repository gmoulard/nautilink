import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/conduite.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/polaire_calcul.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/polaire.dart';
import 'package:nautilink/screens/mode_nuit.dart';
import 'package:nautilink/screens/polaire_directe.dart';
import 'package:nautilink/screens/vitesse_cap.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';

/// « Polaire en direct » (RG-NAV-63, D-384) : calcul fait sur le
/// téléphone, comme celui du serveur ; points du GPS sans réseau ; traînée ;
/// « Rejouer » ; lissage commun avec « Vitesse & cap ».
PointPolaire point(
  DateTime h,
  double angle,
  double vitesse, {
  bool tri = true,
  double vent = 12,
}) => PointPolaire(
  heure: h,
  angle: angle,
  tribord: tri,
  vent: vent,
  direction: 0,
  vitesse: vitesse,
);

void main() {
  final t0 = DateTime.utc(2026, 12, 17, 9);

  group('calcul', () {
    test('centile, case dessinée dès 1 point, comme le serveur (D-393)', () {
      expect(centile([1, 2, 3, 4, 5], 0.9), closeTo(4.6, 1e-9));
      expect(centile([7], 0.9), 7);
      expect(centile([], 0.9), isNaN);
      final p = calculerPolaire([
        point(t0, 92, 5),
        point(t0, 95, 6),
        point(t0, 99, 7),
        point(t0, 45, 4), // seul dans sa case : dessiné (D-393)
      ]);
      expect(p.points, 4);
      expect(p.courbes.single.force, 12);
      expect(p.courbes.single.tribord[9], closeTo(6.8, 1e-9));
      expect(p.courbes.single.tribord[4], 4);
    });

    test('% du vent, forces classiques et de la navigation', () {
      final pts = [for (var i = 0; i < 3; i++) point(t0, 90, 6, vent: 11)];
      expect(
        calculerPolaire(pts, pourcentage: true).courbes.single.tribord[9],
        closeTo(100 * 6 / 11, 1e-9),
      );
      expect(forcePolaire(11, false), 10); // 10 et 12 à égalité : la première
      expect(forcePolaire(13.9, false), 12);
      expect(forcePolaire(13, true), 14);
      expect(forcePolaire(0.5, true), 2);
    });

    test('angle du vent réel et son côté', () {
      expect(angleVentReel(250, 90), (160.0, true));
      expect(angleVentReel(0, 90), (90.0, false));
      expect(angleVentReel(10, 350), (20.0, true));
    });

    test('échelle de toute la navigation', () {
      final pts = [
        for (var i = 0; i < 30; i++)
          point(t0.add(Duration(minutes: i)), 40.0 + i * 4, 3 + i / 10),
      ];
      expect(echellePolaireDirecte(pts, false), 6);
      expect(echellePolaireDirecte(const [], false), 0);
    });
  });

  group('écran', () {
    late FauxServeurNautiLink serveur;
    late DepotReel depot;
    late FauxGps gps;

    setUp(() async {
      SharedPreferences.setMockInitialValues({});
      FlutterSecureStorage.setMockInitialValues({});
      final session = await StockageSession.ouvrir();
      serveur = FauxServeurNautiLink()..navigationEnCours = false;
      gps = FauxGps(positionEssai());
      depot = serveur.depot(session, BaseMemoire(), positions: gps);
      await depot.ouvrir();
      await depot.connexion('marin@example.org', 'secret123');
    });

    Future<void> afficher(WidgetTester tester, Widget w) => tester.pumpWidget(
      DepotScope(
        depot: depot,
        child: MaterialApp(
          locale: const Locale('fr'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: w,
        ),
      ),
    );

    DessinPolaire dessin(WidgetTester tester) =>
        tester.widget<DessinPolaire>(find.byKey(const Key('polaire-direct')));

    testWidgets('sans point : allures du bateau et « Info » (RG-NAV-71)', (
      tester,
    ) async {
      serveur.pointsPolaire = [];
      serveur.finPointsPolaire = t0.add(const Duration(hours: 2));
      serveur.alluresPolaire = {
        'forceNoeuds': 12,
        'vitessesNoeuds': [
          null,
          null,
          null,
          4,
          5,
          6,
          6,
          6,
          6,
          6,
          6,
          6,
          5,
          5,
          4,
          4,
          3,
          null,
        ],
        'remonteeDegres': 45,
        'descenteDegres': 145,
      };
      await afficher(
        tester,
        PolaireDirecteScreen(
          depot: depot,
          navigationId: 'n0',
          enCours: false,
          ecranAllume: (_) async {},
        ),
      );
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));
      expect(find.byKey(const Key('polaire-allures')), findsOneWidget);
      expect(find.byKey(const Key('polaire-direct-vide')), findsNothing);
      expect(dessin(tester).echelleFixe, greaterThan(0));
      expect(find.byKey(const Key('polaire-explication')), findsNothing);
      await tester.scrollUntilVisible(
        find.byKey(const Key('polaire-info')),
        300,
      );
      await tester.tap(find.byKey(const Key('polaire-info')));
      await tester.pump();
      expect(find.textContaining('Velocity Made Good'), findsOneWidget);
      await tester.scrollUntilVisible(
        find.byKey(const Key('polaire-tableau-allures')),
        300,
      );
      expect(find.text('Grand largue'), findsOneWidget);
      expect(find.text('140° – 160°'), findsOneWidget);
      serveur.alluresPolaire = null;
      await tester.pumpWidget(const SizedBox());
    });

    testWidgets(
      'navigation terminée : « Rejouer la polaire » montre sa construction',
      (tester) async {
        serveur.pointsPolaire = [
          for (var i = 0; i < 120; i++)
            {
              'heure': t0.add(Duration(minutes: i)).toIso8601String(),
              'angleDegres': 40 + (i * 7) % 130,
              'tribord': i.isEven,
              'ventNoeuds': 12,
              'directionVentDegres': 0,
              'vitesseNoeuds': 3 + ((i * 7) % 130) / 40,
              'voilure': 'GV',
            },
        ];
        serveur.finPointsPolaire = t0.add(const Duration(hours: 2));
        final allume = <bool>[];
        await afficher(
          tester,
          PolaireDirecteScreen(
            depot: depot,
            navigationId: 'n0',
            enCours: false,
            rejouer: true,
            ecranAllume: (a) async => allume.add(a),
          ),
        );
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 100));
        // Le rejeu est parti : peu de points au début.
        await tester.pump(const Duration(seconds: 1));
        final tot = dessin(tester);
        expect(tot.polaire.points, lessThan(30));
        final echelle = tot.echelleFixe;
        await tester.pump(const Duration(seconds: 5));
        final milieu = dessin(tester);
        expect(milieu.polaire.points, greaterThan(tot.polaire.points));
        expect(
          milieu.echelleFixe,
          echelle,
          reason: 'échelle fixe pendant le rejeu',
        );
        expect(milieu.trainee, isNotEmpty);
        expect(milieu.moment, isNotNull);
        await tester.pumpAndSettle();
        final fin = dessin(tester);
        expect(fin.polaire.points, 120);
        await tester.scrollUntilVisible(
          find.byKey(const Key('polaire-rejouer')),
          300,
        );
        expect(
          tester
              .widget<FilledButton>(find.byKey(const Key('polaire-rejouer')))
              .onPressed,
          isNotNull,
        );
        expect(find.byKey(const Key('polaire-direct-lissage')), findsNothing);
        // D-387 : pas de « Moteur » sur une navigation terminée.
        expect(find.byKey(const Key('bord-moteur')), findsNothing);
        expect(allume, [true]);
        await tester.pumpWidget(const SizedBox());
        expect(allume, [true, false]);
      },
    );

    testWidgets(
      'en navigation, sans réseau : points du GPS toutes les 5 s, vent saisi, moteur écarté ; lissage commun',
      (tester) async {
        final n = (await tester.runAsync(() async {
          final n = await depot.demarrer(
            bateau: (await depot.bateauxDuTelephone()).first,
            personnesABord: 2,
            personnesAlertees: const [],
            parametres: depot.parametres,
          );
          await depot.changerParametres(
            vent: VentSaisi(
              vitesseNoeuds: 12,
              directionDegres: 250,
              heure: DateTime.now(),
            ),
          );
          return n;
        }))!;
        serveur.coupe = true;
        await afficher(
          tester,
          PolaireDirecteScreen(
            depot: depot,
            navigationId: n.id,
            ecranAllume: (_) async {},
          ),
        );
        await tester.pump();
        expect(find.byKey(const Key('polaire-direct-vide')), findsOneWidget);
        // D-407 : le cercle de la polaire est dessiné même sans point.
        expect(find.byKey(const Key('polaire-direct')), findsOneWidget);
        // D-387 : « Moteur », « Voilure », « Vent » dans cet écran, sous le
        // cercle : la liste défile jusqu'à eux, puis revient en haut.
        await tester.scrollUntilVisible(
          find.byKey(const Key('bord-vent')),
          200,
          scrollable: find.byType(Scrollable).first,
        );
        for (final k in ['bord-moteur', 'bord-voilure', 'bord-vent']) {
          expect(find.byKey(Key(k)), findsOneWidget);
        }
        await tester.drag(find.byType(ListView), const Offset(0, 2000));
        await tester.pump();

        // 6 nœuds au 090 : vent du 250 reçu à tribord, à 160°.
        for (var s = 0; s < 6; s++) {
          gps.vitesses.add(
            MesureVitesse(
              heure: DateTime.now(),
              metresParSeconde: 6 * 1852 / 3600,
              degres: 90,
              precisionMetres: 5,
            ),
          );
          await tester.pump(const Duration(seconds: 1));
        }
        final pts = depot.pointsPolaireTelephone[n.id]!;
        expect(pts, hasLength(1));
        expect(pts.single.angle, closeTo(160, 0.5));
        expect(pts.single.tribord, isTrue);
        expect(pts.single.vent, 12);
        expect(pts.single.vitesse, closeTo(6, 0.2));
        expect(dessin(tester).moment, isNotNull);

        // Moteur en marche : plus de point.
        await tester.runAsync(() => depot.changerParametres(moteur: true));
        gps.vitesses.add(
          MesureVitesse(
            heure: DateTime.now(),
            metresParSeconde: 3,
            degres: 90,
            precisionMetres: 5,
          ),
        );
        await tester.pump(const Duration(seconds: 6));
        expect(depot.pointsPolaireTelephone[n.id], hasLength(1));

        // Lissage : le même choix que « Vitesse & cap », gardé.
        expect(depot.lissage, 'reactif');
        await tester.tap(find.byKey(const Key('polaire-direct-lissage')));
        await tester.pump();
        expect(depot.lissage, 'stable');
        expect(Lissage.depuisCode(depot.lissage), Lissage.stable);
        expect(find.text('Stable'), findsOneWidget);

        // Mode nuit : le choix « Nœuds » / « % du vent » sans rien de clair
        // (RG-NAV-46).
        modeNuit.value = true;
        await tester.pump();
        final choix = tester.widget<SegmentedButton<bool>>(
          find.byKey(const Key('polaire-direct-unite')),
        );
        expect(
          choix.style?.backgroundColor?.resolve(<WidgetState>{}),
          Colors.black,
        );
        modeNuit.value = false;

        await tester.pumpWidget(const SizedBox());
        serveur.coupe = false;
        await tester.runAsync(() => depot.conduite.terminer());
      },
    );
  });

  test('descente vers la destination, sinon au vent arrière (D-453)', () {
    final sans = Allures.depuisJson({
      'forceNoeuds': 12,
      'vitessesNoeuds': [],
      'remonteeDegres': 45,
      'descenteDegres': 135,
    })!;
    expect(sans.descenteDe(true), 135);
    expect(sans.descenteDe(false), 135);
    final avec = Allures.depuisJson({
      'forceNoeuds': 12,
      'vitessesNoeuds': [],
      'remonteeDegres': 45,
      'descenteDegres': 135,
      'descenteBabordDegres': 85,
    })!;
    expect(avec.descenteDe(true), 0);
    expect(avec.descenteDe(false), 85);
  });
}
