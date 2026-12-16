import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';

/// Espagnol, italien et allemand (D-356, TODO-5.86) : chaque fichier de
/// textes a toutes les clés de l'anglais, avec les mêmes paramètres.
void main() {
  Map<String, Object?> arb(String langue) =>
      jsonDecode(File('lib/l10n/app_$langue.arb').readAsStringSync())
          as Map<String, Object?>;

  Set<String> parametres(String texte) => RegExp(
    r'\{(\w+)[,}]',
  ).allMatches(texte).map((m) => m.group(1)!).toSet();

  final en = arb('en');
  final cles = en.keys.where((k) => !k.startsWith('@')).toSet();

  for (final langue in ['es', 'it', 'de']) {
    test('$langue : mêmes clés et paramètres que l\'anglais', () {
      final t = arb(langue);
      expect(t['@@locale'], langue);
      expect(t.keys.where((k) => !k.startsWith('@')).toSet(), cles);
      for (final k in cles) {
        expect(
          parametres(t[k] as String),
          parametres(en[k] as String),
          reason: '$langue : $k',
        );
      }
    });
  }

  test('les cinq langues sont proposées', () {
    expect(
      AppLocalizations.supportedLocales.map((l) => l.languageCode).toSet(),
      {'fr', 'en', 'es', 'it', 'de'},
    );
    expect(
      lookupAppLocalizations(const Locale('es')).sosButton,
      'SOS - Mayday',
    );
    expect(lookupAppLocalizations(const Locale('it')).localeName, 'it');
    expect(lookupAppLocalizations(const Locale('de')).localeName, 'de');
  });
}
