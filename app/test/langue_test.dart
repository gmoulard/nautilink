import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/compte.dart' show SettingsScreen;
import 'package:nautilink/screens/langue.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show setPhone;

/// Langue de l'application : celle du téléphone par défaut, changeable dans
/// les paramètres, gardée par le compte pour les messages envoyés (RG-PRM-03,
/// RG-PRM-04).
void main() {
  testWidgets(
    'téléphone en anglais, puis français choisi dans « Paramètres » (RG-PRM-03)',
    (tester) async {
      SharedPreferences.setMockInitialValues({
        // Téléphone qui a déjà porté un compte : écran de connexion (RG-CPT-18).
        'nautilink.compteEmail': 'ancien@exemple.fr',
      });
      FlutterSecureStorage.setMockInitialValues({});
      tester.platformDispatcher.localeTestValue = const Locale('en', 'US');
      tester.platformDispatcher.localesTestValue = const [Locale('en', 'US')];
      addTearDown(tester.platformDispatcher.clearAllTestValues);
      final serveur = FauxServeurNautiLink()..navigationEnCours = false;
      setPhone(tester);
      final session = await tester.runAsync(StockageSession.ouvrir);
      await tester.pumpWidget(
        NautiLinkApp(
          depot: serveur.depot(session!, BaseMemoire()),
          langueDuTelephone: true,
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Sign in'), findsWidgets);
      await tester.enterText(
        find.byKey(const Key('login-email')),
        'marin@example.org',
      );
      await tester.enterText(
        find.byKey(const Key('login-password')),
        'secret123',
      );
      await tester.tap(find.widgetWithText(FilledButton, 'Sign in'));
      await tester.pumpAndSettle();
      await tester.tap(find.byType(PopupMenuButton<String>));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Settings'));
      await tester.pumpAndSettle();
      // « Langue » en dernier : deux drapeaux, l'anglais entouré (D-255).
      await tester.scrollUntilVisible(
        find.byKey(const Key('language-fr')),
        300,
        scrollable: find
            .descendant(
              of: find.byType(SettingsScreen),
              matching: find.byType(Scrollable),
            )
            .first,
      );
      expect(
        tester.getSemantics(find.byKey(const Key('language-en'))),
        isSemantics(isButton: true, isSelected: true, label: 'English'),
      );
      await tester.ensureVisible(find.byKey(const Key('language-fr')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('language-fr')));
      await tester.pumpAndSettle();
      expect(find.text('Paramètres'), findsOneWidget);
      expect(session.langue, 'fr');
      expect(serveur.corps['PATCH /v1/compte'], {'langue': 'fr'});
    },
  );

  testWidgets(
    'téléphone en français, anglais choisi sur l\'écran de connexion puis envoyé au compte (RG-PRM-03, D-238)',
    (tester) async {
      SharedPreferences.setMockInitialValues({
        // Téléphone qui a déjà porté un compte : écran de connexion (RG-CPT-18).
        'nautilink.compteEmail': 'ancien@exemple.fr',
      });
      FlutterSecureStorage.setMockInitialValues({});
      tester.platformDispatcher.localeTestValue = const Locale('fr', 'FR');
      tester.platformDispatcher.localesTestValue = const [Locale('fr', 'FR')];
      addTearDown(tester.platformDispatcher.clearAllTestValues);
      final serveur = FauxServeurNautiLink()..navigationEnCours = false;
      setPhone(tester);
      final session = await tester.runAsync(StockageSession.ouvrir);
      await tester.pumpWidget(
        NautiLinkApp(
          depot: serveur.depot(session!, BaseMemoire()),
          langueDuTelephone: true,
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('login-language')), findsOneWidget);
      await tester.tap(find.byKey(const Key('language-en')));
      await tester.pumpAndSettle();
      // Écran de connexion en anglais, rien envoyé tant qu'il n'y a pas de session.
      expect(find.widgetWithText(FilledButton, 'Sign in'), findsOneWidget);
      expect(session.langue, 'en');
      expect(serveur.corps.containsKey('PATCH /v1/compte'), isFalse);
      await tester.enterText(
        find.byKey(const Key('login-email')),
        'marin@example.org',
      );
      await tester.enterText(
        find.byKey(const Key('login-password')),
        'secret123',
      );
      await tester.tap(find.widgetWithText(FilledButton, 'Sign in'));
      await tester.pumpAndSettle();
      // Le compte (en français sur le serveur) reçoit la langue choisie.
      expect(serveur.corps['PATCH /v1/compte'], {'langue': 'en'});
      // Même réglage dans « Settings ».
      await tester.tap(find.byType(PopupMenuButton<String>));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Settings'));
      await tester.pumpAndSettle();
      expect(find.widgetWithText(AppBar, 'Settings'), findsOneWidget);
    },
  );

  test('langue inconnue du téléphone : anglais par défaut (D-255, D-356)', () {
    expect(langueParDefaut('fr'), 'fr');
    expect(langueParDefaut('en'), 'en');
    expect(langueParDefaut('es'), 'es');
    expect(langueParDefaut('it'), 'it');
    expect(langueParDefaut('de'), 'de');
    expect(langueParDefaut('pt'), 'en');
    expect(langueParDefaut(null), 'en');
  });

  for (final (nom, locale, bouton, code, libelle) in const [
    ('allemand', Locale('de', 'DE'), 'Anmelden', 'de', 'Deutsch'),
    ('portugais', Locale('pt', 'PT'), 'Sign in', 'en', 'English'),
  ]) {
    testWidgets(
      'téléphone en $nom : application en « $libelle » (D-255, D-356)',
      (tester) async {
        SharedPreferences.setMockInitialValues({
          // Téléphone qui a déjà porté un compte : écran de connexion (RG-CPT-18).
          'nautilink.compteEmail': 'ancien@exemple.fr',
        });
        FlutterSecureStorage.setMockInitialValues({});
        tester.platformDispatcher.localeTestValue = locale;
        tester.platformDispatcher.localesTestValue = [locale];
        addTearDown(tester.platformDispatcher.clearAllTestValues);
        final serveur = FauxServeurNautiLink()..navigationEnCours = false;
        setPhone(tester);
        final session = await tester.runAsync(StockageSession.ouvrir);
        await tester.pumpWidget(
          NautiLinkApp(
            depot: serveur.depot(session!, BaseMemoire()),
            langueDuTelephone: true,
          ),
        );
        await tester.pumpAndSettle();
        expect(find.widgetWithText(FilledButton, bouton), findsOneWidget);
        expect(
          tester.getSemantics(find.byKey(Key('language-$code'))),
          isSemantics(isButton: true, isSelected: true, label: libelle),
        );
      },
    );
  }
}
