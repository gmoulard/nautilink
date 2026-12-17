import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/conduite.dart';
import 'package:nautilink/screens/suivi_reel.dart';

/// Vent affiché pendant la navigation (RG-NAV-56, TODO-5.92).
void main() {
  final fr = lookupAppLocalizations(const Locale('fr'));
  final heure = DateTime.utc(2026, 12, 17, 10, 30).toIso8601String();
  final vent = <String, Object?>{
    'vitesseNoeuds': 12.4,
    'rafalesNoeuds': 18.0,
    'directionDegres': 250,
    'heurePrevision': heure,
    'source': 'Météo-France',
    'modele': 'AROME',
    'releveLe': heure,
  };

  test('texte du vent : force, rafales, degrés, point cardinal, source', () {
    final t = texteVentEnCours(fr, vent, 'fr')!;
    expect(t, contains('12.4 nœuds'));
    expect(t, contains('rafales 18 nœuds'));
    expect(t, contains('250° (de l\'ouest-sud-ouest)'));
    expect(t, endsWith('Météo-France'));
  });

  test('sans rafales, et sans vent', () {
    final sans = {...vent}..remove('rafalesNoeuds');
    expect(texteVentEnCours(fr, sans, 'fr'), isNot(contains('rafales')));
    expect(texteVentEnCours(fr, null, 'fr'), isNull);
  });

  test('textes dans les cinq langues', () {
    for (final lg in ['fr', 'en', 'es', 'it', 'de']) {
      final t = texteVentEnCours(
        lookupAppLocalizations(Locale(lg)),
        vent,
        lg,
      );
      expect(t, contains('250°'), reason: lg);
    }
  });

  test('le dernier vent est gardé dans la copie locale', () {
    final n = NavigationLocale(
      id: 'n1',
      nom: 'N',
      bateauId: 'b',
      bateauNom: 'B',
      debut: DateTime.utc(2026, 12, 17, 9),
      personnesABord: 1,
      dernierVent: vent,
    );
    final relue = NavigationLocale.depuisJson(n.versJson())!;
    expect(relue.dernierVent?['directionDegres'], 250);
  });
}
