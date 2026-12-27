import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/foundation.dart';

import '../data.dart'
    show frequenceParDefautSecondes, frequencesSecondes, frequenceAdmise;
import '../depot/depot.dart';
import 'api.dart';
import 'base_locale.dart';
import 'file_attente.dart';

/// Événement du journal tenu sur le téléphone pendant la navigation, affiché
/// sur l'écran de navigation (schéma `Evenement`, champs utiles à l'écran).
class EvenementLocal {
  const EvenementLocal({
    required this.id,
    required this.type,
    required this.heure,
    this.position,
    this.texte,
    this.dureeSecondes,
    this.vent,
    this.lieu,
  });

  final String id;

  /// debut, position_automatique, position_manuelle, note, photo,
  /// note_vocale, sos, fin (RG-JRN-02) ; meteo, écrit par le serveur
  /// (RG-NAV-57).
  final String type;
  final DateTime heure;
  final PositionGps? position;
  final String? texte;
  final int? dureeSecondes;

  /// Vent d'un élément « Météo » (schéma `Vent`, RG-NAV-57).
  final Map<String, Object?>? vent;

  /// Nom du lieu le plus proche, donné par le serveur (RG-JRN-10).
  final String? lieu;

  EvenementLocal avecLieu(String nom) => EvenementLocal(
    id: id,
    type: type,
    heure: heure,
    position: position,
    texte: texte,
    dureeSecondes: dureeSecondes,
    vent: vent,
    lieu: nom,
  );

  Map<String, Object?> versJson() => {
    'id': id,
    'type': type,
    'heure': heureRfc3339(heure),
    'position': position?.versJson(),
    'texte': texte,
    'dureeSecondes': dureeSecondes,
    'vent': ?vent,
    'lieu': ?lieu,
  };

  static EvenementLocal? depuisJson(Object? j) {
    if (j is! Map || j['id'] is! String || j['type'] is! String) return null;
    final h = j['heure'] is String ? DateTime.tryParse(j['heure']) : null;
    if (h == null) return null;
    return EvenementLocal(
      id: j['id'] as String,
      type: j['type'] as String,
      heure: h.toLocal(),
      position: PositionGps.depuisJson(j['position']),
      texte: j['texte'] as String?,
      dureeSecondes: (j['dureeSecondes'] as num?)?.toInt(),
      vent: j['vent'] is Map
          ? Map<String, Object?>.from(j['vent'] as Map)
          : null,
      lieu: j['lieu'] as String?,
    );
  }
}

/// Cases `casesAmis` lues du serveur (RG-NAV-25, schéma `CaseAmi`) :
/// personnes cochées « E-mail » et « SMS » (nulle : cochée) ; `null` sans
/// cases. « alerteSeulement », ancienne case (D-210), est ignorée (D-298).
({List<String> email, List<String> sms})? lireCasesAmis(Object? j) {
  if (j is! List) return null;
  final email = <String>[], sms = <String>[];
  for (final c in j) {
    if (c is! Map || c['contactId'] is! String) continue;
    final id = c['contactId'] as String;
    if (c['email'] != false) email.add(id);
    if (c['sms'] != false) sms.add(id);
  }
  return (email: email, sms: sms);
}

/// Navigation en cours sur ce téléphone, gardée dans la base locale : elle
/// survit à une fermeture forcée ou à un redémarrage (RG-NAV-12).
class NavigationLocale {
  NavigationLocale({
    required this.id,
    required this.nom,
    required this.bateauId,
    required this.bateauNom,
    required this.debut,
    required this.personnesABord,
    this.destination,
    this.personnesAlertees = const [],
    this.personnesSms,
    this.parametres,
    List<EvenementLocal>? journal,
    this.derniereAutomatique,
    this.dernierePosition,
    this.refus,
    this.continuerLe,
    this.questionLongueLe,
    this.questionPoseeLe,
    this.arretServeurLe,
    this.rappelLongue = false,
    this.rejointe = false,
    this.parametresEnAttente,
    this.chefDeBord,
    this.lienPublic,
    this.smsParServeur = false,
    this.curseurJournal,
    this.destinationPosition,
    this.frequenceSecondes = frequenceParDefautSecondes,
    this.moteur = false,
    List<String>? voilure,
    this.ventSaisi,
    this.dernierVent,
  }) : journal = journal ?? [],
       voilure = voilure ?? [];

  /// Intervalle des positions automatiques en secondes : 30, 60, 120 ou
  /// 300 (RG-NAV-05, D-372), changeable par « Paramètres navigation ».
  int frequenceSecondes;

  /// « Moteur », « Voilure » et « Vent » (RG-NAV-53) : état actuel, tenu
  /// par ce téléphone et repris des événements « paramètres » du serveur.
  bool moteur;
  List<String> voilure;

  /// Dernier vent saisi : force en nœuds, direction d'où il vient, heure de
  /// la saisie ; il vaut 1 heure au plus (RG-NAV-53).
  VentSaisi? ventSaisi;

  /// Dernier vent de Météo-France reçu du serveur (`dernierVent`,
  /// RG-NAV-56) : gardé sur le téléphone, affiché avec son heure sans
  /// réseau.
  Map<String, Object?>? dernierVent;

  /// Destination choisie sur une carte (RG-NAV-04), changeable par
  /// « Paramètres navigation » (D-221).
  PositionGps? destinationPosition;

  /// Curseur `depuis` du journal relu du serveur (événements « paramètres »,
  /// D-221).
  String? curseurJournal;

  /// Chef de bord relu du serveur avec la navigation (RG-NAV-36), pour le
  /// premier SMS SOS ; vide tant qu'il n'est pas connu (D-221).
  String? chefDeBord;

  /// Lien public de la navigation relu du serveur (RG-PAR-15, D-233), pour
  /// les SMS de photo, de note vocale et d'incident (RG-SMS-09) ; vide tant
  /// qu'il n'est pas connu ou qu'il n'est plus valable.
  String? lienPublic;

  /// Le serveur envoie par SMS le début et la fin que le téléphone ne déclare
  /// pas (RG-SMS-11, RG-SMS-12) : relu du serveur, faux tant qu'il n'est pas
  /// connu (D-350).
  bool smsParServeur;

  /// Changements de « Paramètres navigation » faits sur ce téléphone, pas
  /// encore reçus par le serveur (corps de `PATCH …/parametres`), gardés
  /// hors connexion et envoyés au retour (RG-NAV-42, RG-COM-05).
  Map<String, Object?>? parametresEnAttente;

  /// Navigation rejointe depuis ce téléphone, démarrée par un autre téléphone
  /// du compte (RG-NAV-39, D-177, D-184) : il y ajoute positions manuelles,
  /// notes, photos, notes vocales et SOS, sans positions automatiques ni fin.
  final bool rejointe;

  final String id;
  String nom;
  // Bateau, personnes à bord, destination et personnes alertées
  // changent par « Paramètres navigation » (RG-NAV-42).
  String bateauId;
  String bateauNom;
  final DateTime debut;
  int personnesABord;
  String? destination;
  List<String> personnesAlertees;

  /// Personnes cochées « SMS » au démarrage (D-166), gardées sur le
  /// téléphone ; `null` pour une navigation d'avant ce choix : celles de
  /// [personnesAlertees].
  List<String>? personnesSms;

  /// La personne [id] reçoit les SMS de cette navigation (RG-NAV-25, D-166).
  bool recoitSms(String id) => (personnesSms ?? personnesAlertees).contains(id);

  /// Cases de chaque personne [ids] pour le serveur (`casesAmis`,
  /// RG-NAV-25) ; « SMS » nulle sans circuit SMS ([sms] faux : iPhone).
  /// « alerteSeulement » toujours vraie : aucun ami ne reçoit les positions
  /// automatiques (D-298), pour un serveur ou une application d'avant.
  static List<Map<String, Object?>> cases(
    Iterable<String> ids, {
    required Set<String> email,
    required Set<String>? sms,
  }) => [
    for (final id in ids)
      {
        'contactId': id,
        'alerteSeulement': true,
        'email': email.contains(id),
        'sms': sms?.contains(id),
      },
  ];

  /// Paramètres de cette navigation (RG-NAV-06) : réglages des SMS.
  final ParametresGeneraux? parametres;
  final List<EvenementLocal> journal;

  /// Heure de la dernière position automatique enregistrée (RG-GPS-03).
  DateTime? derniereAutomatique;

  /// Heure d'acquisition de la dernière position (automatique ou
  /// manuelle) reçue par le serveur ; une position encore en file ne compte
  /// pas (RG-NAV-10, D-229).
  DateTime? dernierePosition;

  /// « Dernier envoi » de l'écran de navigation (RG-NAV-10, D-229) : la
  /// dernière position reçue par le serveur, sinon l'heure du début.
  DateTime get dernierEnvoi => dernierePosition ?? debut;

  /// Distance parcourue affichée sous « Dernier envoi » (RG-NAV-10, D-232) :
  /// somme des écarts entre les positions successives du journal, en mètres.
  double get distanceParcourue {
    var total = 0.0;
    PositionGps? avant;
    for (final e in journal) {
      final p = e.position;
      if (p == null) continue;
      if (avant != null) total += ConduiteNavigation.distanceMetres(avant, p);
      avant = p;
    }
    return total;
  }

  /// Dernière position connue du journal (RG-JRN-10), pour « Prévision
  /// AROME » (RG-NAV-37, D-232).
  PositionGps? get dernierePositionConnue {
    for (final e in journal.reversed) {
      if (e.position != null) return e.position;
    }
    return null;
  }

  /// Message du serveur qui a refusé cette navigation ou ses envois
  /// (démarrage refusé après coup, clôture automatique : D-140, RG-ECO-12).
  String? refus;

  /// « Continuer » après la proposition de fin (RG-NAV-24) : la proposition
  /// revient après 2 nouvelles heures sans éloignement.
  DateTime? continuerLe;

  /// Prochaine question « Est-ce une navigation longue ? » (RG-NAV-85) ;
  /// vide : jamais confirmée, 8 heures après le début.
  DateTime? questionLongueLe;

  /// Heure où ce téléphone a posé la question ; vide : pas posée.
  DateTime? questionPoseeLe;

  /// Heure de l'arrêt sans réponse annoncée par le serveur.
  DateTime? arretServeurLe;

  /// Rappel de la question déjà donné.
  bool rappelLongue;

  Map<String, Object?> versJson() => {
    'id': id,
    'nom': nom,
    'bateauId': bateauId,
    'bateauNom': bateauNom,
    'debut': heureRfc3339(debut),
    'personnesABord': personnesABord,
    'destination': destination,
    'personnesAlertees': personnesAlertees,
    'personnesSms': ?personnesSms,
    'parametres': ?parametres?.versJson(),
    'journal': [for (final e in journal) e.versJson()],
    'derniereAutomatique': derniereAutomatique == null
        ? null
        : heureRfc3339(derniereAutomatique!),
    'dernierePosition': dernierePosition == null
        ? null
        : heureRfc3339(dernierePosition!),
    'refus': refus,
    'continuerLe': continuerLe == null ? null : heureRfc3339(continuerLe!),
    if (questionLongueLe != null)
      'questionLongueLe': heureRfc3339(questionLongueLe!),
    if (questionPoseeLe != null)
      'questionPoseeLe': heureRfc3339(questionPoseeLe!),
    if (arretServeurLe != null) 'arretServeurLe': heureRfc3339(arretServeurLe!),
    if (rappelLongue) 'rappelLongue': true,
    if (rejointe) 'rejointe': true,
    'parametresEnAttente': ?parametresEnAttente,
    'chefDeBord': ?chefDeBord,
    'lienPublic': ?lienPublic,
    if (smsParServeur) 'smsParServeur': true,
    'curseurJournal': ?curseurJournal,
    'destinationPosition': ?destinationPosition?.versJson(),
    'frequenceSecondes': frequenceSecondes,
    if (moteur) 'moteur': true,
    if (voilure.isNotEmpty) 'voilure': voilure,
    'ventSaisi': ?ventSaisi?.versJson(),
    'dernierVent': ?dernierVent,
  };

  static DateTime? _h(Object? v) =>
      v is String ? DateTime.tryParse(v)?.toLocal() : null;

  static NavigationLocale? depuisJson(Object? j) {
    if (j is! Map || j['id'] is! String) return null;
    final debut = _h(j['debut']);
    if (debut == null) return null;
    return NavigationLocale(
      id: j['id'] as String,
      nom: (j['nom'] as String?) ?? '',
      bateauId: (j['bateauId'] as String?) ?? '',
      bateauNom: (j['bateauNom'] as String?) ?? '',
      debut: debut,
      personnesABord: (j['personnesABord'] as num?)?.toInt() ?? 1,
      destination: j['destination'] as String?,
      personnesAlertees: [
        for (final p in (j['personnesAlertees'] as List?) ?? const [])
          if (p is String) p,
      ],
      personnesSms: j['personnesSms'] is List
          ? [
              for (final p in j['personnesSms'] as List)
                if (p is String) p,
            ]
          : null,
      parametres: ParametresGeneraux.depuisJson(j['parametres']),
      journal: [
        for (final e in (j['journal'] as List?) ?? const [])
          ?EvenementLocal.depuisJson(e),
      ],
      derniereAutomatique: _h(j['derniereAutomatique']),
      dernierePosition: _h(j['dernierePosition']),
      refus: j['refus'] as String?,
      continuerLe: _h(j['continuerLe']),
      questionLongueLe: _h(j['questionLongueLe']),
      questionPoseeLe: _h(j['questionPoseeLe']),
      arretServeurLe: _h(j['arretServeurLe']),
      rappelLongue: j['rappelLongue'] == true,
      rejointe: j['rejointe'] == true,
      parametresEnAttente: j['parametresEnAttente'] is Map
          ? Map<String, Object?>.from(j['parametresEnAttente'] as Map)
          : null,
      chefDeBord: j['chefDeBord'] as String?,
      lienPublic: j['lienPublic'] as String?,
      smsParServeur: j['smsParServeur'] == true,
      curseurJournal: j['curseurJournal'] as String?,
      destinationPosition: PositionGps.depuisJson(j['destinationPosition']),
      frequenceSecondes: frequenceAdmise(
        (j['frequenceSecondes'] as num?)?.toInt(),
      ),
      moteur: j['moteur'] == true,
      voilure: [
        for (final v in (j['voilure'] as List?) ?? const [])
          if (v is String) v,
      ],
      ventSaisi: VentSaisi.depuisJson(j['ventSaisi']),
      dernierVent: j['dernierVent'] is Map
          ? Map<String, Object?>.from(j['dernierVent'] as Map)
          : null,
    );
  }

  ResumeNavigation get resume => ResumeNavigation(
    id: id,
    nom: nom,
    enCours: true,
    debut: debut,
    bateauId: bateauId,
    bateauNom: bateauNom,
  );
}

/// Démarrage refusé, avant l'envoi (quota épuisé d'après le dernier état reçu,
/// RG-ECO-04) ou par le serveur (message du serveur : quota épuisé, adresse
/// non confirmée, pas propriétaire, navigation déjà en cours…).
class RefusDemarrage implements Exception {
  const RefusDemarrage({
    this.erreur,
    this.quotaEpuise = false,
    this.disponibleLe,
  });

  final ErreurApi? erreur;
  final bool quotaEpuise;

  /// Heure à laquelle des minutes redeviennent disponibles (RG-ECO-04).
  final DateTime? disponibleLe;

  @override
  String toString() => 'RefusDemarrage(${erreur ?? 'quota'})';
}

/// Nature de la position transmise avec une alerte SOS (RG-SOS-09 à RG-SOS-11).
enum NaturePosition { actuelle, derniereConnue, aucune }

/// Alerte SOS envoyée (TODO-5.5) : position transmise, sa nature, et état
/// de l'envoi au serveur.
class AlerteEnvoyee {
  const AlerteEnvoyee({
    required this.id,
    required this.nature,
    required this.etat,
    this.position,
  });
  final String id;
  final PositionGps? position;
  final NaturePosition nature;
  final EtatEnvoi etat;
}

/// Conduite de la navigation sur le téléphone, en mode réel : démarrage
/// (TODO-5.2), positions automatiques (TODO-5.3), journal tenu sur le
/// téléphone, envois par la file d'attente (RG-COM-05) et état gardé dans
/// la base locale (RG-NAV-12).
class ConduiteNavigation extends ChangeNotifier {
  ConduiteNavigation({
    required this.file,
    required this.base,
    required this.positions,
    required this.appareilId,
    this.origine = 'android',
    DateTime Function()? maintenant,
    this.attenteEnvoi = const Duration(seconds: 20),
    this.pasVerification = const Duration(minutes: 1),
  }) : _maintenant = maintenant ?? DateTime.now {
    _abonnementReussis = file.reussis.listen(_envoiReussi);
  }

  final FileAttente file;
  final BaseLocale base;
  final SourcePosition positions;

  /// Appelée à chaque changement de la navigation en cours (notification
  /// après un redémarrage, RG-NAV-12).
  void Function(bool enCours)? surEnCours;

  /// Appelée quand le serveur a reçu le début ou une position automatique
  /// de la navigation en cours : il en relève le vent de Météo-France dans
  /// la minute (RG-NAV-55, D-403), à relire (D-420).
  void Function()? surVentAttendu;

  /// Question « Est-ce une navigation longue ? » à signaler au navigateur
  /// ([rappel] : 30 minutes après), et délai de réponse passé (RG-NAV-85).
  void Function(bool rappel)? surQuestionLongue;
  void Function()? surReponseManquante;
  final Future<String> Function() appareilId;

  /// `android` ou `ios` (schéma `Evenement`).
  final String origine;
  final DateTime Function() _maintenant;

  /// Attente maximale du serveur avant d'afficher le résultat d'un envoi ;
  /// passé ce délai, l'envoi reste en file et part plus tard.
  final Duration attenteEnvoi;

  /// Intervalle de la vérification des positions automatiques dues, en plus
  /// des positions remises par le suivi ; vide : pas de minuterie (essais).
  final Duration? pasVerification;

  /// Intervalle entre deux positions automatiques de la navigation en
  /// cours (RG-NAV-05, D-372) ; 5 minutes sans navigation.
  Duration get frequence =>
      Duration(seconds: _nav?.frequenceSecondes ?? frequenceParDefautSecondes);

  /// Avance tolérée sur l'heure d'une position automatique : le suivi du
  /// téléphone remet ses positions à peu près à la fréquence demandée ;
  /// 15 secondes, le quart de l'intervalle au plus.
  Duration get tolerance {
    final quart = frequence ~/ 4;
    return quart < const Duration(seconds: 15)
        ? quart
        : const Duration(seconds: 15);
  }

  /// Âge maximal d'une position remise par le suivi pour servir de position
  /// automatique ; plus ancienne, une nouvelle acquisition est faite.
  static const fraicheur = Duration(minutes: 2);

  /// Fin d'une navigation (RG-NAV-84) : attente maximale du GPS, et âge
  /// maximal de la dernière position connue, prise s'il ne répond pas.
  static const attenteGpsFin = Duration(seconds: 5);
  static const agePositionFin = Duration(minutes: 10);

  static const _cle = 'navigation_locale';

  /// Fin confirmée, pas encore dans la file d'attente : elle survit à une
  /// fermeture de l'application pendant l'attente du GPS (RG-NAV-84).
  static const _cleFin = 'fin_en_cours';

  /// Navigations terminées sur ce téléphone, que la liste reçue du serveur
  /// peut encore dire en cours (RG-NAV-84).
  static const _cleTerminees = 'navigations_terminees';
  final _terminees = <String>{};

  /// Vrai si ce téléphone a terminé la navigation [id] et que le serveur ne
  /// l'a pas encore confirmé.
  bool terminee(String id) => _terminees.contains(id);

  Future<void> _garderTerminees() =>
      base.ecrireCopie(_cleTerminees, _terminees.toList(), maintenant);

  /// Navigations terminées ici dont la fin n'attend plus dans la file : la
  /// prochaine liste du serveur fait foi pour elles.
  Future<Set<String>> finsTraitees() async {
    if (_terminees.isEmpty) return const {};
    final attendues = {
      ((await base.lireCopie(_cleFin))?.valeur as Map?)?['navigationId'],
      for (final e in await base.elementsAEnvoyer())
        if (e.operation == 'fin') e.id,
    };
    return _terminees.difference(attendues);
  }

  /// Liste du serveur relue après la réception des fins [ids].
  Future<void> oublierFins(Set<String> ids) async {
    if (ids.isEmpty) return;
    _terminees.removeAll(ids);
    await _garderTerminees();
  }

  NavigationLocale? _nav;
  StreamSubscription<EnvoiReussi>? _abonnementReussis;
  StreamSubscription<PositionGps>? _suivi;
  Timer? _minuterie;
  PositionGps? _derniereRecue;
  bool _acquisition = false;
  bool _ferme = false;

  /// Vrai pendant le suivi des positions automatiques.
  bool get suiviActif => _suivi != null;

  /// Navigation en cours sur ce téléphone, s'il y en a une.
  NavigationLocale? get enCours => _nav;

  /// Position de la dernière fin de navigation (SMS de fin, RG-SMS-03).
  PositionGps? derniereFin;

  DateTime get maintenant => _maintenant();

  void _notifier() {
    if (!_ferme) notifyListeners();
  }

  Future<void> _garder() async {
    final n = _nav;
    await base.ecrireCopie(_cle, n?.versJson(), maintenant);
    surEnCours?.call(n != null);
  }

  /// Relit la navigation en cours gardée sur le téléphone (ouverture de
  /// l'application, RG-NAV-12).
  Future<void> charger() async {
    _nav = NavigationLocale.depuisJson((await base.lireCopie(_cle))?.valeur);
    final terminees = (await base.lireCopie(_cleTerminees))?.valeur;
    if (terminees is List) _terminees.addAll(terminees.whereType<String>());
    // Application fermée avant l'enregistrement de la fin (RG-NAV-84) : la fin
    // part maintenant, avec son heure réelle.
    final fin = (await base.lireCopie(_cleFin))?.valeur;
    if (fin is Map && fin['navigationId'] is String && fin['fin'] is Map) {
      final id = fin['navigationId'] as String;
      _terminees.add(id);
      await _garderTerminees();
      if (_nav?.id == id) {
        _nav = null;
        await _garder();
      }
      await file.fin(id, Map<String, Object?>.from(fin['fin'] as Map));
      await base.ecrireCopie(_cleFin, null, maintenant);
    }
    _notifier();
    // Les positions automatiques reprennent à la réouverture (RG-NAV-12).
    if (_nav != null && _nav!.refus == null) _lancerAutomatiques();
  }

  // ------------------------------------------------ positions automatiques

  /// Positions automatiques (RG-GPS-01 à RG-GPS-04, RG-NAV-11) : à la
  /// fréquence de la navigation, une position est acquise et enregistrée sur
  /// le téléphone, puis envoyée par la file d'attente, dans l'ordre
  /// d'acquisition, que le serveur soit joignable ou non.
  void _lancerAutomatiques() {
    final n = _nav;
    // Navigation rejointe : positions automatiques aussi (RG-NAV-39, D-414).
    if (n == null || _suivi != null) return;
    _suivi = positions.suivre(frequence).listen((p) {
      _derniereRecue = p;
      unawaited(verifierPositionAutomatique());
    });
    final pas = pasVerification;
    if (pas != null) {
      _minuterie = Timer.periodic(
        pas < frequence ? pas : frequence,
        (_) => unawaited(verifierPositionAutomatique()),
      );
    }
  }

  void _arreterAutomatiques() {
    unawaited(_suivi?.cancel());
    _suivi = null;
    _minuterie?.cancel();
    _minuterie = null;
    _derniereRecue = null;
  }

  /// « Paramètres navigation » (RG-NAV-42) : changements appliqués à la
  /// navigation du téléphone et gardés pour le serveur ([parametresEnAttente],
  /// fusionnés avec ceux qui attendent encore). Rend les amis qui
  /// entrent dans les destinataires des SMS (SMS de début, D-216).
  Future<List<String>> changerParametres({
    BateauNl? bateau,
    String? destination,
    PositionGps? destinationPosition,
    int? personnesABord,
    List<Map<String, Object?>>? casesAmis,
    int? frequenceSecondes,
    bool? moteur,
    List<String>? voilure,
    VentSaisi? vent,
  }) async {
    final n = _nav;
    if (n == null) return const [];
    bool memePoint(PositionGps? a, PositionGps? b) =>
        a?.latitude == b?.latitude && a?.longitude == b?.longitude;
    final corps = <String, Object?>{...?n.parametresEnAttente};
    if (bateau != null && bateau.id != n.bateauId) {
      n.bateauId = bateau.id;
      n.bateauNom = bateau.nom;
      corps['bateauId'] = bateau.id;
    }
    // Destination en texte et point choisi sur une carte (RG-NAV-04, D-221) ;
    // [destination] nulle : inchangée.
    final dest = destination?.trim();
    if (dest != null &&
        (dest != (n.destination ?? '') ||
            !memePoint(destinationPosition, n.destinationPosition))) {
      n.destination = dest.isEmpty ? null : dest;
      n.destinationPosition = destinationPosition;
      corps['destination'] = dest.isEmpty && destinationPosition == null
          ? null
          : {
              if (dest.isNotEmpty) 'texte': dest,
              'position': ?destinationPosition?.versJson(),
            };
    }
    if (personnesABord != null && personnesABord != n.personnesABord) {
      n.personnesABord = personnesABord;
      corps['personnesABord'] = personnesABord;
    }
    // Fréquence des positions (RG-NAV-42, D-372) : le suivi reprend au
    // nouvel intervalle.
    if (frequenceSecondes != null &&
        frequencesSecondes.contains(frequenceSecondes) &&
        frequenceSecondes != n.frequenceSecondes) {
      n.frequenceSecondes = frequenceSecondes;
      corps['frequenceSecondes'] = frequenceSecondes;
      if (_suivi != null) {
        _arreterAutomatiques();
        _lancerAutomatiques();
      }
    }
    // « Moteur », « Voilure », « Vent » (RG-NAV-53).
    if (moteur != null && moteur != n.moteur) {
      n.moteur = moteur;
      corps['moteur'] = moteur;
    }
    if (voilure != null) {
      n.voilure = voilure;
      corps['voilure'] = voilure;
    }
    if (vent != null) {
      n.ventSaisi = vent;
      corps['vent'] = {
        'vitesseNoeuds': vent.vitesseNoeuds,
        'directionDegres': vent.directionDegres,
      };
    }
    var ajoutes = const <String>[];
    if (casesAmis != null) {
      final avant = {for (final c in casesAmis) c['contactId'] as String}
          .where(n.recoitSms)
          .toSet();
      final lu = lireCasesAmis(casesAmis)!;
      n.personnesAlertees = lu.email;
      // « SMS » nulle (pas de circuit SMS) : les cases SMS restent.
      if (casesAmis.any((c) => c['sms'] != null)) n.personnesSms = lu.sms;
      ajoutes = [
        for (final id in n.personnesSms ?? const <String>[])
          if (!avant.contains(id)) id,
      ];
      corps['casesAmis'] = casesAmis;
      corps['personnesAlertees'] = lu.email;
    }
    n.parametresEnAttente = corps.isEmpty ? null : corps;
    await _garder();
    _notifier();
    return ajoutes;
  }

  /// Changements reçus par le serveur : plus rien en attente.
  Future<void> parametresRecus(Map<String, Object?> envoyes) async {
    final n = _nav;
    if (n == null || !identical(n.parametresEnAttente, envoyes)) return;
    n.parametresEnAttente = null;
    await _garder();
  }

  /// Dernier vent de la navigation relu du serveur (RG-NAV-56) ; absent de
  /// la réponse : le dernier vent reçu reste affiché.
  Future<void> dernierVentRecu(Map<String, Object?> d) async {
    final n = _nav;
    final v = d['dernierVent'];
    if (n == null || d['id'] != n.id || v is! Map) return;
    final m = Map<String, Object?>.from(v);
    if (n.dernierVent?['heurePrevision'] == m['heurePrevision'] &&
        n.dernierVent?['releveLe'] == m['releveLe']) {
      return;
    }
    n.dernierVent = m;
    await _garder();
    _notifier();
  }

  /// Paramètres relus du serveur, changés sur l'Application web ou un autre
  /// téléphone (RG-NAV-42, RG-NAV-39) ; ignorés tant que des changements de
  /// ce téléphone attendent.
  Future<void> reprendreParametres(Map<String, Object?> d) async {
    final n = _nav;
    if (n == null || d['id'] != n.id) return;
    var change = false;
    // Chef de bord (RG-NAV-36), pour le premier SMS SOS (D-221).
    final chef = (d['chefDeBord'] as String?)?.trim();
    if (chef != null && chef.isNotEmpty && chef != n.chefDeBord) {
      n.chefDeBord = chef;
      change = true;
    }
    // Lien public (RG-PAR-15), donné au navigateur seul ; absent : plus de
    // lien valable (RG-SMS-09).
    if (d['role'] == 'navigateur') {
      final lien = (d['lienPublic'] as String?)?.trim();
      final valable = lien == null || lien.isEmpty ? null : lien;
      if (valable != n.lienPublic) {
        n.lienPublic = valable;
        change = true;
      }
      // SMS de début et de fin envoyés par le serveur (D-350).
      final parServeur = d['smsParServeur'] == true;
      if (parServeur != n.smsParServeur) {
        n.smsParServeur = parServeur;
        change = true;
      }
      if (_reprendreQuestion(n, d['navigationLongue'])) change = true;
    }
    if (n.parametresEnAttente != null) {
      if (change) {
        await _garder();
        _notifier();
      }
      return;
    }
    final b = d['bateau'];
    if (b is Map && b['id'] is String && b['id'] != n.bateauId) {
      n.bateauId = b['id'] as String;
      n.bateauNom = (b['nom'] as String?) ?? n.bateauNom;
      change = true;
    }
    final dest = d['destination'];
    final texte = dest is Map ? dest['texte'] as String? : null;
    final point = dest is Map ? PositionGps.depuisJson(dest['position']) : null;
    if (d.containsKey('destination') &&
        (texte != n.destination ||
            point?.latitude != n.destinationPosition?.latitude ||
            point?.longitude != n.destinationPosition?.longitude)) {
      n.destination = texte;
      n.destinationPosition = point;
      change = true;
    }
    final p = (d['personnesABord'] as num?)?.toInt();
    if (p != null && p != n.personnesABord) {
      n.personnesABord = p;
      change = true;
    }
    final f = (d['frequenceSecondes'] as num?)?.toInt();
    if (f != null &&
        frequencesSecondes.contains(f) &&
        f != n.frequenceSecondes) {
      n.frequenceSecondes = f;
      change = true;
      if (_suivi != null) {
        _arreterAutomatiques();
        _lancerAutomatiques();
      }
    }
    final cases = lireCasesAmis(d['casesAmis']);
    if (cases != null) {
      n.personnesAlertees = cases.email;
      final sansSms = (d['casesAmis'] as List).every(
        (c) => c is Map && c['sms'] == null,
      );
      if (!sansSms) n.personnesSms = cases.sms;
      change = true;
    }
    if (!change) return;
    await _garder();
    _notifier();
  }

  /// Événements « paramètres » (RG-NAV-42, D-221) et « meteo » (RG-NAV-57)
  /// écrits par le serveur, relus avec le curseur `depuis` et rangés à leur
  /// heure dans le journal du téléphone ; les autres événements sont déjà
  /// sur le téléphone.
  Future<void> journalServeur(
    String navigationId,
    Map<String, Object?> r,
  ) async {
    final n = _nav;
    if (n == null || n.id != navigationId) return;
    final supprimes = {
      for (final id in (r['supprimes'] as List?) ?? const [])
        if (id is String) id,
    };
    // Noms de lieux des événements de ce téléphone (RG-JRN-10, RG-JRN-13).
    var nommes = false;
    for (final e in (r['evenements'] as List?) ?? const []) {
      if (e is! Map || e['lieu'] is! String) continue;
      final i = n.journal.indexWhere((x) => x.id == e['id']);
      if (i < 0 || n.journal[i].lieu == e['lieu']) continue;
      n.journal[i] = n.journal[i].avecLieu(e['lieu'] as String);
      nommes = true;
    }
    final recus = <EvenementLocal>[];
    for (final e in (r['evenements'] as List?) ?? const []) {
      if (e is! Map ||
          !_typesServeur.contains(e['type']) ||
          e['id'] is! String) {
        continue;
      }
      final h = DateTime.tryParse('${e['heureAcquisition']}');
      if (h == null) continue;
      // « Moteur », « Voilure », « Vent » changés ici ou ailleurs
      // (RG-NAV-53) : la valeur du serveur, sauf changements en attente.
      final etat = e['etat'];
      if (etat is Map && n.parametresEnAttente == null) {
        if (etat['moteur'] is bool) n.moteur = etat['moteur'] as bool;
        if (etat['voilure'] is List) {
          n.voilure = [
            for (final v in etat['voilure'] as List)
              if (v is String) v,
          ];
        }
        final v = VentSaisi.depuisJson({
          ...?(etat['vent'] as Map?)?.cast<String, Object?>(),
          'heure': e['heureAcquisition'],
        });
        if (etat['vent'] is Map && v != null) n.ventSaisi = v;
      }
      recus.add(
        EvenementLocal(
          id: e['id'] as String,
          type: e['type'] as String,
          heure: h.toLocal(),
          texte: e['texte'] as String?,
          vent: e['vent'] is Map
              ? Map<String, Object?>.from(e['vent'] as Map)
              : null,
        ),
      );
    }
    final ids = {for (final e in recus) e.id};
    n.journal.removeWhere(
      (e) =>
          _typesServeur.contains(e.type) &&
          (supprimes.contains(e.id) || ids.contains(e.id)),
    );
    for (final e in recus) {
      final i = n.journal.indexWhere((x) => x.heure.isAfter(e.heure));
      i < 0 ? n.journal.add(e) : n.journal.insert(i, e);
    }
    n.curseurJournal = r['curseur'] as String? ?? n.curseurJournal;
    await _garder();
    if (nommes || recus.isNotEmpty || supprimes.isNotEmpty) _notifier();
  }

  /// Types d'événements écrits par le serveur seul.
  static const _typesServeur = {'parametres', 'meteo'};

  /// Distance en mètres entre deux positions (haversine).
  static double distanceMetres(PositionGps a, PositionGps b) {
    const r = 6371000.0;
    double rad(double d) => d * math.pi / 180;
    final dLat = rad(b.latitude - a.latitude);
    final dLon = rad(b.longitude - a.longitude);
    final h =
        math.sin(dLat / 2) * math.sin(dLat / 2) +
        math.cos(rad(a.latitude)) *
            math.cos(rad(b.latitude)) *
            math.sin(dLon / 2) *
            math.sin(dLon / 2);
    return 2 * r * math.asin(math.min(1, math.sqrt(h)));
  }

  /// Durée et distance de RG-NAV-24.
  static const dureeImmobile = Duration(hours: 2);
  static const rayonImmobile = 10.0;

  /// RG-NAV-24 : vrai quand les positions des 2 dernières heures (depuis le
  /// début, ou depuis « Continuer ») restent toutes à 10 mètres au plus de
  /// la dernière ; l'application propose alors de terminer, sans jamais
  /// terminer d'elle-même.
  bool get propositionFin {
    final n = _nav;
    if (n == null || n.refus != null || n.rejointe) return false;
    final depuis = n.continuerLe ?? n.debut;
    final pts = [
      for (final e in n.journal)
        if (e.position != null && !e.heure.isBefore(depuis)) e,
    ];
    if (pts.isEmpty) return false;
    final derniere = pts.last;
    final limite = derniere.heure.subtract(dureeImmobile);
    // Il faut au moins 2 heures de positions après le point de départ du calcul.
    if (limite.isBefore(depuis) || pts.first.heure.isAfter(limite)) {
      return false;
    }
    return pts
        .where((e) => !e.heure.isBefore(limite))
        .every(
          (e) =>
              distanceMetres(e.position!, derniere.position!) <= rayonImmobile,
        );
  }

  /// Début de l'immobilité du bateau (D-454) : heure de la plus ancienne des
  /// dernières positions restées à 10 mètres au plus de la dernière, sans
  /// interruption. Heure proposée comme fin réelle après la proposition de
  /// terminer. Nulle sans position.
  DateTime? get debutImmobilite {
    final n = _nav;
    if (n == null) return null;
    final pts = [
      for (final e in n.journal)
        if (e.position != null && !e.heure.isBefore(n.debut)) e,
    ];
    if (pts.isEmpty) return null;
    final derniere = pts.last;
    var debut = derniere.heure;
    for (final e in pts.reversed) {
      if (distanceMetres(e.position!, derniere.position!) > rayonImmobile) {
        break;
      }
      debut = e.heure;
    }
    return debut;
  }

  /// « Continuer » : la proposition revient après 2 nouvelles heures (RG-NAV-24).
  Future<void> continuer() async {
    final n = _nav;
    if (n == null) return;
    n.continuerLe = maintenant;
    await _garder();
    _notifier();
  }

  // ------------------------------------------------ navigation longue

  /// RG-NAV-85 : première question 8 heures après le début, puis une semaine
  /// après chaque réponse ; 1 heure pour répondre, rappel à 30 minutes.
  static const delaiQuestionLongue = Duration(hours: 8);
  static const dureeNavigationLongue = Duration(days: 7);
  static const delaiReponseLongue = Duration(hours: 1);
  static const delaiRappelLongue = Duration(minutes: 30);

  static DateTime _prochaineQuestion(NavigationLocale n) =>
      n.questionLongueLe ?? n.debut.add(delaiQuestionLongue);

  /// Vrai quand la question attend une réponse. Elle est posée sur le
  /// téléphone qui a démarré la navigation, comme la fin (RG-NAV-39).
  bool get questionLongue {
    final n = _nav;
    return n != null &&
        n.refus == null &&
        !n.rejointe &&
        !maintenant.isBefore(_prochaineQuestion(n));
  }

  /// Vrai si la navigation a déjà été confirmée longue : la question est
  /// alors « Faut-il continuer la navigation ? ».
  bool get dejaLongue => _nav?.questionLongueLe != null;

  /// Heure de l'arrêt sans réponse : 1 heure après la question posée ici, ou
  /// l'heure du serveur si elle est plus tardive.
  DateTime? get arretSansReponseLe {
    final n = _nav;
    if (n == null || !questionLongue) return null;
    final ici = (n.questionPoseeLe ?? maintenant).add(delaiReponseLongue);
    final serveur = n.arretServeurLe;
    return serveur != null && serveur.isAfter(ici) ? serveur : ici;
  }

  /// Question, rappel ou délai passé, avec ou sans réseau (RG-NAV-85).
  Future<void> verifierQuestionLongue() async {
    final n = _nav;
    if (n == null || !questionLongue) return;
    final posee = n.questionPoseeLe;
    if (posee == null) {
      n.questionPoseeLe = maintenant;
      await _garder();
      surQuestionLongue?.call(false);
      _notifier();
    } else if (!maintenant.isBefore(arretSansReponseLe!)) {
      surReponseManquante?.call();
    } else if (!n.rappelLongue &&
        !maintenant.isBefore(posee.add(delaiRappelLongue))) {
      n.rappelLongue = true;
      await _garder();
      surQuestionLongue?.call(true);
    }
  }

  void _questionRepondue(NavigationLocale n, DateTime prochaine) {
    n
      ..questionLongueLe = prochaine
      ..questionPoseeLe = null
      ..arretServeurLe = null
      ..rappelLongue = false;
  }

  /// « Navigation longue » ou « Continuer » (RG-NAV-86) : la réponse part par
  /// la file d'attente ; une semaine avant la question suivante.
  Future<void> confirmerNavigationLongue() async {
    final n = _nav;
    if (n == null) return;
    _questionRepondue(n, maintenant.add(dureeNavigationLongue));
    await enregistrer('navigation_longue');
  }

  /// Question relue du serveur : réponse donnée ailleurs (Application web),
  /// ou heure de l'arrêt annoncée. Une réponse d'ici, pas encore reçue par
  /// le serveur, l'emporte.
  bool _reprendreQuestion(NavigationLocale n, Object? j) {
    if (j is! Map) return false;
    final prochaine = DateTime.tryParse('${j['prochaineQuestionLe']}');
    if (prochaine == null) return false;
    final ecart = prochaine.difference(_prochaineQuestion(n));
    if (j['dejaConfirmee'] == true && ecart > const Duration(minutes: 1)) {
      _questionRepondue(n, prochaine.toLocal());
      return true;
    }
    if (ecart < const Duration(minutes: -1)) return false;
    final arret = DateTime.tryParse('${j['arretLe']}')?.toLocal();
    if (arret == n.arretServeurLe) return false;
    n.arretServeurLe = arret;
    return true;
  }

  /// Vrai si une réponse à la question attend encore dans la file : le
  /// serveur rouvrira la navigation s'il l'a arrêtée (RG-NAV-87).
  Future<bool> reponseLongueEnAttente(String navigationId) async =>
      (await base.elementsAEnvoyer()).any((e) {
        final c = e.contenu;
        return e.navigationId == navigationId &&
            c is Map &&
            c['type'] == 'navigation_longue';
      });

  /// Heure de la prochaine position automatique.
  DateTime? get prochaineAutomatique {
    final n = _nav;
    if (n == null) return null;
    return (n.derniereAutomatique ?? n.debut).add(frequence);
  }

  /// Enregistre une position automatique si elle est due. Position remise
  /// par le suivi si elle est récente, sinon acquisition ; sans réponse du
  /// GPS, la position automatique est enregistrée « GPS non disponible »
  /// (D-139).
  Future<void> verifierPositionAutomatique() async {
    await verifierQuestionLongue();
    final n = _nav;
    final due = prochaineAutomatique;
    if (n == null || due == null || n.refus != null || _acquisition) return;
    if (maintenant.isBefore(due.subtract(tolerance))) return;
    _acquisition = true;
    try {
      var p = _derniereRecue;
      if (p == null || maintenant.difference(p.heureAcquisition) > fraicheur) {
        p = await positions.positionActuelle();
      }
      if (_nav?.id != n.id) return; // navigation terminée pendant l'acquisition
      n.derniereAutomatique = maintenant;
      _derniereRecue = null;
      await enregistrer('position_automatique', position: p, gps: true);
    } finally {
      _acquisition = false;
    }
  }

  /// Ajoute un événement au journal de la navigation en cours : enregistré
  /// sur le téléphone et mis en file (RG-COM-05) ; rend sa clé dans la file.
  Future<String?> enregistrer(
    String type, {
    PositionGps? position,
    bool gps = false,
    String? texte,
    Map<String, Object?>? fichier,
    int? dureeSecondes,
    String? id,
  }) async {
    final n = _nav;
    if (n == null) return null;
    final heure = maintenant;
    final e = await file.evenement(n.id, {
      'id': id ?? file.nouvelId(),
      'type': type,
      'heureAcquisition': heureRfc3339(heure),
      if (position != null) 'position': position.versJson(),
      if (gps) 'gpsDisponible': position != null,
      if (texte != null && texte.isNotEmpty) 'texte': texte,
      'fichier': ?fichier,
      'origine': origine,
    });
    final local = EvenementLocal(
      id: e['id'] as String,
      type: type,
      heure: heure,
      position: position,
      texte: texte,
      dureeSecondes: dureeSecondes,
    );
    n.journal.add(local);
    // Reçu par le serveur avant d'être inscrit au journal du téléphone.
    if (_recusAvantJournal.remove(local.id)) _positionRecue(n, local);
    await _garder();
    _notifier();
    return 'evenement:${e['id']}';
  }

  /// Événements reçus par le serveur avant leur inscription au journal.
  final _recusAvantJournal = <String>{};

  /// « Dernier envoi » (RG-NAV-10, D-229) : position automatique ou
  /// manuelle de cette navigation reçue par le serveur. Les notes, photos,
  /// notes vocales et SMS ne comptent pas.
  void _envoiReussi(EnvoiReussi e) {
    final n = _nav;
    if (n == null || e.navigationId != n.id) return;
    // Début parti après le lancement (sans réseau au départ).
    if (e.operation == 'demarrage') surVentAttendu?.call();
    if (e.operation != 'evenement') return;
    EvenementLocal? local;
    for (final j in n.journal) {
      if (j.id == e.id) local = j;
    }
    if (local == null) {
      _recusAvantJournal.add(e.id);
      return;
    }
    if (_positionRecue(n, local)) {
      unawaited(_garder());
      _notifier();
    }
  }

  /// Retient l'heure de [e] si c'est une position plus récente que la
  /// dernière reçue ; rend vrai si elle change. Une position automatique
  /// reçoit son vent sur le serveur (RG-NAV-55) : [surVentAttendu].
  bool _positionRecue(NavigationLocale n, EvenementLocal e) {
    if (e.type == 'position_automatique') surVentAttendu?.call();
    if (e.type != 'position_automatique' && e.type != 'position_manuelle') {
      return false;
    }
    final d = n.dernierePosition;
    if (d != null && !e.heure.isAfter(d)) return false;
    n.dernierePosition = e.heure;
    return true;
  }

  /// Démarre une navigation (RG-NAV-08) : heure de début, acquisition d'une
  /// position, envoi au serveur par la file d'attente. Lève [RefusDemarrage]
  /// si le dernier état reçu du quota dit « épuisé sans abonnement »
  /// (RG-ECO-04, RG-COM-06) ou si le serveur refuse ; sans réponse du
  /// serveur, la navigation démarre sur le téléphone et le démarrage part
  /// au retour de la connexion (RG-COM-06).
  Future<NavigationLocale> demarrer({
    required BateauNl bateau,
    required int personnesABord,
    required List<String> personnesAlertees,
    List<String>? personnesSms,
    List<Map<String, Object?>>? casesAmis,
    String? destination,
    PositionGps? destinationPosition,
    ParametresGeneraux? parametres,
    EtatQuota? quota,
    String? chefDeBord,
    Future<PositionGps?> Function()? surCarte,
    int? frequenceSecondes,
  }) async {
    if (quota != null && quota.epuise && !quota.abonnementActif) {
      throw RefusDemarrage(
        quotaEpuise: true,
        disponibleLe: quota.prochainesMinutesLe,
      );
    }
    final id = file.nouvelId();
    final debut = maintenant;
    var position = await positions.positionActuelle(demander: true);
    // Sans position du GPS : choisie sur une carte (RG-WEB-05, D-414).
    if (position == null && surCarte != null) position = await surCarte();
    final dest = destination?.trim();
    // RG-NAV-35, RG-NAV-36 : chef de bord ; vide, le serveur prend le
    // nom du navigateur.
    final chef = chefDeBord?.trim();
    // Fréquence par défaut : 5 minutes pour tous, plus de choix dans
    // « Paramètres » (RG-PRM-12, D-409) ; elle se change ensuite dans
    // « Paramètres navigation ». `frequenceMinutes` reste pour un serveur
    // d'avant.
    // Navigation reprise (RG-NAV-81) : sa fréquence.
    final frequenceS = frequencesSecondes.contains(frequenceSecondes)
        ? frequenceSecondes!
        : frequenceParDefautSecondes;
    final contenu = <String, Object?>{
      'bateauId': bateau.id,
      'appareilId': await appareilId(),
      // Le téléphone déclare ses SMS de début et de fin (RG-SMS-12, D-313).
      'declareSms': true,
      // RG-NAV-04 : destination en texte, ou point choisi sur une carte.
      if ((dest != null && dest.isNotEmpty) || destinationPosition != null)
        'destination': {
          if (dest != null && dest.isNotEmpty) 'texte': dest,
          'position': ?destinationPosition?.versJson(),
        },
      'frequenceMinutes': (frequenceS + 59) ~/ 60,
      'frequenceSecondes': frequenceS,
      'parametres': ?parametres?.versJson(),
      'personnesABord': personnesABord,
      'personnesAlertees': personnesAlertees,
      'casesAmis': ?casesAmis,
      if (chef != null && chef.isNotEmpty) 'chefDeBord': chef,
      'debut': {
        'type': 'debut',
        'heureAcquisition': heureRfc3339(debut),
        'position': ?position?.versJson(),
        'gpsDisponible': position != null,
        'origine': origine,
      },
    };
    final c = await file.demarrage(id, contenu);
    final etat = await file.etatApresPasse('demarrage:$id', attenteEnvoi);
    if (etat.refuse) {
      // Refus définitif : rien ne démarre sur le téléphone.
      await file.oublier('demarrage:$id');
      final e = etat.refus!;
      throw RefusDemarrage(
        erreur: e,
        quotaEpuise: e.code == 'quota_epuise',
        disponibleLe: e.disponibleLe,
      );
    }
    final debutEnvoye = c['debut'] as Map<String, Object?>;
    final n = NavigationLocale(
      id: id,
      // Nom généré comme le serveur (RG-NAV-17) ; remplacé par le sien à la relecture.
      nom: dest != null && dest.isNotEmpty
          ? '${bateau.nom} — $dest'
          : '${bateau.nom} — ${heureRfc3339(debut).substring(0, 16).replaceFirst('T', ' ')}',
      bateauId: bateau.id,
      bateauNom: bateau.nom,
      debut: debut,
      personnesABord: personnesABord,
      destination: dest,
      destinationPosition: destinationPosition,
      personnesAlertees: personnesAlertees,
      personnesSms: personnesSms,
      parametres: parametres,
      frequenceSecondes: frequenceS,
      chefDeBord: chef != null && chef.isNotEmpty ? chef : null,
      journal: [
        EvenementLocal(
          id: debutEnvoye['id'] as String,
          type: 'debut',
          heure: debut,
          position: position,
        ),
      ],
    );
    _nav = n;
    await _garder();
    _notifier();
    _lancerAutomatiques(); // RG-NAV-08 : activation des positions automatiques
    // Vent du début relevé par le serveur dans la minute (D-403).
    surVentAttendu?.call();
    return n;
  }

  // ------------------------------------------------ envois du navigateur

  Future<EtatEnvoi> _etat(String? cle) async => cle == null
      ? EtatEnvoi.enAttente
      : file.etatApresPasse(cle, attenteEnvoi);

  /// « Envoyer information position » (RG-NAV-11) : position acquise à
  /// l'écran, l'autorisation refusée est redemandée (RG-AND-03) ; sans
  /// position du GPS, [surCarte] propose de la choisir sur une carte
  /// (RG-WEB-05, D-414).
  Future<EtatEnvoi> positionManuelle({
    Future<PositionGps?> Function()? surCarte,
  }) async {
    var p = await positions.positionActuelle(demander: true);
    if (p == null && surCarte != null) {
      final choisie = await surCarte();
      if (choisie != null) return positionChoisie(choisie);
    }
    return _etat(
      await enregistrer('position_manuelle', position: p, gps: true),
    );
  }

  /// Position choisie sur la carte, envoyée comme une position manuelle,
  /// marquée « choisie sur la carte » (RG-WEB-05, D-212).
  Future<EtatEnvoi> positionChoisie(PositionGps p) async =>
      _etat(await enregistrer('position_manuelle', position: p));

  /// « NOTE » : note écrite (RG-JRN-02).
  Future<EtatEnvoi> note(String texte) async =>
      _etat(await enregistrer('note', texte: texte.trim()));

  /// « Photo » : l'événement part avec les éléments légers, son fichier
  /// JPEG ensuite (RG-COM-05) ; 20 photos au plus par navigation, refus du
  /// serveur au-delà (RG-JRN-08).
  Future<EtatEnvoi> photo(String evenementId, String chemin, int taille) =>
      _media(evenementId, 'photo', chemin, 'image/jpeg', taille);

  /// « Vocal » : note vocale AAC (`audio/mp4`), 1 minute au plus, sans
  /// transcription (RG-JRN-04).
  Future<EtatEnvoi> noteVocale(
    String evenementId,
    String chemin,
    int taille,
    int dureeSecondes,
  ) => _media(
    evenementId,
    'note_vocale',
    chemin,
    'audio/mp4',
    taille,
    dureeSecondes: dureeSecondes.clamp(1, 60),
  );

  /// Incident ou avarie, bouton « PAN - Incident » (RG-JRN-11, D-154, D-225,
  /// D-165) : texte facultatif, une photo ou une note vocale facultative.
  Future<EtatEnvoi> incident(
    String texte, {
    String? id,
    String? chemin,
    String? typeMedia,
    int? taille,
    int? dureeSecondes,
  }) async {
    if (chemin == null || typeMedia == null || taille == null) {
      return _etat(await enregistrer('incident', id: id, texte: texte.trim()));
    }
    return _media(
      id ?? file.nouvelId(),
      'incident',
      chemin,
      typeMedia,
      taille,
      dureeSecondes: dureeSecondes?.clamp(1, 60),
      texte: texte.trim(),
    );
  }

  Future<EtatEnvoi> _media(
    String id,
    String type,
    String chemin,
    String typeMedia,
    int taille, {
    int? dureeSecondes,
    String? texte,
  }) async {
    final cle = await enregistrer(
      type,
      id: id,
      texte: texte,
      fichier: {
        'typeMedia': typeMedia,
        'tailleOctets': taille,
        'dureeSecondes': ?dureeSecondes,
      },
      dureeSecondes: dureeSecondes,
    );
    if (cle == null) return EtatEnvoi.enAttente;
    await file.fichier(id, chemin, typeMedia);
    return _etat(cle);
  }

  // ------------------------------------------------ fin et reprise

  /// « Terminer la navigation » confirmé (RG-NAV-13, RG-NAV-14) : fin
  /// enregistrée aussitôt sur le téléphone avec son heure réelle, avant
  /// d'attendre le GPS ([attenteGpsFin] au plus, RG-NAV-84), positions
  /// automatiques arrêtées, fin envoyée par la file d'attente (transmise plus
  /// tard sans Internet). Rend l'identifiant de la navigation et l'état de
  /// l'envoi de la fin.
  ///
  /// [finReelle] : heure réelle de la fin donnée par le navigateur après la
  /// proposition de terminer (D-454), ramenée entre le début et maintenant ;
  /// les positions d'après sont gardées mais masquées du tracé (RG-NAV-22).
  Future<(String, EtatEnvoi)?> terminer({DateTime? finReelle}) async {
    final n = _nav;
    // La fin reste au téléphone qui a démarré la navigation (RG-NAV-39).
    if (n == null || n.rejointe) return null;
    final heure = finReelle == null ? maintenant : bornerFin(finReelle);
    final connue = _dernierePosition(n);
    final age = connue == null
        ? null
        : maintenant.difference(connue.heureAcquisition);
    Map<String, Object?> contenu(PositionGps? p) => {
      'heureAcquisition': heureRfc3339(heure),
      'position': ?p?.versJson(),
      'gpsDisponible': p != null,
      'origine': origine,
    };
    final secours = age != null && age <= agePositionFin ? connue : null;
    // Close avant toute attente : un second appui est sans effet.
    _nav = null;
    _terminees.add(n.id);
    // Le suivi du GPS reste ouvert jusqu'à l'envoi : sans lui, le système
    // suspend l'application mise en arrière-plan et la fin ne part pas.
    final suivi = _suivi;
    _suivi = null;
    _arreterAutomatiques();
    try {
      await base.ecrireCopie(_cleFin, {
        'navigationId': n.id,
        'fin': contenu(secours),
      }, maintenant);
      await _garderTerminees();
      await _garder();
      _notifier();
      final p = age != null && age <= fraicheur
          ? connue
          : await positions
                    .positionActuelle(demander: true)
                    .timeout(attenteGpsFin, onTimeout: () => null) ??
                secours;
      derniereFin = p;
      await file.fin(n.id, contenu(p));
      await base.ecrireCopie(_cleFin, null, maintenant);
      return (n.id, await file.etatApresPasse('fin:${n.id}', attenteEnvoi));
    } finally {
      unawaited(suivi?.cancel());
    }
  }

  /// Heure de fin réelle ramenée entre le début de la navigation en cours et
  /// maintenant (D-454).
  DateTime bornerFin(DateTime heure) {
    final n = _nav;
    final m = maintenant;
    if (heure.isAfter(m)) return m;
    if (n != null && heure.isBefore(n.debut)) return n.debut;
    return heure;
  }

  /// Reprend sur ce téléphone une navigation en cours qu'il ne connaît pas
  /// (copie locale perdue : réinstallation, autre compte entre-temps), d'après
  /// le serveur (D-140), ou la rejoint ([NavigationLocale.rejointe], sans
  /// la fin, RG-NAV-39) ; positions automatiques dans les deux cas (D-414).
  Future<void> adopter(NavigationLocale n) async {
    if (_nav != null) return;
    if (_terminees.remove(n.id)) await _garderTerminees();
    _nav = n;
    await _garder();
    _notifier();
    _lancerAutomatiques();
  }

  /// Navigation terminée ailleurs (Web, clôture automatique) : elle n'est
  /// plus en cours sur le téléphone, les positions automatiques s'arrêtent
  /// (D-140).
  Future<void> oublierTerminee() async {
    if (_nav == null) return;
    _arreterAutomatiques();
    _nav = null;
    await _garder();
    _notifier();
  }

  // ------------------------------------------------ alerte SOS

  /// Position d'une alerte SOS : elle part sans attendre le GPS, avec la
  /// dernière position connue, du GPS ou du journal de la navigation
  /// (RG-SOS-23, RG-SOS-10, D-411), sinon aucune (RG-SOS-11). La position du
  /// GPS suit par [positionGpsApresSos].
  Future<(PositionGps?, NaturePosition)> positionSos() async {
    final derniere = _dernierePosition(_nav);
    return derniere == null
        ? (null, NaturePosition.aucune)
        : (derniere, NaturePosition.derniereConnue);
  }

  /// Dernière position connue, la plus récente du GPS ou du journal de [n].
  PositionGps? _dernierePosition(NavigationLocale? n) {
    final gps = positions.derniereConnue;
    final journal = n?.dernierePositionConnue;
    if (gps == null || journal == null) return gps ?? journal;
    return journal.heureAcquisition.isAfter(gps.heureAcquisition)
        ? journal
        : gps;
  }

  /// « Position du SOS » (RG-SOS-23, D-411) : première position du GPS
  /// après l'alerte [alerteId], envoyée une seule fois au serveur, par la
  /// file d'attente, après l'alerte (RG-COM-05) ; le serveur envoie le second
  /// e-mail, la notification push et, pour un abonné, le SMS. Vide si le GPS
  /// ne donne pas de position.
  Future<PositionGps?> positionGpsApresSos(String alerteId) async {
    final p = await positions.positionActuelle(demander: true);
    if (p == null) return null;
    await file.positionSos(alerteId, p.versJson());
    return p;
  }

  /// Alerte SOS (RG-SOS-02 à RG-SOS-04) : pendant la navigation en cours,
  /// rattachée à elle ; sinon au bateau [bateauId] (SOS depuis l'accueil,
  /// RG-SOS-15). Elle part avant tout le reste, sans attendre la file
  /// (RG-COM-05) ; acceptée quel que soit le quota (RG-SOS-03). Le serveur
  /// l'inscrit au journal ; le téléphone l'ajoute au sien.
  Future<AlerteEnvoyee> envoyerSos({
    required PositionGps? position,
    required NaturePosition nature,
    String? bateauId,
    String? probleme,
    int? personnesABord,
    String? id,
    String? nomNavigateur,
  }) async {
    final n = _nav;
    id ??= file.nouvelId();
    final heure = maintenant;
    final p = probleme?.trim();
    final alerte = <String, Object?>{
      'id': id,
      'bateauId': n?.bateauId ?? bateauId,
      'navigationId': ?n?.id,
      'appareilId': await appareilId(),
      // Le téléphone déclare ses SMS SOS (RG-SMS-12, D-313).
      'declareSms': true,
      'heureDeclenchement': heureRfc3339(heure),
      'position': ?position?.versJson(),
      'naturePosition': switch (nature) {
        NaturePosition.actuelle => 'actuelle',
        NaturePosition.derniereConnue => 'derniere_connue',
        NaturePosition.aucune => 'aucune',
      },
      if (p != null && p.isNotEmpty) 'problemeRencontre': p,
      'personnesABord': ?(n?.personnesABord ?? personnesABord),
      // Compte par défaut sans nom : « Votre nom » du SOS (RG-CPT-20, D-266).
      if (nomNavigateur != null && nomNavigateur.trim().isNotEmpty)
        'nomNavigateur': nomNavigateur.trim(),
    };
    if (n != null) {
      n.journal.add(
        EvenementLocal(
          id: id,
          type: 'sos',
          heure: heure,
          position: position,
          texte: p == null || p.isEmpty ? null : p,
        ),
      );
      await _garder();
      _notifier();
    }
    await file.alerteSos(id, alerte);
    return AlerteEnvoyee(
      id: id,
      position: position,
      nature: nature,
      etat: await file.etat('alerte_sos:$id'),
    );
  }

  /// Démarrage parti hors connexion puis refusé par le serveur à sa réception
  /// (adresse non confirmée, bateau d'un autre, navigation déjà en cours…) :
  /// le message du serveur est gardé et affiché sur l'écran de navigation ;
  /// la navigation reste sur le téléphone jusqu'à « Terminer la navigation »
  /// (D-140).
  Future<void> verifierRefus() async {
    final n = _nav;
    if (n == null || n.refus != null) return;
    if (await reponseLongueEnAttente(n.id)) return;
    var refus = (await file.etat('demarrage:${n.id}')).refus;
    if (refus == null) {
      // Clôture automatique : les envois acquis après sont refusés ;
      // les positions automatiques s'arrêtent et le navigateur est prévenu
      // (RG-ECO-12).
      for (final e in await base.elementsMisDeCote()) {
        if (e.navigationId == n.id && e.operation == 'evenement') {
          final r = (await file.etat(e.cle)).refus;
          if (r?.code == 'navigation_cloturee') refus = r;
        }
      }
    }
    if (refus == null) return;
    n.refus = refus.message.isEmpty ? refus.code : refus.message;
    _arreterAutomatiques();
    await _garder();
    _notifier();
  }

  /// Élément du journal modifié (texte) ou supprimé sur le serveur
  /// (RG-JRN-06) : le journal du téléphone suit.
  Future<void> remplacerEvenement(
    String id, {
    String? texte,
    bool supprime = false,
  }) async {
    final n = _nav;
    if (n == null) return;
    final i = n.journal.indexWhere((e) => e.id == id);
    if (i < 0) return;
    if (supprime) {
      n.journal.removeAt(i);
    } else {
      final e = n.journal[i];
      n.journal[i] = EvenementLocal(
        id: e.id,
        type: e.type,
        heure: e.heure,
        position: e.position,
        texte: texte,
        dureeSecondes: e.dureeSecondes,
      );
    }
    await _garder();
    _notifier();
  }

  /// Nom donné par le serveur à la navigation en cours (RG-NAV-17).
  Future<void> nommer(String nom) async {
    final n = _nav;
    if (n == null || n.nom == nom) return;
    n.nom = nom;
    await _garder();
    _notifier();
  }

  @override
  void dispose() {
    _ferme = true;
    _arreterAutomatiques();
    _abonnementReussis?.cancel();
    super.dispose();
  }
}

/// Vent réel saisi à bord avec « Vent » (RG-NAV-53) : il remplace celui de
/// Météo-France pour la polaire pendant 1 heure.
class VentSaisi {
  const VentSaisi({
    required this.vitesseNoeuds,
    required this.directionDegres,
    required this.heure,
  });
  final double vitesseNoeuds;
  final double directionDegres;
  final DateTime heure;

  static const duree = Duration(hours: 1);

  /// Encore valable à [maintenant].
  bool valableA(DateTime maintenant) => maintenant.difference(heure) <= duree;

  Map<String, Object?> versJson() => {
    'vitesseNoeuds': vitesseNoeuds,
    'directionDegres': directionDegres,
    'heure': heureRfc3339(heure),
  };

  static VentSaisi? depuisJson(Object? j) {
    if (j is! Map) return null;
    final v = j['vitesseNoeuds'], d = j['directionDegres'];
    final h = j['heure'] is String
        ? DateTime.tryParse(j['heure'] as String)?.toLocal()
        : null;
    if (v is! num || d is! num || h == null) return null;
    return VentSaisi(
      vitesseNoeuds: v.toDouble(),
      directionDegres: d.toDouble(),
      heure: h,
    );
  }
}
