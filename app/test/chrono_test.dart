import 'package:flutter_test/flutter_test.dart';
import 'package:flutter/widgets.dart';
import 'package:nautilink/data.dart';
import 'package:nautilink/l10n/app_localizations.dart';

/// Chronomètre et distance de l'écran de navigation sans zéros non
/// significatifs (RG-NAV-10, D-441).
void main() {
  test('durée : 57 ; 4:05 ; 1:02:03', () {
    expect(fmtChrono(const Duration(seconds: 57)), '57');
    expect(fmtChrono(const Duration(minutes: 4, seconds: 5)), '4:05');
    expect(
      fmtChrono(const Duration(hours: 1, minutes: 2, seconds: 3)),
      '1:02:03',
    );
  });
  test('distance : 0 mille, 1,5 mille, 2 milles', () {
    final fr = lookupAppLocalizations(const Locale('fr'));
    final en = lookupAppLocalizations(const Locale('en'));
    expect(fmtMillesChrono(fr, 0), '0 mille');
    expect(fmtMillesChrono(fr, 1.5 * 1852), '1,5 mille');
    expect(fmtMillesChrono(fr, 2 * 1852), '2 milles');
    expect(fmtMillesChrono(fr, 12.34 * 1852), '12,3 milles');
    expect(fmtMillesChrono(en, 1852), '1 nautical mile');
    expect(fmtMillesChrono(en, 0), '0 nautical miles');
  });
}
