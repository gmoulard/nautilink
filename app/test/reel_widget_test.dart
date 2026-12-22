import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';

void setPhone(WidgetTester tester) {
  tester.view.physicalSize = const Size(1080, 2400);
  tester.view.devicePixelRatio = 2.5;
  addTearDown(tester.view.reset);
}

Future<void> reveal(WidgetTester tester, Finder finder) async {
  // La liste de l'écran du dessus : les écrans précédents restent dans l'arbre.
  final list = find.byType(Scrollable).hitTestable().first;
  await tester.scrollUntilVisible(finder, 200, scrollable: list);
  await tester.pumpAndSettle();
}

/// Comme [reveal], dans l'écran de détail d'une navigation : la liste est
/// déplacée sans glisser, la carte, au milieu, gardant les gestes pour elle.
Future<void> revealDetail(WidgetTester tester, Finder finder) async {
  final position = tester
      .state<ScrollableState>(
        find
            .descendant(
              of: find.byKey(const Key('detail')),
              matching: find.byType(Scrollable),
            )
            .first,
      )
      .position;
  position.jumpTo(0);
  await tester.pump();
  while (finder.evaluate().isEmpty &&
      position.pixels < position.maxScrollExtent) {
    position.jumpTo(position.pixels + 200);
    await tester.pump();
  }
  await tester.ensureVisible(finder.first);
  await tester.pumpAndSettle();
}

/// Touche l'en-tête de la carte d'une navigation dans « Log de nav » : la
/// carte du téléphone ne montre pas le nom (D-22dec26-12:20-1).
Future<void> ouvrirCarte(WidgetTester tester, String id) async {
  final carte = find.byKey(Key('carte-log-$id'));
  if (carte.hitTestable().evaluate().isEmpty) await reveal(tester, carte);
  await tester.tap(
    find.descendant(of: carte, matching: find.byType(ListTile)),
  );
  await tester.pumpAndSettle();
}

Future<void> tapText(WidgetTester tester, String text) async {
  final f = find.text(text).hitTestable();
  if (f.evaluate().isEmpty) await reveal(tester, find.text(text));
  await tester.tap(find.text(text).hitTestable().first);
  await tester.pumpAndSettle();
}

void main() {
  late FauxServeurNautiLink serveur;

  setUp(() {
    SharedPreferences.setMockInitialValues({
      // Téléphone qui a déjà porté un compte : écran de connexion (RG-CPT-18).
      'nautilink.compteEmail': 'ancien@exemple.fr',
    });
    FlutterSecureStorage.setMockInitialValues({});
    serveur = FauxServeurNautiLink();
  });

  Future<void> ouvrir(WidgetTester tester) async {
    setPhone(tester);
    final session = await tester.runAsync(StockageSession.ouvrir);
    await tester.pumpWidget(
      NautiLinkApp(depot: serveur.depot(session!, BaseMemoire())),
    );
    await tester.pumpAndSettle();
  }

  testWidgets(
    'vraie application : connexion, Google et Apple désactivés, accueil branché sur le serveur',
    (tester) async {
      await ouvrir(tester);
      expect(find.text('Connexion'), findsWidgets);
      // RG-CPT-07, D-178 : plus de bandeau, le lien « Version bêta » du pied
      // de page ; bandeau photo du bateau en haut de la connexion.
      expect(find.text('Version bêta'), findsOneWidget);
      expect(find.byKey(const Key('footer-beta')), findsOneWidget);
      expect(find.byKey(const Key('bandeau-photo')), findsOneWidget);
      await tester.ensureVisible(find.byKey(const Key('footer-beta')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('footer-beta')));
      await tester.pumpAndSettle();
      expect(find.text('Avertissement bêta'), findsOneWidget);
      Navigator.of(tester.element(find.text('Avertissement bêta'))).pop();
      await tester.pumpAndSettle();
      final google = tester.widget<OutlinedButton>(
        find.widgetWithText(OutlinedButton, 'Continuer avec Google'),
      );
      final apple = tester.widget<OutlinedButton>(
        find.widgetWithText(OutlinedButton, 'Continuer avec Apple'),
      );
      expect(google.onPressed, isNull);
      expect(apple.onPressed, isNull);
      // Connexion par l'e-mail ou par le nom du compte (RG-CPT-16, D-251).
      expect(find.text('E-mail ou nom'), findsOneWidget);

      await tester.enterText(
        find.byKey(const Key('login-email')),
        'marin@example.org',
      );
      await tester.enterText(find.byKey(const Key('login-password')), 'faux');
      await tapText(tester, 'Se connecter');
      expect(
        find.text('Adresse e-mail ou mot de passe incorrect.'),
        findsOneWidget,
      );

      await tester.enterText(
        find.byKey(const Key('login-password')),
        'secret123',
      );
      await tapText(tester, 'Se connecter');
      expect(find.text('Démarrer navigation'), findsOneWidget);
      expect(find.text('Navigation en cours : Alizé — Houat'), findsOneWidget);
      // Accueil : « Version gratuite » seulement ; détail sur « Quota et
      // abonnement » (RG-ECO-10, D-131).
      await tester.scrollUntilVisible(
        find.text('Version gratuite'),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      expect(find.text('Version gratuite'), findsOneWidget);
      expect(find.text('SOS - Mayday'), findsOneWidget);
      // D-225 : « PAN - Incident » seulement pendant une navigation.
      expect(find.text('PAN - Incident'), findsNothing);
      expect(find.text('Mémo sécurité en mer'), findsOneWidget);
      // Une navigation est en cours sur le compte, inconnue de ce téléphone :
      // il peut en démarrer une autre, sur un autre bateau (D-177, RG-NAV-39).
      expect(
        tester
            .widget<ButtonStyleButton>(
              find.ancestor(
                of: find.text('Démarrer navigation'),
                matching: find.bySubtype<ButtonStyleButton>(),
              ),
            )
            .onPressed,
        isNotNull,
      );

      await tapText(tester, 'Log de nav');
      expect(find.byKey(const Key('carte-log-n0')), findsOneWidget);
    },
  );

  testWidgets(
    'hors connexion à l\'ouverture : session gardée, accueil sur les données locales (RG-COM-06)',
    (tester) async {
      await ouvrir(tester);
      await tester.enterText(
        find.byKey(const Key('login-email')),
        'marin@example.org',
      );
      await tester.enterText(
        find.byKey(const Key('login-password')),
        'secret123',
      );
      await tapText(tester, 'Se connecter');
      expect(find.text('Navigation en cours : Alizé — Houat'), findsOneWidget);

      serveur.coupe = true;
      // Accueil tiré vers le bas : actualisation sans réseau.
      await tester.drag(find.text('Démarrer navigation'), const Offset(0, 400));
      await tester.pumpAndSettle();
      expect(
        find.textContaining('Hors connexion · données du'),
        findsOneWidget,
      );
      expect(find.text('Navigation en cours : Alizé — Houat'), findsOneWidget);

      await tapText(tester, 'Log de nav');
      expect(
        find.textContaining('Hors connexion : dernière liste reçue le'),
        findsOneWidget,
      );
      await ouvrirCarte(tester, 'n0');
      expect(
        find.text(
          'La page de la navigation sera disponible au retour de la connexion.',
        ),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'création du compte : bouton actif seulement une fois l\'avertissement accepté (RG-CPT-06)',
    (tester) async {
      await ouvrir(tester);
      await tapText(tester, 'Créer un compte');
      expect(find.text('Version bêta et responsabilité'), findsOneWidget);
      await tester.enterText(find.byKey(const Key('account-name')), 'Marin');
      await tester.enterText(
        find.byKey(const Key('account-email')),
        'marin@example.org',
      );
      await tester.enterText(
        find.byKey(const Key('account-password')),
        'secret123',
      );
      await reveal(tester, find.text('Créer mon compte'));
      final bouton = find.widgetWithText(FilledButton, 'Créer mon compte');
      expect(tester.widget<FilledButton>(bouton).onPressed, isNull);
      await tapText(tester, 'J\'ai lu et j\'accepte cet avertissement');
      expect(tester.widget<FilledButton>(bouton).onPressed, isNotNull);
      await tapText(tester, 'Créer mon compte');
      expect(find.text('Démarrer navigation'), findsOneWidget);
      // Adresse pas encore confirmée (RG-CPT-09).
      expect(
        find.textContaining(
          'Confirmez votre adresse e-mail (marin@example.org)',
        ),
        findsOneWidget,
      );
      await tapText(tester, 'Recevoir un nouveau lien');
      expect(find.text('Lien envoyé.'), findsOneWidget);
    },
  );

  testWidgets(
    '« Mot de passe oublié ? » (RG-CPT-10) et avertissement changé (428)',
    (tester) async {
      await ouvrir(tester);
      await tester.enterText(
        find.byKey(const Key('login-email')),
        'marin@example.org',
      );
      expect(find.byKey(const Key('login-google-reminder')), findsOneWidget);
      await tapText(tester, 'Mot de passe oublié ?');
      expect(
        find.byKey(const Key('forgot-google-reminder')),
        findsOneWidget,
      );
      await tapText(tester, 'Recevoir le lien');
      expect(find.byKey(const Key('forgot-sent')), findsOneWidget);
      expect(serveur.corps['POST /v1/compte/mot-de-passe/oubli'], {
        'email': 'marin@example.org',
      });
      await tester.tap(find.byType(BackButton));
      await tester.pumpAndSettle();

      serveur
        ..avertissementChange = true
        ..avertissement = '2027-01-01';
      await tester.enterText(
        find.byKey(const Key('login-password')),
        'secret123',
      );
      await tapText(tester, 'Se connecter');
      expect(
        find.text(
          'L\'avertissement a changé : lisez-le et acceptez-le pour continuer.',
        ),
        findsOneWidget,
      );
      await tapText(tester, 'J\'ai lu et j\'accepte cet avertissement');
      await tapText(tester, 'Continuer');
      expect(find.text('Démarrer navigation'), findsOneWidget);
      expect(
        (serveur.corps['POST /v1/sessions'] as Map)['avertissementVersion'],
        '2027-01-01',
      );
    },
  );

  testWidgets('déconnexion : retour à l\'écran de connexion', (tester) async {
    await ouvrir(tester);
    await tester.enterText(
      find.byKey(const Key('login-email')),
      'marin@example.org',
    );
    await tester.enterText(
      find.byKey(const Key('login-password')),
      'secret123',
    );
    await tapText(tester, 'Se connecter');
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    // Autres écrans du cahier des charges §5.5 (TODO-5.7).
    for (final m in [
      'Mes amis',
      'Paramètres',
      'Offre et abonnement',
      'Alertes SOS',
      // Carte publique de la couverture du réseau mobile (D-408).
      'Couverture réseau',
      'Assistance',
    ]) {
      expect(find.text(m), findsOneWidget);
    }
    // Plus de menu « Mes amis en mer » ni « Contacts » (D-234).
    expect(find.text('Mes amis en mer'), findsNothing);
    expect(find.text('Contacts'), findsNothing);
    await tapText(tester, 'Se déconnecter');
    expect(find.text('Se connecter'), findsOneWidget);
  });
}
