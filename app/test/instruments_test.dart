import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/cap_boussole.dart';
import 'package:nautilink/screens/instrument_courbes.dart';
import 'package:nautilink/screens/instrument_rose.dart';
import 'package:nautilink/screens/instrument_rose_courbes.dart';
import 'package:nautilink/screens/instruments.dart';

import 'faux_serveur.dart';

Widget appliBoussole(Widget corps) => MaterialApp(
  locale: const Locale('fr'),
  localizationsDelegates: AppLocalizations.localizationsDelegates,
  supportedLocales: AppLocalizations.supportedLocales,
  home: Scaffold(body: corps),
);

/// « Instruments » (RG-NAV-73), rose (RG-NAV-74) et courbes (RG-NAV-75) de
/// « Rose & courbes », D-20dec26-17:58-54, D-20dec26-20:07-940.
void main() {
  testWidgets('« Cap à la boussole » : cap « Compas non recalé » en attendant '
      'le GPS, puis la route (RG-NAV-90, TS-NAV-101)', (tester) async {
    final gps = FauxGps();
    final compas = StreamController<MesureBoussole>.broadcast();
    final boussole = CapBoussole(gps, boussole: compas.stream);
    addTearDown(boussole.dispose);
    await tester.pumpWidget(
      appliBoussole(InstrumentRose(positions: gps, boussole: boussole)),
    );
    PeintreRose peintre() =>
        tester.widget<CustomPaint>(find.byKey(const Key('rose'))).painter!
            as PeintreRose;
    compas.add(MesureBoussole(DateTime.now(), 52, (0, 0, 9.81)));
    await tester.pump();
    await tester.pump();
    expect(peintre().cap, '052');
    expect(peintre().orientation, 52);
    expect(peintre().mention, 'Compas non recalé');
    gps.vitesses.add(
      MesureVitesse(heure: DateTime.now(), metresParSeconde: 3, degres: 200),
    );
    await tester.pump();
    await tester.pump();
    expect(peintre().cap, '200');
    expect(peintre().mention, isNull);
    await tester.pumpWidget(const SizedBox());
  });

  Widget appli(Widget accueil) => MaterialApp(
    locale: const Locale('fr'),
    localizationsDelegates: const [
      AppLocalizations.delegate,
      GlobalMaterialLocalizations.delegate,
      GlobalWidgetsLocalizations.delegate,
      GlobalCupertinoLocalizations.delegate,
    ],
    supportedLocales: AppLocalizations.supportedLocales,
    home: accueil,
  );

  testWidgets('« Instruments » : flèches, boucle, toucher, glissement et '
      'dernier instrument regardé (RG-NAV-73)', (tester) async {
    dernierInstrument = 0;
    final allume = <bool>[];
    Instrument faux(String cle, {bool bord = false}) => Instrument(
      cle: cle,
      nom: (_) => cle,
      bordSeulement: bord,
      construire: (_, _) => Center(child: Text('contenu $cle')),
    );
    final liste = [faux('a'), faux('b', bord: true), faux('c')];
    await tester.pumpWidget(
      appli(
        Builder(
          builder: (context) => Scaffold(
            body: Center(
              child: TextButton(
                onPressed: () => Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => InstrumentsScreen(
                      instruments: liste,
                      ecranAllume: (a) async => allume.add(a),
                    ),
                  ),
                ),
                child: const Text('ouvrir'),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('ouvrir'));
    await tester.pumpAndSettle();
    expect(allume, [true]);
    String nom() =>
        tester.widget<Text>(find.byKey(const Key('instrument-nom'))).data!;
    expect(nom(), 'a');

    await tester.tap(find.byKey(const Key('instrument-suivant')));
    await tester.pump();
    expect(nom(), 'b');
    await tester.tap(find.byKey(const Key('instrument-precedent')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('instrument-precedent')));
    await tester.pump();
    expect(nom(), 'c', reason: 'en boucle');

    // Toucher l'instrument : le suivant, comme un carrousel.
    await tester.tap(find.text('contenu c'));
    await tester.pump();
    expect(nom(), 'a');

    // Glisser vers la gauche : le suivant.
    await tester.fling(find.text('contenu a'), const Offset(-300, 0), 1500);
    await tester.pumpAndSettle();
    expect(nom(), 'b');

    // Le doigt sert à l'instrument : seul un glissement parti du bord.
    await tester.fling(find.text('contenu b'), const Offset(-300, 0), 1500);
    await tester.pumpAndSettle();
    expect(nom(), 'b');
    final zone = tester.getRect(find.byKey(const Key('instrument-b')));
    await tester.flingFrom(
      Offset(zone.right - 10, zone.center.dy),
      const Offset(-300, 0),
      1500,
    );
    await tester.pumpAndSettle();
    expect(nom(), 'c');

    // Retour, puis réouverture sur le dernier instrument regardé.
    await tester.tap(find.byKey(const Key('instruments-retour')));
    await tester.pumpAndSettle();
    expect(allume, [true, false]);
    await tester.tap(find.text('ouvrir'));
    await tester.pumpAndSettle();
    expect(nom(), 'c');
  });

  test('angle du vent et allure du moment (RG-NAV-74)', () async {
    final l = await AppLocalizations.delegate.load(const Locale('fr'));
    expect(angleDuVent(95, 45), closeTo(50, 1e-9));
    expect(angleDuVent(0, 350), closeTo(10, 1e-9));
    expect(angleDuVent(300, 45), closeTo(-105, 1e-9));
    expect(nomAllure(l, 20), 'Bout au vent');
    expect(nomAllure(l, 40), 'Près');
    expect(nomAllure(l, 50), 'Bon plein');
    expect(nomAllure(l, -105), 'Travers');
    expect(nomAllure(l, 125), 'Largue');
    expect(nomAllure(l, -150), 'Grand largue');
    expect(nomAllure(l, 175), 'Vent arrière');
  });

  testWidgets('« Rose » : cap en haut, vitesse, allure, et dernière '
      'orientation sans cap (RG-NAV-74)', (tester) async {
    final gps = FauxGps();
    await tester.pumpWidget(
      appli(
        Scaffold(
          body: InstrumentRose(
            positions: gps,
            ventRecu: () => {'directionDegres': 95},
          ),
        ),
      ),
    );
    PeintreRose peintre() =>
        tester.widget<CustomPaint>(find.byKey(const Key('rose'))).painter!
            as PeintreRose;
    expect(peintre().cap, '—');
    expect(peintre().orientation, 0, reason: 'nord en haut au départ');
    expect(peintre().allure, isNull);
    expect(peintre().ventDegres, 95);
    expect(peintre().lettres, ['N', 'E', 'S', 'O']);
    expect(PeintreRose.sousLeCap(-10), isTrue);
    expect(PeintreRose.sousLeCap(45), isFalse);

    // 3,19 m/s ≈ 6,2 nœuds, route au 045.
    final t0 = DateTime.now();
    gps.vitesses.add(
      MesureVitesse(heure: t0, metresParSeconde: 3.19, degres: 45),
    );
    await tester.pump();
    await tester.pump();
    expect(peintre().cap, '045');
    expect(peintre().orientation, closeTo(45, 1e-6));
    expect(peintre().vitesse, '6,2');
    expect(peintre().unite, 'nœuds');
    expect(peintre().allure, 'Bon plein');

    // À l'arrêt, le cap que donne le GPS reste montré (sans hystérésis).
    for (var i = 1; i <= 40; i++) {
      gps.vitesses.add(
        MesureVitesse(
          heure: t0.add(Duration(seconds: i)),
          metresParSeconde: 0,
          degres: 45,
        ),
      );
      await tester.pump();
    }
    await tester.pump();
    expect(peintre().cap, '045');
    expect(peintre().orientation, closeTo(45, 1e-6));
    expect(peintre().allure, 'Bon plein', reason: 'allure gardée à l\'arrêt');
  });

  test('« Courbes » sans perte : le pic d\'une seconde reste (RG-NAV-75)', () {
    final debut = DateTime(2026, 12, 20, 14);
    final serie = [
      for (var i = 0; i < 4 * 3600; i++)
        (debut.add(Duration(seconds: i)), i == 5000 ? 12.0 : 5.0),
    ];
    final morceaux = PeintreCourbes.pointsCourbe(
      serie,
      debut,
      debut.add(const Duration(hours: 4)),
      300,
      (v) => v,
    );
    expect(morceaux, hasLength(1));
    final valeurs = [for (final (_, v) in morceaux.single) v];
    expect(valeurs.reduce((a, b) => a > b ? a : b), 12);
    expect(valeurs.where((v) => v == 12), hasLength(1));
    final colonnes = {for (final (x, _) in morceaux.single) x};
    expect(colonnes.length, lessThanOrEqualTo(300));

    // Un trou de plus de 15 secondes coupe la courbe.
    final trouee = [...serie.take(100), ...serie.skip(200).take(100)];
    expect(
      PeintreCourbes.pointsCourbe(
        trouee,
        debut,
        debut.add(const Duration(minutes: 10)),
        300,
        (v) => v,
      ),
      hasLength(2),
    );
  });

  testWidgets('« Courbes » : vue de départ, pincer, glisser, « Direct », '
      'double toucher et choix du cap (RG-NAV-75)', (tester) async {
    courbeCapChoisie = false;
    final maintenant = DateTime.now();
    final debut = maintenant.subtract(const Duration(hours: 4));
    final journal = [
      for (var s = 0; s < 4 * 3600; s += 5)
        MesureVitesse(
          heure: debut.add(Duration(seconds: s)),
          metresParSeconde: 3,
          degres: 90,
        ),
    ];
    var touchers = 0;
    await tester.pumpWidget(
      appli(
        Scaffold(
          body: InstrumentCourbes(
            positions: FauxGps(),
            journal: () => journal,
            onToucher: () => touchers++,
          ),
        ),
      ),
    );
    String duree() =>
        tester.widget<Text>(find.byKey(const Key('courbes-duree'))).data!;
    expect(duree(), '2 h affichées');
    expect(find.byKey(const Key('courbes-direct')), findsNothing);

    final graphe = tester.getCenter(find.byKey(const Key('courbes-graphe')));
    // Deux doigts écartés à l'horizontale : la durée diminue de moitié.
    final a = await tester.startGesture(graphe - const Offset(100, 0));
    final b = await tester.startGesture(graphe + const Offset(100, 0));
    await a.moveTo(graphe - const Offset(200, 0));
    await b.moveTo(graphe + const Offset(200, 0));
    await a.up();
    await b.up();
    await tester.pump();
    expect(duree(), '1 h affichées');

    // Rapprochés : jusqu'à toute la navigation, pas au-delà.
    final c = await tester.startGesture(graphe - const Offset(200, 0));
    final d = await tester.startGesture(graphe + const Offset(200, 0));
    await c.moveTo(graphe - const Offset(40, 0));
    await d.moveTo(graphe + const Offset(40, 0));
    await c.up();
    await d.up();
    await tester.pump();
    expect(duree(), '4 h affichées');

    // Double toucher : vue de départ ; pas d'instrument suivant.
    await tester.tap(find.byKey(const Key('courbes-graphe')));
    await tester.pump(const Duration(milliseconds: 50));
    await tester.tap(find.byKey(const Key('courbes-graphe')));
    await tester.pump(const Duration(milliseconds: 400));
    expect(duree(), '2 h affichées');
    expect(touchers, 0);

    // Un doigt vers la droite : la vue remonte le temps, « Direct » revient.
    await tester.drag(
      find.byKey(const Key('courbes-graphe')),
      const Offset(200, 0),
    );
    await tester.pump();
    expect(duree(), startsWith('2 h affichées, avant '));
    await tester.tap(find.byKey(const Key('courbes-direct')));
    await tester.pump();
    expect(duree(), '2 h affichées');

    // Toucher simple : l'instrument suivant.
    await tester.tap(find.byKey(const Key('courbes-graphe')));
    await tester.pump(const Duration(milliseconds: 400));
    expect(touchers, 1);

    // « Cap » : les 10 dernières minutes de route.
    await tester.tap(find.byKey(const Key('courbe-cap')));
    await tester.pump();
    expect(duree(), '10 min affichées');
    expect(courbeCapChoisie, isTrue);
    courbeCapChoisie = false;
  });

  testWidgets('« Rose & courbes » : la rose en haut, les courbes dessous, '
      'mêmes mesures ; toucher la rose ou le graphe : pleine page, glisser la '
      'rose change d\'instrument (RG-NAV-73 à 75)', (tester) async {
    tester.view.physicalSize = const Size(1080, 2400);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    courbeCapChoisie = false;
    final gps = FauxGps();
    final pas = <int>[];
    await tester.pumpWidget(
      appli(
        Scaffold(
          body: InstrumentRoseCourbes(
            positions: gps,
            ventRecu: () => {'directionDegres': 95},
            aller: pas.add,
          ),
        ),
      ),
    );
    final rose = tester.getRect(find.byKey(const Key('partie-rose')));
    final courbes = tester.getRect(find.byKey(const Key('partie-courbes')));
    expect(rose.bottom, lessThanOrEqualTo(courbes.top + 0.5));
    expect(rose.height, closeTo(rose.width, 0.5), reason: 'rose carrée');
    expect(courbes.height, greaterThan(rose.height));
    expect(gps.vitesses.hasListener, isTrue);

    for (final (partie, pleine) in [
      ('partie-rose', 'rose-pleine-page'),
      ('courbes-graphe', 'courbes-graphe'),
    ]) {
      await tester.tap(find.byKey(Key(partie)));
      await tester.pump(const Duration(milliseconds: 400));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('pleine-page')), findsOneWidget);
      await tester.tap(find.byKey(Key(pleine)).last);
      await tester.pump(const Duration(milliseconds: 400));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('pleine-page')), findsNothing);
    }
    expect(pas, isEmpty);
    await tester.fling(
      find.byKey(const Key('partie-rose')),
      const Offset(300, 0),
      1500,
    );
    await tester.pumpAndSettle();
    expect(pas, [-1]);

    // Une mesure du GPS arrive aux deux parties.
    gps.vitesses.add(
      MesureVitesse(heure: DateTime.now(), metresParSeconde: 3.19, degres: 45),
    );
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));
    final peintre =
        tester.widget<CustomPaint>(find.byKey(const Key('rose'))).painter!
            as PeintreRose;
    expect(peintre.cap, '045');
    expect(
      tester.widget<Text>(find.byKey(const Key('courbes-valeur'))).data,
      'Vitesse 6,2',
    );
  });

  testWidgets('nom long sur écran étroit : entier, réduit (RG-NAV-73)', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(320, 640);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      appli(
        InstrumentsScreen(
          instruments: [
            Instrument(
              cle: 'a',
              nom: (_) => 'Rose & courbes, un nom bien long',
              construire: (_, _) => const SizedBox(),
            ),
          ],
          ecranAllume: (_) async {},
        ),
      ),
    );
    final nom = find.byKey(const Key('instrument-nom'));
    final place = find.ancestor(of: nom, matching: find.byType(FittedBox));
    expect(tester.widget<Text>(nom).overflow, isNull);
    expect(
      tester.getRect(nom).width,
      lessThanOrEqualTo(tester.getSize(place).width + 0.1),
    );
  });

  testWidgets('« Courbes » : incertitudes et source sous le graphe, mesure '
      'peu fiable comprise (RG-NAV-75)', (tester) async {
    final gps = FauxGps();
    await tester.pumpWidget(
      appli(Scaffold(body: InstrumentCourbes(positions: gps))),
    );
    String texte() =>
        tester.widget<Text>(find.byKey(const Key('courbes-diagnostic'))).data!;
    expect(texte(), contains('position ± — m'));
    expect(texte(), contains('Source : —'));

    // Incertitude de vitesse au-delà du seuil : mesure reprise, et dite.
    gps.vitesses.add(
      MesureVitesse(
        heure: DateTime.now(),
        metresParSeconde: 2.5,
        degres: 188,
        precisionMetres: 8,
        precisionVitesse: 0.9,
      ),
    );
    await tester.pump(const Duration(seconds: 1));
    expect(texte(), contains('position ± 8 m, vitesse ± 0,9 m/s'));
    expect(texte(), contains('Source : GPS'));

    gps.vitesses.add(
      MesureVitesse(
        heure: DateTime.now().add(const Duration(seconds: 1)),
        metresParSeconde: 2.5,
        degres: 188,
        precisionMetres: 6,
        precisionVitesse: 0.2,
      ),
    );
    await tester.pump(const Duration(seconds: 1));
    expect(texte(), contains('Source : GPS'));
    await tester.pumpWidget(const SizedBox());
  });
}
