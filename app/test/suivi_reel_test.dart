import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/dashboard.dart' show SeaMap;
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show setPhone;

/// Vue ami de la vraie application, sur Android et iPhone (RG-IOS-05,
/// RG-AND-09, D-143).
void main() {
  late FauxServeurNautiLink serveur;

  setUp(() {
    SharedPreferences.setMockInitialValues({});
    serveur = FauxServeurNautiLink()..navigationEnCours = false;
    SeaMap.tilesEnabled = false; // aucun accès réseau pendant les essais
  });

  Future<void> attendre(WidgetTester tester) async {
    for (var i = 0; i < 6; i++) {
      await tester.pump(const Duration(milliseconds: 300));
    }
  }

  for (final plateforme in ['android', 'ios']) {
    testWidgets(
      'navigations des amis dans « Navigations enregistrées », page avec carte, journal, alerte SOS, mise à jour ($plateforme)',
      (tester) async {
        setPhone(tester);
        final session = await tester.runAsync(StockageSession.ouvrir);
        await tester.pumpWidget(
          NautiLinkApp(
            depot: serveur.depot(
              session!,
              BaseMemoire(),
              plateforme: plateforme,
            ),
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
        await tester.tap(find.text('Se connecter'));
        await tester.pumpAndSettle();

        await tester.tap(find.text('Navigations enregistrées'));
        await attendre(tester);
        // Navigations des amis sous les miennes, filtrables (D-234) ; seul
        // le premier log (bateau du navigateur) est ouvert (D-246).
        expect(find.text('Mistral — Glénan'), findsNothing);
        // Filtre « Mes amis en mer » : les logs des amis restent fermés.
        await tester.tap(find.widgetWithText(ChoiceChip, 'Mes amis en mer'));
        await attendre(tester);
        expect(find.text('Mistral — Glénan'), findsNothing);
        await tester.tap(find.text('Toutes'));
        await attendre(tester);
        await tester.tap(find.text('Log de nav de Mistral'));
        await attendre(tester);
        expect(find.text('Mistral — Glénan'), findsOneWidget);
        // Filtre « Mes amis en mer » : le log ouvert à la main le reste.
        await tester.tap(find.widgetWithText(ChoiceChip, 'Mes amis en mer'));
        await attendre(tester);
        expect(find.text('Mistral — Glénan'), findsOneWidget);
        // Filtre « Comme navigateur » : la navigation suivie disparaît.
        await tester.tap(find.text('Comme navigateur'));
        await attendre(tester);
        expect(find.text('Mistral — Glénan'), findsNothing);
        await tester.tap(find.text('Toutes'));
        await attendre(tester);
        // Un deuxième appui sur le titre ferme le log, un troisième le rouvre.
        await tester.tap(find.text('Log de nav de Mistral'));
        await attendre(tester);
        expect(find.text('Mistral — Glénan'), findsNothing);
        await tester.tap(find.text('Log de nav de Mistral'));
        await attendre(tester);

        await tester.tap(find.text('Mistral — Glénan'));
        await attendre(tester);
        expect(find.byKey(const Key('follow-live')), findsOneWidget);
        expect(find.text('Navigateur : Yann'), findsOneWidget);
        expect(find.text('Lieu de départ : Concarneau'), findsOneWidget);
        expect(find.byKey(const Key('follow-map')), findsOneWidget);
        expect(find.text('Alertes SOS de la navigation'), findsOneWidget);
        expect(find.textContaining('Voie d\'eau'), findsOneWidget);
        expect(find.text('Fiche du bateau'), findsOneWidget);
        // D-176, D-186 : une seule liste « Amis » ; RG-NAV-29 : mention des
        // fonds de carte.
        expect(find.text('Amis (2)'), findsOneWidget);
        expect(find.byKey(const Key('map-attribution')), findsOneWidget);
        expect(find.textContaining('Photo'), findsWidgets);

        // Nouvelle position reçue par le serveur : relue sans recharger.
        serveur.journalSuivi.add({
          '_rang': 3,
          'id': 'e3',
          'type': 'position_automatique',
          'heureAcquisition': '2026-11-26T10:00:00+01:00',
          'position': {
            'latitude': 47.75,
            'longitude': -3.98,
            'heureAcquisition': '2026-11-26T10:00:00+01:00',
          },
        });
        await tester.pump(const Duration(seconds: 31));
        await attendre(tester);
        expect(find.textContaining('47.75000, -3.98000'), findsOneWidget);
        expect(
          serveur.adresses.any(
            (u) =>
                u.path.endsWith('/s1/evenements') &&
                u.queryParameters['depuis'] == '2',
          ),
          isTrue,
        );
        // Lecture seule : aucun envoi vers le serveur.
        expect(
          serveur.appels.where(
            (a) => a.contains('/s1') && !a.startsWith('GET'),
          ),
          isEmpty,
        );
      },
    );
  }
}
