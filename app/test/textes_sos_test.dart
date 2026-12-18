import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';

/// Textes sur les amis prévenus du SOS (RG-SOS-05, RG-NAV-25, D-298) : le
/// SOS part à tous les amis, cochés ou non, en français et en anglais.
void main() {
  test('le SOS ne dépend pas des cases cochées au démarrage', () {
    final fr = lookupAppLocalizations(const Locale('fr'));
    final en = lookupAppLocalizations(const Locale('en'));
    expect(
      fr.sosReelSmsNoContact,
      'Aucun ami avec un numéro : pas de SMS SOS.',
    );
    expect(
      en.sosReelSmsNoContact,
      'No friend with a number: no SOS text message.',
    );
    expect(fr.sosReelSmsNoContact, isNot(contains('coché')));
    expect(en.sosReelSmsNoContact, isNot(contains('checked')));
    expect(
      fr.contactsFriends,
      contains('Vos alertes SOS lui parviennent toujours'),
    );
    expect(en.contactsFriends, contains('Your SOS alerts always reach them'));
  });
}
