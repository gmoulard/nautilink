import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/api.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/notifications.dart';
import 'package:nautilink/reel/file_attente.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/compte.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show reveal;

/// Faux serveur avec les contacts, les invitations, les accès, les
/// paramètres et l'historique des alertes SOS tenus en mémoire (TODO-5.7).
class FauxServeurCompte extends FauxServeurNautiLink {
  static const _champsAmi = {
    'id',
    'nom',
    'telephone',
    'email',
    'perimetre',
    'navigationId',
    'inviter',
  };
  final contacts = <String, Map<String, Object?>>{
    'c1': {
      'id': 'c1',
      'nom': 'Claire',
      'telephone': '+33612345678',
      'email': 'claire@example.org',
      'perimetre': 'navigateur',
      'etatInvitation': 'acceptee',
      'utilisateurId': 'u2',
    },
  };
  final invitations = <Map<String, Object?>>[];
  final acces = <Map<String, Object?>>[
    {
      'id': 'a1',
      'ami': {'id': 'u2', 'nom': 'Claire'},
      'perimetre': 'navigateur',
      'navigationId': null,
    },
  ];
  final parametres = <String, Object?>{
    'smsActifs': true,
    'smsParType': <String, Object?>{'debut': true, 'notes': true},
    'frequenceParDefaut': 60,
  };
  List<Object?> alertes = [];

  /// Code d'erreur 5xx rendu aux modifications (serveur en panne).
  int? panne;

  http.Response? _compte(http.Request r, String chemin, Object? c) {
    if (!(r.headers['Authorization'] ?? '').startsWith('Bearer A')) {
      return null;
    }
    final m = c is Map ? c.cast<String, Object?>() : <String, Object?>{};
    final ecriture = r.method != 'GET';
    if (ecriture && panne != null && chemin.startsWith('/v1/contacts')) {
      return erreur(panne!, 'erreur_interne', 'Panne.');
    }
    if (chemin == '/v1/contacts' && r.method == 'GET') {
      return reponse(200, {
        'contacts': contacts.values.toList(),
        'supprimes': [],
        'curseur': 'k${contacts.length}',
      });
    }
    if (chemin == '/v1/contacts' && r.method == 'POST') {
      final id = m['id'] as String;
      if (contacts.containsKey(id)) return reponse(200, contacts[id]);
      // D-186 : seuls champs d'un ami ; « inviter: false » : sans invitation.
      final inconnus = m.keys.where((k) => !_champsAmi.contains(k));
      if (inconnus.isNotEmpty) {
        return erreur(422, 'invalide', 'Champ « ${inconnus.first} » inconnu.');
      }
      final inviter = m['inviter'] != false;
      if (inviter && !emailVerifie) {
        return erreur(
          403,
          'email_non_verifie',
          'Confirmez d\'abord votre adresse e-mail.',
        );
      }
      if (inviter && m['perimetre'] == null) {
        return erreur(422, 'invalide', 'Choisissez ce que votre ami verra.');
      }
      final k = {
        ...Map.of(m)..remove('inviter'),
        'etatInvitation': inviter ? 'envoyee' : 'aucune',
      };
      contacts[id] = k;
      return reponse(201, k);
    }
    // « Renvoyer l'invitation » (RG-PAR-05, D-197) : même canal que la
    // dernière invitation, tant que l'ami n'a pas de compte.
    if (chemin.endsWith('/renvoi-invitation') && r.method == 'POST') {
      final id = chemin.split('/')[3];
      final k = contacts[id]!;
      if (k['utilisateurId'] != null) {
        return erreur(409, 'ami_avec_compte', 'Cet ami a un compte NautiLink.');
      }
      final derniere = invitations.lastWhere((i) => i['contactId'] == id);
      derniere['etat'] = 'annulee';
      final i = {
        ...derniere,
        'id': 'i${invitations.length + 1}',
        'lien':
            'https://essai.example/nautilink/invitation?jeton=J${invitations.length + 1}',
        'etat': 'envoyee',
      };
      invitations.add(i);
      k['etatInvitation'] = 'envoyee';
      return reponse(201, i);
    }
    if (chemin.startsWith('/v1/contacts/')) {
      final id = chemin.split('/').last;
      final k = contacts[id];
      if (k == null) return erreur(404, 'introuvable', 'Introuvable.');
      if (r.method == 'DELETE') {
        contacts.remove(id);
        return reponse(204);
      }
      final inconnus = m.keys.where(
        (k) => !_champsAmi.contains(k) || k == 'inviter' || k == 'id',
      );
      if (inconnus.isNotEmpty) {
        return erreur(422, 'invalide', 'Champ « ${inconnus.first} » inconnu.');
      }
      k.addAll(m);
      return reponse(200, k);
    }
    if (chemin == '/v1/invitations' && r.method == 'GET') {
      return reponse(200, invitations);
    }
    if (chemin == '/v1/invitations' && r.method == 'POST') {
      final k = contacts[m['contactId']]!;
      for (final i in invitations) {
        if (i['contactId'] == m['contactId'] && i['etat'] == 'envoyee') {
          i['etat'] = 'annulee';
        }
      }
      final i = {
        ...m,
        'id': 'i${invitations.length + 1}',
        'telephone': k['telephone'],
        'email': k['email'],
        'lien':
            'https://essai.example/nautilink/invitation?jeton=J${invitations.length + 1}',
        'etat': 'envoyee',
      };
      invitations.add(i);
      k['etatInvitation'] = 'envoyee';
      k['perimetre'] = m['perimetre'];
      return reponse(201, i);
    }
    if (chemin.startsWith('/v1/invitations/') && r.method == 'DELETE') {
      final i = invitations.firstWhere(
        (i) => i['id'] == chemin.split('/').last,
      );
      i['etat'] = 'annulee';
      contacts[i['contactId']]!['etatInvitation'] = 'annulee';
      return reponse(204);
    }
    if (chemin == '/v1/acces') return reponse(200, acces);
    if (chemin.startsWith('/v1/acces/')) {
      final id = chemin.split('/').last;
      final a = acces.firstWhere((a) => a['id'] == id);
      if (r.method == 'DELETE') {
        acces.remove(a);
        for (final k in contacts.values) {
          if (k['utilisateurId'] == (a['ami'] as Map)['id']) {
            k['etatInvitation'] = 'aucune';
          }
        }
        return reponse(204);
      }
      a.addAll(m);
      for (final k in contacts.values) {
        if (k['utilisateurId'] == (a['ami'] as Map)['id']) {
          k['perimetre'] = m['perimetre'];
        }
      }
      return reponse(200, a);
    }
    if (chemin == '/v1/parametres') {
      if (r.method == 'PATCH') {
        final t = m['smsParType'];
        final types = parametres['smsParType'] as Map<String, Object?>;
        parametres.addAll({...m}..remove('smsParType'));
        if (t is Map) types.addAll(t.cast<String, Object?>());
      }
      return reponse(200, parametres);
    }
    if (chemin == '/v1/alertes-sos' && r.method == 'GET') {
      return reponse(
        200,
        r.url.queryParameters['bateauId'] == 'b1' ? alertes : [],
      );
    }
    return null;
  }

  @override
  MockClient get client {
    final parent = super.client;
    return MockClient((r) async {
      if (coupe) throw http.ClientException('pas de réseau');
      final chemin = r.url.path.replaceFirst(RegExp(r'^.*/api'), '');
      final c = r.body.isEmpty ? null : jsonDecode(r.body);
      final rep = _compte(r, chemin, c);
      if (rep != null) {
        appels.add('${r.method} $chemin');
        corps['${r.method} $chemin'] = c;
        return rep;
      }
      final copie = http.Request(r.method, r.url)
        ..headers.addAll(r.headers)
        ..bodyBytes = r.bodyBytes;
      return http.Response.fromStream(await parent.send(copie));
    });
  }

  DepotReel depotSur(
    StockageSession session,
    BaseLocale base, {
    String plateforme = 'android',
    NotificationsPush? notifications,
  }) {
    final api = ClientApi(
      base: 'https://essai.example/nautilink/api',
      session: session,
      client: client,
    )..attendre = (_) async {};
    return DepotReel(
      api: api,
      session: session,
      base: base,
      plateforme: plateforme,
      notifications: notifications,
      file: FileAttente(
        base: base,
        api: api,
        appareilId: session.appareilId,
        planifier: (_, _) {},
      ),
    );
  }
}

void setPhone(WidgetTester tester) {
  tester.view.physicalSize = const Size(1080, 2400);
  tester.view.devicePixelRatio = 2.5;
  addTearDown(tester.view.reset);
}

Future<void> tapText(WidgetTester tester, String text) async {
  final f = find.text(text).hitTestable();
  if (f.evaluate().isEmpty) {
    await tester.scrollUntilVisible(
      find.text(text),
      200,
      scrollable: find.byType(Scrollable).hitTestable().first,
    );
    await tester.pumpAndSettle();
  }
  await tester.tap(find.text(text).hitTestable().first);
  await tester.pumpAndSettle();
}

Future<void> tapKey(WidgetTester tester, String key) async {
  final f = find.byKey(Key(key));
  await tester.ensureVisible(f);
  await tester.pumpAndSettle();
  await tester.tap(f);
  await tester.pumpAndSettle();
}

void main() {
  late FauxServeurCompte serveur;
  late BaseLocale base;
  late StockageSession session;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    FlutterSecureStorage.setMockInitialValues({});
    session = await StockageSession.ouvrir();
    base = BaseMemoire();
    serveur = FauxServeurCompte();
  });

  group('dépôt', () {
    test('contact ajouté hors connexion : visible tout de suite (SOS compris), envoyé au retour sans doublon (RG-COM-06, RG-CTC-03)', () async {
      final d = serveur.depotSur(session, base);
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      expect(d.contacts.single.nom, 'Claire');

      serveur.coupe = true;
      final id = await d.compte.ajouterContact(
        nom: 'Marc',
        telephone: '+33698765432',
        perimetre: 'navigateur',
      );
      await d.modifierContact('c1', {'nom': 'Claire M.'});
      final marc = d.contacts.firstWhere((c) => c.id == id);
      expect(marc.telephone, '+33698765432');
      expect(marc.enAttente, isTrue);
      expect(d.contacts.firstWhere((c) => c.id == 'c1').nom, 'Claire M.');
      expect(d.compte.enAttente.length, 2);

      // Après un redémarrage de l'application, toujours là.
      final d2 = serveur.depotSur(session, base);
      await d2.ouvrir();
      expect(d2.contacts.map((c) => c.nom), ['Claire M.', 'Marc']);

      serveur.coupe = false;
      await d2.actualiser();
      expect(d2.compte.enAttente, isEmpty);
      expect(serveur.corps['POST /v1/contacts'], containsPair('id', id));
      expect(serveur.corps['PATCH /v1/contacts/c1'], {'nom': 'Claire M.'});
      expect(serveur.contacts[id]!['nom'], 'Marc');
      expect(d2.contacts.every((c) => !c.enAttente), isTrue);

      // Renvoi du même ajout : pas de doublon (200).
      await d2.compte.ajouterContact(
        nom: 'X',
        email: 'x@example.org',
        perimetre: 'navigateur',
      );
      expect(serveur.contacts.length, 3);
      d.dispose();
      d2.dispose();
    });

    test('erreur 5xx : modification gardée ; refus 4xx : retirée avec son message (D-136)', () async {
      final d = serveur.depotSur(session, base);
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      serveur.panne = 503;
      await d.modifierContact('c1', {'nom': 'Claire M.'});
      expect(d.compte.enAttente.length, 1);
      expect(d.contacts.single.nom, 'Claire M.');
      serveur.panne = null;
      await d.compte.envoyer();
      expect(serveur.contacts['c1']!['nom'], 'Claire M.');
      expect(d.compte.enAttente, isEmpty);

      await d.modifierContact('c1', {'role': 'ami'});
      expect(d.compte.enAttente, isEmpty);
      expect(d.compte.dernierRefus, 'Champ « role » inconnu.');
      d.dispose();
    });

    test('adresse non confirmée : l\'ami est ajouté sans invitation, par « inviter: false » (RG-CPT-09, D-185, D-186)', () async {
      final d = serveur.depotSur(session, base);
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      serveur.emailVerifie = false;
      final id = await d.compte.ajouterContact(
        nom: 'Marc',
        telephone: '06 98 76 54 32',
        perimetre: 'navigateur',
      );
      expect(
        serveur.corps['POST /v1/contacts'],
        containsPair('inviter', false),
      );
      expect(serveur.contacts[id]!['etatInvitation'], 'aucune');
      expect(serveur.contacts[id]!['telephone'], '06 98 76 54 32');
      expect(d.compte.dernierRefus, 'Confirmez d\'abord votre adresse e-mail.');
      d.dispose();
    });

    test(
      'adresse confirmée par le lien : annoncée à l\'accueil une fois (D-285)',
      () async {
        serveur.emailVerifie = false;
        final d = serveur.depotSur(session, base);
        await d.ouvrir();
        await d.connexion('marin@example.org', 'secret123');
        expect(d.adresseConfirmee, isFalse);
        serveur.emailVerifie = true;
        await d.actualiser();
        expect(d.adresseConfirmee, isTrue);
        d.oublierAdresseConfirmee();
        await d.actualiser();
        expect(d.adresseConfirmee, isFalse);
        d.dispose();
      },
    );

    test('paramètres : seuls les champs changés partent, hors connexion gardés (RG-PRM-01, RG-COM-04)', () async {
      final d = serveur.depotSur(session, base);
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      await d.modifierParametres({'frequenceParDefaut': 120});
      expect(serveur.corps['PATCH /v1/parametres'], {
        'frequenceParDefaut': 120,
      });
      expect(d.parametres?.frequenceParDefaut, 120);

      serveur.coupe = true;
      await d.modifierParametres({
        'smsParType': {'notes': false},
      });
      expect(d.parametres?.smsParType['notes'], isFalse);
      expect(d.parametres?.smsParType['debut'], isTrue);
      // Modifié sur le Web entre-temps : la fréquence du Web reste.
      serveur.parametres['frequenceParDefaut'] = 30;
      serveur.coupe = false;
      await d.actualiser();
      expect(serveur.corps['PATCH /v1/parametres'], {
        'smsParType': {'notes': false},
      });
      expect(d.parametres?.frequenceParDefaut, 30);
      expect(d.parametres?.smsParType['notes'], isFalse);
      d.dispose();
    });

    test('invitation par téléphone, annulation, périmètre, retrait (RG-PAR-02 à RG-PAR-06)', () async {
      final d = serveur.depotSur(session, base);
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      final id = await d.compte.ajouterContact(
        nom: 'Marc',
        telephone: '+33698765432',
        perimetre: 'navigateur',
      );
      final i = await d.compte.inviter(
        contactId: id,
        canal: 'telephone',
        perimetre: 'navigation',
        navigationId: 'n0',
      );
      expect(i.lien, contains('/invitation?jeton='));
      expect(serveur.corps['POST /v1/invitations'], {
        'contactId': id,
        'canal': 'telephone',
        'perimetre': 'navigation',
        'navigationId': 'n0',
      });
      expect(
        d.contacts.firstWhere((c) => c.id == id).etatInvitation,
        'envoyee',
      );
      await d.compte.annulerInvitation(i.id);
      expect(
        d.contacts.firstWhere((c) => c.id == id).etatInvitation,
        'annulee',
      );

      await d.compte.changerPerimetre('a1', 'navigation', navigationId: 'n1');
      expect(serveur.corps['PATCH /v1/acces/a1'], {
        'perimetre': 'navigation',
        'navigationId': 'n1',
      });
      await d.compte.retirerAcces('a1');
      expect(
        d.contacts.firstWhere((c) => c.id == 'c1').etatInvitation,
        'aucune',
      );

      serveur.coupe = true;
      await expectLater(d.compte.invitations(), throwsA(isA<HorsConnexion>()));
      d.dispose();
    });

    test('historique des alertes : statuts des SMS et e-mails ; alerte encore en file montrée (RG-SOS-13, RG-COM-06)', () async {
      serveur.alertes = [
        {
          'id': 's1',
          'bateauId': 'b1',
          'heureDeclenchement': '2026-11-21T15:02:00+01:00',
          'naturePosition': 'actuelle',
          'position': {
            'latitude': 47.4183,
            'longitude': -3.107,
            'heureAcquisition': '2026-11-21T15:02:00+01:00',
          },
          'sms': [
            {
              'contactId': 'c1',
              'telephone': '+33612345678',
              'rang': 1,
              'statut': 'livraison_confirmee',
            },
          ],
          'emailsEnvoyesA': ['claire@example.org'],
        },
      ];
      final d = serveur.depotSur(session, base);
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      expect(d.alertes.single.sms.single.statut, 'livraison_confirmee');
      expect(d.alertes.single.position?.latitude, 47.4183);

      serveur.coupe = true;
      await d.file.alerteSos('s2', {
        'bateauId': 'b1',
        'heureDeclenchement': '2026-11-25T10:00:00+01:00',
        'naturePosition': 'aucune',
      });
      final l = await d.compte.alertesEnAttente();
      expect(l.single.id, 's2');
      expect(l.single.enAttente, isTrue);
      d.dispose();
    });
  });

  group('écrans', () {
    Future<DepotReel> ouvrir(
      WidgetTester tester, {
      String plateforme = 'android',
      NotificationsPush? notifications,
    }) async {
      setPhone(tester);
      final d = serveur.depotSur(
        session,
        base,
        plateforme: plateforme,
        notifications: notifications,
      );
      await tester.runAsync(
        () => d.connexion('marin@example.org', 'secret123'),
      );
      await tester.pumpWidget(NautiLinkApp(depot: d));
      await tester.pumpAndSettle();
      return d;
    }

    Future<void> menu(WidgetTester tester, String entree) async {
      await tester.tap(find.byType(PopupMenuButton<String>));
      await tester.pumpAndSettle();
      await tapText(tester, entree);
    }

    testWidgets(
      'contacts : des amis, sans case de rôle, ajout avec le périmètre, invitation par téléphone par SMS (D-176)',
      (tester) async {
        await ouvrir(tester);
        await menu(tester, 'Mes amis');
        expect(find.text('Claire'), findsOneWidget);
        expect(find.text('Invitation acceptée'), findsOneWidget);
        expect(find.byType(CheckboxListTile), findsNothing);
        expect(
          find.textContaining('Chaque contact est un ami'),
          findsOneWidget,
        );

        await tapKey(tester, 'contact-add');
        expect(find.byType(CheckboxListTile), findsNothing);
        await tester.enterText(find.byKey(const Key('contact-name')), 'Marc');
        await tester.enterText(
          find.byKey(const Key('contact-phone')),
          '+33698765432',
        );
        await tester.pumpAndSettle();
        await tapKey(tester, 'contact-save');
        // Chaque ami est invité : choix du périmètre (RG-CTC-04, RG-PAR-02).
        expect(find.text('Ce que l\'ami voit'), findsOneWidget);
        // D-221 : deux boutons de portée.
        expect(
          tester.widget(find.byKey(const Key('scope-navigateur'))),
          isA<FilledButton>(),
        );
        await tapKey(tester, 'scope-navigation');
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
        final post = serveur.corps['POST /v1/contacts'] as Map;
        expect(post['perimetre'], 'navigation');
        expect(post['navigationId'], 'n1');
        expect(post.containsKey('inviter'), isFalse);
        expect(find.text('Marc'), findsOneWidget);

        // Fiche du contact : invitation par téléphone, lien et SMS (Android).
        await tapText(tester, 'Marc');
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
        await tapKey(tester, 'invite-phone');
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('invitation-link')), findsOneWidget);
        expect(find.byKey(const Key('invitation-sms')), findsOneWidget);
        expect(find.byKey(const Key('invitation-cancel')), findsOneWidget);
      },
    );

    testWidgets(
      '« Invitation non envoyée » dans la liste et sur la fiche tant que l\'e-mail n\'est pas parti, à jour à la relecture (RG-NOT-08, D-209)',
      (tester) async {
        serveur.contacts['c2'] = {
          'id': 'c2',
          'nom': 'Léa',
          'email': 'lea@example.org',
          'perimetre': 'navigateur',
          'etatInvitation': 'envoyee',
          'invitationNonEnvoyee': true,
        };
        final d = await ouvrir(tester);
        await menu(tester, 'Mes amis');
        Text etat() =>
            tester.widget<Text>(find.byKey(const Key('invitation-state-c2')));
        expect(etat().data, 'Invitation non envoyée');
        // L'e-mail est parti : relecture.
        serveur.contacts['c2'] = {
          ...serveur.contacts['c2']!,
          'invitationNonEnvoyee': false,
        };
        await tester.runAsync(d.actualiser);
        await tester.pumpAndSettle();
        expect(etat().data, 'Invitation envoyée, pas encore acceptée');
      },
    );

    testWidgets(
      'liste des amis : « Renvoyer l\'invitation » tant que l\'ami n\'a pas de compte, expirée comprise (RG-PAR-05, D-197)',
      (tester) async {
        serveur.contacts['c2'] = {
          'id': 'c2',
          'nom': 'Léa',
          'email': 'lea@example.org',
          'perimetre': 'navigateur',
          'etatInvitation': 'expiree',
        };
        serveur.contacts['c3'] = {
          'id': 'c3',
          'nom': 'Marc',
          'telephone': '+33698765432',
          'perimetre': 'navigateur',
          'etatInvitation': 'envoyee',
        };
        serveur.invitations.addAll([
          {
            'id': 'i1',
            'contactId': 'c2',
            'canal': 'email',
            'email': 'lea@example.org',
            'perimetre': 'navigateur',
            'lien': 'https://essai.example/nautilink/invitation?jeton=J1',
            'etat': 'expiree',
          },
          {
            'id': 'i2',
            'contactId': 'c3',
            'canal': 'telephone',
            'telephone': '+33698765432',
            'perimetre': 'navigateur',
            'lien': 'https://essai.example/nautilink/invitation?jeton=J2',
            'etat': 'envoyee',
          },
        ]);
        await ouvrir(tester, plateforme: 'ios');
        await menu(tester, 'Mes amis');
        expect(
          find.text(
            'Invitation expirée : valable un mois, elle n\'a pas été acceptée',
          ),
          findsOneWidget,
        );
        // Claire a un compte : pas de renvoi.
        expect(find.byKey(const Key('invitation-resend-c1')), findsNothing);
        expect(find.byKey(const Key('invitation-resend-c3')), findsOneWidget);

        // Par e-mail : le serveur envoie la nouvelle invitation.
        await tapKey(tester, 'invitation-resend-c2');
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
        expect(serveur.invitations.last['canal'], 'email');
        expect(serveur.invitations.last['etat'], 'envoyee');
        expect(find.byKey(const Key('invitation-resend-c2')), findsOneWidget);
        expect(
          find.text('Invitation envoyée, pas encore acceptée'),
          findsWidgets,
        );

        // Par téléphone sur iPhone : lien à copier, sans SMS (RG-IOS-02).
        await tapKey(tester, 'invitation-resend-c3');
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('invitation-link')), findsOneWidget);
        expect(find.textContaining('jeton=J4'), findsOneWidget);
      },
    );

    testWidgets(
      'contacts hors connexion : liste locale, message ; iPhone : lien sans SMS',
      (tester) async {
        final d = await ouvrir(tester, plateforme: 'ios');
        serveur.coupe = true;
        await tester.runAsync(d.actualiser);
        await tester.pumpAndSettle();
        await menu(tester, 'Mes amis');
        expect(find.byKey(const Key('contacts-offline')), findsOneWidget);
        expect(find.text('Claire'), findsOneWidget);
        serveur.coupe = false;
        await tester.runAsync(d.actualiser);
        await tester.pumpAndSettle();
        await tapText(tester, 'Claire');
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
        // Accès accepté : périmètre et retrait, pas de nouvelle invitation.
        expect(find.byKey(const Key('invite-phone')), findsNothing);
        expect(find.byKey(const Key('scope-change')), findsOneWidget);
        expect(find.byKey(const Key('follower-remove')), findsOneWidget);
      },
    );

    testWidgets(
      'notifications push : début, fin, photo ; plus de « Position en retard » (RG-NOT-09, D-219)',
      (tester) async {
        await ouvrir(tester, notifications: _FauxPush());
        await menu(tester, 'Paramètres');
        await reveal(tester, find.byKey(const Key('push-photo')));
        for (final k in ['debut', 'fin', 'photo']) {
          expect(find.byKey(Key('push-$k')), findsOneWidget);
        }
        expect(find.byKey(const Key('push-positionEnRetard')), findsNothing);
        expect(find.text('Position en retard'), findsNothing);
      },
    );

    testWidgets(
      '« Lien public pour mes nouvelles navigations » enregistré dans le compte (RG-PAR-15)',
      (tester) async {
        await ouvrir(tester);
        await menu(tester, 'Paramètres');
        final cle = find.byKey(const Key('lien-public'));
        await reveal(tester, cle);
        expect(tester.widget<SwitchListTile>(cle).value, isTrue);
        await tester.tap(cle);
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
        expect(serveur.lienPublic, isFalse);
        expect(tester.widget<SwitchListTile>(cle).value, isFalse);
      },
    );

    testWidgets(
      '« Contribuer à la carte des trous de réseau » : coché par défaut, enregistré dans le compte (RG-PRM-11, TS-PRM-14)',
      (tester) async {
        await ouvrir(tester);
        await menu(tester, 'Paramètres');
        final cle = find.byKey(const Key('contribute-gaps'));
        await reveal(tester, cle);
        expect(
          find.text('Contribuer à la carte des trous de réseau'),
          findsOneWidget,
        );
        expect(tester.widget<SwitchListTile>(cle).value, isTrue);
        await tester.tap(cle);
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
        expect(serveur.contribuerTrousReseau, isFalse);
        expect(serveur.corps['PATCH /v1/compte'], {
          'contribuerTrousReseau': false,
        });
        expect(tester.widget<SwitchListTile>(cle).value, isFalse);
      },
    );

    testWidgets(
      'paramètres : interrupteur et types envoyés au serveur ; iPhone : SMS sans effet (RG-IOS-02)',
      (tester) async {
        await ouvrir(tester, plateforme: 'ios');
        await menu(tester, 'Paramètres');
        // Ni fréquence ni SMS des positions automatiques (D-342).
        expect(find.text('Fréquence par défaut'), findsNothing);
        expect(find.text('Positions automatiques'), findsNothing);
        await reveal(tester, find.byKey(const Key('settings-iphone')));
        expect(find.byKey(const Key('settings-iphone')), findsOneWidget);
        final notes = find.widgetWithText(SwitchListTile, 'Notes écrites');
        await reveal(tester, notes);
        await tester.tap(notes);
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pumpAndSettle();
        expect(serveur.corps['PATCH /v1/parametres'], {
          'smsParType': {'notes': false},
        });
        // D-388 : plus de réglage « Joindre la photo en MMS ».
        expect(find.byKey(const Key('photo-mms')), findsNothing);
        expect(find.textContaining('MMS'), findsNothing);
      },
    );

    testWidgets(
      '« Supprimer mon compte » depuis l\'assistance : case, mot de passe, refus, puis écran de connexion (RG-CPT-14)',
      (tester) async {
        final d = await ouvrir(tester);
        await menu(tester, 'Assistance');
        await tapKey(tester, 'assistance-delete-account');
        expect(find.textContaining('sans remboursement'), findsOneWidget);
        expect(find.textContaining('sous 30 jours'), findsOneWidget);
        FilledButton bouton() => tester.widget<FilledButton>(
          find.byKey(const Key('delete-account-button')),
        );
        await tester.enterText(
          find.byKey(const Key('delete-account-password')),
          'faux',
        );
        await tester.pumpAndSettle();
        expect(bouton().onPressed, isNull); // case non cochée
        await tapKey(tester, 'delete-account-confirm');
        expect(bouton().onPressed, isNotNull);
        await tester.runAsync(() async {
          await tester.tap(find.byKey(const Key('delete-account-button')));
          await Future<void>.delayed(const Duration(milliseconds: 100));
        });
        await tester.pumpAndSettle();
        expect(find.textContaining('Mot de passe incorrect'), findsOneWidget);
        expect(serveur.compteSupprime, isFalse);

        await tester.enterText(
          find.byKey(const Key('delete-account-password')),
          'secret123',
        );
        await tester.pumpAndSettle();
        await tester.runAsync(() async {
          await tester.tap(find.byKey(const Key('delete-account-button')));
          await Future<void>.delayed(const Duration(milliseconds: 100));
        });
        await tester.pumpAndSettle();
        expect(serveur.compteSupprime, isTrue);
        expect(d.etatSession, EtatSession.deconnecte);
        expect(
          find.text('Votre compte et toutes ses données sont supprimés.'),
          findsOneWidget,
        );
        expect(
          find.byKey(const Key('assistance-delete-account')),
          findsNothing,
        );
      },
    );

    testWidgets(
      '« Écrire à l\'équipe NautiLink » : e-mail à contact@nautilink.org, refusé hors connexion (RG-COM-09)',
      (tester) async {
        final ouvertes = <Uri>[];
        final avant = ouvrirAssistance;
        ouvrirAssistance = (u) async {
          ouvertes.add(u);
          return true;
        };
        addTearDown(() => ouvrirAssistance = avant);
        final d = await ouvrir(tester);
        await menu(tester, 'Assistance');
        expect(find.text('Par e-mail : contact@nautilink.org'), findsOneWidget);
        await tapKey(tester, 'assistance-write');
        expect(ouvertes.single.scheme, 'mailto');
        expect(ouvertes.single.path, 'contact@nautilink.org');

        serveur.coupe = true;
        await tester.runAsync(d.actualiser);
        await tester.pumpAndSettle();
        await tapKey(tester, 'assistance-write');
        expect(
          find.text('Contact de l\'équipe impossible sans Internet.'),
          findsOneWidget,
        );
        expect(ouvertes, hasLength(1));
      },
    );

    testWidgets(
      'alertes SOS, assistance, quota : historique, avertissement, souscription pas encore ouverte',
      (tester) async {
        serveur.alertes = [
          {
            'id': 's1',
            'bateauId': 'b1',
            'heureDeclenchement': '2026-11-21T15:02:00+01:00',
            'naturePosition': 'derniere_connue',
            'position': {
              'latitude': 47.4183,
              'longitude': -3.107,
              'heureAcquisition': '2026-11-21T14:40:00+01:00',
            },
            'sms': [
              {
                'contactId': 'c1',
                'telephone': '+33612345678',
                'rang': 1,
                'statut': 'livraison_confirmee',
              },
            ],
            'emailsEnvoyesA': ['claire@example.org'],
          },
        ];
        await ouvrir(tester);
        await menu(tester, 'Alertes SOS');
        expect(find.textContaining('SOS · '), findsOneWidget);
        expect(find.textContaining('Dernière position connue'), findsOneWidget);
        expect(find.text('✓ Claire · livraison confirmée'), findsOneWidget);
        expect(find.text('✓ E-mail envoyé à 1 adresse(s)'), findsOneWidget);
        await tester.tap(find.byType(BackButton).hitTestable().first);
        await tester.pumpAndSettle();

        await menu(tester, 'Assistance');
        expect(find.text('Écrire à l\'équipe NautiLink'), findsOneWidget);
        await tapKey(tester, 'assistance-warning');
        expect(find.textContaining('équipement de sécurité'), findsWidgets);
        await tester.tap(find.byType(BackButton).hitTestable().first);
        await tester.pumpAndSettle();
        await tester.tap(find.byType(BackButton).hitTestable().first);
        await tester.pumpAndSettle();

        await menu(tester, 'Offre et abonnement');
        await tapKey(tester, 'subscribe');
        expect(find.textContaining('pas encore ouvert'), findsOneWidget);
      },
    );
  });
}

/// Notifications push sans Firebase (section des paramètres).
class _FauxPush implements NotificationsPush {
  @override
  Future<String?> jeton() async => null;
  @override
  Future<bool> demander() async => false;
  @override
  Stream<String> get jetonsRenouveles => const Stream.empty();
  @override
  Stream<String> get navigationsTouchees => const Stream.empty();
  @override
  Future<String?> navigationInitiale() async => null;
  @override
  Stream<void> get avisDeCloture => const Stream.empty();
}
