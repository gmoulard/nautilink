import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/main.dart' show alerterBatterie, navigateurApp;
import 'package:nautilink/reel/alarme_batterie.dart';
import 'package:nautilink/reel/frequence_gps.dart';

/// Alarme de batterie sur les écrans qui lisent le GPS souvent (RG-NAV-76,
/// D-21dec26-13:41-932).
void main() {
  test('une alarme par seuil franchi en descendant, rien à la remontée', () {
    final s = SeuilsBatterie();
    expect(s.lire(80), isNull);
    expect(s.lire(31), isNull);
    expect(s.lire(30), 30);
    expect(s.lire(29), isNull);
    expect(s.lire(25), isNull);
    expect(s.lire(19), 20);
    expect(s.lire(22), isNull); // remontée
    expect(s.lire(20), isNull); // petite variation : pas de nouvelle alarme
    expect(s.lire(4), 5); // 10 et 5 franchis d'un coup : le plus bas
    expect(s.lire(9), isNull);
  });

  test('un seuil redevient possible après la recharge', () {
    final s = SeuilsBatterie();
    expect(s.lire(28), 30);
    expect(s.lire(60), isNull);
    expect(s.lire(30), 30);
  });

  test('lecture seulement tant qu\'un écran rapide est ouvert', () async {
    final niveaux = <int>[];
    var lectures = 0;
    final w = SurveillanceBatterie(
      actif: true,
      pas: const Duration(hours: 1),
      lire: () async {
        lectures++;
        return 18;
      },
      alerter: (n) async => niveaux.add(n),
    )..demarrer();
    await Future<void>.delayed(Duration.zero);
    expect(lectures, 0);
    ecransGpsRapides.value++;
    await Future<void>.delayed(Duration.zero);
    expect(niveaux, [18]);
    await w.verifier();
    expect(niveaux, [18]);
    ecransGpsRapides.value--;
    await w.verifier();
    expect(lectures, 2);
    w.arreter();
  });

  testWidgets('« Quitter cet écran » ferme l\'écran du dessus', (t) async {
    await t.pumpWidget(
      MaterialApp(
        navigatorKey: navigateurApp,
        locale: const Locale('fr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: const Text('navigation'),
      ),
    );
    navigateurApp.currentState!.push(
      MaterialPageRoute<void>(builder: (_) => const Text('instruments')),
    );
    await t.pumpAndSettle();
    final fin = alerterBatterie(20);
    await t.pumpAndSettle();
    expect(find.text('Batterie à 20 %'), findsOneWidget);
    expect(find.textContaining("restez sur l'écran de navigation"), findsOne);
    await t.tap(find.text('Quitter cet écran'));
    await t.pumpAndSettle();
    await fin;
    expect(find.text('navigation'), findsOneWidget);
    expect(find.text('instruments'), findsNothing);
  });
}
