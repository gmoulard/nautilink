import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/reprise_iphone.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/compte.dart' show ReglageToujours;
import 'package:nautilink/screens/navigation_reel.dart' show proposerToujours;
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';

/// iPhone : « Toujours » au premier « Démarrer navigation » réussi, refus
/// sans blocage, ligne de « Paramètres », suivi des changements de position
/// importants pendant la navigation (RG-IOS-08, D-21dec26-12:33-725).
void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const canal = MethodChannel('fr.nautilink/reprise');
  late List<MethodCall> appels;
  late String autorisation;
  late FauxServeurNautiLink serveur;

  setUp(() {
    appels = [];
    autorisation = 'utilisation';
    SharedPreferences.setMockInitialValues({});
    FlutterSecureStorage.setMockInitialValues({});
    serveur = FauxServeurNautiLink()..navigationEnCours = false;
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(canal, (appel) async {
          appels.add(appel);
          switch (appel.method) {
            case 'autorisation':
              return autorisation;
            case 'demanderToujours':
              autorisation = 'toujours';
              return autorisation;
          }
          return null;
        });
  });

  tearDown(() {
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(canal, null);
  });

  Future<DepotReel> depot() async {
    final session = await StockageSession.ouvrir();
    return serveur.depot(
      session,
      BaseMemoire(),
      plateforme: 'ios',
      reprise: const RepriseIPhone(),
      positions: FauxGps(positionEssai()),
    );
  }

  Widget appli(Widget enfant) => MaterialApp(
    locale: const Locale('fr'),
    localizationsDelegates: AppLocalizations.localizationsDelegates,
    supportedLocales: AppLocalizations.supportedLocales,
    home: Scaffold(body: enfant),
  );

  test('suivi demandé au début de la navigation avec les textes de la '
      'notification, arrêté à la fin', () async {
    final d = await depot();
    await d.ouvrir();
    await d.connexion('marin@example.org', 'secret123');
    d.textesReprise = ('NautiLink', 'Navigation en cours : rouvrez');
    await d.demarrer(
      bateau: (await d.bateauxDuTelephone()).first,
      personnesABord: 2,
      personnesAlertees: ['c1'],
      parametres: d.parametres,
    );
    await Future<void>.delayed(Duration.zero);
    final debut = appels.lastWhere((a) => a.method == 'suivre');
    expect(debut.arguments, {
      'actif': true,
      'titre': 'NautiLink',
      'texte': 'Navigation en cours : rouvrez',
    });
    await d.terminer();
    await Future<void>.delayed(Duration.zero);
    expect(
      (appels.lastWhere((a) => a.method == 'suivre').arguments as Map)['actif'],
      isFalse,
    );
    d.dispose();
  });

  testWidgets('« Toujours » expliquée puis demandée une seule fois', (
    tester,
  ) async {
    final d = (await tester.runAsync(depot))!;
    await tester.pumpWidget(
      appli(
        Builder(
          builder: (ctx) => TextButton(
            onPressed: () => proposerToujours(ctx, d),
            child: const Text('démarrer'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('démarrer'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('proposer-toujours')), findsOneWidget);
    expect(
      find.textContaining('prévenir si NautiLink est fermée'),
      findsOneWidget,
    );
    expect(appels.where((a) => a.method == 'demanderToujours'), isEmpty);
    await tester.tap(find.text('Continuer'));
    await tester.pumpAndSettle();
    expect(appels.where((a) => a.method == 'demanderToujours'), hasLength(1));
    expect(d.session.toujoursPropose, isTrue);
    // Pas une seconde fois.
    autorisation = 'refusee';
    await tester.tap(find.text('démarrer'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('proposer-toujours')), findsNothing);
    expect(appels.where((a) => a.method == 'demanderToujours'), hasLength(1));
  });

  testWidgets('« Paramètres » : ligne vers les réglages sans « Toujours », '
      'rien avec', (tester) async {
    final d = (await tester.runAsync(depot))!;
    await d.session.proposerToujours();
    autorisation = 'refusee';
    await tester.pumpWidget(appli(ReglageToujours(depot: d)));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('settings-always')), findsOneWidget);
    await tester.tap(find.byKey(const Key('settings-always')));
    expect(appels.last.method, 'ouvrirReglages');
    autorisation = 'toujours';
    await tester.pumpWidget(appli(ReglageToujours(key: UniqueKey(), depot: d)));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('settings-always')), findsNothing);
  });
}
