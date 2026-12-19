import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/screens/navigation_reel.dart' show Chronos;
import 'package:nautilink/screens/suivi_reel.dart';

// Dernier vent reçu sur deux lignes, modèle et date courte (RG-NAV-56, D-401).
void main() {
  final heure = DateTime(2026, 12, 17, 21, 40).toUtc().toIso8601String();
  Map<String, Object?> vent({String? modele}) => {
    'vitesseNoeuds': 25.2,
    'rafalesNoeuds': 33.6,
    'directionDegres': 123,
    'heurePrevision': heure,
    'source': 'Météo-France',
    'modele': ?modele,
  };

  test('français : deux lignes, Arome, 17 déc 21:40 ; formes courtes de la première (D-420)', () {
    final l = lookupAppLocalizations(const Locale('fr'));
    final t = texteDernierVent(l, vent(modele: 'AROME'))!;
    expect(t.formes, [
      'Vent 25 nœuds, rafales 34 nœuds, 123° (est-sud-est)',
      'Vent 25 nœuds, rafales 34 nœuds, 123° (ESE)',
      'Vent 25 nd, rafales 34 nd, 123° (ESE)',
    ]);
    expect(t.source, 'Arome 17 déc 21:40');
  });

  test('état de la mer et son modèle à la place de la source (D-449)', () {
    final v = {
      ...vent(modele: 'AROME'),
      'hauteurVaguesMetres': 0.6,
      'etatMer': 'peu agitée',
    };
    expect(
      texteDernierVent(lookupAppLocalizations(const Locale('fr')), v)!.source,
      'Mer peu agitée 0,6 m MFWAM 17 déc 21:40',
    );
    expect(
      texteDernierVent(lookupAppLocalizations(const Locale('en')), v)!.source,
      'Sea slight 0.6 m MFWAM 17 dec 21:40',
    );
  });

  test('anglais ; sans modèle, la source seule', () {
    final l = lookupAppLocalizations(const Locale('en'));
    final t = texteDernierVent(l, vent())!;
    expect(t.formes, [
      'Wind 25 knots, gusts 34 knots, 123° (east-southeast)',
      'Wind 25 knots, gusts 34 knots, 123° (ESE)',
      'Wind 25 kn, gusts 34 kn, 123° (ESE)',
    ]);
    expect(t.source, 'Météo-France 17 dec 21:40');
  });

  test('sans rafales ; sud-sud-ouest', () {
    final l = lookupAppLocalizations(const Locale('fr'));
    final t = texteDernierVent(l, {
      ...vent(),
      'rafalesNoeuds': null,
      'directionDegres': 206,
    })!;
    expect(t.formes, [
      'Vent 25 nœuds, 206° (sud-sud-ouest)',
      'Vent 25 nœuds, 206° (SSO)',
      'Vent 25 nd, 206° (SSO)',
    ]);
  });

  test('16 directions en clair dans chaque langue', () {
    for (final code in ['fr', 'en', 'de', 'es', 'it']) {
      final l = lookupAppLocalizations(Locale(code));
      expect(l.compassPointsFull.split(','), hasLength(16), reason: code);
      expect(l.compassPoints.split(','), hasLength(16), reason: code);
    }
  });

  test('Arpège Europe', () {
    expect(nomModele('ARPEGE Europe'), 'Arpège Europe');
  });

  test('sans vent : rien', () {
    expect(
      texteDernierVent(lookupAppLocalizations(const Locale('fr')), null),
      isNull,
    );
  });

  /// Première ligne affichée sous le chronomètre, avec sa largeur à l'écran
  /// et celle de son texte sans réduction.
  Future<(String, double, double)> premiereLigne(
    WidgetTester tester, {
    required double largeur,
    double echelle = 1,
  }) async {
    tester.view.physicalSize = Size(largeur * 2.625, 2340);
    tester.view.devicePixelRatio = 2.625;
    tester.platformDispatcher.textScaleFactorTestValue = echelle;
    addTearDown(tester.view.reset);
    addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
    final l = lookupAppLocalizations(const Locale('fr'));
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Padding(
            padding: const EdgeInsets.all(16),
            child: Chronos(
              depuisDebut: const Duration(minutes: 19),
              distance: '0,4 mille',
              vent: texteDernierVent(l, vent(modele: 'AROME')),
            ),
          ),
        ),
      ),
    );
    final lignes = find.descendant(
      of: find.byKey(const Key('latest-wind')),
      matching: find.byType(Text),
    );
    expect(lignes, findsNWidgets(2));
    expect(tester.takeException(), isNull);
    final premiere = lignes.first;
    return (
      tester.widget<Text>(premiere).data!,
      tester.getRect(premiere).width,
      (tester.renderObject(premiere) as RenderBox).size.width,
    );
  }

  testWidgets(
    'sous le chronomètre, avec de la place : direction en clair (D-420)',
    (tester) async {
      final (texte, affichee, naturelle) = await premiereLigne(
        tester,
        largeur: 800,
      );
      expect(texte, 'Vent 25 nœuds, rafales 34 nœuds, 123° (est-sud-est)');
      expect(affichee, naturelle); // police non réduite
    },
  );

  // La police des essais a des caractères carrés de 14 points : 51
  // caractères pour la forme complète, 43 avec « ESE », 37 avec « nd » ;
  // largeur du texte : celle de l'écran moins 64 points (marges, carte).
  testWidgets(
    'moins de place : direction abrégée, police non réduite (D-420)',
    (tester) async {
      final (texte, affichee, naturelle) = await premiereLigne(
        tester,
        largeur: 700,
      );
      expect(texte, 'Vent 25 nœuds, rafales 34 nœuds, 123° (ESE)');
      expect(affichee, naturelle);
    },
  );

  testWidgets('encore moins : nœuds abrégés, police non réduite (D-420)', (
    tester,
  ) async {
    final (texte, affichee, naturelle) = await premiereLigne(
      tester,
      largeur: 620,
    );
    expect(texte, 'Vent 25 nd, rafales 34 nd, 123° (ESE)');
    expect(affichee, naturelle);
  });

  testWidgets(
    'trop étroit même abrégée (grands caractères) : forme la plus courte, réduite (D-420)',
    (tester) async {
      final (texte, affichee, naturelle) = await premiereLigne(
        tester,
        largeur: 411,
        echelle: 1.6,
      );
      expect(texte, 'Vent 25 nd, rafales 34 nd, 123° (ESE)');
      expect(affichee, lessThan(naturelle));
    },
  );
}
