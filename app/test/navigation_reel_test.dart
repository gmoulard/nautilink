import 'dart:async';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/conduite.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/reel/telephone.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';

/// Vraie application, navigation (TODO-5.2 à TODO-5.6), contre le faux serveur.
/// Téléphone Android qui garde les notifications demandées.
class FauxTelephoneNotifie extends TelephoneAndroid {
  final avis = <(String, String)>[];

  @override
  Future<void> notifier(String titre, String texte) async =>
      avis.add((titre, texte));
}

void main() {
  late FauxServeurNautiLink serveur;
  late BaseLocale base;
  late StockageSession session;
  late FauxGps gps;
  late DateTime heure;

  setUp(() async {
    heure = DateTime(2026, 11, 25, 10);
    SharedPreferences.setMockInitialValues({});
    FlutterSecureStorage.setMockInitialValues({});
    session = await StockageSession.ouvrir();
    base = BaseMemoire();
    serveur = FauxServeurNautiLink()..navigationEnCours = false;
    gps = FauxGps(positionEssai());
  });

  Future<DepotReel> connecte() async {
    final d = serveur.depot(
      session,
      base,
      positions: gps,
      horloge: () => heure,
    );
    await d.ouvrir();
    await d.connexion('marin@example.org', 'secret123');
    return d;
  }

  /// Éléments `evenement` reçus par le serveur, dans l'ordre.
  List<Map> evenements() => [
    for (final (op, _, c) in serveur.elements)
      if (op == 'evenement') c as Map,
  ];

  Future<NavigationLocale> demarrer(DepotReel d, {String? destination}) async =>
      d.demarrer(
        bateau: d.bateaux.first,
        personnesABord: 3,
        personnesAlertees: ['c1'],
        destination: destination,
        parametres: d.parametres,
      );

  group('démarrage (TODO-5.2)', () {
    test('démarrage envoyé au serveur avec bateau, destination, fréquence, personnes et position (RG-NAV-08)', () async {
      final d = await connecte();
      expect(d.navigationEnCours, isNull);
      // Tous les bateaux du compte sont proposés (RG-NAV-02).
      expect(d.bateaux.map((b) => b.id), ['b1', 'b2']);

      final n = await demarrer(d, destination: ' Houat ');
      final (op, id, c) = serveur.elements.single;
      expect((op, id), ('demarrage', n.id));
      final contenu = c as Map;
      expect(contenu['bateauId'], 'b1');
      expect(contenu['appareilId'], await session.appareilId());
      expect(contenu['destination'], {'texte': 'Houat'});
      expect(contenu['frequenceMinutes'], 5); // RG-NAV-05, D-342
      expect(contenu['personnesABord'], 3);
      expect(contenu['personnesAlertees'], ['c1']);
      expect((contenu['parametres'] as Map)['frequenceParDefaut'], 60);
      final debut = contenu['debut'] as Map;
      expect(debut['type'], 'debut');
      expect(debut['numeroOrdre'], 1);
      expect(debut['gpsDisponible'], isTrue);
      expect(debut['origine'], 'android');
      expect((debut['position'] as Map)['latitude'], 47.38);
      expect(gps.demandes, 1); // autorisation demandée à l'écran (RG-AND-02)

      // Avant la première position, le début compte comme dernier envoi
      // (RG-NAV-10, D-229).
      expect(n.dernierePosition, isNull);
      expect(n.dernierEnvoi, n.debut);
      expect(d.navigationEnCours?.id, n.id);
      await Future<void>.delayed(Duration.zero);
      await d.actualiser();
      expect(d.navigationEnCours?.nom, 'Alizé — Houat'); // nom du serveur
      expect(session.dernierNombrePersonnes, 3); // RG-NAV-27
    });

    test('quota épuisé d\'après le dernier état reçu : refus sans envoi (RG-ECO-04, RG-NAV-07)', () async {
      serveur.quotaEpuise = true;
      final d = await connecte();
      await expectLater(
        demarrer(d),
        throwsA(
          isA<RefusDemarrage>()
              .having((r) => r.quotaEpuise, 'quota', isTrue)
              .having((r) => r.disponibleLe, 'disponibleLe', isNotNull),
        ),
      );
      expect(serveur.elements, isEmpty);
      expect(d.navigationEnCours, isNull);
    });

    test('refus du serveur (adresse non confirmée) : message du serveur, rien ne démarre', () async {
      final d = await connecte();
      serveur.refusDemarrage = (
        403,
        'email_non_verifie',
        'Vérifiez d\'abord votre adresse e-mail.',
      );
      await expectLater(
        demarrer(d),
        throwsA(
          isA<RefusDemarrage>().having(
            (r) => r.erreur?.message,
            'message',
            'Vérifiez d\'abord votre adresse e-mail.',
          ),
        ),
      );
      expect(d.navigationEnCours, isNull);
      expect(await base.elementsMisDeCote(), isEmpty); // refus lu, retiré
    });

    test('refus du serveur (quota épuisé) : heure du retour des minutes (RG-ECO-04)', () async {
      final d = await connecte();
      serveur.refusDemarrage = (403, 'quota_epuise', 'Quota épuisé.');
      await expectLater(
        demarrer(d),
        throwsA(
          isA<RefusDemarrage>()
              .having((r) => r.quotaEpuise, 'quota', isTrue)
              .having((r) => r.disponibleLe?.toUtc().hour, 'heure', 12),
        ),
      );
    });

    test('hors connexion : la navigation démarre sur le téléphone, le démarrage part au retour (RG-COM-06)', () async {
      final d = await connecte();
      serveur.coupe = true;
      final n = await demarrer(d);
      expect(d.navigationEnCours?.id, n.id);
      expect(n.dernierEnvoi, n.debut);
      expect(await d.envois.enAttente(), 1);

      // Fermeture forcée : la navigation reste en cours (RG-NAV-12).
      final d2 = serveur.depot(session, base, positions: gps);
      await d2.ouvrir();
      expect(d2.navigationEnCours?.id, n.id);
      expect(d2.conduite.enCours?.personnesABord, 3);

      serveur.coupe = false;
      await d2.file.relancer();
      expect(serveur.elements.single.$1, 'demarrage');
      expect(await d2.envois.enAttente(), 0);
      expect(d2.conduite.enCours?.dernierEnvoi, n.debut);
    });

    test('démarrage hors connexion refusé à sa réception : message gardé sur l\'écran de navigation (D-140)', () async {
      final d = await connecte();
      serveur.coupe = true;
      final n = await demarrer(d);
      serveur
        ..coupe = false
        ..refusDemarrage = (
          403,
          'email_non_verifie',
          'Vérifiez d\'abord votre adresse e-mail.',
        );
      await d.file.relancer();
      await d.actualiser();
      expect(d.conduite.enCours?.id, n.id);
      expect(
        d.conduite.enCours?.refus,
        'Vérifiez d\'abord votre adresse e-mail.',
      );
    });

    test('GPS indisponible : démarrage sans position (RG-AND-03)', () async {
      gps.position = null;
      final d = await connecte();
      await demarrer(d);
      final debut = (serveur.elements.single.$3 as Map)['debut'] as Map;
      expect(debut['gpsDisponible'], isFalse);
      expect(debut.containsKey('position'), isFalse);
    });

    test(
      'tout bateau du compte démarre depuis ce téléphone (RG-NAV-34)',
      () async {
        final d = await connecte();
        final b2 = d.bateaux.firstWhere((b) => b.id == 'b2');
        await d.demarrer(
          bateau: b2,
          personnesABord: 1,
          personnesAlertees: const [],
        );
        expect(serveur.appels.where((a) => a.endsWith('/telephone')), isEmpty);
        expect((serveur.elements.single.$3 as Map)['bateauId'], 'b2');
      },
    );
  });

  group('vent de Météo-France (RG-NAV-55, D-420)', () {
    // Relectures rapides pour l'essai (30 s dans l'application).
    const pas = Duration(milliseconds: 40);
    Future<void> attendre([int pasAttendus = 1]) =>
        Future<void>.delayed(pas * pasAttendus + pas ~/ 2);
    Map<String, Object?> vent(int direction, String heure) => {
      'vitesseNoeuds': 11,
      'rafalesNoeuds': 21,
      'directionDegres': direction,
      'heurePrevision': heure,
      'source': 'Météo-France',
      'modele': 'AROME',
      'releveLe': heure,
    };

    test('relu sans attendre après le début, puis après une position automatique, jusqu\'à son arrivée', () async {
      final d = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
        pasRelectureVent: pas,
      );
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      final n = await demarrer(d);
      int lectures() => serveur.appels
          .where((a) => a == 'GET /v1/navigations/${n.id}')
          .length;
      // Le serveur n'a pas encore relevé le vent du début : relu au pas
      // suivant, toujours rien.
      await attendre();
      final avant = lectures();
      expect(avant, greaterThanOrEqualTo(1));
      expect(d.conduite.enCours!.dernierVent, isNull);
      // Vent relevé par la tâche de fond : il arrive à la relecture
      // suivante, sans retour au premier plan ni autre action.
      serveur.demarrees[n.id]!['dernierVent'] = vent(
        206,
        '2026-11-25T09:00:00Z',
      );
      await attendre();
      expect(d.conduite.enCours!.dernierVent?['directionDegres'], 206);
      // Vent arrivé : plus de relecture.
      final apres = lectures();
      await attendre(3);
      expect(lectures(), apres);

      // Position automatique reçue par le serveur : relue jusqu'à son vent.
      heure = heure.add(const Duration(minutes: 5));
      gps.position = positionEssai(heure);
      await d.conduite.verifierPositionAutomatique();
      await d.file.attendrePasse();
      serveur.demarrees[n.id]!['dernierVent'] = vent(
        220,
        '2026-11-25T09:05:00Z',
      );
      await attendre();
      expect(d.conduite.enCours!.dernierVent?['directionDegres'], 220);
      d.dispose();
    });

    test('vent qui n\'arrive pas : 5 relectures au plus', () async {
      final d = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
        pasRelectureVent: pas,
      );
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      final n = await demarrer(d);
      // Relecture de l'actualisation qui suit le démarrage, puis 5 au plus.
      await attendre(DepotReel.relecturesVent + 3);
      final lectures = serveur.appels
          .where((a) => a == 'GET /v1/navigations/${n.id}')
          .length;
      expect(lectures, lessThanOrEqualTo(DepotReel.relecturesVent + 1));
      expect(lectures, greaterThanOrEqualTo(DepotReel.relecturesVent));
      d.dispose();
    });
  });

  group('positions automatiques (TODO-5.3)', () {
    test('2 heures sans éloignement de plus de 10 m : proposition de fin, puis 2 nouvelles heures après « Continuer » (RG-NAV-24)', () async {
      final d = await connecte();
      await demarrer(d);
      final c = d.conduite;
      Future<void> position(double dLat) async {
        heure = heure.add(const Duration(hours: 1));
        gps.position = PositionGps(
          latitude: 47.38 + dLat,
          longitude: -2.95,
          heureAcquisition: heure,
        );
        await c.verifierPositionAutomatique();
      }

      await position(0.0001); // 11 m
      expect(c.propositionFin, isFalse); // 1 heure seulement
      await position(0.00005);
      expect(c.propositionFin, isTrue); // 2 heures à moins de 10 m
      await c.continuer();
      expect(c.propositionFin, isFalse);
      await position(0.00005);
      expect(c.propositionFin, isFalse);
      await position(0.00008);
      expect(c.propositionFin, isTrue); // 2 nouvelles heures (D-85)
      // Un éloignement de plus de 10 m (environ 55 m) : pas de proposition.
      await c.continuer();
      await position(0.0001);
      await position(0.0006);
      await position(0.0006);
      expect(c.propositionFin, isFalse);
      // Jamais de fin automatique.
      expect(c.enCours, isNotNull);
    });

    test('une position toutes les 5 minutes, pas plus, envoyées dans l\'ordre (RG-NAV-05, D-342)', () async {
      final d = await connecte();
      await demarrer(d);
      expect(gps.frequenceSuivie, const Duration(minutes: 5));
      final c = d.conduite;
      // Vérifications chaque minute pendant 25 minutes : 5 positions.
      for (var i = 0; i < 25; i++) {
        heure = heure.add(const Duration(minutes: 1));
        gps.position = positionEssai(heure);
        await c.verifierPositionAutomatique();
      }
      await d.file.attendrePasse();
      final positions = [
        for (final e in evenements())
          if (e['type'] == 'position_automatique') e,
      ];
      expect(positions.length, 5);
      expect([for (final e in positions) e['numeroOrdre']], [2, 3, 4, 5, 6]);
    });

    test(
      'délai de « Paramètres » suivi ; au journal du téléphone, une position '
      'par minute au plus, toutes envoyées (RG-PRM-14)',
      () async {
        final d = await connecte();
        await d.modifierParametres({'frequenceSecondes': 10});
        final n = await demarrer(d);
        expect(n.frequenceSecondes, 10);
        expect(gps.frequenceSuivie, const Duration(seconds: 10));
        for (var i = 0; i < 60; i++) {
          heure = heure.add(const Duration(seconds: 10));
          gps.position = positionEssai(heure);
          await d.conduite.verifierPositionAutomatique();
        }
        await d.file.attendrePasse();
        final envoyees = evenements().where(
          (e) => e['type'] == 'position_automatique',
        );
        expect(envoyees.length, 60);
        final gardees = d.conduite.enCours!.journal
            .where((e) => e.type == 'position_automatique')
            .toList();
        expect(gardees.length, lessThanOrEqualTo(12));
        expect(gardees.last.heure, heure);
        expect(d.conduite.enCours!.dernierEnvoi, heure);
        // Gardé sur le téléphone avec la navigation.
        expect(
          NavigationLocale.depuisJson(d.conduite.enCours!.versJson())!
              .frequenceSecondes,
          10,
        );
      },
    );

    test('position enregistrée à la fréquence de la navigation et envoyée au serveur (RG-GPS-02, RG-GPS-03)', () async {
      final d = await connecte();
      await demarrer(d);
      expect(gps.frequenceSuivie, const Duration(minutes: 5)); // suivi lancé
      final c = d.conduite;

      heure = heure.add(const Duration(minutes: 4));
      await c.verifierPositionAutomatique();
      expect(evenements(), isEmpty); // pas encore due

      // Tolérance de 15 secondes.
      heure = heure.add(const Duration(seconds: 50));
      gps.position = positionEssai(heure);
      await c.verifierPositionAutomatique();
      await d.file.attendrePasse();
      final e = evenements().single;
      expect(e['type'], 'position_automatique');
      expect(e['numeroOrdre'], 2);
      expect(e['gpsDisponible'], isTrue);
      expect(e['origine'], 'android');
      expect((e['position'] as Map)['heureAcquisition'], heureRfc3339(heure));
      expect(c.enCours!.journal.last.type, 'position_automatique');
      expect(c.prochaineAutomatique, heure.add(const Duration(minutes: 5)));
      expect(c.enCours!.dernierEnvoi, heure); // RG-NAV-10, D-229
    });

    test(
      'position remise par le suivi du téléphone : pas de nouvelle acquisition',
      () async {
        final d = await connecte();
        await demarrer(d);
        final avant = gps.acquisitions;
        heure = heure.add(const Duration(hours: 1));
        gps.suivi.add(positionEssai(heure));
        await Future<void>.delayed(const Duration(milliseconds: 10));
        await d.file.attendrePasse();
        expect(evenements().single['type'], 'position_automatique');
        expect(gps.acquisitions, avant);
      },
    );

    test(
      'GPS sans réponse : position automatique « GPS non disponible » (D-139)',
      () async {
        final d = await connecte();
        await demarrer(d);
        gps.position = null;
        heure = heure.add(const Duration(hours: 1));
        await d.conduite.verifierPositionAutomatique();
        await d.file.attendrePasse();
        final e = evenements().single;
        expect(e['gpsDisponible'], isFalse);
        expect(e.containsKey('position'), isFalse);
      },
    );

    test('« Paramètres navigation » : hors connexion gardés et envoyés au retour, repris du serveur (RG-NAV-42, RG-COM-05)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      await Future<void>.delayed(Duration.zero);
      serveur.coupe = true;
      final refus = await d.changerParametres(
        personnesABord: 4,
        destination: 'Houat',
      );
      expect(refus, isNull);
      expect(serveur.parametresRecus, isEmpty);
      expect(n.parametresEnAttente, {
        'personnesABord': 4,
        'destination': {'texte': 'Houat'},
      });
      // Gardés après une fermeture forcée, envoyés au retour de la connexion.
      final d2 = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
      );
      await d2.ouvrir();
      expect(d2.conduite.enCours!.parametresEnAttente, isNotNull);
      serveur.coupe = false;
      await d2.actualiser();
      expect(serveur.parametresRecus.last['personnesABord'], 4);
      expect(d2.conduite.enCours!.parametresEnAttente, isNull);

      // Changés sur l'Application web : repris à la relecture.
      serveur.demarrees[n.id]!['personnesABord'] = 6;
      serveur.demarrees[n.id]!['frequenceMinutes'] = 120;
      serveur.demarrees[n.id]!['casesAmis'] = [
        {
          'contactId': 'c1',
          'alerteSeulement': false,
          'email': true,
          'sms': true,
        },
      ];
      await d2.actualiser();
      final m = d2.conduite.enCours!;
      expect(m.personnesABord, 6);
      expect(m.recoitSms('c1'), isTrue);
      // Fréquence demandée ailleurs : sans effet, toujours 5 minutes
      // (RG-NAV-05).
      serveur.demarrees[n.id]!['frequenceSecondes'] = 60;
      await d2.actualiser();
      expect(d2.conduite.frequence, const Duration(minutes: 5));
    });

    test('destination choisie sur une carte dans « Paramètres navigation », puis retirée (RG-NAV-04, D-221)', () async {
      final d = await connecte();
      final n = await demarrer(d, destination: 'Houat');
      final p = PositionGps(
        latitude: 47.39,
        longitude: -2.96,
        heureAcquisition: DateTime.utc(2026, 11, 25, 9),
      );
      await d.changerParametres(destination: 'Houat', destinationPosition: p);
      final c = serveur.parametresRecus.last['destination'] as Map;
      expect(c['texte'], 'Houat');
      expect((c['position'] as Map)['latitude'], 47.39);
      expect(n.destinationPosition?.longitude, -2.96);
      // Même destination : rien n'est renvoyé.
      await d.actualiser();
      final avant = serveur.parametresRecus.length;
      await d.changerParametres(destination: 'Houat', destinationPosition: p);
      expect(serveur.parametresRecus, hasLength(avant));
      // Point retiré : le texte seul.
      await d.changerParametres(destination: 'Houat');
      expect(serveur.parametresRecus.last['destination'], {'texte': 'Houat'});
      expect(n.destinationPosition, isNull);
    });

    test('événements « paramètres » du serveur dans le journal du téléphone, à leur heure (RG-NAV-42, D-221)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      serveur.journaux[n.id]!.add({
        'id': 'p1',
        'type': 'parametres',
        'heureAcquisition': heureRfc3339(n.debut),
        'texte': 'Personnes à bord : 3 ; fréquence : 1 heure',
      });
      await d.actualiser();
      final j = d.conduite.enCours!.journal;
      expect(j.map((e) => e.type), ['debut', 'parametres']);
      expect(j.last.texte, 'Personnes à bord : 3 ; fréquence : 1 heure');
      // Relu une deuxième fois : pas de doublon.
      await d.actualiser();
      expect(
        d.conduite.enCours!.journal.where((e) => e.type == 'parametres'),
        hasLength(1),
      );
    });

    test('hors connexion : positions gardées sur le téléphone, envoyées au retour dans l\'ordre d\'acquisition (RG-GPS-04)', () async {
      final d = await connecte();
      await demarrer(d);
      serveur.coupe = true;
      for (var i = 1; i <= 3; i++) {
        heure = heure.add(const Duration(hours: 1));
        gps.position = positionEssai(heure);
        await d.conduite.verifierPositionAutomatique();
      }
      expect(await d.envois.enAttente(), 3);
      expect(d.conduite.enCours!.journal.length, 4);

      // Fermeture forcée puis réouverture : rien n'est perdu (RG-NAV-12).
      final d2 = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
      );
      gps.frequenceSuivie = null;
      await d2.ouvrir();
      expect(gps.frequenceSuivie, const Duration(minutes: 5)); // suivi repris
      expect(
        d2.conduite.prochaineAutomatique,
        heure.add(const Duration(minutes: 5)),
      );

      serveur.coupe = false;
      await d2.file.relancer();
      expect(evenements().map((e) => e['numeroOrdre']), [2, 3, 4]);
      expect(await d2.envois.enAttente(), 0);
    });

    test('clôture automatique : envois refusés, positions automatiques arrêtées, navigateur prévenu (RG-ECO-12)', () async {
      final d = await connecte();
      await demarrer(d);
      serveur.refusEvenements = (
        409,
        'navigation_cloturee',
        'Navigation clôturée : quota épuisé depuis 24 heures.',
      );
      heure = heure.add(const Duration(hours: 1));
      await d.conduite.verifierPositionAutomatique();
      await d.file.attendrePasse();
      await d.actualiser();
      expect(
        d.conduite.enCours?.refus,
        'Navigation clôturée : quota épuisé depuis 24 heures.',
      );
      expect(d.conduite.suiviActif, isFalse);
      heure = heure.add(const Duration(hours: 1));
      await d.conduite.verifierPositionAutomatique();
      expect(d.conduite.enCours!.journal.length, 2);
    });

    test('quota épuisé en mer : clôture annoncée, connue hors connexion et après une réouverture, annulée par un abonnement (RG-ECO-05)', () async {
      final d = await connecte();
      await demarrer(d);
      await d.actualiser();
      expect(d.cloturePrevue, isNull);

      final cloture = heure.add(const Duration(hours: 30));
      serveur
        ..quotaEpuise = true
        ..clotureAnnoncee = cloture;
      // Pas plus d'une lecture par intervalle de positions automatiques.
      heure = heure.add(const Duration(minutes: 1));
      await d.relireQuota();
      expect(d.cloturePrevue, isNull);
      heure = heure.add(d.conduite.frequence);
      await d.relireQuota();
      expect(d.cloturePrevue, cloture);

      serveur.coupe = true;
      final d2 = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
      );
      await d2.ouvrir();
      expect(d2.cloturePrevue, cloture);

      serveur
        ..coupe = false
        ..abonnementActif = true;
      await d2.relireQuota(toutDeSuite: true);
      expect(d2.cloturePrevue, isNull);
    });

    test('clôture automatique apprise à son heure : navigation arrêtée, message gardé jusqu\'à sa fermeture (RG-ECO-12)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      final cloture = heure.add(const Duration(hours: 30));
      serveur
        ..quotaEpuise = true
        ..clotureAnnoncee = cloture;
      await d.relireQuota(toutDeSuite: true);
      serveur.clotureAnnoncee = null;
      serveur.demarrees[n.id]!
        ..['etat'] = 'terminee'
        ..['clotureAutomatiqueLe'] = heureRfc3339(cloture);
      heure = cloture.add(const Duration(minutes: 1));
      await d.relireQuota();
      expect(d.conduite.enCours, isNull);
      expect(d.conduite.suiviActif, isFalse);
      expect(d.navigationCloturee?.le, cloture);
      expect(d.cloturePrevue, isNull);
      // Gardé après une autre relecture ; fermé par le navigateur.
      await d.actualiser();
      expect(d.navigationCloturee?.le, cloture);
      await d.oublierCloture();
      await d.actualiser();
      expect(d.navigationCloturee, isNull);
    });

    test('navigation terminée sur un autre support : pas de message de clôture (D-140)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      serveur.demarrees[n.id]!['etat'] = 'terminee';
      await d.actualiser();
      expect(d.conduite.enCours, isNull);
      expect(d.navigationCloturee, isNull);
    });
  });

  group('navigation longue (RG-NAV-85 à RG-NAV-87)', () {
    late FauxTelephoneNotifie telephone;

    Future<DepotReel> enMer() async {
      telephone = FauxTelephoneNotifie();
      await session.choisirLangue('fr');
      final d = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
        telephone: telephone,
      );
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      return d;
    }

    /// Passe le temps, avec la vérification de chaque minute.
    Future<void> passer(DepotReel d, Duration t) async {
      heure = heure.add(t);
      await d.conduite.verifierPositionAutomatique();
      await d.file.attendrePasse();
      await Future<void>.delayed(const Duration(milliseconds: 20));
    }

    test('sans réseau : question à 8 heures, rappel à 30 minutes, arrêt 1 heure après, « Je suis arrivé » envoyé au retour', () async {
      final d = await enMer();
      final n = await demarrer(d);
      await d.file.attendrePasse();
      serveur.coupe = true;
      await d.actualiser();
      await passer(d, const Duration(hours: 7, minutes: 59));
      expect(d.conduite.questionLongue, isFalse);
      await passer(d, const Duration(minutes: 1));
      expect(d.conduite.questionLongue, isTrue);
      expect(telephone.avis, [
        (
          'Est-ce une navigation longue ?',
          'Sans réponse de votre part, la navigation sera arrêtée à 19:00.',
        ),
      ]);
      await passer(d, const Duration(minutes: 30));
      await passer(d, const Duration(minutes: 10));
      expect(telephone.avis.length, 2);
      await passer(d, const Duration(minutes: 19));
      expect(d.conduite.enCours, isNotNull);
      await passer(d, const Duration(minutes: 1));
      expect(d.conduite.enCours, isNull);
      expect(d.conduite.suiviActif, isFalse);
      expect(d.navigationCloturee?.id, n.id);
      expect(d.navigationCloturee?.le, DateTime(2026, 11, 25, 19));

      // Gardé après une fermeture de l'application.
      final d2 = serveur.depot(session, base, horloge: () => heure);
      await d2.ouvrir();
      expect(d2.navigationCloturee?.id, n.id);

      await d.confirmerArrivee();
      serveur.coupe = false;
      await d.file.relancer();
      expect(serveur.elements.last.$1, 'fin');
      expect(d.navigationCloturee, isNull);
    });

    test('réponse sans réseau : une semaine de plus, gardée après une fermeture ; la navigation arrêtée entre-temps par le serveur reste sur le téléphone', () async {
      final d = await enMer();
      final n = await demarrer(d);
      await d.file.attendrePasse();
      serveur.coupe = true;
      await d.actualiser();
      await passer(d, const Duration(hours: 8));
      await d.conduite.confirmerNavigationLongue();
      expect(d.conduite.questionLongue, isFalse);

      serveur.coupe = false;
      serveur.demarrees[n.id]!
        ..['etat'] = 'terminee'
        ..['arretSansReponse'] = true
        ..['clotureAutomatiqueLe'] = heureRfc3339(heure);
      expect(await d.conduite.reponseLongueEnAttente(n.id), isTrue);
      await d.actualiser();
      expect(d.conduite.enCours?.id, n.id);
      expect(d.navigationCloturee, isNull);
      await d.file.relancer();
      expect(serveur.demarrees[n.id]!['etat'], 'en_cours');
      expect(evenements().map((e) => e['type']), contains('navigation_longue'));

      final d2 = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
      );
      await d2.ouvrir();
      heure = heure.add(const Duration(days: 6, hours: 23));
      expect(d2.conduite.questionLongue, isFalse);
      heure = heure.add(const Duration(hours: 1));
      expect(d2.conduite.questionLongue, isTrue);
      expect(d2.conduite.dejaLongue, isTrue);
    });

    test('positions refusées après l\'arrêt, renvoyées quand « Continuer » rouvre la navigation', () async {
      final d = await enMer();
      final n = await demarrer(d);
      await d.file.attendrePasse();
      serveur.refusEvenements = (409, 'navigation_cloturee', 'Arrêtée.');
      await passer(d, const Duration(minutes: 5));
      expect((await base.elementsMisDeCote()).length, 1);
      serveur
        ..refusEvenements = null
        ..elements.clear();
      serveur.demarrees[n.id]!
        ..['etat'] = 'terminee'
        ..['arretSansReponse'] = true
        ..['clotureAutomatiqueLe'] = heureRfc3339(heure);
      await d.actualiser();
      expect(d.navigationCloturee?.id, n.id);
      expect(await d.continuerApresArret(), isNull);
      await d.file.attendrePasse();
      expect(await base.elementsMisDeCote(), isEmpty);
      expect(evenements().map((e) => e['type']), [
        'navigation_longue',
        'position_automatique',
      ]);
      expect(d.navigationCloturee, isNull);
    });

    test('avec réseau : heure d\'arrêt du serveur suivie, arrêt appris de lui, pas de notification en double', () async {
      final d = await enMer();
      final n = await demarrer(d);
      await d.file.attendrePasse();
      await passer(d, const Duration(hours: 8));
      expect(telephone.avis, isEmpty);
      final arret = heure.add(const Duration(minutes: 90));
      serveur.demarrees[n.id]!['navigationLongue'] = {
        'prochaineQuestionLe': heureRfc3339(
          n.debut.add(const Duration(hours: 8)),
        ),
        'questionLe': heureRfc3339(heure.add(const Duration(minutes: 30))),
        'arretLe': heureRfc3339(arret),
        'dejaConfirmee': false,
      };
      await d.actualiser();
      expect(d.conduite.arretSansReponseLe, arret);
      await passer(d, const Duration(minutes: 91));
      expect(d.conduite.enCours, isNotNull); // le serveur arrête d'abord
      serveur.demarrees[n.id]!
        ..remove('navigationLongue')
        ..['etat'] = 'terminee'
        ..['arretSansReponse'] = true
        ..['clotureAutomatiqueLe'] = heureRfc3339(arret);
      await passer(d, const Duration(minutes: 1));
      expect(d.conduite.enCours, isNull);
      expect(d.navigationCloturee?.le, arret);
    });
  });

  group('position manuelle, NOTE, Photo, Vocal (TODO-5.4)', () {
    late FauxMedias medias;

    Future<DepotReel> enNavigation() async {
      medias = FauxMedias();
      final d = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
        medias: medias,
      );
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      await demarrer(d);
      serveur.elements.clear();
      return d;
    }

    test('position manuelle : autorisation redemandée, envoyée au serveur (RG-NAV-11, RG-AND-03)', () async {
      final d = await enNavigation();
      final demandes = gps.demandes;
      final etat = await d.conduite.positionManuelle();
      expect(etat.recu, isTrue);
      expect(gps.demandes, demandes + 1);
      final e = evenements().single;
      expect(e['type'], 'position_manuelle');
      expect(e['gpsDisponible'], isTrue);
      expect((e['position'] as Map)['longitude'], -2.95);
    });

    test('« Dernier envoi » : dernière position reçue par le serveur, manuelle comprise ; ni note ni position en file (RG-NAV-10, D-229)', () async {
      final d = await enNavigation();
      final n = d.conduite.enCours!;
      expect(n.dernierEnvoi, n.debut);

      heure = heure.add(const Duration(minutes: 10));
      expect((await d.conduite.positionManuelle()).recu, isTrue);
      await Future<void>.delayed(Duration.zero);
      final manuelle = heure;
      expect(d.conduite.enCours!.dernierEnvoi, manuelle);

      heure = heure.add(const Duration(minutes: 5));
      expect((await d.conduite.note('Grain')).recu, isTrue);
      await Future<void>.delayed(Duration.zero);
      expect(
        d.conduite.enCours!.dernierEnvoi,
        manuelle,
      ); // la note ne compte pas

      // Hors connexion : la position gardée en file ne compte pas.
      serveur.coupe = true;
      heure = heure.add(const Duration(minutes: 5));
      expect((await d.conduite.positionManuelle()).recu, isFalse);
      expect(d.conduite.enCours!.dernierEnvoi, manuelle);

      serveur.coupe = false;
      await d.file.relancer();
      await Future<void>.delayed(Duration.zero);
      expect(d.conduite.enCours!.dernierEnvoi, heure);
      expect(d.conduite.enCours!.versJson()['dernierePosition'], isNotNull);
    });

    test(
      'NOTE : texte envoyé au journal ; hors connexion, en attente',
      () async {
        final d = await enNavigation();
        expect((await d.conduite.note('  Mouillage à Houat ')).recu, isTrue);
        expect(evenements().single['texte'], 'Mouillage à Houat');
        serveur.coupe = true;
        final etat = await d.conduite.note('Grain');
        expect(etat.recu, isFalse);
        expect(etat.refuse, isFalse);
        expect(d.conduite.enCours!.journal.last.texte, 'Grain');
      },
    );

    test('Photo : événement puis fichier JPEG, copie locale effacée après dépôt (RG-COM-05)', () async {
      final d = await enNavigation();
      final id = d.file.nouvelId();
      final f = await medias.photo(id);
      final etat = await d.conduite.photo(id, f!.chemin, f.tailleOctets);
      expect(etat.recu, isTrue);
      await d.file.attendrePasse();
      final e = evenements().single;
      expect(e['id'], id);
      expect(e['type'], 'photo');
      expect(e['fichier'], {'typeMedia': 'image/jpeg', 'tailleOctets': 950000});
      expect(serveur.fichiers[id], ('image/jpeg', 1000));
      // Le fichier part après son événement.
      final i = serveur.appels.indexOf('PUT /v1/fichiers/$id');
      expect(
        i,
        greaterThan(serveur.appels.lastIndexOf('POST /v1/synchronisation')),
      );
      await Future<void>.delayed(Duration.zero);
      expect(medias.oublies, [id]);
    });

    test(
      'Photo refusée au-delà de 20 (RG-JRN-08) : message du serveur',
      () async {
        final d = await enNavigation();
        serveur.refusEvenements = (
          409,
          'limite_photos',
          'Une navigation compte au plus 20 photos.',
        );
        final id = d.file.nouvelId();
        final etat = await d.conduite.photo(id, '/essai/$id.jpg', 900000);
        expect(etat.refuse, isTrue);
        expect(etat.refus!.message, 'Une navigation compte au plus 20 photos.');
      },
    );

    test(
      'Vocal : note vocale AAC, durée, fichier audio/mp4 (RG-JRN-04)',
      () async {
        final d = await enNavigation();
        final id = d.file.nouvelId();
        final etat = await d.conduite.noteVocale(
          id,
          '/essai/$id.m4a',
          120000,
          75,
        );
        expect(etat.recu, isTrue);
        await d.file.attendrePasse();
        final e = evenements().single;
        expect(e['type'], 'note_vocale');
        expect((e['fichier'] as Map)['typeMedia'], 'audio/mp4');
        expect((e['fichier'] as Map)['dureeSecondes'], 60); // 1 minute au plus
        expect(serveur.fichiers[id]?.$1, 'audio/mp4');
      },
    );
  });

  group('alerte SOS (TODO-5.5)', () {
    test('SOS pendant la navigation : rattaché à elle, dernière position connue sans attendre le GPS, personnes à bord, problème (RG-SOS-04, RG-SOS-23)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      final acquisitions = gps.acquisitions;
      final (p, nature) = await d.conduite.positionSos();
      expect(nature, NaturePosition.derniereConnue);
      expect(gps.acquisitions, acquisitions); // pas d'attente du GPS
      final a = await d.conduite.envoyerSos(
        position: p,
        nature: nature,
        probleme: ' Voie d\'eau ',
      );
      expect(a.etat.recu, isTrue);
      final c = serveur.alertesRecues[a.id] as Map;
      expect(c['navigationId'], n.id);
      expect(c['bateauId'], 'b1');
      expect(c['naturePosition'], 'derniere_connue');
      expect(c['personnesABord'], 3);
      expect(c['problemeRencontre'], 'Voie d\'eau');
      expect((c['position'] as Map)['latitude'], 47.38);
      expect(d.conduite.enCours!.journal.last.type, 'sos');
    });

    test('« Position du SOS » : première position du GPS, une seule fois, après l\'alerte, gardée hors connexion (RG-SOS-23, RG-COM-05)', () async {
      final d = await connecte();
      await demarrer(d);
      serveur.coupe = true;
      final (p, nature) = await d.conduite.positionSos();
      final a = await d.conduite.envoyerSos(position: p, nature: nature);
      final g = await d.conduite.positionGpsApresSos(a.id);
      expect(g?.latitude, 47.38);
      expect(serveur.positionsSos, isEmpty);
      serveur.coupe = false;
      await d.file.envoyer();
      expect(serveur.alertesRecues.containsKey(a.id), isTrue);
      expect(serveur.positionsSos[a.id]?['latitude'], 47.38);
      expect(await d.file.enAttente(), 0);
      // GPS muet : rien n'est envoyé.
      gps.position = null;
      final b = await d.conduite.envoyerSos(position: p, nature: nature);
      expect(await d.conduite.positionGpsApresSos(b.id), isNull);
      expect(serveur.positionsSos.containsKey(b.id), isFalse);
    });

    test('Position du SOS choisie sur la carte faute de GPS : envoyée marquée « choisie sur la carte » (TODO-5.100, RG-WEB-05)', () async {
      final d = await connecte();
      await demarrer(d);
      gps.position = null;
      final (p, nature) = await d.conduite.positionSos();
      final a = await d.conduite.envoyerSos(position: p, nature: nature);
      final c = PositionGps(
        latitude: 47.6,
        longitude: -3.2,
        heureAcquisition: DateTime.now(),
        choisieSurCarte: true,
      );
      await d.file.positionSos(a.id, c.versJson());
      await d.file.envoyer();
      expect(serveur.positionsSos[a.id]?['latitude'], 47.6);
      expect(serveur.positionsSos[a.id]?['choisieSurCarte'], isTrue);
    });

    test('GPS indisponible : dernière position connue (RG-SOS-10), sinon aucune (RG-SOS-11)', () async {
      final d = await connecte();
      await demarrer(d); // début avec une position
      gps.position = null;
      final (p, nature) = await d.conduite.positionSos();
      expect(nature, NaturePosition.derniereConnue);
      expect(p?.latitude, 47.38);

      final g2 = FauxGps();
      final d3 = serveur.depot(session, BaseMemoire(), positions: g2);
      await d3.ouvrir();
      expect((await d3.conduite.positionSos()).$2, NaturePosition.aucune);
    });

    test('SOS depuis l\'accueil, hors connexion : alerte gardée puis partie avant tout le reste (RG-SOS-15, RG-COM-05)', () async {
      final d = await connecte();
      serveur.coupe = true;
      final a = await d.conduite.envoyerSos(
        position: null,
        nature: NaturePosition.aucune,
        bateauId: 'b1',
        personnesABord: 2,
      );
      expect(a.etat.recu, isFalse);
      expect(await d.envois.enAttente(), 1);
      serveur.coupe = false;
      await d.file.relancer();
      final c = serveur.alertesRecues[a.id] as Map;
      expect(c.containsKey('navigationId'), isFalse);
      expect(c['bateauId'], 'b1');
      expect(c['naturePosition'], 'aucune');
      expect(await d.envois.enAttente(), 0);
    });

    test('quota épuisé : le SOS part quand même (RG-SOS-03)', () async {
      serveur.quotaEpuise = true;
      final d = await connecte();
      final a = await d.conduite.envoyerSos(
        position: positionEssai(),
        nature: NaturePosition.actuelle,
        bateauId: 'b1',
      );
      expect(a.etat.recu, isTrue);
    });
  });

  group('fin et reprise (TODO-5.6)', () {
    test('fin : heure réelle envoyée, navigation close sur le téléphone, positions arrêtées (RG-NAV-13)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      heure = heure.add(const Duration(hours: 3));
      final r = await d.terminer();
      expect(r?.$1, n.id);
      expect(r?.$2.recu, isTrue);
      final (op, id, c) = serveur.elements.last;
      expect((op, id), ('fin', n.id));
      expect((c as Map)['type'], 'fin');
      expect(c['heureAcquisition'], heureRfc3339(heure));
      expect(c['numeroOrdre'], 2);
      expect(d.conduite.enCours, isNull);
      expect(d.conduite.suiviActif, isFalse);
      await d.actualiser();
      expect(d.navigationEnCours, isNull);
    });

    test('fin hors connexion : gardée avec son heure réelle, transmise plus tard (RG-NAV-14)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      serveur.coupe = true;
      heure = heure.add(const Duration(hours: 2));
      final fin = heureRfc3339(heure);
      final r = await d.terminer();
      expect(r?.$2.recu, isFalse);
      expect(d.navigationEnCours, isNull);
      heure = heure.add(const Duration(hours: 5));
      serveur.coupe = false;
      await d.file.relancer();
      final (op, id, c) = serveur.elements.last;
      expect((op, id), ('fin', n.id));
      expect((c as Map)['heureAcquisition'], fin);
    });

    test('fin sans attendre le GPS : la navigation est close tout de suite, une seule fois (RG-NAV-84)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      heure = heure.add(const Duration(hours: 3));
      gps.attente = Completer<void>(); // le GPS ne répond pas
      final fin = d.terminer();
      await Future<void>.delayed(const Duration(milliseconds: 20));
      expect(d.conduite.enCours, isNull);
      expect(d.navigationEnCours, isNull);
      expect(await d.terminer(), isNull); // second appui : sans effet
      // GPS ouvert jusqu'à l'envoi : l'application n'est pas suspendue.
      expect(gps.suivi.hasListener, isTrue);
      gps.attente!.complete();
      expect((await fin)?.$2.recu, isTrue);
      expect(gps.suivi.hasListener, isFalse);
      expect(serveur.elements.where((e) => e.$1 == 'fin'), hasLength(1));
      expect(serveur.elements.last.$2, n.id);
    });

    test('application fermée pendant l\'attente du GPS : la fin part à la réouverture, avec son heure réelle (RG-NAV-84)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      heure = heure.add(const Duration(hours: 3));
      final fin = heureRfc3339(heure);
      gps.attente = Completer<void>();
      unawaited(d.terminer());
      await Future<void>.delayed(const Duration(milliseconds: 20));
      // Application tuée : une autre s'ouvre sur la même base.
      heure = heure.add(const Duration(minutes: 30));
      gps = FauxGps(positionEssai());
      final d2 = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
      );
      await d2.ouvrir();
      await d2.file.attendrePasse();
      expect(d2.conduite.enCours, isNull);
      expect(d2.conduite.suiviActif, isFalse);
      final (op, id, c) = serveur.elements.last;
      expect((op, id), ('fin', n.id));
      expect((c as Map)['heureAcquisition'], fin);
    });

    test('fin pas encore reçue par le serveur : la navigation n\'est plus proposée ni reprise, même après une réouverture (RG-NAV-84)', () async {
      final d = await connecte();
      await demarrer(d);
      await d.actualiser(); // la liste du serveur la dit en cours
      serveur.coupe = true;
      await d.terminer();
      expect(d.navigationEnCours, isNull);
      expect(await d.reprendre(), isNull);
      expect(d.conduite.enCours, isNull);
      final d2 = serveur.depot(
        session,
        base,
        positions: gps,
        horloge: () => heure,
      );
      await d2.ouvrir();
      expect(d2.navigationEnCours, isNull);
      serveur.coupe = false;
      await d2.file.relancer();
      expect(serveur.elements.last.$1, 'fin');
      await d2.actualiser();
      expect(d2.navigationEnCours, isNull);
    });

    test('navigation terminée puis reprise ailleurs : de nouveau proposée (RG-NAV-84, RG-NAV-81)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      await d.terminer();
      await d.actualiser();
      expect(d.navigationEnCours, isNull);
      serveur.demarrees[n.id]!['etat'] = 'en_cours';
      await d.actualiser();
      expect(d.navigationEnCours?.id, n.id);
    });

    test('fin après la proposition : heure réelle proposée au début de l\'immobilité, envoyée telle quelle, bornée au début et à maintenant (D-454)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      final c = d.conduite;
      final debut = heure;
      Future<void> position(double dLat) async {
        heure = heure.add(const Duration(hours: 1));
        gps.position = PositionGps(
          latitude: 47.38 + dLat,
          longitude: -2.95,
          heureAcquisition: heure,
        );
        await c.verifierPositionAutomatique();
      }

      await position(0.001); // 110 m : le bateau avance encore
      final arret = heure;
      await position(0.00102); // 2 m
      await position(0.00101);
      expect(c.propositionFin, isTrue);
      expect(c.debutImmobilite, arret);
      // Bornes : jamais après maintenant, jamais avant le début.
      expect(c.bornerFin(heure.add(const Duration(hours: 1))), heure);
      expect(c.bornerFin(debut.subtract(const Duration(days: 1))), debut);
      final r = await d.terminer(finReelle: arret);
      expect(r?.$1, n.id);
      final (op, id, contenu) = serveur.elements.last;
      expect((op, id), ('fin', n.id));
      expect((contenu as Map)['heureAcquisition'], heureRfc3339(arret));
    });

    test('reprise d\'une navigation en cours inconnue du téléphone, relue sur le serveur (RG-NAV-12, D-140)', () async {
      serveur.navigationEnCours = true;
      final d = await connecte();
      expect(d.conduite.enCours, isNull);
      expect(d.navigationEnCours?.id, 'n1');
      final n = await d.reprendre();
      expect(n?.id, 'n1');
      expect(n?.personnesABord, 3);
      expect(serveur.appels, contains('GET /v1/navigations/n1'));
      expect(gps.frequenceSuivie, const Duration(minutes: 5));
      // La fin part pour cette navigation.
      await d.terminer();
      expect(serveur.elements.last.$1, 'fin');
      expect(serveur.navigationEnCours, isFalse);
    });

    test('navigation terminée sur un autre support : elle n\'est plus en cours sur le téléphone (D-140)', () async {
      final d = await connecte();
      final n = await demarrer(d);
      serveur.demarrees[n.id]!['etat'] = 'terminee';
      await d.actualiser();
      expect(d.conduite.enCours, isNull);
      expect(d.conduite.suiviActif, isFalse);
    });
  });
}
