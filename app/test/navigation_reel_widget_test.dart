import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/data.dart' show fmtTime;
import 'package:nautilink/depot/depot.dart'
    show CauseSansPosition, heureRfc3339;
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/screens/dashboard.dart' show SeaMap;
import 'package:nautilink/screens/mode_nuit.dart';
import 'package:nautilink/screens/instruments.dart' show dernierInstrument;
import 'package:nautilink/screens/navigation_reel.dart';
import 'package:nautilink/theme.dart' show SosButton, rougeNuit;
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show reveal, revealDetail, setPhone;

/// Écrans de navigation de la vraie application (TODO-5.2 à TODO-5.6).
void main() {
  late FauxServeurNautiLink serveur;
  late FauxGps gps;
  late FauxMedias medias;
  late FauxSms sms;

  setUp(() {
    sms = FauxSms();
    SharedPreferences.setMockInitialValues({
      // Téléphone qui a déjà porté un compte : écran de connexion (RG-CPT-18).
      'nautilink.compteEmail': 'ancien@exemple.fr',
    });
    FlutterSecureStorage.setMockInitialValues({});
    serveur = FauxServeurNautiLink()..navigationEnCours = false;
    gps = FauxGps(positionEssai());
    medias = FauxMedias();
  });

  /// Quelques images, sans attendre la fin : l'écran de navigation a des chronomètres.
  Future<void> attendre(WidgetTester tester) async {
    for (var i = 0; i < 6; i++) {
      await tester.pump(const Duration(milliseconds: 300));
    }
  }

  Future<void> toucher(WidgetTester tester, String texte) async {
    final f = find.text(texte).hitTestable();
    if (f.evaluate().isEmpty) await reveal(tester, find.text(texte));
    await tester.tap(find.text(texte).hitTestable().first);
    await attendre(tester);
  }

  /// « Début de navigation », avec l'explication de
  /// l'autorisation d'envoi de SMS, redemandée tant qu'elle manque (RG-AND-02),
  /// laissée pour plus tard.
  Future<void> demarrer(WidgetTester tester) async {
    await toucher(tester, 'Début de navigation');
    if (find.text('Envoi de SMS').evaluate().isNotEmpty) {
      await toucher(tester, 'Plus tard');
    }
  }

  /// Le serveur dit que ce téléphone a déjà rejoint la navigation n1.
  Future<void> rejointeParCeTelephone(WidgetTester tester) async {
    final id = await tester.runAsync(
      () async => (await StockageSession.ouvrir()).appareilId(),
    );
    serveur.telephonesRejointsN1 = [id!];
  }

  Future<void> connecter(
    WidgetTester tester, {
    String plateforme = 'android',
  }) async {
    setPhone(tester);
    final session = await tester.runAsync(StockageSession.ouvrir);
    await tester.pumpWidget(
      NautiLinkApp(
        depot: serveur.depot(
          session!,
          BaseMemoire(),
          positions: gps,
          medias: medias,
          // Pas de SMS sur iPhone (RG-IOS-02).
          sms: plateforme == 'ios' ? null : sms,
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
  }

  testWidgets(
    '« Démarrer navigation » : écran de démarrage, envoi, écran de navigation (TODO-5.2)',
    (tester) async {
      await connecter(tester);
      await toucher(tester, 'Démarrer navigation');
      // Plus de rappel avant la première navigation (D-280).
      expect(find.text('Avant votre première navigation'), findsNothing);

      // Deux bateaux dans le compte : menu déroulant, celui du téléphone
      // choisi d'office (D-254).
      expect(find.byKey(const Key('start-boat')), findsOneWidget);
      expect(
        find.descendant(
          of: find.byKey(const Key('start-boat')),
          matching: find.text('Alizé'),
        ),
        findsOneWidget,
      );
      expect(find.text('Claire'), findsOneWidget); // personne alertée, cochée
      // TODO-5.13, TODO-5.14 : « Début de navigation » au-dessus des
      // personnes alertées et de leur titre.
      final bouton = tester.getTopLeft(find.byKey(const Key('start-send'))).dy;
      expect(bouton, lessThan(tester.getTopLeft(find.text('Amis alertés')).dy));
      expect(bouton, lessThan(tester.getTopLeft(find.text('Claire')).dy));
      // Plus de fréquence à choisir (RG-NAV-05, D-342).
      expect(find.text('Fréquence d\'envoi automatique'), findsNothing);
      await tester.enterText(
        find.byKey(const Key('start-destination')),
        'Houat',
      );
      // RG-NAV-27, D-217 : menu déroulant de 1 à 100.
      await tester.tap(find.byKey(const Key('persons')));
      await attendre(tester);
      expect(find.text('100'), findsNothing); // menu long : à faire défiler
      await tester.tap(find.text('2').last);
      await attendre(tester);
      final menu = tester.widget<DropdownButton<int>>(
        find.descendant(
          of: find.byKey(const Key('persons')),
          matching: find.byType(DropdownButton<int>),
        ),
      );
      expect(menu.items!.map((i) => i.value), [
        for (var i = 1; i <= 100; i++) i,
      ]);
      expect(menu.value, 2);

      await demarrer(tester);
      // RG-COM-03 : résultat de chaque circuit.
      expect(find.text('Navigation démarrée'), findsOneWidget);
      expect(find.text('Serveur : envoyé'), findsOneWidget);
      await toucher(tester, 'OK');
      expect(find.text('Alizé — Houat'), findsOneWidget);
      expect(find.text('Depuis le début'), findsNothing); // D-402
      expect(find.textContaining('Début de navigation'), findsWidgets);
      final c = serveur.elements.single.$3 as Map;
      expect(c['personnesABord'], 2);
      expect(c['destination'], {'texte': 'Houat'});
      // RG-NAV-25 : cases de chaque ami envoyées avec le démarrage ;
      // « alerteSeulement » toujours vraie (D-298).
      final cases = (c['casesAmis'] as List).cast<Map>();
      expect(cases.first['contactId'], 'c1');
      expect(cases.first['alerteSeulement'], isTrue);
      expect(cases.first['sms'], isTrue);
    },
  );

  testWidgets(
    'sans aucun ami : avertissement sur « Démarrer navigation » (D-359)',
    (tester) async {
      serveur.sansAmi = true;
      await connecter(tester);
      await toucher(tester, 'Démarrer navigation');
      expect(find.byKey(const Key('start-no-friend')), findsOneWidget);
      expect(
        find.text(
          'Aucun ami dans votre liste : personne ne recevra votre alerte SOS. Ajoutez un ami ci-dessous.',
        ),
        findsOneWidget,
      );
      expect(find.byKey(const Key('start-add-person')), findsOneWidget);
    },
  );

  testWidgets(
    'autorisation d\'envoi de SMS : paramètres d\'Android ouverts (D-286)',
    (tester) async {
      await connecter(tester);
      await toucher(tester, 'Démarrer navigation');
      await toucher(tester, 'Début de navigation');
      expect(find.text('Envoi de SMS'), findsOneWidget);
      expect(
        find.textContaining('Autoriser les paramètres restreints'),
        findsOneWidget,
      );
      await toucher(tester, 'Ouvrir les paramètres');
      expect(
        sms.demandes,
        1,
      ); // page de l'application, pas de demande à l'écran
    },
  );

  testWidgets(
    'remarques du 2026-11-26 : E-mail et SMS par personne, chronomètres, météo, « Position », mémo en pied de page (Q-102)',
    (tester) async {
      await connecter(tester);
      // Mémo sécurité en mer sous le SOS et en pied de page de l'accueil.
      expect(find.byKey(const Key('home-memo')), findsOneWidget);
      await reveal(tester, find.byKey(const Key('footer-memo')));
      expect(find.byKey(const Key('footer-memo')), findsOneWidget);
      // RG-WEB-24 : ligne du Web.
      for (final k in [
        'footer-site',
        'footer-beta',
        'footer-privacy',
        'footer-version',
      ]) {
        expect(find.byKey(Key(k)), findsOneWidget);
      }
      // Nom du navigateur dans le pied de page (D-287).
      expect(find.text('Navigateur : Marin'), findsOneWidget);
      await tester.drag(find.byType(ListView).first, const Offset(0, 2000));
      await attendre(tester);
      await toucher(tester, 'Démarrer navigation');
      // Claire : numéro sans adresse : « SMS » coché, « E-mail » impossible.
      // TODO-5.14 : tableau sans bordure, cases « E-mail » et « SMS ».
      expect(find.byKey(const Key('alerted-table')), findsOneWidget);
      final email = tester.widget<Checkbox>(
        find.byKey(const Key('alert-email-c1')),
      );
      final smsChoix = tester.widget<Checkbox>(
        find.byKey(const Key('alert-sms-c1')),
      );
      expect(email.value, isFalse);
      expect(email.onChanged, isNull);
      // D-298 : plus de case « Alerte seulement ».
      expect(find.byKey(const Key('alert-only-c1')), findsNothing);
      expect(find.text('Alerte seulement'), findsNothing);
      expect(find.text('Amis alertés'), findsOneWidget);
      expect(smsChoix.value, isTrue);
      // « Début de navigation », puis « Paramètres de cette navigation »,
      // au-dessus de la liste.
      final yDebut = tester.getTopLeft(find.text('Début de navigation')).dy;
      final yParam = tester
          .getTopLeft(find.byKey(const Key('start-settings')))
          .dy;
      final yListe = tester
          .getTopLeft(find.byKey(const Key('alerted-table')))
          .dy;
      expect(yDebut < yParam && yParam < yListe, isTrue);
      // Décochée pour les SMS : pas de SMS de début pour elle.
      await reveal(tester, find.byKey(const Key('alert-sms-c1')));
      await tester.tap(find.byKey(const Key('alert-sms-c1')));
      await attendre(tester);
      await demarrer(tester);
      await toucher(tester, 'OK');
      expect(
        sms.preremplis.where((p) => p.$1.contains('+33612345678')),
        isEmpty,
      );
      // Écran de navigation : un seul chronomètre (D-229), dernier envoi et
      // prochain prévu, météo, « Position ».
      expect(find.text('Depuis le début'), findsNothing); // D-402
      expect(find.text('Depuis le dernier envoi position'), findsNothing);
      expect(
        find.byWidgetPredicate(
          (w) =>
              w is Text &&
              RegExp(r'^Envois position \d\d:\d\d ok, prochain \d\d:\d\d$')
                  .hasMatch(w.data ?? ''),
        ),
        findsOneWidget,
      );
      expect(find.byKey(const Key('weather-link')), findsOneWidget);
      // D-232 : distance parcourue et « Prévision AROME » (RG-NAV-10, RG-NAV-37).
      expect(
        find.byWidgetPredicate(
          (w) =>
              w is Text &&
              RegExp(r'^\d+(,\d)? milles?$').hasMatch(w.data ?? ''),
        ),
        findsOneWidget,
      );
      expect(find.byKey(const Key('arome-link')), findsOneWidget);
      // RG-NAV-73 : « Instruments », de la couleur de « Météo » et « Windy »,
      // sur leur ligne, à la place de « Vitesse & cap », « Polaire en
      // direct » et « Carte » ; quatre lignes de boutons de la même hauteur.
      expect(find.byKey(const Key('instruments-ouvrir')), findsOneWidget);
      for (final cle in [
        'vitesse-cap',
        'polaire-direct-ouvrir',
        'carte-ouvrir',
      ]) {
        expect(find.byKey(Key(cle)), findsNothing);
      }
      Color? fond(String cle) => tester
          .widget<FilledButton>(
            find.descendant(
              of: find.byKey(Key(cle)),
              matching: find.byType(FilledButton),
            ),
          )
          .style
          ?.backgroundColor
          ?.resolve({});
      expect(fond('instruments-ouvrir'), fond('weather-link'));
      expect(fond('arome-link'), fond('weather-link'));
      expect(
        tester.getTopLeft(find.byKey(const Key('instruments-ouvrir'))).dy,
        tester.getTopLeft(find.byKey(const Key('weather-link'))).dy,
      );
      double hauteur(String cle) => tester.getSize(find.byKey(Key(cle))).height;
      final h = hauteur('instruments-ouvrir');
      expect(hauteur('weather-link'), h);
      expect(hauteur('send-position'), h);
      expect(hauteur('pan-incident'), h);
      if (find.byKey(const Key('terminer-navigation')).evaluate().isNotEmpty) {
        expect(hauteur('terminer-navigation'), h);
      }
      for (final t in ['Note', 'Photo', 'Vocal']) {
        expect(
          tester.getTopLeft(find.byKey(const Key('send-position'))).dy,
          tester
              .getTopLeft(
                find.ancestor(
                  of: find.text(t),
                  matching: find.byType(BoutonCompact),
                ),
              )
              .dy,
        );
      }
      // D-248, D-338 : « Météo » et « Windy » côte à côte.
      expect(find.text('Météo'), findsOneWidget);
      // D-387 : « Moteur », « Voilure », « Vent » sont dans « Polaire en
      // direct », plus sur l'écran de navigation.
      expect(find.byKey(const Key('bord-vent')), findsNothing);
      expect(find.byKey(const Key('bord-moteur')), findsNothing);
      expect(find.text('Windy'), findsOneWidget);
      expect(find.text('Position'), findsOneWidget);
      // D-241 : « SOS - Mayday » sans l'icône qui répétait « SOS » ; « Note »
      // écrit comme « Photo » et « Vocal ».
      expect(
        find.descendant(
          of: find.byType(SosButton),
          matching: find.byIcon(Icons.sos),
        ),
        findsNothing,
      );
      expect(find.text('NOTE'), findsNothing);
      for (final b in ['Note', 'Photo', 'Vocal']) {
        expect(
          find.ancestor(
            of: find.text(b),
            matching: find.byWidgetPredicate((w) => w is FilledButton),
          ),
          findsOneWidget,
        );
      }
      await reveal(tester, find.byKey(const Key('footer-memo')));
      expect(find.byKey(const Key('footer-memo')), findsOneWidget);
    },
  );

  testWidgets('compte sans bateau : « Mon bateau » créé d\'office au démarrage '
      '(RG-NAV-34, D-294)', (tester) async {
    serveur.aucunBateau = true;
    await connecter(tester);
    await toucher(tester, 'Démarrer navigation');
    expect(serveur.bateauxAjoutes, hasLength(1));
    expect(serveur.bateauxAjoutes.single['nom'], 'Mon bateau');
    expect(serveur.bateauxAjoutes.single['type'], 'voilier');
    expect(find.text('Nouveau bateau'), findsNothing);
    final menu = find.byKey(const Key('start-boat'));
    expect(
      find.descendant(of: menu, matching: find.text('Mon bateau')),
      findsOneWidget,
    );
    expect(find.text('Début de navigation'), findsWidgets);
  });

  testWidgets(
    'un seul bateau : menu déroulant avec « Ajouter un bateau », sans '
    "encadré d'avertissement (RG-NAV-02)",
    (tester) async {
      serveur.unSeulBateau = true;
      await connecter(tester);
      await toucher(tester, 'Démarrer navigation');
      expect(find.byKey(const Key('start-boat-name')), findsNothing);
      final menu = find.byKey(const Key('start-boat'));
      expect(menu, findsOneWidget);
      expect(
        find.descendant(of: menu, matching: find.text('Alizé')),
        findsOneWidget,
      );
      expect(find.textContaining('Sans autorisation'), findsNothing);
      expect(find.textContaining('aucun ami'), findsNothing);
      await tester.tap(menu);
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('start-boat-add')), findsOneWidget);
      expect(find.text('Ajouter un bateau'), findsOneWidget);
    },
  );

  testWidgets(
    'quota épuisé : démarrage refusé, heure du retour des minutes et abonnement (RG-ECO-04)',
    (tester) async {
      serveur.quotaEpuise = true;
      await connecter(tester);
      await toucher(tester, 'Démarrer navigation');
      await demarrer(tester);
      expect(find.text('Démarrage refusé'), findsOneWidget);
      expect(
        find.textContaining('Quota de navigation gratuite épuisé'),
        findsOneWidget,
      );
      await toucher(tester, 'Offre et abonnement');
      expect(find.text('En savoir plus sur l\'abonnement'), findsOneWidget);
      // D-179 : plus de prochaines minutes récupérables sur l'écran.
      expect(find.textContaining('récupérables'), findsNothing);
      expect(serveur.elements, isEmpty);
    },
  );

  testWidgets('adresse non confirmée : message du serveur', (tester) async {
    serveur.refusDemarrage = (
      403,
      'email_non_verifie',
      'Vérifiez d\'abord votre adresse e-mail.',
    );
    await connecter(tester);
    await toucher(tester, 'Démarrer navigation');
    await demarrer(tester);
    expect(
      find.text('Vérifiez d\'abord votre adresse e-mail.'),
      findsOneWidget,
    );
  });

  Future<void> naviguer(WidgetTester tester, {String? destination}) async {
    await connecter(tester);
    await toucher(tester, 'Démarrer navigation');
    if (destination != null) {
      await tester.enterText(
        find.byKey(const Key('start-destination')),
        destination,
      );
    }
    await demarrer(tester);
    await toucher(tester, 'OK');
    serveur.elements.clear();
  }

  testWidgets(
    'quota épuisé en mer : message à l\'écran de navigation, puis 1 heure avant la clôture, puis navigation clôturée (RG-ECO-05, RG-ECO-12)',
    (tester) async {
      await naviguer(tester);
      final depot =
          tester.widget<NautiLinkApp>(find.byType(NautiLinkApp)).depot!
              as DepotReel;
      Future<void> relire() async {
        unawaited(depot.relireQuota(toutDeSuite: true));
        await attendre(tester);
      }

      await relire();
      expect(find.byKey(const Key('closure-planned')), findsNothing);
      expect(find.byKey(const Key('closure-soon')), findsNothing);

      serveur
        ..quotaEpuise = true
        ..clotureAnnoncee = DateTime.now().add(const Duration(hours: 10));
      await relire();
      expect(find.byKey(const Key('closure-planned')), findsOneWidget);
      expect(
        find.textContaining('Quota de navigation gratuite épuisé'),
        findsOneWidget,
      );

      serveur.clotureAnnoncee = DateTime.now().add(const Duration(minutes: 50));
      await relire();
      expect(find.byKey(const Key('closure-planned')), findsNothing);
      expect(find.byKey(const Key('closure-soon')), findsOneWidget);
      expect(
        find.textContaining(
          'Clôture automatique à ${fmtTime(serveur.clotureAnnoncee!)}',
        ),
        findsOneWidget,
      );

      serveur.demarrees.values.single
        ..['etat'] = 'terminee'
        ..['clotureAutomatiqueLe'] = heureRfc3339(DateTime.now());
      unawaited(depot.actualiser());
      await attendre(tester);
      expect(find.text('Aucune navigation en cours.'), findsOneWidget);
      expect(find.byKey(const Key('voyage-closed')), findsOneWidget);
      await tester.tap(find.byIcon(Icons.close).hitTestable());
      await attendre(tester);
      expect(find.byKey(const Key('voyage-closed')), findsNothing);
    },
  );

  testWidgets(
    '« Est-ce une navigation longue ? » : question, réponse, puis arrêt sans réponse et « Je suis arrivé » (RG-NAV-85 à RG-NAV-87)',
    (tester) async {
      await naviguer(tester);
      final depot =
          tester.widget<NautiLinkApp>(find.byType(NautiLinkApp)).depot!
              as DepotReel;
      final n = depot.conduite.enCours!;
      expect(find.byKey(const Key('question-longue')), findsNothing);

      // Question due : deux boutons, réponse envoyée au serveur.
      n.questionLongueLe = DateTime.now();
      await attendre(tester);
      expect(find.text('Faut-il continuer la navigation ?'), findsOneWidget);
      expect(
        find.textContaining('la navigation sera arrêtée à'),
        findsOneWidget,
      );
      await tester.tap(find.byKey(const Key('question-longue-continuer')));
      await attendre(tester);
      expect(find.byKey(const Key('question-longue')), findsNothing);
      expect(
        serveur.elements.map((e) => (e.$3 as Map)['type']),
        contains('navigation_longue'),
      );
      expect(depot.conduite.questionLongue, isFalse);

      // Réponse donnée sur l'Application web : la fenêtre se ferme seule.
      n.questionLongueLe = DateTime.now();
      await attendre(tester);
      expect(find.byKey(const Key('question-longue')), findsOneWidget);
      serveur.demarrees[n.id]!['navigationLongue'] = {
        'prochaineQuestionLe': heureRfc3339(
          DateTime.now().add(const Duration(days: 7)),
        ),
        'dejaConfirmee': true,
      };
      unawaited(depot.actualiser());
      await attendre(tester);
      expect(find.byKey(const Key('question-longue')), findsNothing);

      // Arrêtée par le serveur, question à l'écran.
      n.questionLongueLe = DateTime.now();
      await attendre(tester);
      serveur.demarrees[n.id]!
        ..remove('navigationLongue')
        ..['etat'] = 'terminee'
        ..['arretSansReponse'] = true
        ..['clotureAutomatiqueLe'] = heureRfc3339(DateTime.now());
      unawaited(depot.actualiser());
      await attendre(tester);
      expect(find.byKey(const Key('question-longue')), findsNothing);
      expect(find.textContaining('sans réponse de votre part'), findsOneWidget);
      final a = tester.getSize(find.byKey(const Key('arret-arrive')));
      final b = tester.getSize(find.byKey(const Key('arret-continuer')));
      expect(a.width, b.width);
      serveur.elements.clear();
      await tester.tap(find.byKey(const Key('arret-arrive')));
      await attendre(tester);
      expect(serveur.elements.single.$1, 'fin');
      expect(serveur.elements.single.$2, n.id);
      expect(find.byKey(const Key('voyage-closed')), findsNothing);
    },
  );

  List<Map> evenements() => [
    for (final (op, _, c) in serveur.elements)
      if (op == 'evenement') c as Map,
  ];

  testWidgets(
    '« Paramètres navigation » sous le journal : changements envoyés au serveur, gardés hors connexion, repris d\'ailleurs (RG-NAV-42, D-216)',
    (tester) async {
      sms.autorisee = true;
      await naviguer(tester);
      await reveal(tester, find.byKey(const Key('voyage-params')));
      final y = tester.getTopLeft(find.text('Journal de bord')).dy;
      expect(
        tester.getTopLeft(find.byKey(const Key('voyage-params'))).dy,
        greaterThan(y),
      );
      await tester.tap(find.byKey(const Key('voyage-params')));
      await attendre(tester);
      expect(find.text('Paramètres navigation'), findsWidgets);
      // Plus de case « Alerte seulement » (D-298) ; fréquence des positions
      // réglable, inchangée : pas envoyée (RG-NAV-42, D-372).
      expect(find.byKey(const Key('params-only-c1')), findsNothing);
      expect(find.byKey(const Key('params-frequency')), findsOneWidget);
      await reveal(tester, find.byKey(const Key('params-save')));
      await tester.tap(find.byKey(const Key('params-save')));
      await attendre(tester);
      expect(
        find.text(
          'Paramètres de la navigation enregistrés et inscrits au journal de bord.',
        ),
        findsOneWidget,
      );
      final c = serveur.parametresRecus.single;
      expect(c.containsKey('frequenceMinutes'), isFalse);
      expect(c.containsKey('frequenceSecondes'), isFalse);
      expect(c.containsKey('personnesABord'), isFalse); // inchangé
      final cases = (c['casesAmis'] as List).cast<Map>();
      expect(cases.single['alerteSeulement'], isTrue);
    },
  );

  testWidgets(
    'position, NOTE, Photo, Vocal : envoi et résultat de chaque circuit (TODO-5.4, RG-COM-03)',
    (tester) async {
      // Types activés par le navigateur, désactivés par défaut (D-304).
      serveur.smsParType = {
        'debut': true,
        'positionsManuelles': true,
        'notes': true,
        'photos': true,
        'notesVocales': true,
      };
      await naviguer(tester);
      await toucher(tester, 'Position');
      expect(find.text('Position envoyée'), findsWidgets);
      expect(find.text('Serveur : envoyé'), findsOneWidget);
      // RG-SMS-03 : SMS ordinaire prérempli, aux amis de la navigation.
      expect(
        find.text(
          'SMS : prérempli dans l\'application SMS, appuyez sur « Envoyer »',
        ),
        findsOneWidget,
      );
      expect(sms.preremplis.last.$1, ['+33612345678']);
      expect(sms.preremplis.last.$2, contains('Position 47.38000, -2.95000'));
      await toucher(tester, 'OK');

      await toucher(tester, 'Note');
      await tester.enterText(find.byKey(const Key('note-text')), 'Cap au 270');
      await toucher(tester, 'Valider l\'envoi');
      expect(find.text('Note envoyée'), findsOneWidget);
      await toucher(tester, 'OK');
      expect(find.text('Cap au 270'), findsOneWidget); // journal
      expect(sms.preremplis.last.$2, contains('Note : Cap au 270'));

      await toucher(tester, 'Photo');
      await toucher(tester, 'Prendre une photo');
      expect(find.text('Photo envoyée'), findsOneWidget);
      await toucher(tester, 'OK');

      await toucher(tester, 'Vocal');
      expect(find.text('Enregistrement en cours'), findsOneWidget);
      await tester.pump(const Duration(seconds: 3));
      await toucher(tester, 'Arrêter et envoyer');
      expect(find.text('Note vocale envoyée'), findsOneWidget);
      await toucher(tester, 'OK');
      // RG-SMS-06 : « Note vocale » et lien vers la page de la navigation.
      expect(sms.preremplis.last.$2, contains('Note vocale : https://'));

      expect(evenements().map((e) => e['type']), [
        'position_manuelle',
        'note',
        'photo',
        'note_vocale',
      ]);
      expect(serveur.fichiers.length, 2);
    },
  );

  testWidgets(
    '« PAN - Incident » à côté de « SOS - Mayday » : texte et photo facultatifs, SMS (TODO-5.11, TODO-5.32, RG-JRN-11, D-165, D-225)',
    (tester) async {
      await naviguer(tester);
      // D-225 : plus de choix « Incident - avarie » dans la fenêtre de NOTE.
      await toucher(tester, 'Note');
      expect(find.text('Incident - avarie'), findsNothing);
      expect(find.byKey(const Key('incident-piece-photo')), findsNothing);
      await toucher(tester, 'Annuler');
      await toucher(tester, 'PAN - Incident');
      // RG-JRN-11, D-211 : texte modèle, curseur à la fin ; laissé seul, il
      // compte comme vide, et le texte est facultatif : l'incident part sans
      // texte (RG-JRN-11).
      final note = tester.widget<TextField>(find.byKey(const Key('note-text')));
      expect(note.controller!.text, 'Avarie sur Alizé : ');
      expect(
        note.controller!.selection.baseOffset,
        'Avarie sur Alizé : '.length,
      );
      await toucher(tester, 'Valider l\'envoi');
      expect(find.text('Incident - avarie envoyé'), findsOneWidget);
      await toucher(tester, 'OK');
      expect(evenements().single['texte'], isNull);
      await toucher(tester, 'PAN - Incident');
      await tester.enterText(
        find.byKey(const Key('note-text')),
        'Voie d\'eau au presse-étoupe',
      );
      await tester.pump();
      await toucher(tester, 'Valider l\'envoi');
      expect(find.text('Incident - avarie envoyé'), findsOneWidget);
      await toucher(tester, 'OK');
      // RG-SMS-02 : SMS du type « Incidents - avaries », avec le lien de l'événement.
      expect(sms.preremplis.last.$2, contains('incident - avarie'));
      expect(
        sms.preremplis.last.$2,
        contains('Note : Voie d\'eau au presse-étoupe'),
      );
      expect(sms.preremplis.last.$2, contains('Détails : https://'));
      expect(find.text('Voie d\'eau au presse-étoupe'), findsOneWidget);

      // une seule pièce jointe : photo
      await toucher(tester, 'PAN - Incident');
      await tester.enterText(find.byKey(const Key('note-text')), 'Safran');
      await tester.pump();
      await tester.tap(find.byKey(const Key('incident-piece-photo')));
      await tester.pump();
      await toucher(tester, 'Valider l\'envoi');
      await toucher(tester, 'Choisir dans mes photos');
      expect(find.text('Incident - avarie envoyé'), findsOneWidget);
      await toucher(tester, 'OK');

      final evts = evenements();
      expect(evts.map((e) => e['type']), ['incident', 'incident', 'incident']);
      expect(evts[0]['texte'], isNull);
      expect(evts[1]['texte'], 'Voie d\'eau au presse-étoupe');
      expect(evts[1]['fichier'], isNull);
      expect((evts[2]['fichier'] as Map)['typeMedia'], 'image/jpeg');
      expect(serveur.fichiers.length, 1);
    },
  );

  testWidgets(
    'Position sans GPS : envoi sans position, cause dite (RG-AND-03, RG-IOS-11)',
    (tester) async {
      await naviguer(tester);
      gps.position = null;
      await toucher(tester, 'Position');
      await attendre(tester);
      // La carte est proposée, avec la cause (RG-WEB-05, D-414) ; retour
      // sans choisir : envoi sans position.
      expect(find.byKey(const Key('position-map')), findsOneWidget);
      expect(
        find.textContaining(
          'Position non envoyée : localisation refusée pour NautiLink.',
        ),
        findsOneWidget,
      );
      Navigator.of(tester.element(find.byKey(const Key('position-map')))).pop();
      await attendre(tester);
      expect(
        find.text(
          'Position non envoyée : localisation refusée pour NautiLink.',
        ),
        findsOneWidget,
      );
      await toucher(tester, 'OK');
      gps.cause = CauseSansPosition.delai;
      await toucher(tester, 'Position');
      await attendre(tester);
      Navigator.of(tester.element(find.byKey(const Key('position-map')))).pop();
      await attendre(tester);
      expect(
        find.text(
          'Position non envoyée : délai dépassé, le GPS n\'a pas répondu.',
        ),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'Position choisie sur la carte quand le GPS n\'en donne pas (RG-WEB-05, D-414)',
    (tester) async {
      await naviguer(tester);
      gps.position = null;
      await toucher(tester, 'Position');
      await attendre(tester);
      await tester.tap(find.byKey(const Key('position-map')));
      await attendre(tester);
      await tester.tap(find.byKey(const Key('position-map-validate')));
      await attendre(tester);
      final e = serveur.elements.lastWhere(
        (e) =>
            e.$1 == 'evenement' && (e.$3 as Map)['type'] == 'position_manuelle',
      );
      final pos = (e.$3 as Map)['position'] as Map;
      expect(pos['choisieSurCarte'], isTrue);
      expect((e.$3 as Map).containsKey('gpsDisponible'), isFalse);
    },
  );

  testWidgets('Vocal : micro refusé, message', (tester) async {
    await naviguer(tester);
    medias.micro = false;
    await toucher(tester, 'Vocal');
    expect(
      find.text(
        'Accès au micro refusé : la note vocale ne peut pas être enregistrée.',
      ),
      findsOneWidget,
    );
  });

  testWidgets(
    'SOS sans Internet : SMS SOS prérempli ouvert tout de suite, alerte gardée pour le retour de la connexion (RG-IOS-03, RG-COM-01)',
    (tester) async {
      await connecter(tester);
      serveur.coupe = true;
      await toucher(tester, 'SOS - Mayday');
      // Deux bateaux au compte : choix avant la confirmation (RG-SOS-15).
      await toucher(tester, 'Alizé');
      await toucher(tester, 'Confirmer le SOS');
      await attendre(tester);
      expect(sms.preremplis, hasLength(1));
      expect(serveur.alertesRecues, isEmpty);
      serveur.coupe = false;
      await tester.runAsync(() => serveur.dernierDepot!.file.envoyer());
      expect(serveur.alertesRecues, hasLength(1));
    },
  );

  testWidgets(
    'SOS : copie au navigateur toujours, même sans ami qui a un numéro (RG-SMS-08, D-303)',
    (tester) async {
      serveur.sansAmi = true;
      serveur.telephoneNavigateur = '+33600000001';
      await connecter(tester);
      await toucher(tester, 'SOS - Mayday');
      // Deux bateaux au compte : choix avant la confirmation (RG-SOS-15).
      await toucher(tester, 'Alizé');
      await toucher(tester, 'Confirmer le SOS');
      await attendre(tester);
      expect(sms.preremplis.single.$1, ['+33600000001']);
    },
  );

  testWidgets(
    'SOS depuis l\'accueil : confirmation, SMS SOS prérempli, alerte au serveur (TODO-5.5, RG-SOS-15, RG-AND-04)',
    (tester) async {
      await connecter(tester);
      await toucher(tester, 'SOS - Mayday');
      // Deux bateaux au compte : choix avant la confirmation (RG-SOS-15).
      await toucher(tester, 'Alizé');
      expect(find.text('Envoyer un SOS - Mayday ?'), findsOneWidget);
      await tester.enterText(
        find.byKey(const Key('sos-problem')),
        'Avarie moteur',
      );
      await toucher(tester, 'Confirmer le SOS');
      await attendre(tester);
      expect(find.byKey(const Key('sos-distress')), findsOneWidget);
      // RG-SOS-23 : dernière position connue sans attendre le GPS, puis
      // « Position du SOS ».
      expect(find.textContaining('Dernière position connue'), findsOneWidget);
      expect(
        find.textContaining('Position du SOS envoyée : 47.38000, -2.95000'),
        findsOneWidget,
      );
      expect(serveur.positionsSos.length, 1);
      expect(
        find.text(
          'SMS SOS prérempli ouvert dans l\'application SMS : appuyez sur « Envoyer ».',
        ),
        findsOneWidget,
      );
      expect(
        find.text('Serveur : alerte reçue, e-mails envoyés à vos amis'),
        findsOneWidget,
      );
      final (numeros, texte) = sms.preremplis.single;
      expect(numeros, ['+33612345678']);
      expect(texte, contains('SOS Alizé'));
      // D-245 : longueur en pieds, largeur en mètres.
      expect(texte, contains('longueur 31 pieds, largeur 3.2 m'));
      expect(texte, contains('(suite)')); // second SMS (RG-SOS-08)
      expect(texte, contains('Largeur : 3.2 m.'));
      expect(texte, contains('Problème : Avarie moteur.'));
      expect(texte, contains('Appelez d\'abord Marin'));
      // SOS depuis l'accueil, sans navigation : chef de bord inconnu.
      expect(texte, isNot(contains('Chef de bord')));
      expect(texte, contains('https://maps.google.com/?q=47.38000,-2.95000'));
      // RG-SMS-09 : SOS hors navigation, lien de la dernière navigation du
      // bateau dans le second SMS.
      expect(texte, contains('Suivre la navigation : '));
      final alerte = serveur.alertesRecues.values.single as Map;
      expect(alerte['bateauId'], 'b1');
      expect(alerte['problemeRencontre'], 'Avarie moteur');
      // RG-SOS-24, D-226 : après le résultat, « Que faire maintenant »,
      // avec le nom du bateau de l'alerte ; « J'ai compris » ramène à l'accueil.
      await toucher(tester, 'Que faire maintenant');
      expect(find.byKey(const Key('sos-after-screen')), findsOneWidget);
      expect(
        find.text(
          'Votre SOS est parti vers vos amis. Il ne remplace pas les secours.',
        ),
        findsOneWidget,
      );
      expect(find.textContaining('ici Alizé (3 fois)'), findsOneWidget);
      // Il ne se ferme pas seul.
      await tester.pump(const Duration(minutes: 2));
      expect(find.byKey(const Key('sos-after-screen')), findsOneWidget);
      await toucher(tester, "J'ai compris");
      expect(find.byKey(const Key('sos-after-screen')), findsNothing);
      expect(find.text('Démarrer navigation'), findsOneWidget);
    },
  );

  testWidgets('SOS pendant la navigation, annulé puis confirmé (RG-SOS-02)', (
    tester,
  ) async {
    ouvrirLien = (_) async => true;
    addTearDown(() => ouvrirLien = (_) async => false);
    await naviguer(tester);
    await toucher(tester, 'SOS - Mayday');
    await toucher(tester, 'Annuler');
    expect(serveur.alertesRecues, isEmpty);
    await toucher(tester, 'SOS - Mayday');
    // RG-SOS-02, D-211 : texte modèle, curseur à la fin.
    final champ = tester.widget<TextField>(
      find.byKey(const Key('sos-problem')),
    );
    expect(champ.controller!.text, 'Détresse sur Alizé : ');
    expect(
      champ.controller!.selection.baseOffset,
      champ.controller!.text.length,
    );
    // Modèle laissé tel quel : SOS sans problème rencontré.
    await toucher(tester, 'Confirmer le SOS');
    await attendre(tester);
    final alerte = serveur.alertesRecues.values.single as Map;
    expect(alerte['navigationId'], isNotNull);
    expect(alerte['personnesABord'], 1);
    expect(alerte.containsKey('problemeRencontre'), isFalse);
    final texte = sms.preremplis.last.$2;
    expect(texte, isNot(contains('Problème')));
    expect(texte, isNot(contains('Détresse sur')));
    // RG-SOS-07, D-221 : chef de bord connu du téléphone (relu du serveur).
    expect(texte, contains('Chef de bord : Marin.'));
    // RG-SOS-07, D-217 : procédure, sans numéro connu du navigateur.
    expect(
      texte,
      contains(
        'Appelez d\'abord Marin, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS).',
      ),
    );
    // RG-SOS-24 : le retour du téléphone mène aussi à « Que faire
    // maintenant » ; « J'ai compris » ramène à l'écran de navigation.
    await tester.binding.handlePopRoute();
    await attendre(tester);
    expect(find.byKey(const Key('sos-after-screen')), findsOneWidget);
    await toucher(tester, "J'ai compris");
    expect(find.text('PAN - Incident'), findsOneWidget);
  });

  testWidgets(
    '« Que faire maintenant » sans bateau connu, et en anglais (RG-SOS-24, D-226)',
    (tester) async {
      Future<void> afficher(Locale locale) async {
        await tester.pumpWidget(
          MaterialApp(
            locale: locale,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: const ConduiteApresSosScreen(),
          ),
        );
        await tester.pumpAndSettle();
      }

      await afficher(const Locale('fr'));
      expect(find.text('Que faire maintenant'), findsOneWidget);
      expect(
        find.textContaining('ici le nom de votre bateau (3 fois)'),
        findsOneWidget,
      );
      expect(find.text("J'ai compris"), findsOneWidget);
      await afficher(const Locale('en'));
      expect(find.text('What to do now'), findsOneWidget);
      expect(
        find.textContaining('this is the name of your boat (3 times)'),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    '« Terminer la navigation » : confirmation, résultat, écran de la navigation comme depuis la liste, retour à l\'accueil (TODO-5.16, TODO-6.72, RG-NAV-13, D-190)',
    (tester) async {
      final liens = <Uri>[];
      ouvrirLien = (u) async {
        liens.add(u);
        return true;
      };
      addTearDown(() => ouvrirLien = (_) async => false);
      await naviguer(tester, destination: 'Houat');
      await toucher(tester, 'Note');
      await tester.enterText(find.byKey(const Key('note-text')), 'Bouée verte');
      await toucher(tester, 'Valider l\'envoi');
      await toucher(tester, 'OK');
      await toucher(tester, 'Terminer la navigation');
      expect(find.text('Terminer la navigation ?'), findsOneWidget);
      await toucher(tester, 'Terminer');
      expect(find.text('Navigation terminée'), findsOneWidget);
      expect(find.text('Serveur : envoyé'), findsOneWidget);
      await toucher(tester, 'OK');
      await attendre(tester);
      expect(serveur.elements.where((e) => e.$1 == 'fin'), hasLength(1));
      // Aucun navigateur Internet : le récapitulatif reste dans l'application.
      expect(liens, isEmpty);
      // TODO-6.72 : même écran que depuis la liste des navigations.
      expect(find.byKey(const Key('detail')), findsOneWidget);
      expect(find.byKey(const Key('recap')), findsNothing);
      expect(find.byKey(const Key('recap-back')), findsOneWidget);
      expect(find.text('Bateau : Alizé', findRichText: true), findsOneWidget);
      expect(
        find.text('Personnes à bord : 1', findRichText: true),
        findsOneWidget,
      );
      expect(
        find.text('Chef de bord : Marin', findRichText: true),
        findsOneWidget,
      );
      expect(
        find.text('Lieu de départ : Port-Haliguen', findRichText: true),
        findsOneWidget,
      );
      expect(find.byKey(const Key('follow-map')), findsOneWidget);
      await revealDetail(tester, find.text('Bouée verte'));
      expect(find.text('Bouée verte'), findsOneWidget);
      await revealDetail(tester, find.byKey(const Key('recap-home')));
      await tester.tap(find.byKey(const Key('recap-home')));
      await attendre(tester);
      expect(find.byKey(const Key('detail')), findsNothing);
      expect(find.text('Démarrer navigation'), findsOneWidget);
    },
  );

  testWidgets(
    'fin sans Internet : récapitulatif avec les données du téléphone (D-190, RG-NAV-14)',
    (tester) async {
      final liens = <Uri>[];
      ouvrirLien = (u) async {
        liens.add(u);
        return true;
      };
      addTearDown(() => ouvrirLien = (_) async => false);
      await naviguer(tester, destination: 'Houat');
      serveur.coupe = true;
      await toucher(tester, 'Terminer la navigation');
      await toucher(tester, 'Terminer');
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 100)),
      );
      await attendre(tester);
      await toucher(tester, 'OK');
      await attendre(tester);
      expect(liens, isEmpty);
      expect(find.byKey(const Key('recap')), findsOneWidget);
      expect(find.byKey(const Key('recap-offline')), findsOneWidget);
      expect(find.text('Alizé — Houat'), findsOneWidget);
      expect(find.text('Personnes à bord : 1'), findsOneWidget);
      expect(find.text('Distance : 0,0 milles'), findsOneWidget);
      // Positions du téléphone : la carte reste affichée.
      expect(find.byKey(const Key('follow-map')), findsOneWidget);
      // Flèche retour de la barre de titre : retour à l'accueil.
      await tester.tap(find.byKey(const Key('recap-back')));
      await attendre(tester);
      expect(find.byKey(const Key('recap')), findsNothing);
      expect(find.text('Démarrer navigation'), findsOneWidget);
    },
  );

  testWidgets(
    '« Reprendre la dernière navigation » depuis l\'accueil (RG-NAV-12)',
    (tester) async {
      serveur.navigationEnCours = true;
      await connecter(tester);
      await toucher(tester, 'Reprendre la dernière navigation');
      // D-414 : navigation inconnue du téléphone : reprise sans question.
      await attendre(tester);
      expect(find.byKey(const Key('join-question')), findsNothing);
      expect(find.byKey(const Key('voyage-name')), findsOneWidget);
      expect(find.text('Alizé — Houat'), findsOneWidget);
      expect(find.text('Position'), findsOneWidget);
      expect(find.text('Terminer la navigation'), findsOneWidget);
      expect(serveur.elements.where((e) => e.$1 == 'rejoindre'), isEmpty);
      // Positions automatiques d'office (RG-NAV-33).
      expect(find.byKey(const Key('next-auto-position')), findsOneWidget);
    },
  );

  testWidgets(
    'navigation déjà rejointe par ce téléphone : ajouts et positions automatiques, sans la fin (D-414, RG-NAV-39)',
    (tester) async {
      serveur.navigationEnCours = true;
      await connecter(tester);
      await rejointeParCeTelephone(tester);
      await toucher(tester, 'Reprendre la dernière navigation');
      await attendre(tester);
      expect(find.text('Alizé — Houat'), findsOneWidget);
      expect(find.byKey(const Key('joined-info')), findsOneWidget);
      expect(find.text('Terminer la navigation'), findsNothing);
      expect(find.byKey(const Key('next-auto-position')), findsOneWidget);
      final rejoindre = serveur.elements.firstWhere((e) => e.$1 == 'rejoindre');
      expect(rejoindre.$2, 'n1');
      expect((rejoindre.$3 as Map)['appareilId'], isNotEmpty);
      // Une position manuelle part pour la navigation rejointe.
      await toucher(tester, 'Position');
      await attendre(tester);
      expect(
        serveur.elements.where(
          (e) =>
              e.$1 == 'evenement' &&
              (e.$3 as Map)['type'] == 'position_manuelle',
        ),
        isNotEmpty,
      );
      expect(
        serveur.elements.where(
          (e) =>
              e.$1 == 'evenement' &&
              (e.$3 as Map)['type'] == 'position_automatique',
        ),
        isEmpty,
      );
    },
  );

  testWidgets(
    'iPhone : navigation d\'un autre téléphone déjà rejointe, sans SMS (D-414, RG-IOS-02)',
    (tester) async {
      serveur.navigationEnCours = true;
      await connecter(tester, plateforme: 'ios');
      await rejointeParCeTelephone(tester);
      await toucher(tester, 'Reprendre la dernière navigation');
      await attendre(tester);
      expect(find.byKey(const Key('joined-info')), findsOneWidget);
      expect(find.text('Terminer la navigation'), findsNothing);
      final rejoindre = serveur.elements.firstWhere((e) => e.$1 == 'rejoindre');
      expect(rejoindre.$2, 'n1');
      await toucher(tester, 'Position');
      await attendre(tester);
      expect(
        serveur.elements.where(
          (e) =>
              e.$1 == 'evenement' &&
              (e.$3 as Map)['type'] == 'position_manuelle',
        ),
        isNotEmpty,
      );
      expect(sms.preremplis, isEmpty);
      expect(sms.envoyes, isEmpty);
    },
  );

  testWidgets(
    'iPhone : avertissement au démarrage, aucun SMS, SOS sans Internet (RG-IOS-02 à RG-IOS-04)',
    (tester) async {
      await connecter(tester, plateforme: 'ios');
      await toucher(tester, 'Démarrer navigation');
      await reveal(tester, find.byKey(const Key('ios-start-warning')));
      expect(find.byKey(const Key('ios-start-warning')), findsOneWidget);
      // Claire est ami sans e-mail : elle ne sera pas prévenue.
      expect(
        find.text('Amis sans e-mail, qui ne seront pas prévenus : Claire'),
        findsOneWidget,
      );
      // Pas de colonne « SMS » parmi les personnes alertées (RG-IOS-02).
      expect(
        find.byWidgetPredicate(
          (w) =>
              w.key is ValueKey<String> &&
              (w.key as ValueKey<String>).value.startsWith('alert-sms-'),
        ),
        findsNothing,
      );
      await demarrer(tester);
      expect(find.text('Envoi de SMS'), findsNothing);
      expect(find.textContaining('SMS'), findsNothing);
      await toucher(tester, 'OK');

      serveur.coupe = true;
      await toucher(tester, 'SOS - Mayday');
      await toucher(tester, 'Confirmer le SOS');
      await attendre(tester);
      expect(
        find.textContaining('Sans Internet, l\'alerte au serveur ne peut pas'),
        findsOneWidget,
      );
      expect(sms.preremplis, isEmpty);
      expect(sms.envoyes, isEmpty);
    },
  );

  testWidgets(
    '« Ajouter une personne » : nouveau contact coché, enregistré au démarrage avec le périmètre choisi (RG-NAV-26, RG-PAR-02)',
    (tester) async {
      await connecter(tester);
      await toucher(tester, 'Démarrer navigation');
      await reveal(tester, find.byKey(const Key('start-add-person')));
      await tester.tap(find.byKey(const Key('start-add-person')));
      await attendre(tester);
      await tester.enterText(find.byKey(const Key('add-name')), 'Paul');
      await tester.enterText(
        find.byKey(const Key('add-phone')),
        '+33622222222',
      );
      await attendre(tester);
      await toucher(tester, 'Ajouter');
      // D-215 : deux boutons de portée.
      expect(
        tester.widget(find.byKey(const Key('add-scope-voyage'))),
        isA<FilledButton>(),
      );
      expect(
        tester.widget(find.byKey(const Key('add-scope-navigator'))),
        isA<FilledButton>(),
      );
      await tester.tap(find.byKey(const Key('add-scope-voyage')));
      await attendre(tester);
      expect(find.text('Paul'), findsOneWidget);
      expect(
        find.text('Nouveau contact, enregistré au démarrage'),
        findsOneWidget,
      );
      await demarrer(tester);
      await attendre(tester);
      final (_, navId, c) = serveur.elements.firstWhere(
        (e) => e.$1 == 'demarrage',
      );
      final ajout = serveur.contactsAjoutes.single;
      expect(ajout['nom'], 'Paul');
      expect(ajout['perimetre'], 'navigation');
      expect(ajout['navigationId'], navId);
      // D-186 : l'ami est invité ; « inviter » ne part pas.
      expect(ajout.containsKey('inviter'), isFalse);
      // Q-102 : sans adresse, « E-mail » est décoché (alertes du serveur) ;
      // « SMS » est coché.
      expect((c as Map)['personnesAlertees'], isNot(contains(ajout['id'])));
      // SMS de début prérempli aussi pour la nouvelle personne.
      expect(sms.preremplis.last.$1, contains('+33622222222'));
    },
  );

  testWidgets('destination choisie sur une carte (RG-NAV-04)', (tester) async {
    SeaMap.tilesEnabled = false;
    await connecter(tester);
    await toucher(tester, 'Démarrer navigation');
    await tester.tap(find.byKey(const Key('start-destination-map')));
    await attendre(tester);
    await tester.tap(find.byKey(const Key('destination-map')));
    await attendre(tester);
    // D-331 : le serveur nomme le point touché.
    expect(serveur.appels, contains('GET /v1/lieu'));
    expect(find.text('Port-Tudy'), findsOneWidget);
    await tester.tap(find.byKey(const Key('destination-validate')));
    await attendre(tester);
    final champ = tester.widget<TextField>(
      find.byKey(const Key('start-destination')),
    );
    expect(champ.controller!.text, 'Port-Tudy');
    await demarrer(tester);
    final c = serveur.elements.firstWhere((e) => e.$1 == 'demarrage').$3 as Map;
    final d = c['destination'] as Map;
    // Seul le nom du lieu part, jamais les coordonnées.
    expect(d['texte'], 'Port-Tudy');
    expect(d.containsKey('position'), isFalse);
  });

  testWidgets('point sans nom sur la carte : rien à valider (D-331)', (
    tester,
  ) async {
    SeaMap.tilesEnabled = false;
    serveur.nomLieu = null;
    await connecter(tester);
    await toucher(tester, 'Démarrer navigation');
    await tester.tap(find.byKey(const Key('start-destination-map')));
    await attendre(tester);
    await tester.tap(find.byKey(const Key('destination-map')));
    await attendre(tester);
    expect(find.textContaining('Aucun nom de lieu'), findsOneWidget);
    final valider = tester.widget<TextButton>(
      find.byKey(const Key('destination-validate')),
    );
    expect(valider.onPressed, isNull);
  });

  testWidgets('mode nuit de l\'écran de navigation, le même dans « Vitesse & '
      'cap » et les boîtes de dialogue (RG-NAV-46, D-344)', (tester) async {
    addTearDown(() => modeNuit.value = false);
    await naviguer(tester);
    Color? fondBouton() => tester
        .widget<OutlinedButton>(find.byKey(const Key('mode-nuit')))
        .style
        ?.backgroundColor
        ?.resolve(const {});
    ThemeData theme(String texte) =>
        Theme.of(tester.element(find.text(texte).first));
    expect(fondBouton(), Colors.white);
    expect(theme('Note').scaffoldBackgroundColor, isNot(Colors.black));

    await tester.tap(find.byKey(const Key('mode-nuit')));
    await attendre(tester);
    expect(fondBouton(), Colors.black);
    expect(theme('Note').scaffoldBackgroundColor, Colors.black);
    expect(theme('Note').colorScheme.onSurface, rougeNuit);

    // Boîte de dialogue de la note : noire aussi.
    await toucher(tester, 'Note');
    expect(
      Theme.of(tester.element(find.byType(AlertDialog))).colorScheme.surface,
      Colors.black,
    );
    Navigator.of(tester.element(find.byType(AlertDialog))).pop();
    await attendre(tester);

    // « Instruments » s'ouvre en mode nuit ; le retour au jour vaut pour
    // les deux écrans (RG-NAV-73).
    dernierInstrument = 0;
    await toucher(tester, 'Instruments');
    expect(
      tester.widget<Scaffold>(find.byType(Scaffold).last).backgroundColor,
      Colors.black,
    );
    await tester.tap(find.byKey(const Key('mode-nuit')));
    await attendre(tester);
    await tester.tap(find.byKey(const Key('instruments-retour')));
    await attendre(tester);
    expect(fondBouton(), Colors.white);
    expect(theme('Note').scaffoldBackgroundColor, isNot(Colors.black));
  });

  testWidgets('« Météo » : ouvre directement le site du compte, la météo '
      'marine de Météo-France par défaut (RG-NAV-45, D-346)', (tester) async {
    final ouverts = <Uri>[];
    ouvrirLien = (u) async {
      ouverts.add(u);
      return true;
    };
    addTearDown(() => ouvrirLien = (_) async => false);
    await naviguer(tester);
    await toucher(tester, 'Météo');
    expect(ouverts, [Uri.parse('https://meteofrance.com/meteo-marine')]);
    expect(find.text('Position'), findsOneWidget);
    expect(
      serveur.adresses
          .lastWhere((u) => u.path.endsWith('/v1/sites-meteo'))
          .queryParameters
          .keys,
      containsAll(['latitude', 'longitude']),
    );

    // Site changé dans « Paramètres ».
    for (final s in serveur.sitesMeteo) {
      s['choisi'] = s['id'] == 'm1';
    }
    await toucher(tester, 'Météo');
    expect(
      ouverts.last,
      Uri.parse('https://meteofrance.com/recherche/Lorient'),
    );
    expect(serveur.choixMeteo, isEmpty);
  });

  testWidgets('« Météo » sans serveur : Météo-France proposée (RG-NAV-45)', (
    tester,
  ) async {
    final ouverts = <Uri>[];
    ouvrirLien = (u) async {
      ouverts.add(u);
      return true;
    };
    addTearDown(() => ouvrirLien = (_) async => false);
    await naviguer(tester);
    serveur.coupe = true;
    await toucher(tester, 'Météo');
    expect(find.byKey(const Key('weather-error')), findsOneWidget);
    await toucher(tester, 'Météo-France');
    expect(ouverts, [Uri.parse('https://meteofrance.com/meteo-marine')]);
  });

  testWidgets('même taille de police pour tous les boutons de la navigation, '
      'texte du téléphone agrandi ou non (D-339)', (tester) async {
    await naviguer(tester);
    for (final echelle in [1.0, 1.3]) {
      tester.platformDispatcher.textScaleFactorTestValue = echelle;
      addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
      await tester.drag(
        find.byType(Scrollable).hitTestable().first,
        const Offset(0, 3000),
      );
      await attendre(tester);
      final tailles = <String, double>{};
      for (final b in [
        'Météo',
        'Windy',
        'Instruments',
        'Position',
        'Note',
        'Photo',
        'Vocal',
        'PAN - Incident',
        'SOS - Mayday',
        'Terminer la navigation',
      ]) {
        final f = find.descendant(
          of: find.byWidgetPredicate((w) => w is FilledButton),
          matching: find.text(b),
        );
        if (f.evaluate().isEmpty) await reveal(tester, f);
        final p = tester.renderObject<RenderParagraph>(
          find.descendant(of: f, matching: find.byType(RichText)),
        );
        // Taille vraiment affichée : celle du texte, réduction comprise.
        final affichee = tester.getRect(f).height / p.size.height;
        tailles[b] = p.textScaler.scale(p.text.style!.fontSize!) * affichee;
      }
      final premiere = tailles.values.first;
      for (final e in tailles.entries) {
        expect(e.value, closeTo(premiere, .01), reason: '${e.key} à $echelle');
      }
    }
  });

  testWidgets(
    'note du journal modifiée puis supprimée depuis le téléphone (RG-JRN-06)',
    (tester) async {
      await naviguer(tester);
      await toucher(tester, 'Note');
      await tester.enterText(find.byKey(const Key('note-text')), 'Cap au 270');
      await toucher(tester, 'Valider l\'envoi');
      await toucher(tester, 'OK');
      await toucher(tester, 'Cap au 270');
      await toucher(tester, 'Modifier');
      await tester.enterText(find.byKey(const Key('note-text')), 'Cap au 280');
      await toucher(tester, 'Valider l\'envoi');
      expect(find.text('Cap au 280'), findsOneWidget);
      final patch = serveur.appels.lastWhere((a) => a.startsWith('PATCH'));
      expect(patch, contains('/evenements/'));
      expect(serveur.corps[patch], {'texte': 'Cap au 280'});
      await toucher(tester, 'Cap au 280');
      await toucher(tester, 'Supprimer');
      await tester.tap(find.text('Supprimer').last);
      await attendre(tester);
      expect(find.text('Cap au 280'), findsNothing);
      expect(serveur.appels.last, startsWith('DELETE'));
    },
  );

  testWidgets(
    'autorisation SMS accordée : SMS de début et de position envoyés automatiquement (D-158)',
    (tester) async {
      sms.autorisee = true;
      serveur.smsParType = {'debut': true, 'positionsManuelles': true};
      await naviguer(tester);
      // SMS de début parti tout seul, sans application SMS ; plus de SMS
      // météo (RG-SMS-10, D-411).
      expect(sms.preremplis, isEmpty);
      expect(sms.envoyes.length, 1);
      expect(sms.envoyes.first.$3, contains('début de navigation'));
      await toucher(tester, 'Position');
      expect(
        find.text('SMS : envoyé automatiquement à 1 destinataire'),
        findsOneWidget,
      );
      expect(sms.envoyes.length, 2);
      expect(sms.envoyes.any((e) => e.$3.contains('météo')), isFalse);
      // RG-SMS-09 : lien vers la navigation dans le SMS de position.
      expect(sms.envoyes[1].$3, contains('Suivre la navigation : '));
      expect(sms.preremplis, isEmpty);
    },
  );
}
