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

  group('vitesse et route telles que le GPS les donne (RG-NAV-44)', () {
    test('dernière mesure, sans lissage ni tri', () {
      final f = FiltreVitesseRoute()..ajouter(m(0, 3, 90));
      // Saut brutal, position imprécise, incertitude élevée : repris.
      f.ajouter(m(1, 9, 200, precision: 80, precisionVitesse: 3));
      expect(f.valeur.vitesseNoeuds, closeTo(9 * 3600 / 1852, 0.001));
      expect(f.valeur.routeDegres, 200);
    });

    test('jamais de vitesse tirée des positions', () {
      final f = FiltreVitesseRoute();
      f.ajouter(m(0, 0.1, 90, latitude: 47, longitude: -3));
      f.ajouter(m(10, 0.1, 90, latitude: 47.001, longitude: -3));
      expect(f.valeur.vitesseNoeuds, closeTo(0.194, 0.001));
      expect(f.source, SourceVitesse.gps);
    });

    test('mesure sans vitesse ou plus ancienne ignorée ; cap inconnu', () {
      final f = FiltreVitesseRoute()..ajouter(m(5, 3, 45));
      f.ajouter(m(6, -1, -1));
      f.ajouter(m(4, 8, 10));
      expect(f.valeur.routeDegres, 45);
      f.ajouter(m(7, 0, 0));
      expect(f.valeur.vitesseNoeuds, 0);
      expect(f.valeur.routeDegres, isNull);
    });

    test('sans mesure depuis 15 s, plus rien n\'est affiché', () {
      final f = FiltreVitesseRoute()..ajouter(m(0, 3, 45));
      VitesseRoute a(int s) => f.valeurA(t0.add(Duration(seconds: s)));
      expect(a(10).vitesseNoeuds, isNotNull);
      expect(a(20).vitesseNoeuds, isNull);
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
    // Position imprécise, accélération brusque : montrée telle quelle.
    await mesure(1, 9, 200, precision: 80);
    expect(find.text('GPS brut 17,5'), findsOneWidget);
    expect(find.text('GPS brut 200'), findsOneWidget);
    expect(find.text('17,5'), findsOneWidget);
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
