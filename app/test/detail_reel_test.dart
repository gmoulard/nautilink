import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/medias.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/dashboard.dart' show SeaMap;
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show reveal, revealDetail, setPhone, tapText;

/// Écran de détail d'une navigation en lecture seule et son écran
/// « Modification » (RG-NAV-41, D-200 ; bateau : D-199).
void main() {
  late FauxServeurNautiLink serveur;

  setUp(() {
    SharedPreferences.setMockInitialValues({
      // Téléphone qui a déjà porté un compte : écran de connexion (RG-CPT-18).
      'nautilink.compteEmail': 'ancien@exemple.fr',
    });
    FlutterSecureStorage.setMockInitialValues({});
    serveur = FauxServeurNautiLink();
    SeaMap.tilesEnabled = false;
  });

  Future<void> ouvrirListe(WidgetTester tester, {Medias? medias}) async {
    setPhone(tester);
    final session = await tester.runAsync(StockageSession.ouvrir);
    await tester.pumpWidget(
      NautiLinkApp(
        depot: serveur.depot(session!, BaseMemoire(), medias: medias),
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
    await tapText(tester, 'Se connecter');
    await tapText(tester, 'Log de nav');
  }

  Future<void> toucher(WidgetTester tester, Key cle) async {
    // La liste du détail, déplacée sans glisser : la carte, au centre,
    // garde les gestes pour elle.
    final detail = find.byKey(const Key('detail'));
    if (detail.hitTestable().evaluate().isNotEmpty) {
      final position = tester
          .state<ScrollableState>(
            find
                .descendant(of: detail, matching: find.byType(Scrollable))
                .first,
          )
          .position;
      while (find.byKey(cle).evaluate().isEmpty &&
          position.pixels < position.maxScrollExtent) {
        position.jumpTo(position.pixels + 200);
        await tester.pump();
      }
      await tester.ensureVisible(find.byKey(cle));
      await tester.pumpAndSettle();
    } else {
      await reveal(tester, find.byKey(cle));
    }
    await tester.tap(find.byKey(cle));
    await tester.pumpAndSettle();
  }

  testWidgets(
    'navigation terminée : détail en lecture seule, informations en gras, « Modification »',
    (tester) async {
      await ouvrirListe(tester);
      await tapText(tester, 'Alizé — Belle-Île');
      // Écran de l'application, pas de page Web (RG-NAV-41).
      expect(find.byKey(const Key('detail')), findsOneWidget);
      expect(find.byKey(const Key('detail-title')), findsOneWidget);
      final valeurs = <String>[];
      for (final w in tester.widgetList<Text>(find.byType(Text))) {
        for (final s in (w.textSpan as TextSpan?)?.children ?? const []) {
          if (s is TextSpan && s.style?.fontWeight == FontWeight.w700) {
            valeurs.add(s.text ?? '');
          }
        }
      }
      expect(valeurs, containsAll(['1', 'Alizé', '2', 'Marin', 'Belle-Île']));
      // Rubriques dans l'ordre de la page du Web (RG-WEB-12, D-414).
      expect(find.text('Informations'), findsOneWidget);
      expect(find.text('Carte'), findsOneWidget);
      expect(
        tester.getTopLeft(find.text('Informations')).dy,
        lessThan(tester.getTopLeft(find.text('Carte')).dy),
      );
      await revealDetail(tester, find.text('Dauphins par le travers'));
      expect(find.text('Dauphins par le travers'), findsWidgets);
      // « SMS envoyés par NautiLink » (RG-SMS-14).
      await revealDetail(tester, find.byKey(const Key('detail-sms-serveur')));
      expect(find.text('SMS envoyés par NautiLink'), findsOneWidget);
      expect(
        find.textContaining('Claire (+33612345678) · Reçu'),
        findsOneWidget,
      );
      // Lecture seule : aucun champ de saisie sur l'écran de détail.
      expect(find.byType(TextField), findsNothing);

      await toucher(tester, const Key('detail-edit'));
      expect(find.text('Modification de la navigation'), findsOneWidget);
      await tester.enterText(
        find.byKey(const Key('detail-name')),
        'Sortie à Belle-Île',
      );
      await reveal(tester, find.byKey(const Key('detail-boat')));
      await tester.tap(find.byKey(const Key('detail-boat')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Petit Pingouin').last);
      await tester.pumpAndSettle();
      await toucher(tester, const Key('detail-save'));
      expect(serveur.modificationsN0, [
        {'nom': 'Sortie à Belle-Île', 'bateauId': 'b2'},
      ]);
      expect(find.text('Modifications enregistrées.'), findsOneWidget);

      // Texte d'une note du journal (RG-JRN-06).
      await toucher(tester, const Key('detail-event-note0'));
      await tester.tap(find.text('Modifier'));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.byKey(const Key('detail-event-text')),
        'Dauphins et fous de Bassan',
      );
      await tester.tap(find.text('Enregistrer').last);
      await tester.pumpAndSettle();
      expect(serveur.corps['PATCH /v1/navigations/n0/evenements/note0'], {
        'texte': 'Dauphins et fous de Bassan',
      });

      // Ajout au journal d'une navigation terminée (RG-JRN-05).
      await reveal(tester, find.byKey(const Key('detail-add-text')));
      await tester.enterText(
        find.byKey(const Key('detail-add-text')),
        'Escale à Sauzon',
      );
      await toucher(tester, const Key('detail-add'));
      expect(serveur.ajoutsN0.single['type'], 'ajout');
      expect(serveur.ajoutsN0.single['texte'], 'Escale à Sauzon');
      expect(find.text('Ajout enregistré dans le journal.'), findsOneWidget);

      // Suppression de la navigation, après confirmation (RG-NAV-20).
      await toucher(tester, const Key('detail-delete'));
      await tester.tap(find.byKey(const Key('detail-confirm')));
      await tester.pumpAndSettle();
      expect(serveur.n0Supprimee, isTrue);
      expect(serveur.appels, contains('DELETE /v1/navigations/n0'));
      expect(find.text('Log de nav'), findsWidgets);
      expect(find.text('Sortie à Belle-Île'), findsNothing);
    },
  );

  testWidgets('ajout d\'une note vocale sans Internet : gardé sur le téléphone '
      '(RG-JRN-05, RG-COM-05, D-414)', (tester) async {
    await ouvrirListe(tester, medias: FauxMedias());
    await tapText(tester, 'Alizé — Belle-Île');
    await toucher(tester, const Key('detail-edit'));
    serveur.coupe = true;
    await reveal(tester, find.byKey(const Key('detail-add-voice')));
    await tester.tap(find.byKey(const Key('detail-add-voice')));
    await tester.pump();
    await tester.pump(const Duration(seconds: 3));
    await tester.tap(find.text('Arrêter et envoyer'));
    await tester.pumpAndSettle();
    expect(find.text('Vocal'), findsOneWidget);
    await tester.enterText(
      find.byKey(const Key('detail-add-text')),
      'Mouillage à Port-Andro',
    );
    await toucher(tester, const Key('detail-add'));
    expect(
      find.text(
        'Ajout gardé sur le téléphone, envoyé au retour de la connexion.',
      ),
      findsOneWidget,
    );
    expect(serveur.ajoutsN0, isEmpty);
    // Retour de la connexion : l'ajout part avec sa note vocale.
    serveur.coupe = false;
    final depot =
        DepotScope.of(tester.element(find.byType(Scaffold).last)) as DepotReel;
    await tester.runAsync(depot.file.envoyer);
    expect(serveur.ajoutsN0.single['type'], 'ajout');
    expect(serveur.ajoutsN0.single['texte'], 'Mouillage à Port-Andro');
    expect(
      (serveur.ajoutsN0.single['fichier'] as Map)['typeMedia'],
      'audio/mp4',
    );
  });

  testWidgets(
    'navigation en cours : ni bateau, ni heures, ni ajout, ni suppression (D-199)',
    (tester) async {
      serveur.journaux['n1'] = [];
      await ouvrirListe(tester);
      await tapText(tester, 'Alizé — Houat');
      expect(find.byKey(const Key('detail')), findsOneWidget);
      expect(find.text('En direct'), findsOneWidget);
      await toucher(tester, const Key('detail-edit'));
      expect(find.byKey(const Key('detail-name')), findsOneWidget);
      expect(find.byKey(const Key('detail-skipper')), findsOneWidget);
      expect(find.byKey(const Key('detail-later')), findsOneWidget);
      for (final k in [
        'detail-boat',
        'detail-start',
        'detail-destination',
        'detail-add',
        'detail-delete',
      ]) {
        expect(find.byKey(Key(k)), findsNothing, reason: k);
      }
    },
  );

  testWidgets('flèches : suivante à gauche, précédente à droite (RG-WEB-13)', (
    tester,
  ) async {
    serveur.n0['suivanteId'] = 'n1';
    await ouvrirListe(tester);
    await tapText(tester, 'Alizé — Belle-Île');
    expect(find.byKey(const Key('detail-previous')), findsNothing);
    final gauche = tester.getCenter(find.byKey(const Key('detail-next')));
    expect(gauche.dx, lessThan(200));
    expect(
      find.descendant(
        of: find.byKey(const Key('detail-next')),
        matching: find.byIcon(Icons.arrow_back),
      ),
      findsOneWidget,
    );
    await toucher(tester, const Key('detail-next'));
    expect(find.text('Alizé — Houat'), findsWidgets);
    expect(find.text('Alizé — Belle-Île'), findsNothing);
  });

  testWidgets('lien public du navigateur et « Copier le lien » (RG-PAR-15)', (
    tester,
  ) async {
    String? copie;
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        if (call.method == 'Clipboard.setData') {
          copie = (call.arguments as Map)['text'] as String?;
        }
        return null;
      },
    );
    serveur.n0['lienPublic'] = 'https://essai.example/public/jeton1';
    await ouvrirListe(tester);
    await tapText(tester, 'Alizé — Belle-Île');
    await revealDetail(tester, find.text('Lien public'));
    expect(find.text('Lien public'), findsOneWidget);
    expect(find.text('https://essai.example/public/jeton1'), findsOneWidget);
    await toucher(tester, const Key('detail-copy-public-link'));
    expect(copie, 'https://essai.example/public/jeton1');
    expect(find.text('Lien copié.'), findsOneWidget);
  });

  testWidgets('sans lien public : pas de section « Lien public »', (
    tester,
  ) async {
    await ouvrirListe(tester);
    await tapText(tester, 'Alizé — Belle-Île');
    expect(find.byKey(const Key('detail-public-link')), findsNothing);
  });
}
