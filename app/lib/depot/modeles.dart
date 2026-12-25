/// Données échangées avec le serveur, dans les formats de `docs/api/openapi.yaml`
/// (champs en français, heures RFC 3339, durées en minutes, distances en mètres).
/// Les mêmes classes servent à la démonstration, remplies depuis `lib/data.dart`.
library;

DateTime? _heure(Object? v) => v is String ? DateTime.tryParse(v) : null;

/// Heure au format RFC 3339 avec décalage horaire (08-architecture.md §4).
String heureRfc3339(DateTime t) {
  final l = t.toLocal();
  String d2(int n) => n.toString().padLeft(2, '0');
  final o = l.timeZoneOffset;
  final signe = o.isNegative ? '-' : '+';
  final oh = d2(o.inHours.abs());
  final om = d2(o.inMinutes.abs().remainder(60));
  return '${l.year.toString().padLeft(4, '0')}-${d2(l.month)}-${d2(l.day)}'
      'T${d2(l.hour)}:${d2(l.minute)}:${d2(l.second)}$signe$oh:$om';
}

/// Position GPS (schéma `Position`) : degrés décimaux WGS 84.
class PositionGps {
  const PositionGps({
    required this.latitude,
    required this.longitude,
    required this.heureAcquisition,
    this.precisionMetres,
    this.vitesseNoeuds,
    this.routeDegres,
    this.choisieSurCarte = false,
  });
  final double latitude;
  final double longitude;
  final DateTime heureAcquisition;
  final double? precisionMetres;

  /// Vitesse et route sur le fond données par le GPS, absentes sinon
  /// (RG-NAV-51, D-372) : données de la polaire des vitesses.
  final double? vitesseNoeuds;
  final double? routeDegres;

  /// Position choisie sur la carte, faute de position du GPS (RG-WEB-05,
  /// D-212, D-414) : marquée « choisie sur la carte ».
  final bool choisieSurCarte;

  Map<String, Object?> versJson() => {
    'latitude': latitude,
    'longitude': longitude,
    if (precisionMetres != null) 'precisionMetres': precisionMetres,
    if (vitesseNoeuds != null) 'vitesseNoeuds': vitesseNoeuds,
    if (routeDegres != null) 'routeDegres': routeDegres,
    'heureAcquisition': heureRfc3339(heureAcquisition),
    if (choisieSurCarte) 'choisieSurCarte': true,
  };

  static PositionGps? depuisJson(Object? j) {
    if (j is! Map) return null;
    final la = j['latitude'], lo = j['longitude'];
    final h = _heure(j['heureAcquisition']);
    if (la is! num || lo is! num || h == null) return null;
    return PositionGps(
      latitude: la.toDouble(),
      longitude: lo.toDouble(),
      heureAcquisition: h,
      precisionMetres: (j['precisionMetres'] as num?)?.toDouble(),
      vitesseNoeuds: (j['vitesseNoeuds'] as num?)?.toDouble(),
      routeDegres: (j['routeDegres'] as num?)?.toDouble(),
      choisieSurCarte: j['choisieSurCarte'] == true,
    );
  }
}

/// Résumé d'une navigation (schéma `ResumeNavigation`).
class ResumeNavigation {
  const ResumeNavigation({
    required this.id,
    required this.nom,
    required this.enCours,
    required this.debut,
    this.fin,
    this.bateauId,
    this.bateauNom,
    this.nomNavigateur,
    this.commeAmi = false,
    this.dureeMinutes,
    this.distanceMetres,
    this.numero,
    this.destination,
    this.lieuArrivee,
  });
  final String id;
  final String nom;
  final bool enCours;
  final DateTime debut;
  final DateTime? fin;
  final String? bateauId;
  final String? bateauNom;

  /// Nom du navigateur, pour « Log de nav de `<navigateur>` sur `<bateau>` »
  /// (D-250) ; absent d'un serveur d'avant l'API 0.2.17.
  final String? nomNavigateur;
  final bool commeAmi;
  final int? dureeMinutes;
  final double? distanceMetres;

  /// Numéro de la navigation pour son bateau (RG-NAV-40).
  final int? numero;

  /// Destination saisie au démarrage, en texte.
  final String? destination;

  /// Lieu d'arrivée : nom du lieu le plus proche, sinon ses coordonnées
  /// (RG-NAV-16, RG-JRN-10).
  final String? lieuArrivee;

  static ResumeNavigation? depuisJson(Object? j) {
    if (j is! Map) return null;
    final debut = _heure(j['debut']);
    if (j['id'] is! String || debut == null) return null;
    final bateau = j['bateau'];
    return ResumeNavigation(
      id: j['id'] as String,
      nom: (j['nom'] as String?) ?? '',
      enCours: j['etat'] == 'en_cours',
      debut: debut,
      fin: _heure(j['fin']),
      bateauId: bateau is Map ? bateau['id'] as String? : null,
      bateauNom: bateau is Map ? bateau['nom'] as String? : null,
      nomNavigateur: switch (j['nomNavigateur']) {
        final String n when n.trim().isNotEmpty => n.trim(),
        _ => null,
      },
      commeAmi: j['role'] == 'ami',
      dureeMinutes: (j['dureeMinutes'] as num?)?.toInt(),
      distanceMetres: (j['distanceMetres'] as num?)?.toDouble(),
      numero: (j['numero'] as num?)?.toInt(),
      destination: switch (j['destination']) {
        {'texte': final String t} when t.trim().isNotEmpty => t.trim(),
        _ => null,
      },
      lieuArrivee: _lieuTexte(j['lieuArrivee']),
    );
  }

  /// Lieu (schéma `Lieu`) en texte : son nom, sinon « 47,3456 N, 3,1234 O »
  /// comme sur l'Application web.
  static String? _lieuTexte(Object? j) {
    if (j is! Map) return null;
    final nom = j['nom'];
    if (nom is String && nom.trim().isNotEmpty) return nom.trim();
    final p = PositionGps.depuisJson(j['position']);
    if (p == null) return null;
    String c(double v, int n) =>
        v.abs().toStringAsFixed(n).replaceAll('.', ',');
    return '${c(p.latitude, 4)} ${p.latitude < 0 ? 'S' : 'N'}, '
        '${c(p.longitude, 4)} ${p.longitude < 0 ? 'O' : 'E'}';
  }

  Map<String, Object?> versJson() => {
    'id': id,
    'nom': nom,
    'etat': enCours ? 'en_cours' : 'terminee',
    'debut': heureRfc3339(debut),
    'fin': fin == null ? null : heureRfc3339(fin!),
    'bateau': {'id': bateauId, 'nom': bateauNom},
    'role': commeAmi ? 'ami' : 'navigateur',
    'dureeMinutes': dureeMinutes,
    'distanceMetres': distanceMetres,
    'numero': numero,
    if (destination != null) 'destination': {'texte': destination},
    if (lieuArrivee != null) 'lieuArrivee': {'nom': lieuArrivee},
  };
}

/// Bateau du compte (schéma `Bateau`, champs utiles au téléphone).
class BateauNl {
  const BateauNl({
    required this.id,
    required this.nom,
    required this.type,
    this.appareilAssocieId,
    this.longueurPieds,
    this.largeurMetres,
    this.immatriculation,
    this.portAttache,
    this.moteur,
    this.autonomie,
    this.capaciteCarburantLitres,
    this.vitesseNoeuds,
    this.tirantEauMetres,
    this.aUnePhoto = false,
    this.voiles = const [],
  });
  final String id;
  final String nom;
  final String type; // voilier ou moteur
  final String? appareilAssocieId; // RG-BAT-02

  /// Repris dans le premier SMS SOS (RG-SOS-07) ; longueur en pieds,
  /// largeur en mètres (D-245).
  final double? longueurPieds;
  final double? largeurMetres;
  final String? immatriculation;

  /// Repris dans le second SMS SOS (RG-SOS-08).
  final String? portAttache;
  final String? moteur;
  final String? autonomie;
  final double? capaciteCarburantLitres;
  final double? vitesseNoeuds;
  final double? tirantEauMetres;

  /// Photo posée sur la fiche (`GET /v1/bateaux/{id}/photo`).
  final bool aUnePhoto;

  /// Voiles du bateau (RG-BAT-01, D-372), proposées par « Voilure ».
  final List<String> voiles;

  static BateauNl? depuisJson(Object? j) {
    if (j is! Map || j['id'] is! String) return null;
    return BateauNl(
      id: j['id'] as String,
      nom: (j['nom'] as String?) ?? '',
      type: (j['type'] as String?) ?? 'voilier',
      appareilAssocieId: j['appareilAssocieId'] as String?,
      // Serveur d'avant D-245 : longueur en mètres, convertie en pieds.
      longueurPieds:
          (j['longueurPieds'] as num?)?.toDouble() ??
          switch (j['longueurMetres']) {
            final num m => (m / 0.3048 * 100).roundToDouble() / 100,
            _ => null,
          },
      largeurMetres: (j['largeurMetres'] as num?)?.toDouble(),
      immatriculation: j['immatriculation'] as String?,
      portAttache: j['portAttache'] as String?,
      moteur: j['moteur'] as String?,
      autonomie: j['autonomie'] as String?,
      capaciteCarburantLitres: (j['capaciteCarburantLitres'] as num?)
          ?.toDouble(),
      vitesseNoeuds: (j['vitesseNoeuds'] as num?)?.toDouble(),
      tirantEauMetres: (j['tirantEauMetres'] as num?)?.toDouble(),
      aUnePhoto: j['aUnePhoto'] == true,
      voiles: [
        for (final v in (j['voiles'] as List?) ?? const [])
          if (v is String) v,
      ],
    );
  }

  Map<String, Object?> versJson() => {
    'id': id,
    'nom': nom,
    'type': type,
    'appareilAssocieId': appareilAssocieId,
    'longueurPieds': ?longueurPieds,
    'largeurMetres': ?largeurMetres,
    'immatriculation': ?immatriculation,
    'portAttache': ?portAttache,
    'moteur': ?moteur,
    'autonomie': ?autonomie,
    'capaciteCarburantLitres': ?capaciteCarburantLitres,
    'vitesseNoeuds': ?vitesseNoeuds,
    'tirantEauMetres': ?tirantEauMetres,
    if (voiles.isNotEmpty) 'voiles': voiles,
  };
}

/// Ami du navigateur (schéma `Contact`, RG-CTC-01, D-186).
class ContactNl {
  const ContactNl({
    required this.id,
    required this.nom,
    this.telephone,
    this.email,
    this.perimetre,
    this.navigationId,
    this.etatInvitation = 'aucune',
    this.invitationNonEnvoyee = false,
    this.utilisateurId,
    this.enAttente = false,
    this.recevoirSms = true,
  });
  final String id;
  final String nom;
  final String? telephone;
  final String? email;

  /// Périmètre de l'accès : `navigation` ou `navigateur` (RG-PAR-02).
  final String? perimetre;
  final String? navigationId;

  /// État de la dernière invitation : aucune, envoyee, acceptee, annulee,
  /// expiree (RG-PAR-05).
  final String etatInvitation;

  /// Vrai tant que l'e-mail de l'invitation en attente n'est pas parti :
  /// « Invitation non envoyée » (RG-NOT-08, D-209).
  final bool invitationNonEnvoyee;

  /// Compte de l'ami, une fois l'invitation acceptée.
  final String? utilisateurId;

  /// Modification faite sur le téléphone, pas encore reçue par le serveur
  /// (RG-COM-06, D-136).
  final bool enAttente;

  /// Faux quand l'ami a refusé les SMS dans son profil (RG-SMS-01).
  final bool recevoirSms;

  static ContactNl? depuisJson(Object? j) {
    if (j is! Map || j['id'] is! String) return null;
    return ContactNl(
      id: j['id'] as String,
      nom: (j['nom'] as String?) ?? '',
      telephone: j['telephone'] as String?,
      email: j['email'] as String?,
      perimetre: j['perimetre'] as String?,
      navigationId: j['navigationId'] as String?,
      etatInvitation: (j['etatInvitation'] as String?) ?? 'aucune',
      invitationNonEnvoyee: j['invitationNonEnvoyee'] == true,
      utilisateurId: j['utilisateurId'] as String?,
      enAttente: j['enAttente'] == true,
      recevoirSms: j['recevoirSms'] != false,
    );
  }

  Map<String, Object?> versJson() => {
    'id': id,
    'nom': nom,
    'telephone': telephone,
    'email': email,
    'perimetre': perimetre,
    'navigationId': navigationId,
    'etatInvitation': etatInvitation,
    if (invitationNonEnvoyee) 'invitationNonEnvoyee': true,
    'utilisateurId': utilisateurId,
    if (enAttente) 'enAttente': true,
    if (!recevoirSms) 'recevoirSms': false,
  };
}

/// Invitation envoyée par le navigateur (schéma `Invitation`, RG-PAR-03 à RG-PAR-05).
class InvitationNl {
  const InvitationNl({
    required this.id,
    required this.canal,
    required this.perimetre,
    required this.lien,
    required this.etat,
    this.contactId,
    this.email,
    this.telephone,
    this.navigationId,
    this.creeeLe,
    this.expireLe,
  });
  final String id;
  final String canal; // email ou telephone
  final String perimetre;
  final String lien;

  /// envoyee, acceptee, annulee, expiree (non acceptée au bout d'un mois,
  /// RG-PAR-05).
  final String etat;
  final String? contactId;
  final String? email;
  final String? telephone;
  final String? navigationId;
  final DateTime? creeeLe;

  /// Fin de validité du lien : un mois après la création (RG-PAR-05).
  final DateTime? expireLe;

  static InvitationNl? depuisJson(Object? j) {
    if (j is! Map || j['id'] is! String) return null;
    return InvitationNl(
      id: j['id'] as String,
      canal: (j['canal'] as String?) ?? 'email',
      perimetre: (j['perimetre'] as String?) ?? 'navigateur',
      lien: (j['lien'] as String?) ?? '',
      etat: (j['etat'] as String?) ?? 'envoyee',
      contactId: j['contactId'] as String?,
      email: j['email'] as String?,
      telephone: j['telephone'] as String?,
      navigationId: j['navigationId'] as String?,
      creeeLe: _heure(j['creeeLe']),
      expireLe: _heure(j['expireLe']),
    );
  }
}

/// Accès donné à un ami (schéma `Acces`, RG-PAR-02).
class AccesNl {
  const AccesNl({
    required this.id,
    required this.amiId,
    required this.amiNom,
    required this.perimetre,
    this.amiEmail,
    this.navigationId,
    this.accordeLe,
  });
  final String id;
  final String amiId;
  final String amiNom;
  final String? amiEmail;
  final String perimetre;
  final String? navigationId;
  final DateTime? accordeLe;

  static AccesNl? depuisJson(Object? j) {
    if (j is! Map || j['id'] is! String) return null;
    final s = j['ami'];
    return AccesNl(
      id: j['id'] as String,
      amiId: s is Map ? (s['id'] as String?) ?? '' : '',
      amiNom: s is Map ? (s['nom'] as String?) ?? '' : '',
      amiEmail: s is Map ? s['email'] as String? : null,
      perimetre: (j['perimetre'] as String?) ?? 'navigateur',
      navigationId: j['navigationId'] as String?,
      accordeLe: _heure(j['accordeLe']),
    );
  }
}

/// Paramètres généraux (schéma `Parametres`, RG-PRM-01, RG-SMS-02).
class ParametresGeneraux {
  const ParametresGeneraux({
    required this.smsActifs,
    required this.smsParType,
    required this.frequenceParDefaut,
    this.frequenceSecondes = 300,
    this.mignon = true,
  });
  final bool smsActifs;

  /// Case « Mignon » (RG-NAV-77).
  final bool mignon;

  /// Clés de `smsParType` : debut, positionsAutomatiques, positionsManuelles,
  /// notes, photos, notesVocales, fin.
  final Map<String, bool> smsParType;
  final int frequenceParDefaut;

  /// Fréquence des positions automatiques par défaut, en secondes : 30, 60,
  /// 120 ou 300 (RG-PRM-12, D-372).
  final int frequenceSecondes;

  static ParametresGeneraux? depuisJson(Object? j) {
    if (j is! Map) return null;
    final types = <String, bool>{};
    final t = j['smsParType'];
    if (t is Map) {
      t.forEach((k, v) {
        if (k is String && v is bool) types[k] = v;
      });
    }
    return ParametresGeneraux(
      smsActifs: j['smsActifs'] != false,
      mignon: j['mignon'] != false,
      smsParType: types,
      frequenceParDefaut: (j['frequenceParDefaut'] as num?)?.toInt() ?? 5,
      frequenceSecondes: switch ((j['frequenceSecondes'] as num?)?.toInt()) {
        final s? when const [30, 60, 120, 300].contains(s) => s,
        _ => 300,
      },
    );
  }

  Map<String, Object?> versJson() => {
    'smsActifs': smsActifs,
    'smsParType': smsParType,
    'frequenceParDefaut': frequenceParDefaut,
    'frequenceSecondes': frequenceSecondes,
    'mignon': mignon,
  };
}

/// État du quota calculé par le serveur (schéma `Quota`, RG-ECO-01 à RG-ECO-09).
class EtatQuota {
  const EtatQuota({
    required this.consommeMinutes,
    required this.disponibleMinutes,
    required this.epuise,
    this.abonnementActif = false,
    this.prochainesMinutes,
    this.prochainesMinutesLe,
    this.clotureAutomatiqueLe,
    this.recuLe,
  });
  final int consommeMinutes;
  final int disponibleMinutes;
  final bool epuise;
  final bool abonnementActif;
  final int? prochainesMinutes;
  final DateTime? prochainesMinutesLe;

  /// Clôture automatique annoncée pour la navigation en cours, 24 heures
  /// après l'épuisement du quota (RG-ECO-05) ; vide sinon.
  final DateTime? clotureAutomatiqueLe;

  /// Heure du dernier état reçu, affichée hors connexion (RG-COM-06) ;
  /// vide en démonstration.
  final DateTime? recuLe;

  static EtatQuota? depuisJson(Object? j, {DateTime? recuLe}) {
    if (j is! Map) return null;
    final p = j['prochainesMinutes'];
    final premiere = p is List && p.isNotEmpty && p.first is Map
        ? p.first as Map
        : null;
    final ab = j['abonnement'];
    return EtatQuota(
      consommeMinutes: (j['consommeMinutes'] as num?)?.toInt() ?? 0,
      disponibleMinutes: (j['disponibleMinutes'] as num?)?.toInt() ?? 0,
      epuise: j['epuise'] == true,
      abonnementActif: ab is Map && ab['actif'] == true,
      prochainesMinutes: (premiere?['minutes'] as num?)?.toInt(),
      prochainesMinutesLe: _heure(premiere?['disponiblesLe']),
      clotureAutomatiqueLe: _heure(j['clotureAutomatiqueLe'])?.toLocal(),
      recuLe: recuLe,
    );
  }
}

/// Statut d'un SMS SOS (schéma `StatutSms`, RG-SOS-12).
class StatutSmsNl {
  const StatutSmsNl({
    required this.telephone,
    required this.statut,
    this.contactId,
    this.rang,
  });
  final String telephone;

  /// en_attente, accepte_pour_envoi, livraison_confirmee ou echec.
  final String statut;
  final String? contactId;
  final int? rang;

  static StatutSmsNl? depuisJson(Object? j) {
    if (j is! Map) return null;
    return StatutSmsNl(
      telephone: (j['telephone'] as String?) ?? '',
      statut: (j['statut'] as String?) ?? 'en_attente',
      contactId: j['contactId'] as String?,
      rang: (j['rang'] as num?)?.toInt(),
    );
  }

  Map<String, Object?> versJson() => {
    'telephone': telephone,
    'statut': statut,
    'contactId': contactId,
    'rang': rang,
  };
}

/// Alerte SOS de l'historique (schéma `AlerteSos`, RG-SOS-13).
class AlerteSosResume {
  const AlerteSosResume({
    required this.id,
    required this.bateauId,
    required this.heureDeclenchement,
    this.navigationId,
    this.problemeRencontre,
    this.position,
    this.naturePosition,
    this.sms = const [],
    this.emailsEnvoyesA = const [],
    this.enAttente = false,
  });
  final String id;
  final String bateauId;
  final DateTime heureDeclenchement;
  final String? navigationId;
  final String? problemeRencontre;
  final PositionGps? position;

  /// actuelle, derniere_connue ou aucune (RG-SOS-09 à RG-SOS-11).
  final String? naturePosition;
  final List<StatutSmsNl> sms;
  final List<String> emailsEnvoyesA;

  /// Alerte de ce téléphone encore dans la file d'attente (RG-COM-06).
  final bool enAttente;

  static AlerteSosResume? depuisJson(Object? j, {bool enAttente = false}) {
    if (j is! Map) return null;
    final h = _heure(j['heureDeclenchement']);
    if (j['id'] is! String || h == null) return null;
    final sms = j['sms'];
    final emails = j['emailsEnvoyesA'];
    return AlerteSosResume(
      id: j['id'] as String,
      bateauId: (j['bateauId'] as String?) ?? '',
      heureDeclenchement: h,
      navigationId: j['navigationId'] as String?,
      problemeRencontre: j['problemeRencontre'] as String?,
      position: PositionGps.depuisJson(j['position']),
      naturePosition: j['naturePosition'] as String?,
      sms: sms is List
          ? [for (final s in sms) ?StatutSmsNl.depuisJson(s)]
          : const [],
      emailsEnvoyesA: emails is List
          ? emails.whereType<String>().toList()
          : const [],
      enAttente: enAttente,
    );
  }

  Map<String, Object?> versJson() => {
    'id': id,
    'bateauId': bateauId,
    'heureDeclenchement': heureRfc3339(heureDeclenchement),
    'navigationId': navigationId,
    'problemeRencontre': problemeRencontre,
    if (position != null) 'position': position!.versJson(),
    'naturePosition': naturePosition,
    'sms': [for (final s in sms) s.versJson()],
    'emailsEnvoyesA': emailsEnvoyesA,
  };
}

/// Profil de l'utilisateur connecté (schéma `Profil`, champs utiles au téléphone).
class ProfilNl {
  const ProfilNl({
    required this.email,
    required this.nom,
    required this.emailVerifie,
    this.telephone,
    this.langue,
    this.id,
    this.push = const {},
    this.avecMotDePasse = true,
    this.lienPublic = true,
    this.contribuerTrousReseau = true,
    this.recevoirSms = true,
    this.emailsDebut = true,
    this.parDefaut = false,
    this.libelle,
    this.emailsRestants,
    this.desabonne = false,
  });

  /// Adresse désabonnée par le lien des e-mails (RG-NOT-12, D-440).
  final bool desabonne;

  /// Compte par défaut : e-mails que le serveur peut encore envoyer
  /// aujourd'hui pour lui (RG-CPT-21) ; 0 : limite atteinte.
  final int? emailsRestants;
  final String email;

  /// Compte par défaut, sans mot de passe (RG-CPT-18).
  final bool parDefaut;

  /// Libellé `anonyme_<6 chiffres>` d'un compte par défaut, montré sous
  /// « Mon compte » (RG-CPT-19).
  final String? libelle;
  final String nom;
  final bool emailVerifie; // RG-CPT-09

  /// Numéro du navigateur, pour la copie des SMS (RG-SMS-08).
  final String? telephone;

  /// Langue des messages envoyés (RG-PRM-04) : `fr` ou `en`.
  final String? langue;

  /// Identifiant du compte (« Mes amis en mer », RG-AND-09).
  final String? id;

  /// Notifications push voulues, par type (RG-IOS-06) : debut, fin, photo.
  final Map<String, bool> push;

  /// Le compte a un mot de passe ; faux pour un compte créé par Google ou
  /// par Apple, qui confirme « Supprimer mon compte » par une nouvelle
  /// connexion (RG-CPT-14).
  final bool avecMotDePasse;

  /// « Lien public pour mes nouvelles navigations » (RG-PAR-15, D-233),
  /// coché par défaut.
  final bool lienPublic;

  /// « Contribuer à la carte des trous de réseau » (RG-PRM-11, D-382), coché
  /// par défaut : décoché, les positions arrivées en retard du compte ne
  /// comptent plus dans la carte (RG-NAV-60).
  final bool contribuerTrousReseau;

  /// « Recevoir les SMS des navigations que je suis » (RG-SMS-01, D-241).
  final bool recevoirSms;

  /// « E-mail au début d'une navigation » (RG-NOT-02, D-241).
  final bool emailsDebut;

  static ProfilNl? depuisJson(Object? j) {
    if (j is! Map) return null;
    return ProfilNl(
      email: (j['email'] as String?) ?? '',
      nom: (j['nom'] as String?) ?? '',
      emailVerifie: j['emailVerifie'] == true,
      telephone: j['telephone'] as String?,
      langue: j['langue'] as String?,
      id: j['id'] as String?,
      avecMotDePasse: j['avecMotDePasse'] != false,
      lienPublic: j['lienPublic'] != false,
      contribuerTrousReseau: j['contribuerTrousReseau'] != false,
      recevoirSms: j['recevoirSms'] != false,
      emailsDebut: j['emailsDebut'] != false,
      parDefaut: j['parDefaut'] == true,
      libelle: j['libelle'] as String?,
      emailsRestants: (j['emailsRestants'] as num?)?.toInt(),
      desabonne: j['desabonne'] == true,
      push: {
        if (j['push'] is Map)
          for (final e in (j['push'] as Map).entries)
            if (e.key is String && e.value is bool)
              e.key as String: e.value as bool,
      },
    );
  }
}
