import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/mignon.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';

/// Dépôt réduit à ce que lit le mignon.
class _Depot extends ChangeNotifier implements Depot {
  bool coche = true;

  @override
  bool get demonstration => false;

  @override
  ParametresGeneraux? get parametres =>
      ParametresGeneraux.depuisJson({'mignon': coche});

  void decocher() {
    coche = false;
    notifyListeners();
  }

  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

void main() {
  setUp(() => mignonActif = true);
  tearDown(() => mignonActif = false);

  var heure = DateTime.utc(2026, 12, 22, 10);
  var touches = 0;

  Future<_Depot> ouvrir(WidgetTester tester, {bool immobile = false}) async {
    final depot = _Depot();
    heure = DateTime.utc(2026, 12, 22, 10);
    touches = 0;
    tester.view.physicalSize = const Size(400, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      DepotScope(
        depot: depot,
        child: MaterialApp(
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          builder: (context, child) => MediaQuery(
            data: MediaQuery.of(context).copyWith(disableAnimations: immobile),
            child: MignonCalque(horloge: () => heure, child: child!),
          ),
          home: Scaffold(
            body: Column(
              children: [
                for (var i = 0; i < 4; i++)
                  SizedBox(
                    height: 100,
                    width: double.infinity,
                    child: FilledButton(
                      onPressed: () => touches++,
                      child: Text('bouton $i'),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
    await tester.pump(const Duration(milliseconds: 70));
    return depot;
  }

  Rect mignon(WidgetTester tester) =>
      tester.getRect(find.byKey(const Key('mignon'))).deflate(margeMignon);

  test('14 mignons, un par minute, d’après l’heure', () {
    expect(mignons.toSet(), hasLength(14));
    final debut = DateTime.utc(2026, 12, 22);
    expect({
      for (var m = 0; m < 14; m++) mignonDe(debut.add(Duration(minutes: m))),
    }, hasLength(14));
    // Même valeur que sur le Web : minutes depuis 1970, modulo 14.
    expect(
      mignonDe(DateTime.fromMillisecondsSinceEpoch(15 * 60000)),
      mignons[1],
    );
  });

  testWidgets('vraie application : dès l’écran de connexion', (tester) async {
    SharedPreferences.setMockInitialValues({
      'nautilink.compteEmail': 'ancien@exemple.fr',
    });
    final session = await tester.runAsync(StockageSession.ouvrir);
    await tester.pumpWidget(
      NautiLinkApp(
        depot: FauxServeurNautiLink().depot(session!, BaseMemoire()),
      ),
    );
    await tester.pump(const Duration(milliseconds: 500));
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.text('Connexion'), findsWidgets);
    expect(find.byKey(const Key('mignon')), findsOneWidget);
  });

  testWidgets('2 × 3 mm, dans l’écran, jamais sur un bouton', (tester) async {
    await ouvrir(tester);
    final boutons = [
      for (var i = 0; i < 4; i++)
        tester.getRect(find.widgetWithText(FilledButton, 'bouton $i')),
    ];
    expect(mignon(tester).width, closeTo(tailleMignon.width, .01));
    expect(mignon(tester).height, closeTo(tailleMignon.height, .01));
    final vues = <Offset>{};
    for (var i = 0; i < 300; i++) {
      await tester.pump(const Duration(milliseconds: 66));
      final r = mignon(tester);
      vues.add(r.topLeft);
      expect(const Rect.fromLTWH(0, 0, 400, 800).contains(r.topLeft), isTrue);
      expect(r.right <= 400 && r.bottom <= 800, isTrue);
      for (final b in boutons) {
        expect(r.overlaps(b), isFalse, reason: '$r sur $b');
      }
    }
    expect(vues.length, greaterThan(20));
    await tester.tap(find.text('bouton 0'));
    expect(touches, 1);
  });

  testWidgets('toucher : le suivant ; la minute d’après reprend l’heure', (
    tester,
  ) async {
    await ouvrir(tester, immobile: true);
    final premier = mignonDe(heure);
    expect(find.byKey(Key('mignon-$premier')), findsOneWidget);
    await tester.tap(find.byKey(const Key('mignon')));
    await tester.pump();
    expect(find.byKey(Key('mignon-${mignonDe(heure, 1)}')), findsOneWidget);
    heure = heure.add(const Duration(minutes: 1));
    await tester.pump(const Duration(milliseconds: 70));
    expect(find.byKey(Key('mignon-${mignonDe(heure)}')), findsOneWidget);
  });

  testWidgets('animations réduites : immobile ; décoché : aucun', (
    tester,
  ) async {
    final depot = await ouvrir(tester, immobile: true);
    final avant = mignon(tester);
    await tester.pump(const Duration(seconds: 3));
    expect(mignon(tester), avant);
    depot.decocher();
    await tester.pump();
    expect(find.byKey(const Key('mignon')), findsNothing);
  });
}
