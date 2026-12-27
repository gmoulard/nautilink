import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/filtre_vitesse.dart';
import 'package:nautilink/reel/unite_vitesse.dart';
import 'package:nautilink/screens/vitesse_cap.dart';
import 'package:nautilink/screens/vitesse_cap_dessins.dart';
import 'package:nautilink/theme.dart' show rougeNuit;

import 'faux_serveur.dart';

/// Écran « Vitesse & cap » (RG-NAV-44, D-319) et son filtre (D-320, D-326).
void main() {
  final t0 = DateTime(2026, 12, 13, 10);
  MesureVitesse m(
    int seconde,
    double v,
    double cap, {
    double? precision,
    double? precisionVitesse,
    double? latitude,
    double? longitude,
  }) => MesureVitesse(
    heure: t0.add(Duration(seconds: seconde)),
    metresParSeconde: v,
    degres: cap,
    precisionMetres: precision,
    precisionVitesse: precisionVitesse,
    latitude: latitude,
    longitude: longitude,
  );

  group('filtre de la vitesse et de la route (D-320)', () {
    test('vitesse du GPS convertie en nœuds, route gardée', () {
      final v = FiltreVitesseRoute().ajouter(m(0, 3, 45));
      expect(v.vitesseNoeuds, closeTo(5.83, 0.01));
      expect(v.routeDegres, closeTo(45, 0.001));
    });

    test('route juste en passant par le nord (359° et 1°)', () {
      final f = FiltreVitesseRoute();
      for (var i = 0; i < 20; i++) {
        f.ajouter(m(i, 3, i.isEven ? 359 : 1));
      }
      final r = f.valeur.routeDegres!;
      expect(r < 1.5 || r > 358.5, isTrue, reason: 'route $r');
      expect(f.valeur.vitesseNoeuds, closeTo(5.83, 0.01));
    });

    test('à l\'arrêt, le bruit s\'annule : vitesse vers 0, sans route', () {
      final f = FiltreVitesseRoute();
      for (var i = 0; i < 30; i++) {
        f.ajouter(m(i, 0.4, (i * 97) % 360));
      }
      expect(f.valeur.vitesseNoeuds!, lessThan(0.3));
      expect(f.valeur.routeDegres, isNull);
    });

    test('mesure déjà vue ou imprécise écartée', () {
      final f = FiltreVitesseRoute()..ajouter(m(0, 3, 90));
      f.ajouter(m(0, 8, 90));
      f.ajouter(m(1, 8, 90, precision: 50));
      f.ajouter(m(2, 8, 90, precisionVitesse: 3));
      expect(f.valeur.vitesseNoeuds, closeTo(5.83, 0.01));
      expect(f.heure, t0);
    });

    test('accélération de plus de 1 m/s² écartée, reprise après trois '
        'rejets (D-326)', () {
      final f = FiltreVitesseRoute(tau: 0.001)..ajouter(m(0, 3, 90));
      for (var i = 1; i <= 3; i++) {
        f.ajouter(m(i, 9, 90));
        expect(f.valeur.vitesseNoeuds, closeTo(5.83, 0.01));
      }
      f.ajouter(m(4, 9, 90));
      expect(f.valeur.vitesseNoeuds, closeTo(17.49, 0.01));
    });

    test('pas de vitesse maximale : plus de 25 nœuds affichés (D-340)', () {
      final f = FiltreVitesseRoute(tau: 0.001)..ajouter(m(0, 12, 90));
      for (var i = 1; i <= 8; i++) {
        f.ajouter(m(i, 12.0 + i, 90));
      }
      expect(f.valeur.vitesseNoeuds, closeTo(38.88, 0.01)); // 20 m/s
      expect(f.valeur.routeDegres, closeTo(90, 0.001));
    });

    test('secours sans vitesse du GPS : pas de vitesse maximale (D-340)', () {
      final f = FiltreVitesseRoute();
      f.ajouter(m(0, -1, -1, latitude: 47, longitude: -3));
      // 0,002° de latitude ≈ 222 m en 10 s : environ 43,2 nœuds.
      f.ajouter(m(10, -1, -1, latitude: 47.002, longitude: -3));
      expect(f.valeur.vitesseNoeuds, closeTo(43.2, 0.2));
    });

    test('route qui oscille dans la houle : vitesse pas sous-estimée '
        '(D-326)', () {
      final f = FiltreVitesseRoute();
      for (var i = 0; i < 30; i++) {
        f.ajouter(m(i, 3, i.isEven ? 60 : 120));
      }
      // Le vecteur lissé seul donnerait 3 × cos 30° ≈ 5,05 nœuds.
      expect(f.valeur.vitesseNoeuds, closeTo(5.83, 0.01));
      expect(f.valeur.routeDegres, closeTo(90, 8));
    });

    test('mesure peu précise : elle compte moins (D-326)', () {
      final precis = FiltreVitesseRoute()..ajouter(m(0, 3, 90));
      final flou = FiltreVitesseRoute()..ajouter(m(0, 3, 90));
      precis.ajouter(m(1, 3.8, 90, precisionVitesse: 0.2));
      flou.ajouter(m(1, 3.8, 90, precisionVitesse: 0.45));
      final ecartPrecis = precis.valeur.vitesseNoeuds! - 5.83;
      final ecartFlou = flou.valeur.vitesseNoeuds! - 5.83;
      expect(ecartFlou, greaterThan(0));
      expect(ecartFlou, lessThan(ecartPrecis / 2));
    });

    test('hystérésis : route gardée à 0,4 nœud, masquée sous 0,3', () {
      final f = FiltreVitesseRoute()..ajouter(m(0, 1, 200));
      expect(f.valeur.routeDegres, isNotNull);
      f.ajouter(m(100, 0.4 * 1852 / 3600, 200));
      expect(f.valeur.routeDegres, isNotNull);
      f.ajouter(m(200, 0.2 * 1852 / 3600, 200));
      expect(f.valeur.routeDegres, isNull);
      f.ajouter(m(300, 0.4 * 1852 / 3600, 200));
      expect(f.valeur.routeDegres, isNull);
    });

    test('secours sans vitesse du GPS : deux positions à 10 s d\'écart', () {
      final f = FiltreVitesseRoute();
      f.ajouter(m(0, -1, -1, latitude: 47, longitude: -3));
      f.ajouter(m(5, -1, -1, latitude: 47.0005, longitude: -3));
      expect(f.valeur.vitesseNoeuds, isNull);
      // 0,001° de latitude ≈ 111 m en 10 s, plein nord : environ 21,6 nœuds.
      f.ajouter(m(10, -1, -1, latitude: 47.001, longitude: -3));
      expect(f.valeur.vitesseNoeuds, closeTo(21.6, 0.1));
      final r = f.valeur.routeDegres!;
      expect(r < 0.5 || r > 359.5, isTrue, reason: 'route $r');
    });

    test('sans mesure depuis 15 s, plus rien n\'est affiché', () {
      final f = FiltreVitesseRoute()..ajouter(m(0, 3, 45));
      VitesseRoute a(int s) => f.valeurA(t0.add(Duration(seconds: s)));
      expect(a(10).vitesseNoeuds, isNotNull);
      expect(a(20).vitesseNoeuds, isNull);
    });
  });

  // Positions plein nord à [ms] m/s, une par seconde ; 1° ≈ 111 195 m.
  FiltreVitesseRoute rejouer(
    double ms,
    double vitesseGps, {
    double? precisionVitesse,
    int secondes = 40,
    double precision = 5,
    double Function(int)? bruit,
  }) {
    final f = FiltreVitesseRoute();
    for (var i = 0; i <= secondes; i++) {
      f.ajouter(
        m(
          i,
          vitesseGps,
          90,
          precision: precision,
          precisionVitesse: precisionVitesse,
          latitude: 47 + (ms * i + (bruit?.call(i) ?? 0)) / 111195,
          longitude: -3,
        ),
      );
    }
    return f;
  }

  group('vitesse d\'après les positions (RG-NAV-44)', () {
    test('incertitude de vitesse au-delà du seuil, bonnes positions', () {
      final f = rejouer(2.57, 2.5, precisionVitesse: 0.9);
      expect(f.source, SourceVitesse.positions);
      expect(f.valeur.vitesseNoeuds, closeTo(5, 0.1));
      expect(f.valeur.routeDegres, closeTo(0, 0.5));
    });

    test('vitesse du GPS proche de 0 alors que les positions avancent à '
        '5 nœuds', () {
      final f = rejouer(2.57, 0.15, precisionVitesse: 0.2);
      expect(f.source, SourceVitesse.positions);
      expect(f.valeur.vitesseNoeuds, closeTo(5, 0.1));
      expect(f.valeur.routeDegres, closeTo(0, 0.5));
    });

    test('à l\'arrêt, positions bruitées : pas de fausse vitesse', () {
      for (final pv in [0.2, 0.9]) {
        final f = rejouer(
          0,
          0.1,
          precisionVitesse: pv,
          bruit: (i) => ((i * 37) % 11 - 5).toDouble(),
        );
        expect(f.valeur.vitesseNoeuds!, lessThan(0.3), reason: 'pv $pv');
        expect(f.valeur.routeDegres, isNull);
      }
    });

    test('saut isolé du GPS à l\'arrêt : pas de fausse vitesse', () {
      final f = rejouer(0, 0, bruit: (i) => i >= 20 ? 30 : 0);
      expect(f.source, SourceVitesse.gps);
      expect(f.valeur.vitesseNoeuds, 0);
    });

    test('positions imprécises : on ne dit ni arrêt ni vitesse', () {
      final f = rejouer(0.8, 2, precisionVitesse: 0.9, precision: 20);
      expect(f.valeur.vitesseNoeuds, isNull);
    });

    test('vitesse du GPS fiable et cohérente : gardée', () {
      final f = rejouer(2.57, 2.6, precisionVitesse: 0.2);
      expect(f.source, SourceVitesse.gps);
      expect(f.valeur.vitesseNoeuds, closeTo(5.05, 0.1));
    });
  });

  testWidgets('valeurs en direct, mode nuit et retour aux messages', (
    tester,
  ) async {
    final gps = FauxGps();
    final allume = <bool>[];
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
          builder: (context) => Scaffold(
            body: Center(
              child: TextButton(
                onPressed: () => Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => VitesseCapScreen(
                      positions: gps,
                      ecranAllume: (a) async => allume.add(a),
                    ),
                  ),
                ),
                child: const Text('messages'),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('messages'));
    await tester.pumpAndSettle();

    // Écran gardé allumé à l'ouverture.
    expect(allume, [true]);

    // Sans valeur du GPS : tirets.
    expect(find.text('GPS brut —'), findsNWidgets(2));
    expect(find.text('—'), findsNWidgets(2));
    expect(find.text('Vitesse'), findsOneWidget);
    expect(find.text('Route'), findsOneWidget);
    expect(find.text('nœuds'), findsOneWidget);
    // Graphe derrière la vitesse, boussole autour de la route (D-333).
    expect(find.byType(GrapheVitesse), findsOneWidget);
    expect(find.byType(Boussole), findsOneWidget);

    // 3,21 m/s ≈ 6,24 nœuds.
    gps.vitesses.add(
      MesureVitesse(heure: DateTime.now(), metresParSeconde: 3.21, degres: 7),
    );
    // Une image pour recevoir la mesure du flux, une pour l'afficher.
    await tester.pump();
    await tester.pump();
    expect(find.text('6,2'), findsOneWidget);
    expect(find.text('007'), findsOneWidget);
    final routes = tester.widget<Boussole>(find.byType(Boussole)).routes;
    expect(routes, hasLength(1));
    expect(routes.single.$1, closeTo(7, 0.001));

    // Petites barres du GPS et de la vitesse pondérée, et leur légende
    // (D-368).
    final barres = tester
        .widget<GrapheVitesse>(find.byType(GrapheVitesse))
        .barres;
    expect(barres, hasLength(2));
    final barreGps = barres.singleWhere((b) => b.gps);
    final barreVitesse = barres.singleWhere((b) => !b.gps);
    expect(barreGps.noeuds, closeTo(6.24, 0.01));
    expect(barreVitesse.longueur, barreGps.longueur * 2);
    expect(find.text('GPS brut 6,2'), findsOneWidget);
    expect(find.text('Vitesse 6,2'), findsOneWidget);

    // Courbe de cap derrière la boussole avec les deux moitiés aussi, avec
    // les mêmes barres « GPS » et « Route » et leur légende (D-368).
    expect(find.byType(GrapheRoute), findsOneWidget);
    final barresRoute = tester
        .widget<GrapheRoute>(find.byType(GrapheRoute))
        .barres;
    expect(barresRoute, hasLength(2));
    expect(barresRoute.singleWhere((b) => b.gps).degres, closeTo(7, 0.001));
    expect(
      barresRoute.singleWhere((b) => !b.gps).longueur,
      barresRoute.singleWhere((b) => b.gps).longueur * 2,
    );
    expect(find.text('GPS brut 007'), findsOneWidget);
    expect(find.text('Route 007'), findsOneWidget);
    expect(
      tester.widget<Text>(find.text('6,2')).style?.fontWeight,
      FontWeight.bold,
    );

    // Pleine page au toucher, retour aux deux en touchant de nouveau
    // (D-368).
    await tester.tap(find.byKey(const Key('moitie-vitesse')));
    await tester.pump();
    expect(find.byType(GrapheVitesse), findsOneWidget);
    expect(find.byType(Boussole), findsNothing);
    await tester.tap(find.byKey(const Key('moitie-vitesse')));
    await tester.pump();
    expect(find.byType(GrapheRoute), findsOneWidget);
    await tester.tap(find.byKey(const Key('moitie-route')));
    await tester.pump();
    expect(find.byType(GrapheVitesse), findsNothing);
    expect(find.byType(GrapheRoute), findsOneWidget);
    expect(find.text('Cap des 10 dernières minutes'), findsOneWidget);
    expect(tester.widget<Boussole>(find.byType(Boussole)).transparente, isTrue);
    await tester.tap(find.byKey(const Key('moitie-route')));
    await tester.pump();
    expect(find.byType(GrapheVitesse), findsOneWidget);
    expect(find.byType(Boussole), findsOneWidget);

    // Mode nuit : fond noir, chiffres rouges ; puis retour au mode jour.
    await tester.tap(find.byKey(const Key('mode-nuit')));
    await tester.pump();
    expect(
      tester.widget<Scaffold>(find.byType(Scaffold).last).backgroundColor,
      Colors.black,
    );
    expect(tester.widget<Text>(find.text('6,2')).style?.color, rougeNuit);
    expect(tester.widget<Text>(find.text('007')).style?.color, rougeNuit);
    // Chiffres fins, moins de lumière (D-368).
    for (final t in ['6,2', '007']) {
      expect(
        tester.widget<Text>(find.text(t)).style?.fontWeight,
        FontWeight.w300,
      );
    }
    // Aucun blanc ni fond clair en mode nuit (D-328) : boutons noirs ou
    // rouges.
    for (final cle in ['retour-messages']) {
      final bouton = find.descendant(
        of: find.byKey(Key(cle)),
        matching: find.byType(Material),
      );
      expect(tester.widget<Material>(bouton.first).color, Colors.black);
    }
    await tester.tap(find.byKey(const Key('mode-nuit')));
    await tester.pump();
    expect(
      tester.widget<Scaffold>(find.byType(Scaffold).last).backgroundColor,
      isNot(Colors.black),
    );

    // Un seul lissage, « Réactif » : pas de bouton, une valeur, une courbe.
    expect(find.byKey(const Key('lissage')), findsNothing);
    expect(find.byKey(const Key('vitesse-valeur')), findsOneWidget);
    expect(
      tester.widget<GrapheVitesse>(find.byType(GrapheVitesse)).historiques,
      hasLength(1),
    );

    await tester.tap(find.byKey(const Key('retour-messages')));
    await tester.pumpAndSettle();
    expect(find.text('messages'), findsOneWidget);
    expect(find.byType(VitesseCapScreen), findsNothing);
    // Mise en veille rendue au système en quittant l'écran.
    expect(allume, [true, false]);
  });

  testWidgets('unité choisie : chiffre, légende et graphe (RG-NAV-47)', (
    tester,
  ) async {
    final gps = FauxGps();
    await tester.pumpWidget(
      MaterialApp(
        locale: const Locale('fr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: VitesseCapScreen(
          positions: gps,
          unite: UniteVitesse.kmh,
          ecranAllume: (_) async {},
        ),
      ),
    );
    await tester.pumpAndSettle();
    gps.vitesses.add(
      MesureVitesse(heure: DateTime.now(), metresParSeconde: 3, degres: 90),
    );
    await tester.pump();
    await tester.pump();
    // 3 m/s = 10,8 km/h.
    expect(find.text('10,8'), findsOneWidget);
    expect(find.text('GPS brut 10,8'), findsOneWidget);
    expect(find.text('km/h'), findsOneWidget);
    expect(find.text('nœuds'), findsNothing);
    await tester.pumpWidget(const SizedBox());
  });

  testWidgets(
    'vent prévu : flèche sur la boussole, « Vent prévu » dans la légende, plus de bande du vent réel (D-420)',
    (tester) async {
      final gps = FauxGps();
      Map<String, Object?>? vent = {
        'vitesseNoeuds': 12,
        'rafalesNoeuds': 18,
        'directionDegres': 206,
        'heurePrevision': '2026-12-17T10:25:00',
        'source': 'Météo-France',
      };
      await tester.pumpWidget(
        MaterialApp(
          locale: const Locale('fr'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: VitesseCapScreen(
            positions: gps,
            ecranAllume: (_) async {},
            ventRecu: () => vent,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.widget<Boussole>(find.byType(Boussole)).ventDegres, 206);
      expect(find.byKey(const Key('legende-route-vent')), findsOneWidget);
      expect(find.text('Vent prévu'), findsOneWidget);
      expect(find.byType(FlecheVentLegende), findsOneWidget);
      // Plus d'angle du vent réel ni de vent détaillé sous les deux moitiés.
      expect(find.textContaining('Vent réel'), findsNothing);
      expect(find.textContaining('Météo-France'), findsNothing);
      gps.vitesses.add(
        MesureVitesse(
          heure: DateTime.now(),
          metresParSeconde: 3.21,
          degres: 200,
        ),
      );
      await tester.pump();
      await tester.pump(const Duration(seconds: 1));
      expect(find.textContaining('bâbord'), findsNothing);
      expect(find.textContaining('tribord'), findsNothing);
      // Sans vent reçu : ni flèche, ni légende.
      vent = null;
      await tester.pump(const Duration(seconds: 1));
      expect(tester.widget<Boussole>(find.byType(Boussole)).ventDegres, isNull);
      expect(find.text('Vent prévu'), findsNothing);
      expect(find.byType(FlecheVentLegende), findsNothing);
      await tester.pumpWidget(const SizedBox());
    },
  );

  testWidgets(
    '« Retour » : texte sur une ligne, même en grands caractères (D-420)',
    (tester) async {
      // Téléphone de 411 points de large, caractères agrandis par le
      // système : « Retour » s'écrivait une lettre par ligne.
      tester.view.physicalSize = const Size(1080, 2340);
      tester.view.devicePixelRatio = 2.625;
      tester.platformDispatcher.textScaleFactorTestValue = 1.6;
      addTearDown(tester.view.reset);
      addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
      await tester.pumpWidget(
        MaterialApp(
          locale: const Locale('fr'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: VitesseCapScreen(
            positions: FauxGps(),
            ecranAllume: (_) async {},
          ),
        ),
      );
      await tester.pumpAndSettle();
      // Une seule ligne : chaque mot plus large que haut.
      for (final t in ['Retour']) {
        final texte = tester.widget<Text>(find.text(t));
        expect(texte.maxLines, 1);
        expect(texte.softWrap, isFalse);
        final taille = tester.getSize(find.text(t));
        expect(taille.width, greaterThan(taille.height * 2), reason: t);
      }
      expect(tester.takeException(), isNull);
      await tester.pumpWidget(const SizedBox());
    },
  );

  testWidgets('« GPS brut » : dernière mesure telle quelle, sans lissage ni '
      'rejet (RG-NAV-44)', (tester) async {
    final gps = FauxGps();
    await tester.pumpWidget(
      MaterialApp(
        locale: const Locale('fr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: VitesseCapScreen(positions: gps, ecranAllume: (_) async {}),
      ),
    );
    await tester.pumpAndSettle();
    final debut = DateTime.now();
    Future<void> mesure(
      int ms,
      double v,
      double cap, {
      double? precision,
    }) async {
      gps.vitesses.add(
        MesureVitesse(
          heure: debut.add(Duration(milliseconds: ms)),
          metresParSeconde: v,
          degres: cap,
          precisionMetres: precision,
        ),
      );
      await tester.pump();
      await tester.pump();
    }

    await mesure(0, 3, 90);
    // Position imprécise, accélération brusque : écartée par le filtre,
    // montrée telle quelle.
    await mesure(1, 9, 200, precision: 80);
    expect(find.text('GPS brut 17,5'), findsOneWidget);
    expect(find.text('GPS brut 200'), findsOneWidget);
    expect(find.text('5,8'), findsOneWidget);
    // À l'arrêt, le cap du GPS reste montré (pas d'hystérésis).
    await mesure(2, 0.05, 123);
    expect(find.text('GPS brut 0,1'), findsOneWidget);
    expect(find.text('GPS brut 123'), findsOneWidget);
    // Cap absent (0 à vitesse nulle sur Android), puis vitesse inconnue.
    await mesure(3, 0, 0);
    expect(find.text('GPS brut —'), findsOneWidget);
    await mesure(4, -1, -1);
    expect(find.text('GPS brut —'), findsNWidgets(2));
    // Mesure de plus de 15 s : « — ».
    await mesure(-60000, 5, 45);
    expect(find.text('GPS brut —'), findsNWidgets(2));
    await tester.pumpWidget(const SizedBox());
  });

  testWidgets('« GPS brut » périmé après 15 s', (tester) async {
    final gps = FauxGps();
    await tester.pumpWidget(
      MaterialApp(
        locale: const Locale('fr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: VitesseCapScreen(positions: gps, ecranAllume: (_) async {}),
      ),
    );
    await tester.pumpAndSettle();
    gps.vitesses.add(
      MesureVitesse(
        heure: DateTime.now().subtract(const Duration(seconds: 16)),
        metresParSeconde: 3,
        degres: 90,
      ),
    );
    await tester.pump();
    await tester.pump();
    expect(find.text('GPS brut —'), findsNWidgets(2));
    await tester.pumpWidget(const SizedBox());
  });

  testWidgets(
    'petit téléphone : portrait, paysage, mode nuit sans débordement',
    (tester) async {
      tester.view.devicePixelRatio = 2;
      addTearDown(tester.view.reset);
      for (final taille in const [Size(640, 1136), Size(1136, 640)]) {
        tester.view.physicalSize = taille;
        final gps = FauxGps();
        await tester.pumpWidget(
          MaterialApp(
            key: ValueKey(taille),
            locale: const Locale('es'),
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: VitesseCapScreen(positions: gps, ecranAllume: (_) async {}),
          ),
        );
        await tester.pumpAndSettle();
        gps.vitesses.add(
          MesureVitesse(
            heure: DateTime.now(),
            metresParSeconde: 6,
            degres: 248,
          ),
        );
        await tester.pump();
        await tester.pump();
        expect(tester.takeException(), isNull, reason: '$taille');
        expect(find.byKey(const Key('vitesse-brute')), findsOneWidget);
      }
      await tester.pumpWidget(const SizedBox());
    },
  );

  test('unités de vitesse : conversions et valeur gardée (RG-NAV-47)', () {
    expect(UniteVitesse.kmh.depuisNoeuds(10), closeTo(18.52, 0.001));
    expect(UniteVitesse.ms.depuisNoeuds(10), closeTo(5.144, 0.001));
    expect(UniteVitesse.mph.depuisNoeuds(10), closeTo(11.508, 0.001));
    for (final u in UniteVitesse.values) {
      expect(UniteVitesse.depuisCode(u.code), u);
    }
    expect(UniteVitesse.depuisCode(null), UniteVitesse.noeuds);
    expect(UniteVitesse.depuisCode('inconnu'), UniteVitesse.noeuds);
  });
}
