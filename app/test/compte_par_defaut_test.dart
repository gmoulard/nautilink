import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/compte.dart' show SettingsScreen;
import 'package:nautilink/screens/connexion.dart' show ConnexionScreen;
import 'package:nautilink/screens/navigation.dart' show SosDialog;
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show setPhone;

/// Compte par défaut, sans mot de passe (RG-CPT-18 à RG-CPT-25, D-265, D-266).
class FauxTrousseau implements Trousseau {
  final valeurs = <String, String>{};
  @override
  Future<String?> lire(String cle) async => valeurs[cle];
  @override
  Future<void> ecrire(String cle, String? valeur) async =>
      valeur == null ? valeurs.remove(cle) : valeurs[cle] = valeur;
}

void main() {
  late FauxServeurNautiLink serveur;
  late StockageSession session;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    FlutterSecureStorage.setMockInitialValues({});
    session = await StockageSession.ouvrir();
    serveur = FauxServeurNautiLink();
  });

  test('création d\'office : session ouverte, compte par défaut, nom à '
      'demander, libellé reçu (RG-CPT-18 à RG-CPT-20)', () async {
    final d = serveur.depot(session, BaseMemoire());
    await d.ouvrir();
    expect(d.etatSession, EtatSession.deconnecte);
    await d.creerCompteParDefaut();
    expect(d.etatSession, EtatSession.connecte);
    expect(serveur.corps['POST /v1/comptes/par-defaut'], {
      'avertissementVersion': '2026-11-24',
      'bateauId': isA<String>(),
    });
    expect(session.ouverte, isTrue);
    expect(session.compteParDefautAttendu, isFalse);
    expect(d.compteParDefaut, isTrue);
    expect(d.profil?.libelle, 'anonyme_042917');
    expect(d.nomADemander, isTrue);
    await d.nommerCompte('Marine', telephone: ' ');
    expect(serveur.corps['PATCH /v1/compte'], {'nom': 'Marine'});
    expect(d.nomADemander, isFalse);
  });

  test('premier lancement sans Internet : application ouverte, compte créé '
      'au retour du réseau, file en attente avant (D-266)', () async {
    final d = serveur.depot(session, BaseMemoire());
    await d.ouvrir();
    serveur.coupe = true;
    await d.creerCompteParDefaut();
    expect(d.etatSession, EtatSession.connecte);
    expect(d.compteEnAttente, isTrue);
    expect(d.compteParDefaut, isTrue);
    expect(session.compteParDefautAttendu, isTrue);

    // « Mon bateau » du téléphone : navigation démarrée sans compte (D-267).
    final bateau = (await d.bateauxDuTelephone()).single;
    expect(bateau.nom, 'Mon bateau');
    expect(bateau.id, session.bateauParDefautId);
    await d.demarrer(
      bateau: bateau,
      personnesABord: 1,
      personnesAlertees: const [],
      parametres: d.parametres,
    );

    // Rien ne part tant que le compte n'existe pas.
    final bilan = await d.file.envoyer();
    expect(bilan.joignable, isFalse);
    expect(bilan.restants, greaterThan(0));

    serveur.coupe = false;
    await d.actualiser();
    expect(d.compteEnAttente, isFalse);
    expect(session.ouverte, isTrue);
    expect(
      (serveur.corps['POST /v1/comptes/par-defaut'] as Map)['bateauId'],
      bateau.id,
    );
    expect(session.bateauParDefautId, isNull);
    // Le compte existe : la file part, démarrage compris.
    final apres = await d.file.envoyer();
    expect(apres.joignable, isTrue);
    expect(apres.restants, 0);
  });

  test('« Protéger mon compte » : même compte, limites levées ; adresse '
      'prise : erreur du lien de fusion (RG-CPT-22)', () async {
    final d = serveur.depot(session, BaseMemoire());
    await d.ouvrir();
    await d.creerCompteParDefaut();
    await expectLater(
      d.protegerCompte(email: 'pris@example.org', motDePasse: 'secret123'),
      throwsA(
        predicate(
          (e) => e.toString().contains('email_deja_utilise_lien_envoye'),
        ),
      ),
    );
    await d.protegerCompte(
      email: ' Marin@Example.org ',
      motDePasse: 'secret123',
    );
    expect(serveur.corps['POST /v1/compte/protection'], {
      'email': 'Marin@Example.org',
      'motDePasse': 'secret123',
    });
    expect(d.compteParDefaut, isFalse);
  });

  test('connexion à un autre compte : choix fusionner, le compte par défaut '
      'n\'est plus gardé (RG-CPT-23, RG-CPT-24)', () async {
    final d = serveur.depot(session, BaseMemoire());
    await d.ouvrir();
    await d.creerCompteParDefaut();
    final jeton = session.jetonAcces;
    serveur.parDefautVide = false;
    await d.connexion('marin@example.org', 'secret123');
    expect(serveur.absorptions.single, {
      'jetonCompteParDefaut': jeton,
      'garder': true,
    });
    expect(d.absorptionAChoisir, jeton);
    expect(session.parDefautGarde, isTrue);
    await d.choisirAbsorption('fusionner');
    expect(serveur.absorptions.last, {
      'jetonCompteParDefaut': jeton,
      'choix': 'fusionner',
    });
    expect(d.absorptionAChoisir, isNull);
    expect(session.parDefautGarde, isFalse);
  });

  test('un seul compte par défaut par téléphone : gardé de côté à la '
      'connexion, repris à la déconnexion (RG-CPT-23, D-289)', () async {
    final d = serveur.depot(session, BaseMemoire());
    await d.ouvrir();
    await d.creerCompteParDefaut();
    final acces = session.jetonAcces,
        renouvellement = session.jetonRenouvellement;
    // Vide : gardé sans question.
    await d.connexion('marin@example.org', 'secret123');
    expect(serveur.absorptions.single['garder'], isTrue);
    expect(d.absorptionAChoisir, isNull);
    expect(session.parDefautGarde, isTrue);
    expect(session.jetonAcces, isNot(acces));
    await d.deconnecter();
    expect(d.etatSession, EtatSession.connecte);
    expect(session.jetonAcces, acces);
    expect(session.jetonRenouvellement, renouvellement);
    expect(session.parDefautGarde, isFalse);
    expect(
      serveur.appels.where((a) => a == 'POST /v1/comptes/par-defaut'),
      hasLength(1),
    );
    // Avec des données : « Garder sur ce téléphone », rien n'est supprimé.
    serveur.parDefautVide = false;
    await d.connexion('marin@example.org', 'secret123');
    expect(d.absorptionAChoisir, acces);
    final avant = serveur.absorptions.length;
    await d.choisirAbsorption('garder');
    expect(serveur.absorptions, hasLength(avant));
    expect(session.parDefautGarde, isTrue);
    // « Continuer sans compte » reprend aussi ce compte.
    await d.creerCompteParDefaut();
    expect(session.jetonAcces, acces);
    expect(
      serveur.appels.where((a) => a == 'POST /v1/comptes/par-defaut'),
      hasLength(1),
    );
  });

  test(
    'suppression d\'un compte par défaut sans mot de passe (RG-CPT-25)',
    () async {
      final d = serveur.depot(session, BaseMemoire());
      await d.ouvrir();
      await d.creerCompteParDefaut();
      await d.supprimerCompte();
      expect(serveur.suppressions.single, isEmpty);
      expect(d.etatSession, EtatSession.deconnecte);
    },
  );

  test('trousseau de l\'iPhone : session retrouvée après une réinstallation '
      '(RG-CPT-19)', () async {
    final t = FauxTrousseau();
    final avant = StockageSession(
      await SharedPreferences.getInstance(),
      trousseau: t,
    );
    await avant.enregistrer({'jetonAcces': 'A9', 'jetonRenouvellement': 'R9'});
    await avant.retenirCompte('par-defaut:anonyme_042917');

    SharedPreferences.setMockInitialValues({});

    FlutterSecureStorage.setMockInitialValues({});
    final apres = StockageSession(
      await SharedPreferences.getInstance(),
      trousseau: t,
    );
    expect(apres.ouverte, isFalse);
    await apres.retrouverDuTrousseau();
    expect(apres.ouverte, isTrue);
    expect(apres.jetonAcces, 'A9');
    expect(apres.compteEmail, 'par-defaut:anonyme_042917');
  });

  test('Android : jetons dans le Keystore, repris des préférences après '
      'la mise à jour (D-432, TODO-5.120)', () async {
    SharedPreferences.setMockInitialValues({
      'nautilink.jetonAcces': 'a1',
      'nautilink.jetonRenouvellement': 'r1',
    });
    FlutterSecureStorage.setMockInitialValues({});
    final p = await SharedPreferences.getInstance();
    final k = FauxTrousseau();
    final s = StockageSession(p, keystore: k);
    await s.chargerDuKeystore();
    expect(s.ouverte, isTrue);
    expect(s.jetonAcces, 'a1');
    expect(p.getString('nautilink.jetonAcces'), isNull);
    expect(k.valeurs['nautilink.jetonRenouvellement'], 'r1');
    await s.enregistrer({'jetonAcces': 'a2', 'jetonRenouvellement': 'r2'});
    expect(p.getString('nautilink.jetonAcces'), isNull);
    final apres = StockageSession(p, keystore: k);
    await apres.chargerDuKeystore();
    expect(apres.jetonAcces, 'a2');
    await apres.effacer();
    expect(k.valeurs, isEmpty);
  });

  test('secret du téléphone tiré une fois, gardé dans le coffre '
      '(TODO-5.119)', () async {
    final c = FauxTrousseau();
    final s = StockageSession(await SharedPreferences.getInstance(), coffre: c);
    final secret = await s.secretAppareil();
    expect(secret, isNotNull);
    expect(secret!.length, greaterThanOrEqualTo(43));
    expect(await s.secretAppareil(), secret);
    expect(c.valeurs.values, contains(secret));
    expect(
      await StockageSession(await SharedPreferences.getInstance())
          .secretAppareil(),
      isNull,
    );
  });

  testWidgets('premier lancement : avertissement, compte créé d\'office, '
      'bandeau « Protéger mon compte » (RG-CPT-18, RG-CPT-22)', (tester) async {
    setPhone(tester);
    final s = await tester.runAsync(StockageSession.ouvrir);
    await tester.pumpWidget(
      NautiLinkApp(depot: serveur.depot(s!, BaseMemoire())),
    );
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('first-sign-in')), findsOneWidget);
    expect(find.byKey(const Key('login-email')), findsNothing);
    await tester.scrollUntilVisible(
      find.byKey(const Key('first-continue')),
      300,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.tap(find.byKey(const Key('first-accept')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('first-continue')));
    await tester.pumpAndSettle();
    expect(serveur.appels, contains('POST /v1/comptes/par-defaut'));
    // Accueil : ni bandeau du compte sans mot de passe, ni demande de
    // confirmer l'adresse (D-283).
    expect(find.byKey(const Key('default-account-banner')), findsNothing);
    expect(find.textContaining('Confirmez votre adresse e-mail'), findsNothing);
    expect(find.text('Recevoir un nouveau lien'), findsNothing);
    // Compte par défaut encore sans nom : ni nom du navigateur ni
    // identifiant du compte dans le pied de page (D-287).
    await tester.scrollUntilVisible(
      find.byKey(const Key('footer-memo')),
      300,
      scrollable: find.byType(Scrollable).first,
    );
    expect(find.byKey(const Key('footer-navigator')), findsNothing);
    expect(find.textContaining('Compte :'), findsNothing);
    // Le bandeau reste dans « Paramètres » (RG-CPT-22).
    tester
        .state<NavigatorState>(find.byType(Navigator).first)
        .push(MaterialPageRoute(builder: (_) => const SettingsScreen()));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('default-account-banner')), findsOneWidget);
    expect(
      find.text(
        'Compte sans mot de passe : perdu si vous changez de téléphone.',
      ),
      findsOneWidget,
    );
    expect(find.text('Protéger mon compte'), findsOneWidget);

    // Limite des 20 e-mails du jour atteinte : signalée dans le bandeau
    // (RG-CPT-21).
    serveur.emailsRestants = 0;
    await tester.runAsync(
      DepotScope.of(
        tester.element(find.byKey(const Key('default-account-banner'))),
      ).actualiser,
    );
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('emails-limit-banner')), findsOneWidget);
    expect(
      find.textContaining('Limite de 20 e-mails par jour atteinte'),
      findsOneWidget,
    );
    // Sans SMS sur ce téléphone (iPhone, RG-IOS-02) : pas de phrase sur les SMS.
    expect(
      find.descendant(
        of: find.byKey(const Key('emails-limit-banner')),
        matching: find.textContaining('SMS'),
      ),
      findsNothing,
    );
    expect(find.text('Protéger mon compte'), findsOneWidget);
  });

  testWidgets('compte par défaut perdu : avertissement de nouveau, pas la '
      'connexion (RG-CPT-18, D-279)', (tester) async {
    setPhone(tester);
    final s = await tester.runAsync(StockageSession.ouvrir);
    await tester.runAsync(() => s!.retenirCompte('par-defaut:anonyme_042917'));
    await tester.pumpWidget(
      NautiLinkApp(depot: serveur.depot(s!, BaseMemoire())),
    );
    await tester.pumpAndSettle();
    // Écran du premier lancement (case d'acceptation plus bas, hors écran).
    expect(find.byKey(const Key('first-sign-in')), findsOneWidget);
    expect(find.byKey(const Key('login-email')), findsNothing);
  });

  testWidgets('compte protégé déjà ouvert : connexion avec « Continuer sans '
      'compte », qui mène à l\'avertissement (D-279)', (tester) async {
    setPhone(tester);
    final s = await tester.runAsync(StockageSession.ouvrir);
    await tester.runAsync(() => s!.retenirCompte('marin@example.org'));
    await tester.pumpWidget(
      NautiLinkApp(depot: serveur.depot(s!, BaseMemoire())),
    );
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('login-email')), findsOneWidget);
    final bouton = find.byKey(const Key('login-without-password'));
    await tester.scrollUntilVisible(
      bouton,
      300,
      scrollable: find.byType(Scrollable).first,
    );
    expect(find.text('Continuer sans compte'), findsOneWidget);
    await tester.tap(bouton);
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(
      find.byKey(const Key('first-continue')),
      300,
      scrollable: find.byType(Scrollable).last,
    );
    await tester.tap(find.byKey(const Key('first-accept')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('first-continue')));
    await tester.pumpAndSettle();
    expect(serveur.appels, contains('POST /v1/comptes/par-defaut'));
    expect(find.byKey(const Key('home-memo')), findsOneWidget);
    expect(find.byKey(const Key('first-accept')), findsNothing);
  });

  testWidgets('compte sans mot de passe : « Se connecter » à la place de '
      '« Se déconnecter », vers la connexion (RG-CPT-22, D-293)', (
    tester,
  ) async {
    setPhone(tester);
    final s = await tester.runAsync(StockageSession.ouvrir);
    final d = serveur.depot(s!, BaseMemoire());
    await tester.runAsync(() async {
      await d.ouvrir();
      await d.creerCompteParDefaut();
    });
    await tester.pumpWidget(NautiLinkApp(depot: d));
    await tester.pumpAndSettle();
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    expect(find.text('Se déconnecter'), findsNothing);
    expect(find.text('Créer un compte'), findsNothing);
    await tester.tap(find.text('Se connecter'));
    await tester.pumpAndSettle();
    expect(find.byType(ConnexionScreen), findsOneWidget);
    expect(find.byKey(const Key('protect-email')), findsNothing);
  });

  testWidgets('SOS d\'un compte sans nom : champ « Votre nom » facultatif '
      '(RG-CPT-20, D-266)', (tester) async {
    String? nom;
    String? probleme;
    await tester.pumpWidget(
      MaterialApp(
        locale: const Locale('fr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Builder(
          builder: (context) => TextButton(
            onPressed: () async => probleme = await showDialog<String>(
              context: context,
              builder: (_) => SosDialog(surNom: (v) => nom = v),
            ),
            child: const Text('ouvrir'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('ouvrir'));
    await tester.pumpAndSettle();
    expect(find.text('Votre nom (facultatif)'), findsOneWidget);
    await tester.enterText(find.byKey(const Key('sos-name')), ' Marine ');
    await tester.tap(find.byType(FilledButton));
    await tester.pumpAndSettle();
    expect(nom, 'Marine');
    expect(probleme, '');
  });
}
