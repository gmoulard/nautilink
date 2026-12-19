import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/exports.dart' show partageExports;
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/compte.dart' show SettingsScreen;
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show setPhone;

/// « Paramètres » de l'application mobile, page à rubriques (RG-CPT-15,
/// D-252) : « Langue », « Mon compte » (adresse e-mail affichée, nom et
/// téléphone modifiables, « Recevoir les SMS », lien public, RG-PAR-15),
/// « Bateaux » (RG-BAT-06), « Quand je suis une navigation » (e-mail du début,
/// notifications, D-241) et « Supprimer mon compte » (RG-CPT-14).
/// Fait paraître le champ [cle] de « Paramètres », plus bas ou plus haut.
Future<void> voir(WidgetTester tester, String cle) async {
  final champ = find.byKey(Key(cle));
  if (champ.evaluate().isEmpty) {
    final liste = find
        .descendant(
          of: find.byType(SettingsScreen),
          matching: find.byType(Scrollable),
        )
        .first;
    // Retour en haut de l'écran, puis descente jusqu'au champ.
    await tester.drag(liste, const Offset(0, 5000));
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(champ, 200, scrollable: liste);
  }
  await tester.ensureVisible(champ);
}

void main() {
  Future<(FauxServeurNautiLink, StockageSession)> ouvrir(
    WidgetTester tester,
    Locale locale,
  ) async {
    SharedPreferences.setMockInitialValues({
      // Téléphone qui a déjà porté un compte : écran de connexion (RG-CPT-18).
      'nautilink.compteEmail': 'ancien@exemple.fr',
    });
    FlutterSecureStorage.setMockInitialValues({});
    tester.platformDispatcher.localeTestValue = locale;
    tester.platformDispatcher.localesTestValue = [locale];
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    final serveur = FauxServeurNautiLink()
      ..navigationEnCours = false
      ..emailVerifie = false;
    setPhone(tester);
    final session = await tester.runAsync(StockageSession.ouvrir);
    await tester.pumpWidget(
      NautiLinkApp(
        depot: serveur.depot(session!, BaseMemoire()),
        langueDuTelephone: true,
      ),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('login-email')),
      'marin@example.org',
    );
    await tester.enterText(
      find.byKey(const Key('login-password')),
      'secret123',
    );
    await tester.tap(find.byType(FilledButton).first);
    await tester.pumpAndSettle();
    return (serveur, session);
  }

  Future<void> parametres(WidgetTester tester) async {
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Paramètres'));
    await tester.pumpAndSettle();
  }

  testWidgets('« Paramètres » : Mon compte, Bateaux, Corbeille, Forum, '
      'Notez NautiLink, dans cet ordre (RG-WEB-17, D-413, D-416)', (
    tester,
  ) async {
    await ouvrir(tester, const Locale('fr', 'FR'));
    await parametres(tester);
    await voir(tester, 'settings-rate');
    await tester.pumpAndSettle();
    expect(find.text('Forum'), findsOneWidget);
    expect(find.text('Notez NautiLink'), findsOneWidget);
    double y(String k) => tester.getTopLeft(find.byKey(Key(k))).dy;
    expect(y('settings-forum') < y('settings-rate'), isTrue);
    await voir(tester, 'settings-trash');
    await tester.pumpAndSettle();
    expect(y('settings-trash') < y('settings-forum'), isTrue);
  });

  testWidgets('« Corbeille » de « Paramètres » : navigation supprimée, '
      '« Restaurer » (RG-NAV-20, RG-NAV-30)', (tester) async {
    final (serveur, _) = await ouvrir(tester, const Locale('fr', 'FR'));
    serveur.n0Supprimee = true;
    await parametres(tester);
    await voir(tester, 'settings-trash');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('settings-trash')));
    await tester.pumpAndSettle();
    expect(find.textContaining('Suppression définitive le'), findsOneWidget);
    await tester.tap(find.byKey(const Key('trash-restore-n0')));
    await tester.pumpAndSettle();
    expect(serveur.n0Supprimee, isFalse);
    expect(find.text('Navigation restaurée.'), findsOneWidget);
    expect(find.byKey(const Key('trash-restore-n0')), findsNothing);
  });

  testWidgets('« Mes données » de « Mon compte » : JSON et GPX au partage, '
      'message sans réseau (RG-DON-02)', (tester) async {
    final (serveur, _) = await ouvrir(tester, const Locale('fr', 'FR'));
    final partages = <(String, String)>[];
    partageExports = (octets, nom, type, origine) async {
      partages.add((nom, type));
    };
    await parametres(tester);
    await voir(tester, 'export-my-data');
    await tester.pumpAndSettle();
    expect(find.text('Mes données'), findsOneWidget);
    await tester.tap(find.byKey(const Key('export-my-data')));
    await tester.pumpAndSettle();
    expect(partages, hasLength(1));
    await voir(tester, 'export-my-tracks');
    await tester.tap(find.byKey(const Key('export-my-tracks')));
    await tester.pumpAndSettle();
    expect(serveur.appels, contains('GET /v1/compte/export.json'));
    expect(serveur.appels, contains('GET /v1/compte/traces.gpx'));
    expect(partages, [
      ('export-export.json', 'application/json'),
      ('export-traces.gpx', 'application/gpx+xml'),
    ]);
    serveur.coupe = true;
    await voir(tester, 'export-my-data');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('export-my-data')));
    await tester.pumpAndSettle();
    expect(find.text('Pas de réseau : rien n\'a été exporté.'), findsOneWidget);
    expect(partages, hasLength(2));
  });

  testWidgets('« Météo » de « Paramètres » : site choisi dans la liste '
      'commune, ajout vérifié (RG-NAV-45, D-346)', (tester) async {
    final (serveur, _) = await ouvrir(tester, const Locale('fr', 'FR'));
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Paramètres'));
    await tester.pumpAndSettle();
    await voir(tester, 'settings-weather');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('settings-weather')));
    await tester.pumpAndSettle();
    bool choisi(String id) =>
        tester.widget<ListTile>(find.byKey(Key('weather-site-$id'))).selected;
    expect([choisi('m1'), choisi('m2')], [false, true]);

    // Adresse refusée : message du serveur, saisie gardée ; puis acceptée.
    await voir(tester, 'weather-add');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('weather-add')));
    await tester.pumpAndSettle();
    final verifier = find.byKey(const Key('weather-save'));
    await tester.tap(verifier);
    await tester.pumpAndSettle();
    expect(find.text('Donnez un nom et une adresse.'), findsOneWidget);
    await tester.enterText(find.byKey(const Key('weather-name')), 'Vent');
    await tester.enterText(
      find.byKey(const Key('weather-url')),
      'https://absent.fr',
    );
    await voir(tester, 'weather-save');
    await tester.pumpAndSettle();
    await tester.tap(verifier);
    await tester.pumpAndSettle();
    expect(find.textContaining('code 404'), findsOneWidget);
    expect(serveur.sitesMeteo, hasLength(2));
    await tester.enterText(
      find.byKey(const Key('weather-url')),
      'https://vent.fr/',
    );
    await voir(tester, 'weather-save');
    await tester.pumpAndSettle();
    await tester.tap(verifier);
    await tester.pumpAndSettle();
    await voir(tester, 'weather-site-m3');
    await tester.pumpAndSettle();
    expect(choisi('m3'), isFalse);

    await tester.tap(find.byKey(const Key('weather-site-m3')));
    await tester.pumpAndSettle();
    expect(serveur.choixMeteo, ['m3']);
    expect([choisi('m2'), choisi('m3')], [false, true]);
  });

  testWidgets('« Mon compte » dans « Paramètres » : e-mail, nom, langue, lien '
      'public, « Supprimer mon compte » (D-252)', (tester) async {
    final (serveur, session) = await ouvrir(tester, const Locale('fr', 'FR'));
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    // Plus d'entrée « Mon compte » dans le menu ⋮ (D-252).
    expect(find.text('Mon compte'), findsNothing);
    await tester.tap(find.text('Paramètres'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('settings-account')), findsOneWidget);

    // Adresse e-mail affichée, pas modifiable.
    final email = tester.widget<Text>(find.byKey(const Key('account-email')));
    expect(
      email.textSpan!.toPlainText(),
      'Adresse e-mail : marin@example.org (pas encore confirmée)',
    );

    // Nom : « Enregistrer » seulement après un changement.
    final enregistrer = find.byKey(const Key('account-save'));
    await voir(tester, 'account-save');
    expect(tester.widget<FilledButton>(enregistrer).onPressed, isNull);
    await voir(tester, 'account-name');
    await tester.enterText(find.byKey(const Key('account-name')), ' Marine ');
    await tester.pump();
    await voir(tester, 'account-save');
    await tester.tap(enregistrer);
    await tester.pumpAndSettle();
    expect(serveur.corps['PATCH /v1/compte'], {'nom': 'Marine'});
    expect(serveur.nomNavigateur, 'Marine');
    expect(tester.widget<FilledButton>(enregistrer).onPressed, isNull);

    // Case du lien public, une seule fois.
    expect(serveur.lienPublic, isTrue);
    await voir(tester, 'lien-public');
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('lien-public')), findsOneWidget);
    await tester.tap(find.byKey(const Key('lien-public')));
    await tester.pumpAndSettle();
    expect(serveur.lienPublic, isFalse);

    // RG-NOT-12 : pas de réabonnement tant que l'adresse n'est pas désabonnée.
    expect(find.byKey(const Key('account-resubscribe')), findsNothing);

    // Téléphone : enregistré au format donné, vidé pour le retirer (D-241).
    await voir(tester, 'account-phone');
    await tester.enterText(
      find.byKey(const Key('account-phone')),
      '+33612345678',
    );
    await tester.pump();
    await voir(tester, 'account-save');
    await tester.tap(enregistrer);
    await tester.pumpAndSettle();
    expect(serveur.corps['PATCH /v1/compte'], {'telephone': '+33612345678'});
    expect(serveur.telephoneNavigateur, '+33612345678');
    await voir(tester, 'account-phone');
    await tester.enterText(find.byKey(const Key('account-phone')), '');
    await tester.pump();
    await voir(tester, 'account-save');
    await tester.tap(enregistrer);
    await tester.pumpAndSettle();
    expect(serveur.corps['PATCH /v1/compte'], {'telephone': null});
    expect(serveur.telephoneNavigateur, isNull);

    // « Recevoir les SMS des navigations que je suis ».
    await voir(tester, 'account-receive-sms');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-receive-sms')));
    await tester.pumpAndSettle();
    expect(serveur.recevoirSms, isFalse);

    // « Quand je suis une navigation » : e-mail du début, notifications.
    await voir(tester, 'account-emails-start');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-emails-start')));
    await tester.pumpAndSettle();
    expect(serveur.emailsDebut, isFalse);
    await voir(tester, 'push-photo');
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('push-photo')), findsOneWidget);
    await tester.tap(find.byKey(const Key('push-photo')));
    await tester.pumpAndSettle();
    expect(serveur.push, {'photo': false});

    // « Langue » en dernier : drapeau anglais (D-255).
    await voir(tester, 'language-en');
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('settings-language')), findsOneWidget);
    await tester.tap(find.byKey(const Key('language-en')));
    await tester.pumpAndSettle();
    expect(session.langue, 'en');
    expect(find.widgetWithText(AppBar, 'Settings'), findsOneWidget);
    expect(serveur.corps['PATCH /v1/compte'], {'langue': 'en'});

    // « Supprimer mon compte » ouvre l'écran de suppression.
    await voir(tester, 'account-delete');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-delete')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('delete-account-confirm')), findsOneWidget);
  });

  testWidgets('« Bateaux » dans « Paramètres » : liste, ajout, modification, '
      '« Associer ce téléphone » (RG-BAT-06, D-252)', (tester) async {
    final (serveur, _) = await ouvrir(tester, const Locale('fr', 'FR'));
    await parametres(tester);
    await voir(tester, 'boat-b1');
    await tester.pumpAndSettle();
    expect(find.text('Alizé'), findsOneWidget);
    expect(
      find.text('Voilier · Téléphone associé : ce téléphone'),
      findsOneWidget,
    );
    expect(
      find.text('Bateau à moteur · Téléphone associé : un autre téléphone'),
      findsOneWidget,
    );

    // Ajout : nom obligatoire, nombre à virgule, bateau associé au téléphone.
    await voir(tester, 'boat-add');
    // Écran haut : la fiche entière, voiles comprises (D-372), sans défiler.
    tester.view.physicalSize = const Size(1080, 3000);
    addTearDown(tester.view.resetPhysicalSize);
    await tester.tap(find.byKey(const Key('boat-add')));
    await tester.pumpAndSettle();
    expect(find.widgetWithText(AppBar, 'Nouveau bateau'), findsOneWidget);
    final ajouter = find.byKey(const Key('boat-save'));
    expect(tester.widget<FilledButton>(ajouter).onPressed, isNull);
    await tester.enterText(find.byKey(const Key('boat-field-nom')), 'Mistral');
    await tester.enterText(
      find.byKey(const Key('boat-field-longueurPieds')),
      '27,5',
    );
    await tester.enterText(
      find.byKey(const Key('boat-field-immatriculation')),
      'LO 1234',
    );
    await tester.pump();
    await tester.ensureVisible(ajouter);
    await tester.tap(ajouter);
    await tester.pumpAndSettle();
    expect(serveur.corps['POST /v1/bateaux'], {
      'type': 'voilier',
      'nom': 'Mistral',
      'immatriculation': 'LO 1234',
      'longueurPieds': 27.5,
      // Voilure par défaut proposée d'office (RG-BAT-01, TODO-6.67).
      'voiles': [
        'Grand-voile',
        'Génois',
        'Spinnaker symétrique',
        'Spinnaker asymétrique',
        'Foc',
      ],
    });
    expect(serveur.associations['b3'], isNotNull);
    expect(find.widgetWithText(AppBar, 'Mistral'), findsOneWidget);
    expect(find.text('Fiche enregistrée.'), findsOneWidget);
    await tester.scrollUntilVisible(
      find.byKey(const Key('boat-phone')),
      200,
      scrollable: find.byType(Scrollable).hitTestable().first,
    );
    expect(find.text('Téléphone associé : ce téléphone'), findsOneWidget);
    expect(find.byKey(const Key('boat-associate')), findsNothing);

    // Modification : seul le champ changé est envoyé ; vidé, il est effacé.
    await tester.ensureVisible(
      find.byKey(const Key('boat-field-immatriculation')),
    );
    await tester.enterText(
      find.byKey(const Key('boat-field-immatriculation')),
      '',
    );
    await tester.pump();
    await tester.ensureVisible(ajouter);
    await tester.tap(ajouter);
    await tester.pumpAndSettle();
    expect(serveur.corps['PATCH /v1/bateaux/b3'], {'immatriculation': null});

    // Bateau associé à un autre téléphone : « Associer ce téléphone ».
    await tester.tap(find.byType(BackButton));
    await tester.pumpAndSettle();
    await voir(tester, 'boat-b2');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('boat-b2')));
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(
      find.byKey(const Key('boat-associate')),
      200,
      scrollable: find.byType(Scrollable).hitTestable().first,
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('boat-associate')));
    await tester.pumpAndSettle();
    expect(serveur.appels, contains('PUT /v1/bateaux/b2/telephone'));
    expect(find.byKey(const Key('boat-associate')), findsNothing);
  });

  testWidgets('« Supprimer le bateau » : confirmation, puis seconde '
      'confirmation avec des navigations (RG-BAT-07, D-297)', (tester) async {
    final (serveur, _) = await ouvrir(tester, const Locale('fr', 'FR'));
    serveur.navigationsDuBateau.add('b1');
    await parametres(tester);

    Future<void> ouvrirFiche(String id) async {
      await voir(tester, 'boat-$id');
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(Key('boat-$id')));
      await tester.pumpAndSettle();
      await tester.scrollUntilVisible(
        find.byKey(const Key('boat-delete')),
        200,
        scrollable: find.byType(Scrollable).hitTestable().first,
      );
      await tester.pumpAndSettle();
    }

    // Sans navigation : une confirmation, annulable.
    await ouvrirFiche('b2');
    await tester.tap(find.byKey(const Key('boat-delete')));
    await tester.pumpAndSettle();
    expect(find.text('Supprimer ce bateau ?'), findsOneWidget);
    await tester.tap(find.text('Annuler'));
    await tester.pumpAndSettle();
    expect(serveur.bateauxSupprimes, isEmpty);
    await tester.tap(find.byKey(const Key('boat-delete')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('boat-delete-confirm')));
    await tester.pumpAndSettle();
    expect(serveur.bateauxSupprimes, {'b2'});
    expect(find.text('Bateau supprimé.'), findsOneWidget);
    expect(find.byKey(const Key('boat-b2')), findsNothing);

    // Avec navigations : le serveur demande une seconde confirmation.
    await ouvrirFiche('b1');
    await tester.tap(find.byKey(const Key('boat-delete')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('boat-delete-confirm')));
    await tester.pumpAndSettle();
    expect(find.text('Supprimer aussi ses navigations ?'), findsOneWidget);
    expect(find.textContaining('2 navigation(s)'), findsOneWidget);
    expect(serveur.bateauxSupprimes, {'b2'});
    await tester.tap(find.byKey(const Key('boat-delete-confirm')));
    await tester.pumpAndSettle();
    expect(serveur.bateauxSupprimes, {'b1', 'b2'});
    expect(serveur.appels, contains('DELETE /v1/bateaux/b1'));
  });

  testWidgets('menu ⋮ en anglais : plus de « My account » (D-252)', (
    tester,
  ) async {
    await ouvrir(tester, const Locale('en', 'US'));
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    expect(find.text('My account'), findsNothing);
    expect(find.text('Settings'), findsOneWidget);
    // « Supprimer mon compte » reste aussi dans « Assistance ».
    await tester.tap(find.text('Help'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('assistance-delete-account')), findsOneWidget);
  });
}
