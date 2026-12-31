import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/screens/delai_gps_reglage.dart';
import 'package:nautilink/depot/modeles.dart';
import 'package:nautilink/reel/sms_navigation.dart';

/// Valeurs affichées tant que rien n'est reçu du serveur : celles d'un
/// nouveau compte (RG-PRM-06, TS-PRM-06, `parametresNouveauCompte` du serveur).
void main() {
  test('paramètres d\'un nouveau compte tant que rien n\'est reçu', () {
    final p = ParametresGeneraux.depuisJson(const {})!;
    expect(p.smsActifs, isTrue);
    expect(p.frequenceSecondes, 300);
    for (final cle in ['debut', 'positionsAutomatiques', 'incidents', 'fin']) {
      expect(p.smsParType[cle] ?? smsParDefaut(cle), isTrue, reason: cle);
    }
    for (final cle in [
      'positionsManuelles',
      'notes',
      'photos',
      'notesVocales',
    ]) {
      expect(p.smsParType[cle] ?? smsParDefaut(cle), isFalse, reason: cle);
    }
  });

  testWidgets('« Positions GPS » : profils, et barre de 1 s à 1 h pour '
      '« Personnalisé » (RG-PRM-14)', (tester) async {
    var secondes = 300;
    await tester.pumpWidget(
      MaterialApp(
        locale: const Locale('fr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Scaffold(
          body: SingleChildScrollView(
            child: StatefulBuilder(
              builder: (_, redessiner) => ReglageDelaiGps(
                secondes: secondes,
                choisir: (s) => redessiner(() => secondes = s),
              ),
            ),
          ),
        ),
      ),
    );
    expect(find.byType(Slider), findsNothing);
    await tester.tap(find.byKey(const Key('gps-race')));
    await tester.pump();
    expect(secondes, 10);
    await tester.tap(find.byKey(const Key('gps-custom')));
    await tester.pump();
    tester.widget<Slider>(find.byType(Slider)).onChangeEnd!(0);
    await tester.pump();
    expect(secondes, 1);
    expect(find.text('1 seconde'), findsOneWidget);
    tester.widget<Slider>(find.byType(Slider)).onChangeEnd!(14);
    await tester.pump();
    expect(secondes, 3600);
    expect(find.text('1 heure'), findsOneWidget);
  });

  test('photoEnMms reçu du serveur : sans effet, jamais renvoyé (D-388)', () {
    final p = ParametresGeneraux.depuisJson(const {'photoEnMms': true})!;
    expect(p.versJson().containsKey('photoEnMms'), isFalse);
  });
}
