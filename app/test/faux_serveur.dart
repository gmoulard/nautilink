import 'dart:math';
import 'dart:typed_data';
import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/reel/achats.dart';
import 'package:nautilink/reel/api.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/stockage_meteo.dart';
import 'package:nautilink/reel/file_attente.dart';
import 'package:nautilink/reel/medias.dart';
import 'package:nautilink/reel/sms.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/reel/telephone.dart';

http.Response reponse(int statut, [Object? corps]) => http.Response.bytes(
  corps == null ? const [] : utf8.encode(jsonEncode(corps)),
  statut,
);

http.Response erreur(int statut, String code, String message) =>
    reponse(statut, {'code': code, 'message': message});

/// Faux serveur NautiLink pour les essais de la vraie application : un compte,
/// deux bateaux (le second déjà associé à un autre téléphone), une navigation
/// en cours et une terminée.
class FauxServeurNautiLink {
  /// Vrai : `GET /v1/contacts` ne rend aucun ami (D-359).
  bool sansAmi = false;

  /// Dernier dépôt créé par [depot].
  DepotReel? dernierDepot;

  /// Types de SMS réglés dans le compte (RG-SMS-02).
  Map<String, bool> smsParType = {'debut': true};

  final appels = <String>[];
  final adresses = <Uri>[];
  final corps = <String, Object?>{};
  bool coupe = false;
  bool sessionsFermees = false;
  String motDePasse = 'secret123';
  String avertissement = '2026-11-24';
  bool avertissementChange = false;
  bool emailVerifie = true;

  /// Nom du compte, modifiable dans « Mon compte » (D-239).
  String nomNavigateur = 'Marin';

  /// Nom rendu par `GET /v1/lieu` (destination choisie sur une carte,
  /// D-331) ; vide : point sans nom.
  String? nomLieu = 'Port-Tudy';

  /// Sites météo communs (RG-NAV-45) et choix reçus.
  final sitesMeteo = <Map<String, Object?>>[
    {
      'id': 'm1',
      'nom': 'Météo-France',
      'adresse': 'https://meteofrance.com/recherche/{commune}',
      'lien': 'https://meteofrance.com/recherche/Lorient',
      'choix': 3,
      'choisi': false,
    },
    {
      'id': 'm2',
      'nom': 'Météo-France Marine',
      'adresse': 'https://meteofrance.com/meteo-marine',
      'lien': 'https://meteofrance.com/meteo-marine',
      'choix': 0,
      'choisi': true,
    },
  ];
  final choixMeteo = <String>[];

  /// Réglages du profil de « Mon compte » (D-241).
  bool recevoirSms = true;
  bool emailsDebut = true;
  final Map<String, bool> push = {};

  /// « Supprimer mon compte » (RG-CPT-14) : compte avec mot de passe, et
  /// corps des demandes de suppression reçues.
  bool avecMotDePasse = true;

  /// « Lien public pour mes nouvelles navigations » (RG-PAR-15).
  bool lienPublic = true;

  /// « Contribuer à la carte des trous de réseau » (RG-PRM-11, D-382).
  bool contribuerTrousReseau = true;

  /// Compte par défaut, sans mot de passe (RG-CPT-18) ; vide (RG-CPT-23).
  bool parDefaut = false;
  bool parDefautVide = true;
  int emailsRestants = 20;
  final absorptions = <Map>[];
  final suppressions = <Map>[];
  bool compteSupprime = false;

  /// Annonces de l'administrateur (RG-ADM-06) et celles fermées.
  final annonces = <Map<String, Object?>>[];
  final annoncesFermees = <String>{};

  /// Contacts ajoutés par `POST /v1/contacts`.
  final contactsAjoutes = <Map>[];

  /// Journal de la navigation suivie s1 ; `_rang` sert de curseur `depuis`.
  final journalSuivi = <Map<String, Object?>>[
    {
      '_rang': 1,
      'id': 'e1',
      'type': 'debut',
      'heureAcquisition': '2026-11-26T08:00:00+01:00',
      'position': {
        'latitude': 47.87,
        'longitude': -3.92,
        'heureAcquisition': '2026-11-26T08:00:00+01:00',
      },
    },
    {
      '_rang': 2,
      'id': 'e2',
      'type': 'photo',
      'heureAcquisition': '2026-11-26T09:00:00+01:00',
      'fichier': {'typeMedia': 'image/jpeg', 'recu': true},
    },
  ];

  /// Numéro du profil du navigateur, pour la copie des SMS (RG-SMS-08).
  String? telephoneNavigateur;
  int jetons = 0;

  /// Navigation « Alizé — Houat » en cours sur le serveur.
  bool navigationEnCours = true;

  /// « Position du SOS » reçues (`PUT /v1/alertes-sos/{id}/position`).
  final positionsSos = <String, Map>{};

  /// Téléphones qui ont rejoint la navigation n1 (RG-NAV-39).
  List<String> telephonesRejointsN1 = [];
  bool quotaEpuise = false;

  /// Clôture automatique annoncée par `GET /v1/quota` (RG-ECO-05).
  DateTime? clotureAnnoncee;
  bool abonnementActif = false;

  /// Refus du prochain démarrage reçu : (statut, code, message).
  (int, String, String)? refusDemarrage;

  /// Refus des événements reçus : (statut, code, message).
  (int, String, String)? refusEvenements;

  /// Éléments reçus par `POST /v1/synchronisation` (opération, id, contenu),
  /// alertes SOS et fichiers reçus.
  final elements = <(String, String, Object?)>[];
  final alertesRecues = <String, Object?>{};
  final fichiers = <String, (String?, int)>{};

  /// Corps reçus par `PATCH /v1/navigations/{id}/parametres` (RG-NAV-42).
  final parametresRecus = <Map<String, Object?>>[];

  /// Paramètres des demandes de polaire ; polaire sans aucune case.
  final polairesDemandees = <Map<String, String>>[];
  bool polaireVide = false;

  /// Points de « Polaire en direct » (RG-NAV-63), schéma `PointsPolaire`.
  List<Map<String, Object?>> pointsPolaire = [];
  DateTime? finPointsPolaire;

  /// Fichiers météo reçus (RG-NAV-61) : description et contenu, par
  /// identifiant ; noms reçus avec `?nom=`.
  final fichiersMeteo = <String, (Map<String, Object?>, List<int>)>{};

  /// Navigations démarrées depuis le téléphone (identifiant → résumé).
  final demarrees = <String, Map<String, Object?>>{};

  /// Journal reçu de chaque navigation démarrée depuis le téléphone, rendu
  /// par `GET /v1/navigations/{id}/evenements` (récapitulatif, D-190).
  final journaux = <String, List<Map<String, Object?>>>{};

  /// Navigation terminée n0 « Alizé — Belle-Île » : écran de détail et
  /// écran « Modification » (RG-NAV-41) : champs reçus par `PATCH`,
  /// suppression (`DELETE`), ajouts au journal (`PUT .../evenements`).
  final modificationsN0 = <Map>[];
  bool n0Supprimee = false;
  final ajoutsN0 = <Map>[];
  final journalN0 = <Map<String, Object?>>[
    {
      'id': 'd0',
      'type': 'debut',
      'heureAcquisition': '2026-11-20T09:00:00+01:00',
      'position': {
        'latitude': 47.48,
        'longitude': -3.12,
        'heureAcquisition': '2026-11-20T09:00:00+01:00',
      },
    },
    {
      'id': 'note0',
      'type': 'note',
      'heureAcquisition': '2026-11-20T10:00:00+01:00',
      'texte': 'Dauphins par le travers',
    },
    {
      'id': 'f0',
      'type': 'fin',
      'heureAcquisition': '2026-11-20T13:00:00+01:00',
      'position': {
        'latitude': 47.34,
        'longitude': -3.15,
        'heureAcquisition': '2026-11-20T13:00:00+01:00',
      },
    },
  ];

  /// Fond d'écran du compte (RG-PRM-08) et sa version.
  List<int>? fond;
  int versionFond = 0;

  Map<String, Object?> n0 = {
    'id': 'n0',
    'nom': 'Alizé — Belle-Île',
    'role': 'navigateur',
    'etat': 'terminee',
    'numero': 1,
    'bateau': {'id': 'b1', 'nom': 'Alizé'},
    'debut': '2026-11-20T09:00:00+01:00',
    'fin': '2026-11-20T13:00:00+01:00',
    'chefDeBord': 'Marin',
    'destination': {'texte': 'Belle-Île'},
    'personnesABord': 2,
    'dureeMinutes': 240,
    'distanceMetres': 22224,
    'lieuDepart': {'nom': 'Port-Haliguen'},
  };

  /// Téléphone associé à chaque bateau (RG-BAT-02).
  List<Map<String, Object?>> _bateauxDuCompte() => [
    for (final b in <Map<String, Object?>>[
      if (!aucunBateau)
        {
          'id': 'b1',
          'nom': 'Alizé',
          'type': 'voilier',
          'longueurPieds': 31,
          'largeurMetres': 3.2,
          'appareilAssocieId': associations['b1'],
        },
      if (!unSeulBateau && !aucunBateau)
        {
          'id': 'b2',
          'nom': 'Petit Pingouin',
          'type': 'moteur',
          'appareilAssocieId':
              associations['b2'] ?? '00000000-0000-4000-8000-000000000000',
        },
      ...bateauxAjoutes,
    ].where((b) => !bateauxSupprimes.contains(b['id'])))
      {
        ...b,
        ...?modifsBateaux[b['id']],
        if (associations[b['id']] != null)
          'appareilAssocieId': associations[b['id']],
        'aUnePhoto': photosBateaux.containsKey(b['id']),
      },
  ];

  /// Bateaux créés (`POST /v1/bateaux`) et champs modifiés
  /// (`PATCH /v1/bateaux/{id}`) depuis « Paramètres » (RG-BAT-06).
  final bateauxAjoutes = <Map<String, Object?>>[];

  /// Bateaux supprimés (`DELETE /v1/bateaux/{id}`, RG-BAT-07) et ceux qui
  /// ont des navigations (suppression refusée sans confirmation).
  final bateauxSupprimes = <String>{};
  final navigationsDuBateau = <String>{};
  final modifsBateaux = <String, Map<String, Object?>>{};
  final photosBateaux = <String, List<int>>{};

  final associations = <String, String>{};

  /// Compte d'un seul bateau, « Alizé » : son nom se modifie sur « Démarrer
  /// navigation » (D-280).
  bool unSeulBateau = false;

  /// Compte sans bateau (RG-NAV-34, D-294).
  bool aucunBateau = false;

  Map<String, Object?> _resultat(Map e) {
    final op = e['operation'] as String;
    final id = e['id'] as String;
    elements.add((op, id, e['contenu']));
    Map<String, Object?> refus((int, String, String) r) => {
      'id': id,
      'statut': r.$1,
      'erreur': {
        'code': r.$2,
        'message': r.$3,
        if (r.$2 == 'quota_epuise') 'disponibleLe': '2026-11-27T13:00:00+01:00',
      },
    };
    switch (op) {
      case 'demarrage':
        final r = refusDemarrage;
        if (r != null) return refus(r);
        final c = e['contenu'] as Map;
        final d = (c['destination'] as Map?)?['texte'];
        demarrees[id] = {
          'id': id,
          'nom': d == null ? 'Alizé — 2026-11-25 10:00' : 'Alizé — $d',
          'role': 'navigateur',
          'etat': 'en_cours',
          'bateau': {'id': c['bateauId'], 'nom': 'Alizé'},
          'debut': (c['debut'] as Map)['heureAcquisition'],
          'frequenceMinutes': c['frequenceMinutes'],
          'personnesABord': c['personnesABord'],
          'chefDeBord': 'Marin',
          'lieuDepart': {'nom': 'Port-Haliguen'},
          'meteoDepart': {
            'releveeLe': '2026-11-25T10:00:00+01:00',
            'heurePrevision': '2026-11-25T10:00:00+01:00',
            'source': 'Météo-France',
            'ventVitesseNoeuds': 12,
            'ventDirectionDegres': 270,
            'etatMer': 'peu agitée',
          },
          if (d != null) 'destination': {'texte': d},
        };
        final debut = c['debut'];
        journaux[id] = [
          if (debut is Map) {...debut, 'id': 'debut-$id', 'type': 'debut'},
        ];
      case 'evenement':
        final r = refusEvenements;
        if (r != null) return refus(r);
        final c = e['contenu'];
        if (c is Map) {
          journaux[e['navigationId']]?.add({...c, 'id': id});
          // Ajout à la navigation terminée n0 (RG-JRN-05), par la file.
          if (e['navigationId'] == 'n0') {
            ajoutsN0.add(c);
            journalN0.add({...c, 'id': id});
          }
        }
      case 'fin':
        final n = demarrees[id];
        if (n != null) {
          n['etat'] = 'terminee';
          n['fin'] = (e['contenu'] as Map)['heureAcquisition'];
          n['dureeMinutes'] = 95;
          n['distanceMetres'] = 11112;
        }
        journaux[id]?.add({
          ...(e['contenu'] as Map),
          'id': 'fin-$id',
          'type': 'fin',
        });
        if (id == 'n1') navigationEnCours = false;
    }
    return {'id': id, 'statut': op == 'statuts_sms' ? 204 : 201};
  }

  MockClient get client => MockClient((r) async {
    if (coupe) throw http.ClientException('pas de réseau');
    final chemin = r.url.path.replaceFirst(RegExp(r'^.*/api'), '');
    appels.add('${r.method} $chemin');
    adresses.add(r.url);
    final json = r.headers['Content-Type']?.startsWith('application/json');
    final c = r.bodyBytes.isEmpty || json != true ? null : jsonDecode(r.body);
    corps['${r.method} $chemin'] = c;
    final auth = r.headers['Authorization'];
    final ouvert =
        auth != null && auth.startsWith('Bearer A') && !sessionsFermees;

    http.Response session() {
      jetons++;
      return reponse(
        r.method == 'POST' && chemin == '/v1/comptes' ? 201 : 200,
        {
          'jetonAcces': 'A$jetons',
          'jetonRenouvellement': 'R$jetons',
          'expireLe': '2027-02-23T10:00:00Z',
        },
      );
    }

    switch ((r.method, chemin)) {
      case ('GET', '/v1/avertissement'):
        return reponse(200, {
          'version': avertissement,
          'adresseTexte': 'https://exemple/avertissement.html',
        });
      case ('POST', '/v1/sessions'):
        final m = c as Map;
        if (m['motDePasse'] != motDePasse) {
          return erreur(
            401,
            'non_authentifie',
            'Adresse e-mail ou mot de passe incorrect.',
          );
        }
        if (avertissementChange && m['avertissementVersion'] != avertissement) {
          return erreur(
            428,
            'avertissement_a_accepter',
            'Lisez et acceptez l\'avertissement bêta pour continuer.',
          );
        }
        return session();
      case ('POST', '/v1/comptes'):
        final m = c as Map;
        if (m['avertissementVersion'] != avertissement) {
          return erreur(
            422,
            'avertissement_a_accepter',
            'Lisez et acceptez l\'avertissement bêta.',
          );
        }
        emailVerifie = false;
        return session();
      case ('POST', '/v1/comptes/par-defaut'):
        parDefaut = true;
        // Comme le serveur : pas d'adresse, donc pas confirmée.
        emailVerifie = false;
        nomNavigateur = '';
        avecMotDePasse = false;
        jetons++;
        return reponse(201, {
          'jetonAcces': 'A$jetons',
          'jetonRenouvellement': 'R$jetons',
          'libelle': 'anonyme_042917',
        });
      case ('POST', '/v1/sessions/renouvellement'):
        return sessionsFermees
            ? erreur(401, 'non_authentifie', 'Session expirée.')
            : session();
      case ('POST', '/v1/compte/mot-de-passe/oubli'):
        return reponse(204);
    }
    if (!ouvert) return erreur(401, 'non_authentifie', 'Connectez-vous.');
    if (r.method == 'PUT' &&
        chemin.startsWith('/v1/sites-meteo/') &&
        chemin.endsWith('/choix')) {
      final id = chemin.split('/')[3];
      choixMeteo.add(id);
      for (final s in sitesMeteo) {
        s['choisi'] = s['id'] == id;
      }
      return reponse(204);
    }
    // Fichiers météo du bateau (RG-NAV-61, D-383).
    final meteo = RegExp(r'^/v1/bateaux/([^/]+)/fichiers-meteo(?:/([^/]+))?$')
        .firstMatch(chemin);
    if (meteo != null) {
      final id = meteo.group(2);
      switch ((r.method, id)) {
        case ('GET', null):
          return reponse(200, [for (final f in fichiersMeteo.values) f.$1]);
        case ('GET', final String id):
          final f = fichiersMeteo[id];
          return f == null
              ? erreur(404, 'introuvable', 'Introuvable.')
              : http.Response.bytes(f.$2, 200);
        case ('PUT', final String id):
          fichiersMeteo[id] ??= (
            {
              'id': id,
              'nom': r.url.queryParameters['nom'],
              'taille': r.bodyBytes.length,
              'debut': '2026-12-17T06:00:00Z',
              'fin': '2026-12-17T09:00:00Z',
              'latMin': 47.6,
              'latMax': 47.8,
              'lonMin': -3.5,
              'lonMax': -3.3,
              'importeLe': '2026-12-17T10:00:00Z',
            },
            r.bodyBytes,
          );
          return reponse(200, fichiersMeteo[id]!.$1);
        case ('DELETE', final String id):
          return fichiersMeteo.remove(id) == null
              ? erreur(404, 'introuvable', 'Introuvable.')
              : reponse(204);
      }
    }
    if (r.method == 'GET' &&
        RegExp(r'^/v1/navigations/[^/]+/polaire/points$').hasMatch(chemin)) {
      return reponse(200, {
        'debut': pointsPolaire.firstOrNull?['heure'] ?? '2026-12-17T09:00:00Z',
        'fin': finPointsPolaire?.toUtc().toIso8601String(),
        'enCours': finPointsPolaire == null,
        'points': pointsPolaire,
      });
    }
    // Polaire des vitesses (RG-NAV-52, D-372) : questions reçues gardées.
    if (r.method == 'GET' &&
        RegExp(r'^/v1/(bateaux|navigations)/[^/]+/polaire$').hasMatch(chemin)) {
      polairesDemandees.add(r.url.queryParameters);
      final pourcentage = r.url.queryParameters['unite'] == 'pourcentage';
      // Forme d'un vrai voilier : vitesse maximale vers 110° du vent.
      List<double?> cases(double k) => [
        for (var i = 0; i < 18; i++)
          i < 3
              ? null
              : (pourcentage ? 20 + 12 * k : 2.5 + 2.4 * k) *
                    (0.55 + 0.45 * sin((i * 10 + 5 - 20) * pi / 180 * 0.9)),
      ];
      return reponse(200, {
        'unite': pourcentage ? 'pourcentage' : 'noeuds',
        'forces': r.url.queryParameters['forces'] ?? 'classiques',
        'points': polaireVide ? 0 : 42,
        'voilures': ['GV', 'Génois'],
        'courbes': polaireVide
            ? []
            : [
                {'forceNoeuds': 8, 'tribord': cases(1), 'babord': cases(0.95)},
                {
                  'forceNoeuds': 12,
                  'tribord': cases(1.5),
                  'babord': cases(1.5),
                },
                {
                  'forceNoeuds': 16,
                  'tribord': cases(1.8),
                  'babord': cases(1.85),
                },
              ],
      });
    }
    // Exports du log de nav et d'une navigation (RG-NAV-48, RG-NAV-50).
    if (r.method == 'GET' &&
        RegExp(
          r'^/v1/(bateaux/[^/]+/(log\.\w+|polaire\.pol)|'
          r'navigations/[^/]+/(export\.\w+|pdf|trace\.gpx|polaire\.pol)|'
          r'compte/(export\.json|traces\.gpx))$',
        ).hasMatch(chemin)) {
      return http.Response.bytes(
        utf8.encode('fichier $chemin'),
        200,
        headers: {
          'content-disposition':
              'attachment; filename="export-${chemin.split('/').last}"',
        },
      );
    }
    if (chemin.startsWith('/v1/appareils/')) {
      return reponse(200, {...c as Map, 'id': chemin.split('/').last});
    }
    if (r.method == 'PUT' &&
        chemin.startsWith('/v1/alertes-sos/') &&
        chemin.endsWith('/position')) {
      final id = chemin.split('/')[3];
      if (!alertesRecues.containsKey(id)) {
        return erreur(404, 'introuvable', 'Alerte inconnue.');
      }
      positionsSos.putIfAbsent(id, () => c as Map);
      return reponse(204);
    }
    if (r.method == 'PUT' && chemin.startsWith('/v1/alertes-sos/')) {
      final id = chemin.split('/')[3];
      final deja = alertesRecues.containsKey(id);
      alertesRecues[id] = c;
      return reponse(deja ? 200 : 201, {...c as Map, 'emailsEnvoyesA': []});
    }
    if (r.method == 'PUT' && chemin.startsWith('/v1/fichiers/')) {
      fichiers[chemin.split('/').last] = (
        r.headers['Content-Type'],
        r.bodyBytes.length,
      );
      return reponse(204);
    }
    // Navigation suivie s1 (vue ami, RG-IOS-05, RG-AND-09).
    if (r.method == 'GET' && chemin == '/v1/navigations/s1/evenements') {
      final depuis = r.url.queryParameters['depuis'];
      return reponse(200, {
        'evenements': [
          for (final e in journalSuivi)
            if (depuis == null || (e['_rang'] as int) > int.parse(depuis))
              {...e}..remove('_rang'),
        ],
        'supprimes': [],
        'curseur': '${journalSuivi.length}',
      });
    }
    if (r.method == 'GET' && chemin == '/v1/navigations/s1') {
      return reponse(200, {
        'id': 's1',
        'nom': 'Mistral — Glénan',
        'role': 'ami',
        'etat': journalSuivi.any((e) => e['type'] == 'fin')
            ? 'terminee'
            : 'en_cours',
        'bateau': {'id': 'b9', 'nom': 'Mistral'},
        'debut': '2026-11-26T08:00:00+01:00',
        'navigateur': {'id': 'u9', 'nom': 'Yann'},
        'personnesABord': 2,
        'lieuDepart': {'nom': 'Concarneau'},
        'fiche': {
          'nom': 'Mistral',
          'type': 'voilier',
          'portAttache': 'Concarneau',
        },
        'amis': [
          {'id': 'u1', 'nom': 'Marin', 'suit': true},
          {'id': 'u8', 'nom': 'Anne', 'telephone': '+33699999999'},
        ],
      });
    }
    if (r.method == 'POST' &&
        chemin.startsWith('/v1/annonces/') &&
        chemin.endsWith('/fermeture')) {
      annoncesFermees.add(chemin.split('/')[3]);
      return reponse(204);
    }
    // Navigation n0 : écran de détail et « Modification » (RG-NAV-41).
    if (chemin == '/v1/navigations/n0/evenements' && r.method == 'GET') {
      return reponse(200, {
        'evenements': journalN0,
        'supprimes': [],
        'curseur': '${journalN0.length}',
      });
    }
    if (r.method == 'PUT' &&
        chemin.startsWith('/v1/navigations/n0/evenements/')) {
      ajoutsN0.add(c as Map);
      journalN0.insert(journalN0.length, {...c});
      return reponse(201, c);
    }
    if (r.method == 'DELETE' &&
        chemin.startsWith('/v1/navigations/n0/evenements/')) {
      journalN0.removeWhere((e) => e['id'] == chemin.split('/').last);
      return reponse(204);
    }
    // SMS envoyés par le serveur (RG-SMS-14).
    if (r.method == 'GET' && chemin == '/v1/navigations/n0/sms-serveur') {
      return reponse(200, [
        {
          'id': 's-1',
          'type': 'debut',
          'telephone': '+33612345678',
          'nom': 'Claire',
          'statut': 'envoye',
          'livraison': 'DELIVERED',
          'creeLe': '2026-11-20T09:10:00+01:00',
        },
      ]);
    }
    // Corbeille (RG-NAV-20, RG-NAV-30).
    if (r.method == 'GET' && chemin == '/v1/corbeille') {
      return reponse(200, [
        if (n0Supprimee)
          {
            ...n0,
            'etat': 'corbeille',
            'debut': '2026-11-20T09:00:00+01:00',
            'supprimeeDefinitivementLe': '2026-12-20T09:00:00+01:00',
          },
      ]);
    }
    if (r.method == 'POST' && chemin == '/v1/navigations/n0/restauration') {
      n0Supprimee = false;
      return reponse(200, n0);
    }
    if (chemin == '/v1/navigations/n0') {
      switch (r.method) {
        case 'GET':
          return n0Supprimee
              ? erreur(404, 'introuvable', 'Introuvable.')
              : reponse(200, n0);
        case 'PATCH':
          final m = c as Map;
          modificationsN0.add(m);
          if (m['nom'] is String) n0['nom'] = m['nom'];
          if (m.containsKey('chefDeBord')) n0['chefDeBord'] = m['chefDeBord'];
          if (m['bateauId'] == 'b2') {
            n0['bateau'] = {'id': 'b2', 'nom': 'Petit Pingouin'};
            n0['numero'] = 4;
          }
          return reponse(200, n0);
        case 'DELETE':
          n0Supprimee = true;
          return reponse(204);
      }
    }
    // RG-JRN-06 : modification et suppression d'un élément du journal.
    if ((r.method == 'PATCH' || r.method == 'DELETE') &&
        chemin.contains('/evenements/')) {
      return r.method == 'DELETE'
          ? reponse(204)
          : reponse(200, {...?c as Map?});
    }
    if (r.method == 'GET' && chemin.startsWith('/v1/fichiers/')) {
      // Image d'essai : PNG de 1 × 1 pixel.
      return http.Response.bytes(const [
        137,
        80,
        78,
        71,
        13,
        10,
        26,
        10,
        0,
        0,
        0,
        13,
        73,
        72,
        68,
        82,
        0,
        0,
        0,
        1,
        0,
        0,
        0,
        1,
        8,
        6,
        0,
        0,
        0,
        31,
        21,
        196,
        137,
        0,
        0,
        0,
        13,
        73,
        68,
        65,
        84,
        120,
        218,
        99,
        100,
        248,
        207,
        80,
        15,
        0,
        3,
        134,
        1,
        128,
        90,
        52,
        125,
        107,
        0,
        0,
        0,
        0,
        73,
        69,
        78,
        68,
        174,
        66,
        96,
        130,
      ], 200);
    }
    if (r.method == 'GET' &&
        chemin.startsWith('/v1/navigations/') &&
        chemin.endsWith('/evenements') &&
        journaux.containsKey(chemin.split('/')[3])) {
      return reponse(200, {
        'evenements': journaux[chemin.split('/')[3]],
        'supprimes': [],
        'curseur': '${journaux[chemin.split('/')[3]]!.length}',
      });
    }
    // « Paramètres navigation » (RG-NAV-42).
    if (r.method == 'PATCH' &&
        chemin.startsWith('/v1/navigations/') &&
        chemin.endsWith('/parametres')) {
      final id = chemin.split('/')[3];
      final c = jsonDecode(r.body) as Map<String, Object?>;
      parametresRecus.add(c);
      final n = demarrees[id];
      if (n == null) return erreur(404, 'introuvable', 'Introuvable.');
      for (final k in ['personnesABord', 'frequenceMinutes', 'casesAmis']) {
        if (c.containsKey(k)) n[k] = c[k];
      }
      if (c.containsKey('destination')) n['destination'] = c['destination'];
      return reponse(200, n);
    }
    if (r.method == 'GET' && chemin.startsWith('/v1/navigations/')) {
      final id = chemin.split('/').last;
      final n = demarrees[id];
      if (n != null) return reponse(200, n);
      if (id == 'n1') {
        return reponse(200, {
          'id': 'n1',
          'nom': 'Alizé — Houat',
          'role': 'navigateur',
          'etat': navigationEnCours ? 'en_cours' : 'terminee',
          'bateau': {'id': 'b1', 'nom': 'Alizé'},
          'debut': '2026-11-25T09:00:00+01:00',
          'frequenceMinutes': 60,
          'personnesABord': 3,
          'telephonesRejoints': telephonesRejointsN1,
        });
      }
    }
    if (chemin.startsWith('/v1/bateaux/') && chemin.endsWith('/photo')) {
      final id = chemin.split('/')[3];
      if (r.method == 'PUT') {
        if (r.headers['content-type'] != 'image/jpeg') {
          return erreur(415, 'invalide', 'La photo doit être au format JPEG.');
        }
        photosBateaux[id] = r.bodyBytes;
        return http.Response('', 204);
      }
      final p = photosBateaux[id];
      return p == null
          ? erreur(404, 'introuvable', 'Pas de photo.')
          : http.Response.bytes(
              p,
              200,
              headers: {'content-type': 'image/jpeg'},
            );
    }
    if (r.method == 'DELETE' && chemin.startsWith('/v1/bateaux/')) {
      final id = chemin.split('/')[3];
      if (navigationsDuBateau.contains(id) &&
          r.url.queryParameters['avecNavigations'] != 'true') {
        return erreur(
          409,
          'confirmation_requise',
          'Ce bateau a 2 navigation(s) : confirmez pour les supprimer avec lui.',
        );
      }
      bateauxSupprimes.add(id);
      return http.Response('', 204);
    }
    if (r.method == 'PATCH' && chemin.startsWith('/v1/bateaux/')) {
      final id = chemin.split('/')[3];
      (modifsBateaux[id] ??= {}).addAll((c as Map).cast<String, Object?>());
      return reponse(200, _bateauxDuCompte().firstWhere((b) => b['id'] == id));
    }
    if (chemin.startsWith('/v1/bateaux/') && chemin.endsWith('/telephone')) {
      final id = chemin.split('/')[3];
      associations[id] = (c as Map)['appareilId'] as String;
      return reponse(
        200,
        _bateauxDuCompte().firstWhere(
          (b) => b['id'] == id,
          orElse: () => {'id': id, 'nom': 'Alizé', 'type': 'voilier'},
        )..['appareilAssocieId'] = c['appareilId'],
      );
    }
    switch ((r.method, chemin)) {
      case ('GET', '/v1/sites-meteo'):
        return reponse(200, sitesMeteo);
      case ('POST', '/v1/sites-meteo'):
        final m = c as Map;
        if ((m['adresse'] as String).contains('absent')) {
          return erreur(
            422,
            'invalide',
            'Ce site répond par le code 404 au lieu de 200 : il n\'a pas été enregistré.',
          );
        }
        final s = <String, Object?>{
          'id': 'm${sitesMeteo.length + 1}',
          'nom': m['nom'],
          'adresse': m['adresse'],
          'lien': m['adresse'],
          'choix': 0,
          'choisi': false,
        };
        sitesMeteo.add(s);
        return reponse(201, s);
      case ('GET', '/v1/lieu'):
        return reponse(200, {'nom': nomLieu});
      case ('GET', '/v1/compte'):
        return reponse(200, {
          'id': 'u1',
          'email': parDefaut ? '' : 'marin@example.org',
          'nom': nomNavigateur,
          'parDefaut': parDefaut,
          if (parDefaut) 'libelle': 'anonyme_042917',
          if (parDefaut) 'emailsRestants': emailsRestants,
          'emailVerifie': emailVerifie,
          'avecMotDePasse': avecMotDePasse,
          'telephone': ?telephoneNavigateur,
          'langue': 'fr',
          'lienPublic': lienPublic,
          'contribuerTrousReseau': contribuerTrousReseau,
          'recevoirSms': recevoirSms,
          'emailsDebut': emailsDebut,
          'push': push,
        });
      case ('PATCH', '/v1/compte'):
        final m = c as Map;
        if (m['lienPublic'] is bool) lienPublic = m['lienPublic'] as bool;
        if (m['contribuerTrousReseau'] is bool) {
          contribuerTrousReseau = m['contribuerTrousReseau'] as bool;
        }
        if (m['nom'] is String) nomNavigateur = m['nom'] as String;
        if (m.containsKey('telephone')) {
          telephoneNavigateur = m['telephone'] as String?;
        }
        if (m['recevoirSms'] is bool) recevoirSms = m['recevoirSms'] as bool;
        if (m['emailsDebut'] is bool) emailsDebut = m['emailsDebut'] as bool;
        if (m['push'] is Map) {
          push.addAll((m['push'] as Map).cast<String, bool>());
        }
        return reponse(200, {});
      case ('POST', '/v1/compte/verification/envoi'):
        return reponse(204);
      case ('GET', '/v1/navigations'):
        final role = r.url.queryParameters['role'];
        return reponse(200, {
          'navigations': [
            if (role != 'navigateur')
              {
                'id': 's1',
                'nom': 'Mistral — Glénan',
                'role': 'ami',
                'etat': 'en_cours',
                'bateau': {'id': 'b9', 'nom': 'Mistral'},
                'nomNavigateur': 'Yann',
                'debut': '2026-11-26T08:00:00+01:00',
              },
            ...demarrees.values.where((n) => n['etat'] == 'en_cours'),
            {
              'id': 'n1',
              'nom': 'Alizé — Houat',
              'role': 'navigateur',
              'etat': navigationEnCours ? 'en_cours' : 'terminee',
              'bateau': {'id': 'b1', 'nom': 'Alizé'},
              'debut': '2026-11-25T09:00:00+01:00',
            },
            ...demarrees.values.where((n) => n['etat'] != 'en_cours'),
            if (!n0Supprimee)
              {
                'id': 'n0',
                'nom': n0['nom'],
                'role': 'navigateur',
                'etat': 'terminee',
                'bateau': n0['bateau'],
                'debut': '2026-11-20T09:00:00+01:00',
                'fin': '2026-11-20T13:00:00+01:00',
              },
          ],
          'curseurSuivant': null,
        });
      case ('GET', '/v1/quota'):
        return reponse(200, {
          'consommeMinutes': quotaEpuise ? 1440 : 300,
          'disponibleMinutes': quotaEpuise ? 0 : 1140,
          'epuise': quotaEpuise,
          'prochainesMinutes': [
            {'minutes': 240, 'disponiblesLe': '2026-11-27T13:00:00+01:00'},
          ],
          'clotureAutomatiqueLe': switch (clotureAnnoncee) {
            final c? => heureRfc3339(c),
            null => null,
          },
          'abonnement': {'actif': abonnementActif},
        });
      case ('GET', '/v1/bateaux'):
        return reponse(200, _bateauxDuCompte());
      case ('POST', '/v1/bateaux'):
        final b = <String, Object?>{
          ...(c as Map).cast<String, Object?>(),
          'id': 'b${3 + bateauxAjoutes.length}',
          'appareilAssocieId': null,
        };
        bateauxAjoutes.add(b);
        return reponse(201, b);
      case ('GET', '/v1/annonces'):
        return reponse(200, [
          for (final a in annonces)
            if (!annoncesFermees.contains(a['id'])) a,
        ]);
      case ('POST', '/v1/contacts'):
        contactsAjoutes.add(c as Map);
        return reponse(201, {...c, 'version': 1, 'etatInvitation': 'aucune'});
      case ('GET', '/v1/contacts'):
        return reponse(200, {
          'contacts': [
            if (!sansAmi)
              {'id': 'c1', 'nom': 'Claire', 'telephone': '+33612345678'},
          ],
          'supprimes': [],
          'curseur': 'k1',
        });
      case ('GET', '/v1/fond-ecran'):
        return fond == null
            ? erreur(404, 'introuvable', 'Introuvable.')
            : http.Response.bytes(fond!, 200);
      case ('PUT', '/v1/fond-ecran'):
        if (r.bodyBytes.length < 10) {
          return erreur(422, 'invalide', 'Image trop petite.');
        }
        fond = r.bodyBytes;
        versionFond++;
        return reponse(204);
      case ('DELETE', '/v1/fond-ecran'):
        fond = null;
        return reponse(204);
      case ('GET', '/v1/parametres'):
        return reponse(200, {
          if (fond != null) 'fondEcranVersion': '$versionFond',
          'smsActifs': true,
          'smsParType': smsParType,
          'photoEnMms': false,
          'frequenceParDefaut': 60,
        });
      case ('GET', '/v1/alertes-sos'):
        if (r.url.queryParameters['navigationId'] == 's1') {
          return reponse(200, [
            {
              'id': 'a9',
              'bateauId': 'b9',
              'navigationId': 's1',
              'heureDeclenchement': '2026-11-26T10:30:00+01:00',
              'problemeRencontre': 'Voie d\'eau',
            },
          ]);
        }
        return reponse(200, []);
      case ('DELETE', '/v1/sessions/courante'):
        return reponse(204);
      case ('POST', '/v1/compte/protection'):
        final m = c as Map;
        if (m['email'] == 'pris@example.org') {
          return erreur(
            409,
            'email_deja_utilise_lien_envoye',
            'Adresse déjà utilisée.',
          );
        }
        parDefaut = false;
        avecMotDePasse = m['motDePasse'] != null;
        return reponse(200, {});
      case ('POST', '/v1/compte/absorption'):
        final m = c as Map;
        absorptions.add(m);
        if (!parDefautVide && m['choix'] == null) {
          return erreur(409, 'choix_requis', 'Choisissez.');
        }
        if (m['garder'] == true && (parDefautVide || m['choix'] == 'garder')) {
          return reponse(200, {'resultat': 'garde'}); // D-289
        }
        return reponse(200, {
          'resultat': m['choix'] == 'fusionner' ? 'fusionne' : 'supprime',
        });
      case ('POST', '/v1/compte/suppression'):
        final m = c as Map;
        suppressions.add(m);
        // D-412 : sans mot de passe, simple confirmation.
        final ok =
            parDefaut || !avecMotDePasse || m['motDePasse'] == motDePasse;
        if (!ok) {
          return erreur(
            403,
            'interdit',
            'Mot de passe incorrect : le compte n\'est pas supprimé.',
          );
        }
        compteSupprime = true;
        return reponse(204);
      case ('POST', '/v1/synchronisation'):
        final el = (c as Map)['elements'] as List;
        return reponse(200, {
          'resultats': [for (final e in el) _resultat(e as Map)],
        });
    }
    return erreur(404, 'introuvable', 'Introuvable.');
  });

  /// Dépôt branché sur ce faux serveur, sans minuterie (les essais relancent la file eux-mêmes).
  DepotReel depot(
    StockageSession session,
    BaseLocale base, {
    SourcePosition? positions,
    DateTime Function()? horloge,
    Medias? medias,
    CanalSms? sms,
    String plateforme = 'android',
    Stream<bool>? reseau,
    AchatsAbonnement? achats,
    Future<(Uint8List, String)?> Function()? choisirImage,
    Future<(String, Uint8List)?> Function()? choisirFichierMeteo,
    TelephoneAndroid? telephone,
    Duration? pasRelectureVent,
  }) {
    final api = ClientApi(
      base: 'https://essai.example/nautilink/api',
      session: session,
      client: client,
    );
    return dernierDepot = DepotReel(
      api: api,
      session: session,
      base: base,
      plateforme: plateforme,
      telephone: telephone,
      nomAppareil: 'Essai',
      positions: positions,
      horloge: horloge,
      pasVerification: null,
      pasRelectureVent: pasRelectureVent,
      medias: medias,
      canalSms: sms,
      reseau: reseau,
      achats: achats,
      choisirImage: choisirImage ?? () async => null,
      choisirFichierMeteo: choisirFichierMeteo ?? () async => null,
      stockageMeteo: StockageMeteoMemoire(),
      file: FileAttente(
        base: base,
        api: api,
        appareilId: session.appareilId,
        planifier: (_, _) {},
        // Fichiers d'essai : 1 000 octets, quel que soit le chemin.
        lireFichier: (_) async => List.filled(1000, 7),
      ),
    );
  }
}

/// GPS d'essai : rend [position] (vide : GPS indisponible) ; [suivi] donne
/// les positions du flux des positions automatiques.
class FauxGps implements SourcePosition {
  FauxGps([this.position]);
  PositionGps? position;
  int demandes = 0;
  int acquisitions = 0;
  final suivi = StreamController<PositionGps>.broadcast();
  Duration? frequenceSuivie;

  @override
  Future<PositionGps?> positionActuelle({bool demander = false}) async {
    acquisitions++;
    if (demander) demandes++;
    return position;
  }

  @override
  PositionGps? get derniereConnue => position;

  /// Cause rendue quand [position] est vide.
  CauseSansPosition cause = CauseSansPosition.refusee;

  @override
  CauseSansPosition? get causeSansPosition => position == null ? cause : null;

  @override
  Stream<PositionGps> suivre(Duration frequence) {
    frequenceSuivie = frequence;
    return suivi.stream;
  }

  final vitesses = StreamController<MesureVitesse>.broadcast();

  @override
  Stream<MesureVitesse> mesuresVitesse() => vitesses.stream;
}

PositionGps positionEssai([DateTime? t]) => PositionGps(
  latitude: 47.38,
  longitude: -2.95,
  heureAcquisition: t ?? DateTime(2026, 11, 25, 10),
  precisionMetres: 8,
);

/// Appareil photo et micro d'essai.
class FauxMedias implements Medias {
  bool micro = true;
  bool annulee = false;
  final oublies = <String>[];

  @override
  Future<FichierMedia?> photo(String evenementId) async =>
      annulee ? null : FichierMedia('/essai/$evenementId.jpg', 950000);

  @override
  Future<bool> commencerVocal(String evenementId) async => micro;

  @override
  Future<FichierMedia?> arreterVocal() async =>
      const FichierMedia('/essai/vocal.m4a', 120000);

  @override
  Future<void> annulerVocal() async {}

  @override
  Future<void> oublier(String evenementId) async => oublies.add(evenementId);
}

/// SMS d'essai : permission [autorisee] ; les SMS envoyés automatiquement
/// sont gardés dans [envoyes] et reçoivent l'état [reponse] ; les SMS
/// préremplis dans [preremplis].
class FauxSms implements CanalSms {
  /// Faux : comme un iPhone, sans envoi automatique.
  @override
  bool automatique = true;
  @override
  bool propose(String type) => true;
  FauxSms({this.autorisee = false});
  bool autorisee;
  int demandes = 0;
  EtatSms? reponse = EtatSms.acceptePourEnvoi;
  bool ouvre = true;
  final envoyes = <(String id, String numero, String texte)>[];
  final preremplis = <(List<String> numeros, String texte)>[];
  final _flux = StreamController<StatutRecu>.broadcast();

  @override
  bool get disponible => true;
  @override
  Future<bool> autorise() async => autorisee;
  @override
  Future<bool> ouvrirParametres() async {
    demandes++;
    return true;
  }

  @override
  Future<void> envoyer(String id, String numero, String texte) async {
    envoyes.add((id, numero, texte));
    final r = reponse;
    if (r != null) scheduleMicrotask(() => _flux.add(StatutRecu(id, r)));
  }

  /// État reçu plus tard (accusé de réception).
  void etat(String id, EtatSms e) => _flux.add(StatutRecu(id, e));

  @override
  Stream<StatutRecu> get statuts => _flux.stream;

  @override
  Future<bool> ouvrirPrerempli(List<String> numeros, String texte) async {
    preremplis.add((numeros, texte));
    return ouvre;
  }

  /// « Envoyer » touché dans la fenêtre de message (iPhone).
  bool touche = false;
  @override
  Future<bool> envoiTouche() async => touche;
}

/// Magasin d'essai : rend [resultat] ; [prixAffiche] comme Google Play.
class FauxAchats implements AchatsAbonnement {
  FauxAchats(this.resultat, {this.prixAffiche});
  ResultatAchat resultat;
  final String? prixAffiche;
  int achats = 0;
  void Function()? _ouvert;

  @override
  set surOuvert(void Function()? f) => _ouvert = f;

  @override
  Future<String?> prix() async => prixAffiche;

  @override
  Future<ResultatAchat> acheter() async {
    achats++;
    if (resultat == ResultatAchat.ouvert) _ouvert?.call();
    return resultat;
  }
}
