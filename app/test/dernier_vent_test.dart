import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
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
        if (modele != null) 'modele': modele,
      };

  test('français : deux lignes, Arome, 17déc 21:40', () {
    final l = lookupAppLocalizations(const Locale('fr'));
    expect(
      texteDernierVent(l, vent(modele: 'AROME')),
      'Vent 25 nœuds, rafales 34 nœuds, 123° (ESE)\n'
      'prévision de Météo-France Arome 17déc 21:40',
    );
  });

  test('anglais ; sans modèle, la source seule', () {
    final l = lookupAppLocalizations(const Locale('en'));
    expect(
      texteDernierVent(l, vent()),
      'Wind 25 knots, gusts 34 knots, 123° (ESE)\n'
      'forecast from Météo-France 17dec 21:40',
    );
  });

  test('Arpège Europe', () {
    expect(nomModele('ARPEGE Europe'), 'Arpège Europe');
  });

  test('sans vent : rien', () {
    expect(texteDernierVent(lookupAppLocalizations(const Locale('fr')), null), isNull);
  });
}
