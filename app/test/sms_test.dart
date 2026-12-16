import 'package:fake_async/fake_async.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nautilink/data.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/conduite.dart';
import 'package:nautilink/reel/sms.dart';
import 'package:nautilink/reel/sms_navigation.dart';

import 'faux_serveur.dart';

/// Circuit SMS de l'application Android (RG-SMS-01 à RG-SMS-09, RG-SOS-05 à
/// RG-SOS-08, RG-SOS-12, RG-SOS-16).
void main() {
  var n = 0;
  String id() => 'id${n++}';

  NavigationLocale navigation({ParametresGeneraux? parametres}) =>
      NavigationLocale(
        id: 'nav1',
        nom: 'Alizé — Houat',
        bateauId: 'b1',
        bateauNom: 'Alizé',
        debut: DateTime(2026, 11, 26, 9),
        personnesABord: 2,
        destination: 'Houat',
        personnesAlertees: const ['c1', 'c2', 'c3'],
        // Par défaut ici : le navigateur a activé tous les types (D-304).
        parametres:
            parametres ??
            const ParametresGeneraux(
              smsActifs: true,
              smsParType: {
                'positionsManuelles': true,
                'notes': true,
                'photos': true,
                'notesVocales': true,
              },
              photoEnMms: false,
              frequenceParDefaut: 60,
            ),
      );

  const contacts = [
    ContactNl(id: 'c1', nom: 'Claire', telephone: '+33611111111'),
    // Refuse les SMS dans son profil (RG-SMS-01).
    ContactNl(
      id: 'c2',
      nom: 'Paul',
      telephone: '+33622222222',
      recevoirSms: false,
    ),
    // Décoché au démarrage (RG-NAV-25).
    ContactNl(id: 'c4', nom: 'Léa', telephone: '+33644444444'),
  ];

  late FauxSms canal;
  late EnvoisSms envois;
  late SmsNavigation sms;
  late List<(String, List<Map<String, Object?>>)> statuts;

  void monter() {
    canal = FauxSms();
    envois = EnvoisSms(canal: canal, nouvelId: id);
    statuts = [];
    sms = SmsNavigation(
      canal: canal,
      envois: envois,
      profil: () => const ProfilNl(
        email: 'marin@example.org',
        nom: 'Marin',
        emailVerifie: true,
        telephone: '+33600000000',
        langue: 'fr',
      ),
      contacts: () => contacts,
      bateaux: () => const [],
      langue: () => 'fr',
      pageNavigation: (id) => 'https://essai.example/navigations/$id',
      statutsSos: (a, s) async => statuts.add((a, s)),
    );
  }

  setUp(monter);

  test('amis de la navigation : numéro, « Recevoir les SMS », cochés (RG-SMS-01, RG-NAV-25, D-176)', () {
    expect(sms.amisSms(navigation()).map((d) => d.contactId), ['c1']);
    // SOS : tous les amis avec un numéro, cochés ou non (D-298), en
    // navigation comme hors navigation.
    expect(sms.amisSos(navigation()).map((d) => d.contactId), [
      'c1',
      'c2',
      'c4',
    ]);
    expect(sms.amisSos(null).length, 3);
    // D-176 : les anciens rôles ne comptent plus, chaque contact est un ami.
    final ancien = SmsNavigation(
      canal: canal,
      envois: envois,
      profil: () => null,
      contacts: () => const [
        ContactNl(id: 'c1', nom: 'Jo', telephone: '+33633333333'),
      ],
      bateaux: () => const [],
      langue: () => 'fr',
      pageNavigation: (id) => 'https://essai.example/navigations/$id',
      statutsSos: (a, s) async {},
    );
    expect(ancien.amisSms(navigation()).length, 1);
    expect(ancien.amisSos(navigation()).length, 1);
  });

  test('heures envoyées : heure locale puis UTC (RG-PRM-07, D-146)', () async {
    await initializeDateFormatting('fr');
    await initializeDateFormatting('en');
    final fr = lookupAppLocalizations(const Locale('fr'));
    final en = lookupAppLocalizations(const Locale('en'));
    const hiver = Duration(hours: 1);
    final t = DateTime.utc(2026, 11, 26, 13, 32);
    expect(heureEnvoyee(fr, t, decalage: hiver), '14:32 (13:32 UTC)');
    expect(heureEnvoyee(en, t, decalage: hiver), '14:32 (13:32 UTC)');
    expect(
      heureEnvoyee(fr, t, decalage: hiver, avecDate: true),
      '26 nov. 2026, 14:32 (13:32 UTC)',
    );
    // Jour local différent du jour UTC : date UTC dans la parenthèse.
    expect(
      heureEnvoyee(
        fr,
        DateTime.utc(2026, 11, 26, 23, 30),
        decalage: hiver,
        avecDate: true,
      ),
      '27 nov. 2026, 00:30 (26 nov. 2026, 23:30 UTC)',
    );
    expect(
      heureEnvoyee(
        fr,
        DateTime.utc(2026, 7, 1, 2, 5),
        decalage: const Duration(hours: -4),
      ),
      '22:05 (02:05 UTC)',
    );
    // Sans décalage donné : celui du téléphone.
    final ici = DateTime(2026, 11, 26, 9, 15);
    expect(heureEnvoyee(fr, ici), '09:15 (${fmtTime(ici.toUtc())} UTC)');
    expect(
      sms.texte(navigation(), 'position_manuelle', heure: ici),
      startsWith(
        'NautiLink Alizé — position à 09:15 (${fmtTime(ici.toUtc())} UTC).',
      ),
    );
  });

  test('texte : position ou « GPS NON DISPONIBLE », liens (RG-SMS-04, RG-SMS-06, RG-SMS-09)', () {
    final p = PositionGps(
      latitude: 47.38,
      longitude: -2.95,
      heureAcquisition: DateTime(2026, 11, 26, 10),
    );
    final debut = sms.texte(navigation(), 'debut', position: p);
    expect(debut, contains('début de navigation'));
    expect(debut, contains('Destination : Houat.'));
    expect(debut, contains('https://maps.google.com/?q=47.38000,-2.95000'));
    expect(
      debut,
      contains('Suivre la navigation : https://essai.example/navigations/nav1'),
    );
    expect(
      sms.texte(navigation(), 'position_manuelle'),
      contains('GPS NON DISPONIBLE'),
    );
    expect(
      sms.texte(navigation(), 'note_vocale', evenementId: 'e9'),
      contains(
        'Note vocale : https://essai.example/navigations/nav1#evenement-e9',
      ),
    );
  });

  test('texte : lien public de la navigation quand le téléphone le connaît (RG-SMS-09, RG-PAR-15, D-247)', () {
    final nav = navigation()
      ..lienPublic = 'https://essai.example/public/jeton1';
    expect(
      sms.texte(nav, 'photo', evenementId: 'e7'),
      contains('https://essai.example/public/jeton1#evenement-e7'),
    );
    expect(
      sms.texte(nav, 'note_vocale', evenementId: 'e9'),
      contains('https://essai.example/public/jeton1#evenement-e9'),
    );
    expect(
      sms.texte(nav, 'incident', evenementId: 'e3'),
      contains('https://essai.example/public/jeton1#evenement-e3'),
    );
    // SMS de début aussi (D-247).
    expect(
      sms.texte(nav, 'debut'),
      contains('Suivre la navigation : https://essai.example/public/jeton1'),
    );
    // Gardé avec la navigation du téléphone.
    expect(
      NavigationLocale.depuisJson(nav.versJson())!.lienPublic,
      'https://essai.example/public/jeton1',
    );
  });

  test('SMS prérempli : amis et copie au navigateur ; type désactivé (RG-SMS-02, RG-SMS-03, RG-SMS-08)', () async {
    final (i, nombre) = await sms.ordinaire(
      navigation(),
      'note',
      note: 'Cap au 270',
    );
    expect(i, IssueSms.prerempli);
    expect(nombre, 2);
    expect(canal.preremplis.single.$1, ['+33611111111', '+33600000000']);
    final off = navigation(
      parametres: const ParametresGeneraux(
        smsActifs: true,
        smsParType: {'incidents': false},
        photoEnMms: false,
        frequenceParDefaut: 60,
      ),
    );
    // Type désactivé pour les amis : aucun SMS, pas même la copie au
    // navigateur (RG-SMS-08, D-361).
    final r = await sms.ordinaire(off, 'incident', note: 'x');
    expect(r, (IssueSms.desactive, 0));
    expect(canal.preremplis.length, 1);
  });

  test('sans ami coché « SMS » : aucun SMS, pas de copie au navigateur (RG-SMS-08, D-361)', () async {
    // Navigation dont tous les amis sont décochés « SMS » (RG-NAV-25).
    NavigationLocale decochee() => NavigationLocale(
      id: 'nav2',
      nom: 'Solo',
      bateauId: 'b1',
      bateauNom: 'Alizé',
      debut: DateTime(2026, 12, 16, 9),
      personnesABord: 1,
      personnesAlertees: const ['c1'],
      personnesSms: const [],
    );
    for (final autorisee in [true, false]) {
      canal.autorisee = autorisee;
      for (final type in ['debut', 'incident', 'fin']) {
        expect(await sms.ordinaire(decochee(), type), (
          IssueSms.sansDestinataire,
          0,
        ), reason: type);
      }
      // SMS de début d'un ami ajouté mais décoché « SMS » (RG-NAV-42).
      expect(
        (await sms.ordinaire(navigation(), 'debut', pour: {'c4'})).$1,
        IssueSms.sansDestinataire,
      );
    }
    // SMS météo du début : mêmes destinataires, donc personne (RG-SMS-10).
    expect(sms.destinataires(decochee(), 'debut', null), isEmpty);
    expect(canal.envoyes, isEmpty);
    expect(canal.preremplis, isEmpty);
    // Le SOS part toujours à tous les amis, copie comprise (RG-SOS-05).
    canal.autorisee = true;
    await sms.sos(
      alerteId: 'a1',
      navigation: decochee(),
      premier: 'SOS 1',
      second: 'SOS 2',
    );
    expect(
      canal.envoyes.map((s) => s.$2),
      containsAll(['+33611111111', '+33644444444', '+33600000000']),
    );
  });

  test('photo : MMS prévu, sinon SMS avec le lien (RG-SMS-05, D-49)', () async {
    final mms = navigation(
      parametres: const ParametresGeneraux(
        smsActifs: true,
        smsParType: {'photos': true},
        photoEnMms: true,
        frequenceParDefaut: 60,
      ),
    );
    var r = await sms.ordinaire(
      mms,
      'photo',
      evenementId: 'e1',
      photo: '/tmp/p.jpg',
    );
    expect(r.$1, IssueSms.mms);
    expect(canal.preremplis.last.$3, '/tmp/p.jpg');
    canal.ouvre = false;
    r = await sms.ordinaire(
      mms,
      'photo',
      evenementId: 'e1',
      photo: '/tmp/p.jpg',
    );
    expect(r.$1, IssueSms.echec);
  });

  test('position à la main, note, photo, note vocale : aucun SMS tant que le navigateur ne les active pas (D-304)', () async {
    final reglagesParDefaut = navigation(
      parametres: const ParametresGeneraux(
        smsActifs: true,
        smsParType: {},
        photoEnMms: true,
        frequenceParDefaut: 60,
      ),
    );
    for (final autorisee in [false, true]) {
      canal.autorisee = autorisee;
      for (final t in ['position_manuelle', 'note', 'photo', 'note_vocale']) {
        final r = await sms.ordinaire(
          reglagesParDefaut,
          t,
          evenementId: 'e1',
          photo: '/tmp/p.jpg',
        );
        expect(r, (IssueSms.aucun, 0), reason: t);
      }
    }
    expect(canal.preremplis, isEmpty);
    expect(canal.envoyes, isEmpty);
  });

  test('SMS aux amis selon leur case « SMS », copie au navigateur (RG-NAV-25, D-298)', () async {
    canal.autorisee = true;
    final n = navigation();
    // Note : Claire la reçoit (cochée « SMS »), avec la copie.
    expect(sms.destinataires(n, 'note', null).length, 2);
  });

  test('cases envoyées au serveur et relues (RG-NAV-25, casesAmis)', () {
    final cases = NavigationLocale.cases(
      ['c1', 'c4'],
      email: {'c1'},
      sms: {'c4'},
    );
    expect(cases.first, {
      'contactId': 'c1',
      'alerteSeulement': true,
      'email': true,
      'sms': false,
    });
    expect(
      NavigationLocale.cases(['c1'], email: {}, sms: null).single['sms'],
      isNull,
    );
    final lu = lireCasesAmis([
      ...cases,
      {'contactId': 'c5', 'alerteSeulement': false, 'email': null, 'sms': null},
    ])!;
    expect(lu.email, ['c1', 'c5']);
    expect(lu.sms, ['c4', 'c5']);
    expect(lireCasesAmis(null), isNull);
  });

  test('SMS de position automatique en échec : 3 essais, puis « Réessayer » (RG-SMS-07)', () {
    fakeAsync((f) {
      // Minuteries des nouveaux essais dans l'horloge simulée.
      monter();
      canal
        ..autorisee = true
        ..reponse = EtatSms.echec;
      envois.envoyer(
        'position:e1',
        [const DestinataireSms('+33611111111')],
        ['x'],
      );
      f.flushMicrotasks();
      expect(canal.envoyes.length, 1);
      f.elapse(const Duration(minutes: 1));
      f.flushMicrotasks();
      f.elapse(const Duration(minutes: 1));
      f.flushMicrotasks();
      expect(canal.envoyes.length, 3);
      expect(envois.echecsPosition.length, 1);
      f.elapse(const Duration(minutes: 5));
      expect(canal.envoyes.length, 3); // plus d'essai automatique
      canal.reponse = EtatSms.acceptePourEnvoi;
      envois.reessayer(envois.echecsPosition.single);
      f.flushMicrotasks();
      expect(canal.envoyes.length, 4);
      expect(envois.echecsPosition, isEmpty);
    });
  });

  test('SMS SOS : deux SMS, copie, statuts au serveur, nouvel essai chaque minute jusqu\'à l\'arrêt (RG-SOS-07, RG-SOS-08, RG-SOS-12, RG-SMS-07)', () {
    fakeAsync((f) {
      // Minuteries des nouveaux essais dans l'horloge simulée.
      monter();
      canal
        ..autorisee = true
        ..reponse = EtatSms.echec;
      sms.sos(
        alerteId: 'a1',
        navigation: navigation(),
        premier: 'SOS 1',
        second: 'SOS 2',
      );
      f.flushMicrotasks();
      // Les 3 amis avec un numéro, cochés ou non (D-298), et la copie au
      // navigateur, deux SMS chacun.
      expect(canal.envoyes.length, 8);
      expect(envois.sosRetentes('sos:a1'), isTrue);
      final dernier = statuts.last;
      expect(dernier.$1, 'a1');
      expect(dernier.$2.where((s) => s['rang'] == 2).length, 4);
      expect(
        dernier.$2.firstWhere((s) => s['contactId'] == null)['telephone'],
        '+33600000000',
      );
      expect(dernier.$2.every((s) => s['statut'] == 'echec'), isTrue);
      f.elapse(const Duration(minutes: 1));
      f.flushMicrotasks();
      expect(canal.envoyes.length, 16);
      f.elapse(const Duration(minutes: 1));
      f.flushMicrotasks();
      expect(canal.envoyes.length, 24); // jusqu'à la réussite ou l'arrêt
      envois.arreterSos('sos:a1');
      f.elapse(const Duration(minutes: 3));
      f.flushMicrotasks();
      expect(canal.envoyes.length, 24);
    });
  });

  test('accusé de réception : « livraison confirmée » ne revient pas en arrière (RG-SOS-12)', () async {
    canal.autorisee = true;
    await sms.sos(
      alerteId: 'a2',
      navigation: null,
      premier: 'SOS',
      second: 'suite',
    );
    await Future<void>.delayed(Duration.zero);
    final premier = envois.groupe('sos:a2').first;
    canal.etat(premier.id, EtatSms.livraisonConfirmee);
    await Future<void>.delayed(Duration.zero);
    canal.etat(premier.id, EtatSms.acceptePourEnvoi);
    await Future<void>.delayed(Duration.zero);
    expect(envois.groupe('sos:a2').first.etat, EtatSms.livraisonConfirmee);
    expect(statuts.last.$2.first['statut'], 'livraison_confirmee');
  });

  test('sans permission : SMS SOS prérempli, les deux textes (RG-AND-04, RG-SOS-23)', () async {
    final (i, nombre) = await sms.sos(
      alerteId: 'a3',
      navigation: navigation(),
      premier: 'SOS 1',
      second: 'SOS 2',
    );
    expect(i, IssueSms.prerempli);
    expect(nombre, 4); // 3 amis (D-298) et la copie
    expect(canal.preremplis.single.$2, 'SOS 1\nSOS 2');
  });

  test('iPhone : « Envoyer » touché, SMS SOS déclarés avec le rang 1 (RG-SMS-12)', () async {
    canal
      ..automatique = false
      ..touche = true;
    final (i, _) = await sms.sos(
      alerteId: 'a4',
      navigation: navigation(),
      premier: 'SOS 1',
      second: 'SOS 2',
    );
    expect(i, IssueSms.prerempli);
    await Future<void>.delayed(Duration.zero);
    await Future<void>.delayed(Duration.zero);
    expect(statuts.single.$1, 'a4');
    expect(statuts.single.$2, hasLength(3)); // les 3 amis, sans la copie
    for (final s in statuts.single.$2) {
      expect(s['rang'], 1);
      expect(s['statut'], 'accepte_pour_envoi');
    }
  });

  test('second SMS SOS : fiche du bateau (RG-SOS-08)', () {
    const b = BateauNl(
      id: 'b1',
      nom: 'Alizé',
      type: 'voilier',
      portAttache: 'La Trinité-sur-Mer',
      moteur: 'Volvo 20 ch',
      autonomie: '30 h',
      capaciteCarburantLitres: 40,
      vitesseNoeuds: 6.5,
      largeurMetres: 3.2,
      tirantEauMetres: 1.8,
    );
    final t = sms.secondSos(b, 'Alizé');
    expect(t, contains('Largeur : 3.2 m.'));
    expect(t, contains("Port d'attache : La Trinité-sur-Mer."));
    expect(t, contains('Carburant : 40 L.'));
    expect(t, contains('Vitesse : 6.5 nd.'));
    expect(t, contains("Tirant d'eau : 1.8 m."));
  });

  test('fiche bateau : longueur en pieds, largeur en mètres (D-245)', () {
    final b = BateauNl.depuisJson({
      'id': 'b1',
      'nom': 'Alizé',
      'longueurPieds': 31,
      'largeurMetres': 3.2,
    })!;
    expect(b.longueurPieds, 31);
    expect(b.largeurMetres, 3.2);
    // Serveur d'avant D-245 : longueur en mètres convertie en pieds.
    final ancien = BateauNl.depuisJson({
      'id': 'b2',
      'nom': 'Mistral',
      'longueurMetres': 9.5,
    })!;
    expect(ancien.longueurPieds, 31.17);
  });

  test('avec la permission : SMS ordinaire envoyé automatiquement, avec la copie (D-158, RG-SMS-03)', () async {
    canal.autorisee = true;
    final (i, nombre) = await sms.ordinaire(
      navigation(),
      'note',
      note: 'Cap au 270',
      evenementId: 'e5',
    );
    expect(i, IssueSms.automatique);
    expect(nombre, 2);
    expect(canal.preremplis, isEmpty);
    expect(canal.envoyes.map((s) => s.$2), ['+33611111111', '+33600000000']);
    expect(canal.envoyes.first.$3, contains('Note : Cap au 270'));
  });

  test('photo avec la permission : SMS automatique avec le lien, MMS prérempli en plus si prévu (RG-SMS-05, D-158)', () async {
    canal.autorisee = true;
    final mms = navigation(
      parametres: const ParametresGeneraux(
        smsActifs: true,
        smsParType: {'photos': true},
        photoEnMms: true,
        frequenceParDefaut: 60,
      ),
    );
    final r = await sms.ordinaire(
      mms,
      'photo',
      evenementId: 'e7',
      photo: '/tmp/p.jpg',
    );
    expect(r.$1, IssueSms.automatiqueEtMms);
    expect(
      canal.envoyes.first.$3,
      contains('Photo : https://essai.example/navigations/nav1#evenement-e7'),
    );
    expect(canal.preremplis.single.$3, '/tmp/p.jpg');
  });

  test('invitation par SMS : automatique avec la permission, sinon préremplie (RG-PAR-11, D-158)', () async {
    var r = await sms.invitation(
      'i1',
      '+33655555555',
      'Marin vous invite : https://l',
      contactId: 'c9',
    );
    expect(r.$1, IssueSms.prerempli);
    expect(canal.preremplis.single.$1, ['+33655555555', '+33600000000']);
    canal.autorisee = true;
    r = await sms.invitation(
      'i2',
      '+33655555555',
      'Marin vous invite : https://l',
      contactId: 'c9',
    );
    expect(r.$1, IssueSms.automatique);
    expect(canal.envoyes.map((s) => s.$2), ['+33655555555', '+33600000000']);
  });

  test('SMS ordinaire automatique en échec : 3 essais puis « Réessayer » (RG-SMS-07, D-158)', () {
    fakeAsync((f) {
      monter();
      canal
        ..autorisee = true
        ..reponse = EtatSms.echec;
      sms.ordinaire(navigation(), 'fin');
      f.flushMicrotasks();
      f.elapse(const Duration(minutes: 3));
      f.flushMicrotasks();
      // 2 destinataires, 3 essais chacun.
      expect(canal.envoyes.length, 6);
      expect(envois.echecsPosition.length, 2);
    });
  });

  group('SMS déclarés au serveur (RG-SMS-12, D-313)', () {
    late List<(String, List<Map<String, Object?>>)> declares;
    setUp(() {
      declares = [];
      sms.declarerSms = (nav, l) async => declares.add((nav, l));
    });

    test('Android : début déclaré pour chaque ami quand le réseau l\'accepte, pas la copie', () async {
      canal.autorisee = true;
      await sms.ordinaire(navigation(), 'debut');
      await Future<void>.delayed(Duration.zero);
      final l = declares.last;
      expect(l.$1, 'nav1');
      expect(l.$2, [
        {
          'type': 'debut',
          'telephone': '+33611111111',
          'statut': 'accepte_pour_envoi',
        },
      ]);
    });

    test('Android : une note n\'est jamais déclarée', () async {
      canal.autorisee = true;
      await sms.ordinaire(navigation(), 'note', note: 'x');
      await Future<void>.delayed(Duration.zero);
      expect(declares, isEmpty);
    });

    test('Android sans permission : SMS prérempli non déclaré', () async {
      await sms.ordinaire(navigation(), 'fin');
      await Future<void>.delayed(Duration.zero);
      expect(declares, isEmpty);
    });

    test('Android sans permission : début et fin reçus par le serveur laissés au serveur (D-350)', () async {
      final nav = navigation()..smsParServeur = true;
      expect(
        NavigationLocale.depuisJson(nav.versJson())!.smsParServeur,
        isTrue,
      );
      for (final type in ['debut', 'fin']) {
        expect(await sms.ordinaire(nav, type, recu: true), (
          IssueSms.parServeur,
          1,
        ));
      }
      expect(canal.preremplis, isEmpty);
      // Pas encore reçu (hors connexion), serveur qui n'envoie pas de SMS,
      // ami ajouté en cours de navigation, autre type : prérempli.
      await sms.ordinaire(nav, 'fin');
      await sms.ordinaire(navigation(), 'fin', recu: true);
      await sms.ordinaire(nav, 'debut', recu: true, pour: {'c1'});
      await sms.ordinaire(nav, 'incident', recu: true, note: 'x');
      expect(canal.preremplis.length, 4);
      // Avec la permission, le téléphone envoie lui-même.
      canal.autorisee = true;
      expect(
        (await sms.ordinaire(nav, 'fin', recu: true)).$1,
        IssueSms.automatique,
      );
      // iPhone : le SMS s'ouvre, « Envoyer » touché est déclaré.
      canal
        ..autorisee = false
        ..automatique = false;
      expect(
        (await sms.ordinaire(nav, 'debut', recu: true)).$1,
        IssueSms.prerempli,
      );
    });

    test('iPhone : fin déclarée quand « Envoyer » est touché', () async {
      canal
        ..automatique = false
        ..touche = true;
      expect((await sms.ordinaire(navigation(), 'fin')).$1, IssueSms.prerempli);
      await Future<void>.delayed(Duration.zero);
      expect(declares.single.$2.single['type'], 'fin');
      expect(declares.single.$2.single['telephone'], '+33611111111');
    });

    test('iPhone : fenêtre annulée, rien de déclaré', () async {
      canal.automatique = false;
      await sms.ordinaire(navigation(), 'debut');
      await Future<void>.delayed(Duration.zero);
      expect(declares, isEmpty);
    });

    test('iPhone : SOS déclaré pour chaque ami quand « Envoyer » est touché', () async {
      canal
        ..automatique = false
        ..touche = true;
      await sms.sos(
        alerteId: 'a9',
        navigation: navigation(),
        premier: 'SOS 1',
        second: 'SOS 2',
      );
      await Future<void>.delayed(Duration.zero);
      expect(statuts.single.$1, 'a9');
      expect(statuts.single.$2.map((x) => x['telephone']), [
        '+33611111111',
        '+33622222222',
        '+33644444444',
      ]);
      expect(statuts.single.$2.first['statut'], 'accepte_pour_envoi');
    });
  });
}
