// Anomalies relevées sur les captures de la fiche Google Play
// (application 0.5.37, TODO-5.46) : titre des « Paramètres navigation » du
// récapitulatif, heure et durées de « Quota et abonnement ».

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/data.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/screens/suivi_reel.dart';
import 'package:sqflite_common_ffi/sqflite_ffi.dart';

void main() {
  final fr = lookupAppLocalizations(const Locale('fr'));

  test('« Paramètres navigation » : même icône et même titre sur l\'écran '
      'de navigation et sur le récapitulatif (RG-NAV-42, RG-JRN-06)', () {
    expect(iconeTitreEvenement(fr, 'parametres'), (
      Icons.tune,
      'Paramètres navigation',
    ));
    expect(iconeTitreEvenement(fr, 'incident'), (
      Icons.report_problem_outlined,
      'Incident - avarie',
    ));
    expect(iconeTitreEvenement(fr, 'ajout').$1, Icons.edit_note);
    // Type inconnu : titre brut, comme avant.
    expect(iconeTitreEvenement(fr, 'autre'), (Icons.circle_outlined, 'autre'));
  });

  test('Quota : consommé et disponible dans le même format (RG-ECO-09)', () {
    expect(fmtHeuresMinutes(fr, const Duration(minutes: 1)), '0 h 01 min');
    expect(fmtHeuresMinutes(fr, const Duration(minutes: 1439)), '23 h 59 min');
    expect(fmtHeuresMinutes(fr, const Duration(hours: 24)), '24 h 00 min');
  });

  test('Heure de l\'état reçu rendue en heure locale (RG-NAV-10)', () async {
    sqfliteFfiInit();
    final base = await BaseSqlite.ouvrir(
      fabrique: databaseFactoryFfi,
      chemin: inMemoryDatabasePath,
    );
    final recue = DateTime.utc(2026, 12, 6, 1);
    await base.ecrireCopie('quota', {'consommeMinutes': 1}, recue);
    final lu = (await base.lireCopie('quota'))!.recueLe;
    expect(lu.isUtc, isFalse);
    expect(lu, recue.toLocal());
    expect(lu.hour, recue.toLocal().hour);
  });
}
