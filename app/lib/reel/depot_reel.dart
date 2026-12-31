import 'dart:async';
import 'dart:convert';
import 'dart:ui' show Locale, PlatformDispatcher;

import 'package:connectivity_plus/connectivity_plus.dart';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;

import '../config.dart';
import '../data.dart' show frequenceParDefautSecondes;
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import 'api.dart';
import 'achats.dart';
import 'base_locale.dart';
import 'compte.dart';
import 'conduite.dart';
import 'file_attente.dart';
import 'gps.dart';
import 'identites.dart';
import 'journal_gps.dart';
import 'lecture_fichier.dart';
import 'medias.dart';
import 'notifications.dart';
import 'sms.dart';
import 'sms_navigation.dart';
import 'stockage_session.dart';
import 'polaire_calcul.dart';
import 'unite_vitesse.dart';
import 'reprise_iphone.dart';
import 'telephone.dart';
import 'tuiles_prechargement.dart';
import 'couverture_tuiles.dart';
import 'reseau_telephone.dart';

/// Dépôt de la vraie application (D-127) : données relues sur le serveur,
/// gardées dans la base locale pour l'usage hors connexion (RG-COM-06),
/// envois par la file d'attente (RG-COM-05).
class DepotReel extends Depot {
  DepotReel({
    required this.api,
    required this.session,
    required this.base,
    FileAttente? file,
    this.plateforme,
    this.nomAppareil,
    this.versionApplication = '1.0.0',
    SourcePosition? positions,
    DateTime Function()? horloge,
    Duration? pasVerification = const Duration(minutes: 1),
    this.pasRelectureVent = const Duration(seconds: 30),
    this.medias,
    CanalSms? canalSms,
    this.telephone,
    this.reprise,
    this.achats,
    this.notifications,
    this.pageNavigation = _pageParDefaut,
    Stream<bool>? reseau,
    this.choisirImage = choisirImageDansGalerie,
    this.tuilesCouverture = const TuilesAbsentes(),
  }) : positions = positions ?? const PositionsIndisponibles(),
       canalSms = canalSms ?? const SmsIndisponible() {
    this.file =
        file ??
        FileAttente(base: base, api: api, appareilId: session.appareilId);
    // Premier lancement sans Internet : la file attend le compte (D-266).
    this.file.pret ??= () => session.ouverte;
    api.surSessionPerdue = _sessionPerdue;
    unawaited(tuilesCouverture.preparer());
    conduite = ConduiteNavigation(
      file: this.file,
      base: base,
      positions: this.positions,
      appareilId: session.appareilId,
      origine: plateforme ?? 'android',
      maintenant: horloge,
      pasVerification: pasVerification,
    )..addListener(_notifier);
    // Journal du GPS de la navigation en cours (RG-NAV-67, D-443).
    journalGps = JournalGps(base: base, positions: this.positions);
    conduite.addListener(
      () => unawaited(journalGps.suivre(conduite.enCours?.id)),
    );
    envoisSms = EnvoisSms(canal: this.canalSms, nouvelId: this.file.nouvelId)
      ..addListener(_notifier);
    sms = SmsNavigation(
      canal: this.canalSms,
      envois: envoisSms,
      profil: () => profil,
      contacts: () => contacts,
      bateaux: () => bateaux,
      langue: () => profil?.langue ?? 'fr',
      pageNavigation: pageNavigation,
      statutsSos: this.file.statutsSms,
    )..declarerSms = this.file.smsNavigation;
    // Navigation en cours retenue pour la notification après un redémarrage
    // (RG-NAV-12).
    conduite.surEnCours = (v) {
      unawaited(session.marquerNavigationEnCours(v));
      // iPhone : suivi des changements de position importants pendant la
      // navigation (RG-IOS-08, D-21dec26-12:33-725).
      final r = reprise;
      if (r != null) {
        final (titre, texte) = textesReprise;
        unawaited(
          r
              .suivre(v, titre: titre, texte: texte)
              .catchError((Object e) => debugPrint('Reprise : $e')),
        );
      }
    };
    // Vent relevé par le serveur après le début et chaque position
    // automatique : navigation relue sans attendre (RG-NAV-55, D-420).
    conduite.surVentAttendu = _attendreVent;
    conduite.surQuestionLongue = _signalerQuestion;
    conduite.surReponseManquante = () => unawaited(_reponseManquante());
    achats?.surOuvert = () => unawaited(actualiser());
    // Jeton push renouvelé : remis au serveur.
    _jetons = notifications?.jetonsRenouveles.listen((_) {
      if (_etat == EtatSession.connecte) unawaited(enregistrerTelephone());
    });
    // Avis reçu, application ouverte : message à l'écran tout de suite
    // (question « navigation longue » et arrêt, RG-NAV-85 ; quota, RG-ECO-05).
    _avis = notifications?.avisDeCloture.listen((_) {
      unawaited(relireQuota(toutDeSuite: true));
      if (conduite.enCours != null) unawaited(actualiser());
    });
    // Retour du réseau : relance de la file et relecture (D-135, RG-COM-07).
    _reseau = reseau?.listen((connecte) {
      if (!connecte || _etat != EtatSession.connecte) return;
      unawaited(this.file.relancer());
      unawaited(actualiser());
      // Réseau du téléphone choisi hors connexion : envoyé au retour
      // (RG-PRM-10, RG-COM-04).
      if (!session.reseauEnvoye) unawaited(enregistrerTelephone());
    });
    // Photo ou note vocale déposée : sa copie locale n'est plus utile.
    _fichiersDeposes = this.file.reussis
        .where((e) => e.operation == 'fichier')
        .listen((e) => medias?.oublier(e.id));
  }

  /// Dépôt du téléphone : préférences, base SQLite (en mémoire sur le Web,
  /// où sqflite n'existe pas) et serveur de [kApiUrl].
  static Future<DepotReel> creer() async {
    final session = await StockageSession.ouvrir();
    // RG-PRM-13 : taille du cache des fonds de carte, avant toute carte.
    tailleCacheCarteMo = session.cacheCarteMo ?? tailleCacheCarteParDefautMo;
    BaseLocale base;
    try {
      base = kIsWeb ? BaseMemoire() : await BaseSqlite.ouvrir();
    } catch (_) {
      base = BaseMemoire();
    }
    final api = ClientApi(base: kApiUrl, session: session);
    final p = plateformeDuTelephone();
    final push = p == null ? null : await PushFirebase.creer(ios: p == 'ios');
    final positions = kIsWeb ? null : GpsTelephone();
    // RG-PRM-13, D-445 : fonds de carte préchargés autour de la position
    // actuelle, en arrière-plan.
    if (positions != null) unawaited(_prechargerCarte(positions));
    return DepotReel(
      api: api,
      session: session,
      base: base,
      plateforme: plateformeDuTelephone(),
      positions: positions,
      medias: kIsWeb ? null : MediasTelephone(),
      canalSms: switch (p) {
        'android' => SmsAndroid(),
        'ios' => SmsIPhone(),
        _ => null,
      },
      telephone: plateformeDuTelephone() == 'android'
          ? const TelephoneAndroid()
          : null,
      reprise: plateformeDuTelephone() == 'ios' ? const RepriseIPhone() : null,
      notifications: push,
      tuilesCouverture: TuilesCouverture.telephone(
        kApiUrl.replaceFirst(RegExp(r'/api$'), ''),
      ),
      achats: plateformeDuTelephone() == null
          ? null
          : AchatsMagasin(
              api: api,
              produit: kProduit,
              ios: plateformeDuTelephone() == 'ios',
            ),
      reseau: kIsWeb
          ? null
          : Connectivity().onConnectivityChanged.map(
              (r) => r.any((x) => x != ConnectivityResult.none),
            ),
    );
  }

  /// Préchargement des fonds de carte au démarrage (RG-PRM-13, D-445) :
  /// quelques secondes après l'ouverture, autour de la position actuelle
  /// (sinon la dernière connue), sans demander l'autorisation.
  static Future<void> _prechargerCarte(SourcePosition positions) async {
    await Future<void>.delayed(const Duration(seconds: 10));
    final p = await positions.positionActuelle() ?? positions.derniereConnue;
    final cache = cacheCarte();
    if (p == null || cache == null) return;
    final client = http.Client();
    try {
      await prechargerTuiles(
        latitude: p.latitude,
        longitude: p.longitude,
        cache: cache,
        client: client,
      );
    } finally {
      client.close();
    }
  }

  /// Page d'une navigation sur l'Application web, domaine des liens des SMS
  /// (D-237).
  static String _pageParDefaut(String id) => '$kWebUrl/navigations/$id';

  /// `android` ou `ios` (schéma `Appareil`) ; vide sur le Web, qui n'est pas un téléphone.
  static String? plateformeDuTelephone() {
    if (kIsWeb) return null;
    return switch (defaultTargetPlatform) {
      TargetPlatform.android => 'android',
      TargetPlatform.iOS => 'ios',
      _ => null,
    };
  }

  final ClientApi api;
  final StockageSession session;
  final BaseLocale base;
  late final FileAttente file;

  /// Appareil photo et micro (TODO-5.4) ; vide sur le Web.
  final Medias? medias;

  /// Image choisie pour le fond d'écran (RG-PRM-08) : octets et type
  /// (`image/jpeg` ou `image/png`) ; vide si l'utilisateur annule.
  final Future<(Uint8List, String)?> Function() choisirImage;

  /// Version du fond d'écran reçue (`fondEcranVersion` des paramètres).
  String? _versionFond;

  /// SMS par la carte SIM (Android) ; indisponibles sur iPhone (RG-IOS-02).
  final CanalSms canalSms;
  late final EnvoisSms envoisSms;
  late final SmsNavigation sms;

  /// SMS météo du début attendus (RG-SMS-10).

  /// Notifications push de l'ami (RG-IOS-06, RG-AND-08) ; vides sans
  /// configuration Firebase.
  final NotificationsPush? notifications;
  StreamSubscription<String>? _jetons;
  StreamSubscription<void>? _avis;

  /// Achat intégré de l'abonnement (TODO-5.8, TODO-10.6) ; vide sur le Web.
  final AchatsAbonnement? achats;

  /// Réglages du téléphone Android (batterie, notifications) ; vide ailleurs.
  final TelephoneAndroid? telephone;

  /// iPhone : « Toujours » et relance après une fermeture ou un redémarrage
  /// (RG-IOS-08) ; nul ailleurs.
  final RepriseIPhone? reprise;

  /// Textes de la notification après une relance par iOS, dans la langue de
  /// l'application, donnés à `reprise.suivre` au début d'une navigation.
  (String, String) textesReprise = ('', '');

  /// Dalles de la couverture du réseau mobile gardées sur le téléphone
  /// (RG-NAV-58).
  final TuilesCouverture tuilesCouverture;

  /// Adresse de la page d'une navigation sur l'Application web.
  final String Function(String navigationId) pageNavigation;
  StreamSubscription<EnvoiReussi>? _fichiersDeposes;
  StreamSubscription<bool>? _reseau;

  /// Annonces de l'administrateur, en bandeau de l'accueil (RG-ADM-06).
  List<({String id, String texte})> annonces = const [];

  /// Navigation en cours sur ce téléphone : démarrage, journal, envois (TODO-5.2 à TODO-5.6).
  late final ConduiteNavigation conduite;
  final String? plateforme;
  final String? nomAppareil;
  final String versionApplication;

  @override
  final SourcePosition positions;

  EtatSession _etat = EtatSession.chargement;
  bool _horsConnexion = false;
  DateTime? _actualiseLe;
  ProfilNl? _profil;
  List<ResumeNavigation> _navigations = const [];
  DateTime? _navigationsRecuesLe;
  List<BateauNl> _bateaux = const [];
  List<ContactNl> _contacts = const [];
  ParametresGeneraux? _parametres;
  EtatQuota? _quota;
  List<AlerteSosResume> _alertes = const [];

  /// Vrai quand la session a été fermée par le serveur (expirée, mot de passe changé).
  bool sessionExpiree = false;

  /// Dernière erreur de l'association du téléphone, s'il y en a une.
  Object? erreurEnregistrement;

  @override
  bool get demonstration => false;
  @override
  EtatSession get etatSession => _etat;
  @override
  bool get horsConnexion => _horsConnexion;
  @override
  DateTime? get actualiseLe => _actualiseLe;
  @override
  ProfilNl? get profil => _profil;
  @override
  List<ResumeNavigation> get navigations => _navigations;

  /// Navigation en cours du téléphone : celle gardée sur le téléphone, même
  /// si son démarrage attend encore dans la file (RG-NAV-12, RG-COM-06) ;
  /// sinon celle que le serveur dit en cours.
  @override
  ResumeNavigation? get navigationEnCours =>
      conduite.enCours?.resume ?? _enCoursDuServeur;

  /// Navigation que la dernière liste reçue dit en cours, sauf celles que ce
  /// téléphone a terminées et dont le serveur n'a pas encore la fin
  /// (RG-NAV-84).
  ResumeNavigation? get _enCoursDuServeur {
    for (final n in navigations) {
      if (n.enCours && !n.commeAmi && !conduite.terminee(n.id)) return n;
    }
    return null;
  }

  /// Heure de la dernière liste de navigations reçue (« hors connexion », RG-COM-06).
  DateTime? get navigationsRecuesLe => _navigationsRecuesLe;
  @override
  List<BateauNl> get bateaux {
    // Premier lancement sans Internet : « Mon bateau » du téléphone, pour
    // démarrer une navigation ou envoyer un SOS avant le compte (D-267).
    final id = session.bateauParDefautId;
    if (_bateaux.isEmpty && compteEnAttente && id != null) {
      return [BateauNl(id: id, nom: 'Mon bateau', type: 'voilier')];
    }
    return _bateaux;
  }

  /// Contacts reçus, avec les modifications du téléphone pas encore reçues
  /// par le serveur (RG-COM-06, D-136) : utilisables hors connexion pour le SOS.
  @override
  List<ContactNl> get contacts => compte.appliquerContacts(_contacts);
  @override
  ParametresGeneraux? get parametres => compte.appliquerParametres(_parametres);
  @override
  EtatQuota? get quota => _quota;
  @override
  List<AlerteSosResume> get alertes => _alertes;
  @override
  Envois get envois => file;

  bool _ferme = false;

  /// Contacts, invitations, accès et paramètres généraux (TODO-5.7).
  late final GestionCompte compte = GestionCompte(
    api: api,
    base: base,
    changement: () async {
      await _chargerCopies();
      _notifier();
    },
  );

  @override
  Future<void> modifierContact(String id, Map<String, Object?> champs) =>
      compte.modifierContact(id, champs);

  @override
  Future<void> modifierParametres(Map<String, Object?> champs) =>
      compte.modifierParametres(champs);

  void _notifier() {
    if (!_ferme) notifyListeners();
  }

  void _sessionPerdue() {
    // Compte par défaut gardé de côté : repris à la place (D-289).
    if (session.parDefautGarde) {
      unawaited(_reprendreParDefaut());
      return;
    }
    _etat = EtatSession.deconnecte;
    sessionExpiree = true;
    _notifier();
  }

  // ------------------------------------------------------------ données locales

  static List<T> _liste<T>(Object? v, T? Function(Object?) lire) =>
      v is List ? [for (final e in v) ?lire(e)] : <T>[];

  /// Adresse confirmée par le lien depuis la dernière lecture du profil :
  /// l'accueil l'annonce jusqu'à sa fermeture (D-285).
  bool adresseConfirmee = false;

  void oublierAdresseConfirmee() {
    adresseConfirmee = false;
    _notifier();
  }

  Future<void> _chargerCopies() async {
    // Fichiers météo importés avant D-428 : effacés du téléphone.
    if (await base.lireCopie('fichiers_meteo') != null) {
      await base.ecrireCopie('fichiers_meteo', null, DateTime.now());
    }
    unawaited(effacerFichiersMeteo().catchError((_) {}));
    final p = await base.lireCopie('profil');
    final avant = _profil;
    _profil = ProfilNl.depuisJson(p?.valeur);
    final apres = _profil;
    if (avant != null &&
        !avant.emailVerifie &&
        apres != null &&
        apres.emailVerifie &&
        apres.email.isNotEmpty) {
      adresseConfirmee = true;
    }
    final n = await base.lireCopie('navigations');
    _navigations = _liste(n?.valeur, ResumeNavigation.depuisJson);
    _navigationsRecuesLe = n?.recueLe;
    _bateaux = _liste(
      (await base.lireCopie('bateaux'))?.valeur,
      BateauNl.depuisJson,
    );
    _contacts = _liste(
      (await base.lireCopie('contacts'))?.valeur,
      ContactNl.depuisJson,
    );
    _parametres = ParametresGeneraux.depuisJson(
      (await base.lireCopie('parametres'))?.valeur,
    );
    final q = await base.lireCopie('quota');
    _quota = EtatQuota.depuisJson(q?.valeur, recuLe: q?.recueLe);
    _alertes = _liste(
      (await base.lireCopie('alertes'))?.valeur,
      AlerteSosResume.depuisJson,
    );
    final c = (await base.lireCopie(_cleCloture))?.valeur;
    final le = c is Map ? DateTime.tryParse('${c['le']}') : null;
    navigationCloturee = c is Map && le != null
        ? (
            nom: '${c['nom'] ?? ''}',
            le: le.toLocal(),
            id: c['id'] is String ? c['id'] as String : null,
          )
        : null;
    _actualiseLe = (await base.lireCopie('actualise'))?.recueLe;
    final a = (await base.lireCopie('annonces'))?.valeur;
    annonces = [
      for (final x in a is List ? a : const [])
        if (x is Map && x['id'] is String && x['texte'] is String)
          (id: x['id'] as String, texte: x['texte'] as String),
    ];
  }

  @override
  Future<void> ouvrir() async {
    await compte.charger();
    await _chargerCopies();
    await conduite.charger();
    _etat = session.ouverte || session.compteParDefautAttendu
        ? EtatSession.connecte
        : EtatSession.deconnecte;
    _notifier();
    if (_etat == EtatSession.connecte) {
      // À l'ouverture : relecture du serveur et relance de la file (08-architecture.md §4 et §5).
      unawaited(actualiser());
      unawaited(file.relancer());
    }
  }

  // ------------------------------------------------------------ serveur → téléphone

  @override
  Future<void> actualiser() async {
    if (_etat != EtatSession.connecte) return;
    if (!session.ouverte && session.compteParDefautAttendu) {
      // Premier lancement sans Internet : le compte est créé au retour du
      // réseau, puis la file part (RG-CPT-18, D-266).
      try {
        await _creerCompteParDefautAttendu();
      } on HorsConnexion {
        _horsConnexion = true;
        _notifier();
      } catch (e) {
        debugPrint('Compte par défaut : $e');
      }
      return;
    }
    final maintenant = DateTime.now();
    var finsConfirmees = const <String>{};
    try {
      // Modifications des contacts et des paramètres gardées sur le téléphone
      // d'abord, puis relecture (RG-CTC-03, RG-PRM-02, D-136).
      await compte.envoyer();
      await envoyerParametres();
      final profil = await api.appelObjet('GET', '/v1/compte');
      await base.ecrireCopie('profil', profil, maintenant);

      final fins = await conduite.finsTraitees();
      final nav = await api.appelObjet(
        'GET',
        '/v1/navigations',
        parametres: {'role': 'navigateur'},
      );
      await base.ecrireCopie(
        'navigations',
        nav['navigations'] ?? const [],
        maintenant,
      );
      finsConfirmees = fins;

      await base.ecrireCopie(
        'quota',
        await api.appel('GET', '/v1/quota'),
        maintenant,
      );
      _quotaReluLe = conduite.maintenant;

      final bateaux = await api.appel('GET', '/v1/bateaux');
      await base.ecrireCopie('bateaux', bateaux, maintenant);

      await _actualiserContacts(maintenant);
      final parametres = await api.appel('GET', '/v1/parametres');
      await base.ecrireCopie('parametres', parametres, maintenant);
      await _actualiserFond(parametres);

      // Historique des alertes SOS de chaque bateau (RG-SOS-13).
      final alertes = <Object?>[];
      for (final b in _liste(bateaux, BateauNl.depuisJson)) {
        final l = await api.appel(
          'GET',
          '/v1/alertes-sos',
          parametres: {'bateauId': b.id},
        );
        if (l is List) alertes.addAll(l);
      }
      await base.ecrireCopie('alertes', alertes, maintenant);
      try {
        await base.ecrireCopie(
          'annonces',
          await api.appel('GET', '/v1/annonces'),
          maintenant,
        );
      } on ErreurApi catch (e) {
        debugPrint('Annonces : $e');
      }
      await base.ecrireCopie('actualise', null, maintenant);
      _horsConnexion = false;
    } on HorsConnexion {
      _horsConnexion = true;
    } on ErreurApi catch (e) {
      // 401 : la session perdue est déjà signalée ; autre refus : données locales gardées.
      debugPrint('Actualisation : $e');
    }
    if (_ferme) return;
    await _chargerCopies();
    await conduite.oublierFins(finsConfirmees);
    await _rapprocherNavigation();
    _notifier();
  }

  /// Navigation en cours relue du serveur : dernier vent de Météo-France
  /// (RG-NAV-56), paramètres changés ailleurs (RG-NAV-42), événements du
  /// journal écrits par le serveur, « Paramètres » (D-221) et « Météo »
  /// (RG-NAV-57).
  Future<void> _relireNavigationEnCours(NavigationLocale n) async {
    try {
      final d = await api.appelObjet('GET', '/v1/navigations/${n.id}');
      await conduite.dernierVentRecu(d);
      if (n.parametresEnAttente == null) {
        await conduite.reprendreParametres(d);
      }
    } catch (e) {
      debugPrint('Paramètres de la navigation : $e');
    }
    try {
      final c = conduite.enCours?.curseurJournal;
      await conduite.journalServeur(
        n.id,
        await api.appelObjet(
          'GET',
          '/v1/navigations/${n.id}/evenements',
          parametres: {'depuis': ?c},
        ),
      );
    } catch (e) {
      debugPrint('Journal de la navigation : $e');
    }
  }

  // ------------------------------------------------ vent de Météo-France

  /// Pas des relectures de la navigation en cours qui attendent le vent
  /// relevé par le serveur (D-420) ; vide : pas de relecture (essais).
  final Duration? pasRelectureVent;

  /// Relectures au plus après le début ou une position automatique reçus
  /// par le serveur : sa tâche de fond passe chaque minute (D-403), puis
  /// interroge Météo-France.
  static const relecturesVent = 5;

  Timer? _minuterieVent;
  var _relecturesVentRestantes = 0;

  /// Le serveur a reçu le début ou une position automatique : la navigation
  /// est relue tous les [pasRelectureVent] jusqu'à l'arrivée de son vent,
  /// [relecturesVent] fois au plus, au lieu d'attendre la relecture
  /// suivante (retour au premier plan, D-135) (RG-NAV-55, D-420).
  void _attendreVent() {
    if (pasRelectureVent == null || _ferme) return;
    _relecturesVentRestantes = relecturesVent;
    // Positions rapprochées (RG-PRM-14) : la relecture déjà prévue n'est pas
    // repoussée.
    if (_minuterieVent?.isActive != true) _planifierRelectureVent();
  }

  void _planifierRelectureVent() {
    _minuterieVent?.cancel();
    _minuterieVent = Timer(pasRelectureVent!, () => unawaited(_relireVent()));
  }

  Future<void> _relireVent() async {
    final n = conduite.enCours;
    if (_ferme || n == null || _etat != EtatSession.connecte) return;
    if (_relecturesVentRestantes <= 0) return;
    _relecturesVentRestantes--;
    final avant = n.dernierVent;
    await _relireNavigationEnCours(n);
    if (_ferme) return;
    if (identical(conduite.enCours?.dernierVent, avant) &&
        _relecturesVentRestantes > 0) {
      _planifierRelectureVent();
    } else {
      _relecturesVentRestantes = 0;
    }
  }

  /// « Paramètres navigation » (RG-NAV-42) : changements appliqués sur le
  /// téléphone, puis envoyés au serveur ; hors connexion, gardés et envoyés
  /// à la relecture suivante (RG-COM-05). Sur Android, SMS de début, avec la
  /// position actuelle, aux amis qui entrent dans les destinataires des SMS
  /// (D-216, D-217). Rend le refus du serveur, s'il y en a un.
  Future<ErreurApi?> changerParametres({
    BateauNl? bateau,
    String? destination,
    PositionGps? destinationPosition,
    int? personnesABord,
    List<Map<String, Object?>>? casesAmis,
    bool? moteur,
    List<String>? voilure,
    VentSaisi? vent,
  }) async {
    final ajoutes = await conduite.changerParametres(
      bateau: bateau,
      destination: destination,
      destinationPosition: destinationPosition,
      personnesABord: personnesABord,
      casesAmis: casesAmis,
      moteur: moteur,
      voilure: voilure,
      vent: vent,
    );
    final n = conduite.enCours;
    if (n != null && ajoutes.isNotEmpty && canalSms.disponible) {
      final p = await positions.positionActuelle();
      await sms.ordinaire(
        n,
        'debut',
        defaut: parametres,
        position: p,
        evenementId: file.nouvelId(),
        pour: ajoutes.toSet(),
      );
    }
    final refus = await envoyerParametres();
    _notifier();
    return refus;
  }

  /// Envoie les changements de « Paramètres navigation » qui attendent ;
  /// refus du serveur : abandonnés, rendus pour être affichés.
  Future<ErreurApi?> envoyerParametres() async {
    final n = conduite.enCours;
    final corps = n?.parametresEnAttente;
    if (n == null || corps == null) return null;
    try {
      final r = await api.appelObjet(
        'PATCH',
        '/v1/navigations/${n.id}/parametres',
        json: corps,
      );
      await conduite.parametresRecus(corps);
      await conduite.reprendreParametres(r);
      return null;
    } on HorsConnexion {
      return null;
    } on ErreurApi catch (e) {
      if (e.statut == 401 || e.statut >= 500) return null;
      await conduite.parametresRecus(corps);
      return e;
    }
  }

  /// Lien public de la navigation en cours, relu du serveur juste après le
  /// démarrage pour le SMS de début (RG-SMS-09, D-247) ; sans lien ou hors
  /// connexion, le SMS garde la page avec connexion.
  Future<void> relireLienPublic() async {
    final n = conduite.enCours;
    if (n == null || n.lienPublic != null || _horsConnexion) return;
    try {
      await conduite.reprendreParametres(
        await api
            .appelObjet('GET', '/v1/navigations/${n.id}')
            .timeout(const Duration(seconds: 5)),
      );
    } catch (e) {
      debugPrint('Lien public de la navigation : $e');
    }
  }

  /// Navigation du téléphone d'après la liste reçue : nom donné par le serveur
  /// (RG-NAV-17) ; paramètres changés ailleurs (RG-NAV-42).
  Future<void> _rapprocherNavigation() async {
    final n = conduite.enCours;
    if (n == null) return;
    await conduite.verifierRefus();
    if (_horsConnexion) return;
    for (final r in _navigations) {
      if (r.id != n.id) continue;
      if (r.enCours) {
        await conduite.nommer(r.nom);
        await _relireNavigationEnCours(n);
      } else {
        // Réponse « navigation longue » pas encore reçue : elle rouvrira la
        // navigation (RG-NAV-87).
        if (await conduite.reponseLongueEnAttente(n.id)) continue;
        // Terminée sur un autre support ou clôturée par le serveur (D-140).
        if (await _retenirCloture(n)) await conduite.oublierTerminee();
      }
    }
  }

  // ------------------------------------------------ clôture automatique

  static const _cleCloture = 'navigation_cloturee';

  /// Navigation de ce téléphone clôturée automatiquement par le serveur :
  /// l'application le dit au navigateur (RG-ECO-12) jusqu'à ce qu'il ferme
  /// le message.
  /// [id] : arrêtée sans réponse (RG-NAV-87), à confirmer par « Je suis
  /// arrivé » ou à continuer ; vide : ancienne clôture par le quota.
  ({String nom, DateTime le, String? id})? navigationCloturee;

  /// Heure de la dernière lecture du quota, réussie ou non.
  DateTime? _quotaReluLe;

  /// Heure de la clôture automatique annoncée pour la navigation en cours de
  /// ce téléphone (RG-ECO-05), d'après le dernier état du quota reçu, donc
  /// connue aussi hors connexion ; vide sans clôture prévue ou avec un
  /// abonnement actif, qui l'annule.
  DateTime? get cloturePrevue {
    final n = conduite.enCours;
    final q = _quota;
    final c = q?.clotureAutomatiqueLe;
    if (n == null || q == null || c == null) return null;
    if (n.refus != null || q.abonnementActif || !c.isAfter(n.debut)) {
      return null;
    }
    return c;
  }

  /// Relit l'état du quota pendant la navigation, à la fréquence des
  /// positions automatiques au plus (écran de navigation ouvert), ou
  /// [toutDeSuite] ; à l'heure de la clôture annoncée, relit tout pour
  /// apprendre la clôture (RG-ECO-05, RG-ECO-12).
  Future<void> relireQuota({bool toutDeSuite = false}) async {
    if (_etat != EtatSession.connecte || !session.ouverte) return;
    if (conduite.enCours == null) return;
    final maintenant = conduite.maintenant;
    final avant = _quotaReluLe;
    if (!toutDeSuite &&
        avant != null &&
        maintenant.difference(avant).abs() < const Duration(minutes: 5)) {
      return;
    }
    _quotaReluLe = maintenant;
    final prevue = cloturePrevue;
    if (prevue != null && !maintenant.isBefore(prevue)) {
      await actualiser();
      return;
    }
    try {
      final recu = DateTime.now();
      final q = await api.appel('GET', '/v1/quota');
      await base.ecrireCopie('quota', q, recu);
      if (_ferme) return;
      _quota = EtatQuota.depuisJson(q, recuLe: recu);
      _notifier();
    } catch (e) {
      debugPrint('Quota : $e');
    }
  }

  /// Navigation dite terminée par le serveur : s'il l'a clôturée
  /// automatiquement, le message est gardé. Faux hors connexion : à refaire
  /// à la relecture suivante.
  Future<bool> _retenirCloture(NavigationLocale n) async {
    DateTime? le;
    var sansReponse = false;
    try {
      final d = await api.appelObjet('GET', '/v1/navigations/${n.id}');
      // Rouverte depuis la liste par la réponse de ce téléphone (RG-NAV-87).
      if (d['etat'] == 'en_cours') return false;
      sansReponse = d['arretSansReponse'] == true;
      le = DateTime.tryParse('${d['clotureAutomatiqueLe']}')?.toLocal();
    } on HorsConnexion {
      return false;
    } catch (e) {
      debugPrint('Clôture de la navigation : $e');
    }
    if (le == null) return true;
    await _garderCloture(n, le, sansReponse: sansReponse);
    return true;
  }

  Future<void> _garderCloture(
    NavigationLocale n,
    DateTime le, {
    required bool sansReponse,
  }) async {
    final id = sansReponse ? n.id : null;
    navigationCloturee = (nom: n.nom, le: le, id: id);
    await base.ecrireCopie(_cleCloture, {
      'nom': n.nom,
      'le': heureRfc3339(le),
      'id': ?id,
    }, DateTime.now());
  }

  /// Textes hors d'un écran, dans la langue de l'application.
  AppLocalizations get _textes {
    final code =
        langueChoisie ?? PlatformDispatcher.instance.locale.languageCode;
    final l = Locale(code);
    return lookupAppLocalizations(
      AppLocalizations.delegate.isSupported(l) ? l : const Locale('en'),
    );
  }

  /// Question « Est-ce une navigation longue ? » et rappel : notification du
  /// téléphone lui-même sans réseau ; avec du réseau, celle du serveur suffit
  /// (RG-NAV-85).
  void _signalerQuestion(bool rappel) {
    final arret = conduite.arretSansReponseLe;
    if (!_horsConnexion || arret == null) return;
    final l = _textes;
    final titre = conduite.dejaLongue
        ? l.longVoyageContinueQuestion
        : l.longVoyageQuestion;
    final texte = l.longVoyageStop(
      '${'${arret.hour}'.padLeft(2, '0')}:${'${arret.minute}'.padLeft(2, '0')}',
    );
    unawaited(
      (telephone?.notifier(titre, texte) ??
              reprise?.notifier(titre, texte) ??
              Future<void>.value())
          .catchError((Object e) => debugPrint('Question : $e')),
    );
  }

  /// Attente de l'arrêt fait par le serveur avant celui du téléphone.
  static const margeArretServeur = Duration(minutes: 3);

  /// Délai de réponse passé (RG-NAV-85) : avec du réseau, le serveur arrête
  /// la navigation et prévient les amis, le téléphone l'apprend ; sans
  /// réseau, ou sans arrêt du serveur, le téléphone arrête de lui-même.
  Future<void> _reponseManquante() async {
    final n = conduite.enCours;
    if (n == null) return;
    if (!_horsConnexion) await actualiser();
    final arret = conduite.arretSansReponseLe;
    if (conduite.enCours?.id != n.id || arret == null) return;
    final limite = _horsConnexion ? arret : arret.add(margeArretServeur);
    if (conduite.maintenant.isBefore(limite)) return;
    await _garderCloture(n, arret, sansReponse: true);
    await conduite.oublierTerminee();
    _notifier();
  }

  /// « Je suis arrivé » après un arrêt sans réponse (RG-NAV-87) : la fin part
  /// par la file ; le serveur prévient les amis et lève une alerte de retard.
  Future<void> confirmerArrivee() async {
    final id = navigationCloturee?.id;
    if (id == null) return;
    await oublierCloture();
    await file.fin(id, {
      'heureAcquisition': heureRfc3339(conduite.maintenant),
      'gpsDisponible': false,
      'origine': conduite.origine,
    });
  }

  /// « Continuer » après un arrêt sans réponse (RG-NAV-87) : la réponse
  /// tardive rouvre la navigation. Rend le refus du serveur, par exemple si
  /// le bateau est reparti.
  Future<ErreurApi?> continuerApresArret() async {
    final id = navigationCloturee?.id;
    if (id == null) return null;
    final e = await file.evenement(id, {
      'type': 'navigation_longue',
      'heureAcquisition': heureRfc3339(conduite.maintenant),
      'origine': conduite.origine,
    });
    final etat = await file.etatApresPasse(
      'evenement:${e['id']}',
      conduite.attenteEnvoi,
    );
    if (etat.refus != null) return etat.refus;
    await oublierCloture();
    await actualiser();
    return null;
  }

  /// Message de la clôture automatique fermé par le navigateur.
  Future<void> oublierCloture() async {
    navigationCloturee = null;
    _notifier();
    await base.ecrireCopie(_cleCloture, null, DateTime.now());
  }

  /// Navigation en cours d'un bateau du compte que ce téléphone ne connaît
  /// pas (réinstallation, autre téléphone du compte), à reprendre ou à
  /// rejoindre (RG-NAV-33, RG-NAV-39, D-184) ; vide sinon.
  ResumeNavigation? get navigationInconnue =>
      conduite.enCours == null ? _enCoursDuServeur : null;

  /// Lien de ce téléphone avec [navigationInconnue], d'après le serveur
  /// (D-184) : vrai s'il l'a démarrée (même identifiant), faux s'il l'a
  /// déjà rejointe, vide s'il ne le sait pas (identifiant changé par une
  /// réinstallation, autre téléphone) : l'application demande alors.
  Future<bool?> envoieLesPositionsAutomatiques() async {
    final r = navigationInconnue;
    if (r == null) return null;
    try {
      final d = await api.appelObjet('GET', '/v1/navigations/${r.id}');
      final moi = await session.appareilId();
      if (d['appareilId'] == moi) return true;
      final rejoints = d['telephonesRejoints'];
      if (rejoints is List && rejoints.contains(moi)) return false;
    } catch (e) {
      debugPrint('Lien du téléphone : $e');
    }
    return null;
  }

  /// « Reprendre la dernière navigation » (RG-NAV-12) : la navigation gardée
  /// sur le téléphone ; sinon celle que le serveur dit en cours, relue sur le
  /// serveur (personnes à bord) ou, hors connexion, d'après la
  /// dernière liste reçue (D-140). Vide s'il n'y en a pas.
  /// [rejointe] vrai : le téléphone la rejoint (il l'avait déjà rejointe) ;
  /// il en envoie aussi les positions automatiques, mais pas la fin
  /// (RG-NAV-39, D-414).
  Future<NavigationLocale?> reprendre({bool rejointe = false}) async {
    final locale = conduite.enCours;
    if (locale != null) return locale;
    final r = _enCoursDuServeur;
    if (r == null) return null;
    Map<String, Object?> detail = const {};
    try {
      detail = await api.appelObjet('GET', '/v1/navigations/${r.id}');
    } catch (e) {
      debugPrint('Reprise : $e');
    }
    // Rejoindre, par la file d'attente : avant les événements de ce téléphone.
    if (rejointe) await file.rejoindre(r.id);
    final dest = detail['destination'];
    final cases = lireCasesAmis(detail['casesAmis']);
    await conduite.adopter(
      NavigationLocale(
        id: r.id,
        nom: r.nom,
        bateauId: r.bateauId ?? '',
        bateauNom: r.bateauNom ?? '',
        debut: r.debut,
        frequenceSecondes:
            (detail['frequenceSecondes'] as num?)?.toInt() ??
            frequenceParDefautSecondes,
        personnesABord:
            (detail['personnesABord'] as num?)?.toInt() ??
            session.dernierNombrePersonnes,
        destination: dest is Map ? dest['texte'] as String? : null,
        destinationPosition: dest is Map
            ? PositionGps.depuisJson(dest['position'])
            : null,
        chefDeBord: (detail['chefDeBord'] as String?)?.trim(),
        lienPublic: detail['lienPublic'] as String?,
        smsParServeur: detail['smsParServeur'] == true,
        // Cases relues du serveur (RG-NAV-25) ; sans elles, tous les amis
        // (RG-NAV-33, D-176).
        personnesAlertees: cases?.email ?? [for (final c in _contacts) c.id],
        personnesSms: cases?.sms,
        derniereAutomatique: conduite.maintenant,
        rejointe: rejointe,
      ),
    );
    // Question « navigation longue » déjà répondue ou posée (RG-NAV-86).
    await conduite.reprendreParametres(detail);
    return conduite.enCours;
  }

  /// « Terminer la navigation » (RG-NAV-13, RG-NAV-14), puis relecture.
  /// [finReelle] : heure réelle de la fin après la proposition (D-454).
  Future<(String, EtatEnvoi)?> terminer({DateTime? finReelle}) async {
    final r = await conduite.terminer(finReelle: finReelle);
    unawaited(actualiser());
    return r;
  }

  /// Unité de la vitesse dans « Vitesse & cap » (RG-NAV-47).
  UniteVitesse get uniteVitesse =>
      UniteVitesse.depuisCode(session.uniteVitesse);

  Future<void> choisirUniteVitesse(UniteVitesse unite) async {
    await session.choisirUniteVitesse(unite.code);
    _notifier();
  }

  /// « Cap à la boussole » (RG-NAV-90).
  bool get capBoussole => session.capBoussole;

  Future<void> choisirCapBoussole(bool actif) async {
    await session.choisirCapBoussole(actif);
    _notifier();
  }

  /// Taille maximale du cache des fonds de carte, en Mo (RG-PRM-13) ;
  /// appliquée au prochain démarrage de l'application.
  int get cacheCarteMo => session.cacheCarteMo ?? tailleCacheCarteParDefautMo;

  Future<void> choisirCacheCarteMo(int mo) async {
    await session.choisirCacheCarteMo(mo);
    _notifier();
  }

  /// Points de « Polaire en direct » pris par le GPS du téléphone, par
  /// navigation en cours (RG-NAV-63) : gardés en mémoire tant que
  /// l'application reste ouverte, jamais envoyés.
  final pointsPolaireTelephone = <String, List<PointPolaire>>{};

  /// Mesures du GPS de la navigation en cours (RG-NAV-67, D-443).
  late final JournalGps journalGps;

  /// Langue choisie dans les paramètres ; vide : langue du téléphone (RG-PRM-03).
  String? get langueChoisie => session.langue;

  /// Change la langue de l'application ; le compte la garde pour les SMS,
  /// les e-mails et le journal envoyés (RG-PRM-04).
  Future<void> choisirLangue(
    String? langue, {
    required String effective,
  }) async {
    await session.choisirLangue(langue);
    _notifier();
    // Sur l'écran de connexion : gardée sur le téléphone, envoyée au compte
    // à l'ouverture de la session (D-238).
    if (_etat != EtatSession.connecte) return;
    try {
      await api.appel('PATCH', '/v1/compte', json: {'langue': effective});
      await actualiser();
    } catch (e) {
      debugPrint('Langue du compte : $e');
    }
  }

  /// Modifie le texte d'une note, d'une photo ou d'une note vocale de la
  /// navigation en cours, ou le supprime (RG-JRN-06), directement sur le
  /// serveur : l'élément doit y être arrivé. Lève [HorsConnexion] sans
  /// Internet, [ErreurApi] sur un refus.
  Future<void> changerEvenement(
    String evenementId, {
    String? texte,
    bool supprimer = false,
  }) async {
    final n = conduite.enCours;
    if (n == null) return;
    await file.relancer();
    final chemin = '/v1/navigations/${n.id}/evenements/$evenementId';
    if (supprimer) {
      await api.appel('DELETE', chemin);
    } else {
      await api.appel('PATCH', chemin, json: {'texte': texte});
    }
    await conduite.remplacerEvenement(
      evenementId,
      texte: texte,
      supprime: supprimer,
    );
  }

  /// Écran « Modification » d'une navigation (RG-NAV-41, D-200) : nom, chef
  /// de bord, et une fois la navigation terminée destination, bateau et
  /// heures (`PATCH /v1/navigations/{id}`, RG-NAV-22 ; le bateau d'une
  /// navigation en cours est refusé, D-199). Lève [HorsConnexion] sans
  /// Internet, [ErreurApi] sur un refus.
  Future<void> modifierNavigation(
    String navigationId,
    Map<String, Object?> champs,
  ) async {
    if (champs.isEmpty) return;
    await api.appel('PATCH', '/v1/navigations/$navigationId', json: champs);
    await actualiser();
  }

  /// Élément du journal d'une navigation modifié (texte) ou supprimé depuis
  /// l'écran « Modification » (RG-JRN-06, RG-NAV-41) ; si c'est la
  /// navigation en cours sur ce téléphone, son journal suit.
  Future<void> changerEvenementDe(
    String navigationId,
    String evenementId, {
    String? texte,
    bool supprimer = false,
  }) async {
    final chemin = '/v1/navigations/$navigationId/evenements/$evenementId';
    if (supprimer) {
      await api.appel('DELETE', chemin);
    } else {
      await api.appel('PATCH', chemin, json: {'texte': texte});
    }
    if (conduite.enCours?.id == navigationId) {
      await conduite.remplacerEvenement(
        evenementId,
        texte: texte,
        supprime: supprimer,
      );
    }
  }

  /// Ajout au journal d'une navigation terminée depuis l'écran
  /// « Modification » (RG-JRN-05, RG-NAV-41, D-414) : texte (information
  /// complémentaire), photo ou note vocale, comme la page « Modification » du
  /// Web ; il prend l'heure à laquelle il est fait. Il passe par la file
  /// d'attente : sans Internet, il est gardé sur le téléphone et envoyé au
  /// retour de la connexion (RG-COM-05). La photo ([Medias.photo]) ou la note
  /// vocale ([Medias.commencerVocal]) porte l'identifiant [evenementId].
  Future<EtatEnvoi> ajouterAuJournal(
    String navigationId, {
    required String evenementId,
    String? texte,
    FichierMedia? photo,
    FichierMedia? vocal,
    int? dureeSecondes,
  }) async {
    final t = texte?.trim();
    final media = photo ?? vocal;
    final typeMedia = photo != null ? 'image/jpeg' : 'audio/mp4';
    final duree = vocal != null && photo == null
        ? (dureeSecondes ?? 1).clamp(1, 60)
        : null;
    await file.evenement(navigationId, {
      'id': evenementId,
      'type': 'ajout',
      'heureAcquisition': heureRfc3339(DateTime.now()),
      'origine': conduite.origine,
      if (t != null && t.isNotEmpty) 'texte': t,
      if (media != null)
        'fichier': {
          'typeMedia': typeMedia,
          'tailleOctets': media.tailleOctets,
          'dureeSecondes': ?duree,
        },
    });
    if (media != null) {
      await file.fichier(evenementId, media.chemin, typeMedia);
    }
    return file.etatApresPasse('evenement:$evenementId', conduite.attenteEnvoi);
  }

  /// Suppression d'une navigation terminée depuis l'écran « Modification »
  /// (RG-NAV-20, RG-NAV-41) : elle passe dans la corbeille, restaurable
  /// 30 jours depuis l'Application web.
  Future<void> supprimerNavigation(String navigationId) async {
    await api.appel('DELETE', '/v1/navigations/$navigationId');
    await actualiser();
  }

  /// Préférences des notifications push par type, sauf le SOS (RG-IOS-06) :
  /// `debut`, `fin`, `photo` (plus de « Position en retard », D-219).
  Future<void> modifierPush(Map<String, bool> champs) async {
    await api.appel('PATCH', '/v1/compte', json: {'push': champs});
    await actualiser();
  }

  /// « Lien public pour mes nouvelles navigations » (RG-PAR-15, D-233).
  Future<void> modifierLienPublic(bool actif) async {
    await api.appel('PATCH', '/v1/compte', json: {'lienPublic': actif});
    await actualiser();
  }

  /// « Recevoir de nouveau les e-mails de NautiLink » : réabonnement de
  /// l'adresse désabonnée par le lien des e-mails (RG-NOT-12, D-440).
  Future<void> reabonner() async {
    await api.appel('DELETE', '/v1/compte/desabonnement');
    await actualiser();
  }

  /// « Contribuer à la carte des trous de réseau » (RG-PRM-11, D-382), réglage
  /// du compte, comme sur le Web.
  Future<void> modifierContribuerTrousReseau(bool actif) async {
    await api.appel(
      'PATCH',
      '/v1/compte',
      json: {'contribuerTrousReseau': actif},
    );
    await actualiser();
  }

  /// Champs du profil changés depuis « Mon compte » (D-239, D-241) : `nom`,
  /// `telephone`, `recevoirSms`, `emailsDebut` ; l'adresse e-mail n'est pas
  /// modifiable par l'API.
  Future<void> modifierCompte(Map<String, Object?> champs) async {
    await api.appel('PATCH', '/v1/compte', json: champs);
    await actualiser();
  }

  /// Autorisation des notifications demandée à l'ouverture des navigations
  /// suivies, puis jeton remis au serveur (RG-AND-02).
  Future<void> preparerNotifications() async {
    final n = notifications;
    if (n == null) return;
    if (await n.demander()) await enregistrerTelephone();
  }

  /// Au démarrage d'une navigation sur iPhone : autorisation des
  /// notifications, pour les avis de clôture automatique (RG-ECO-05) ; sur
  /// Android, elle est demandée avec celle de la batterie. Un refus ou une
  /// erreur n'empêche pas de démarrer.
  Future<void> autoriserAvisDeCloture() async {
    final n = notifications;
    if (n == null || plateforme != 'ios') return;
    try {
      if (await n.demander()) unawaited(enregistrerTelephone());
    } catch (e) {
      debugPrint('Notifications : $e');
    }
  }

  /// Fermeture d'une annonce par l'utilisateur (RG-ADM-06).
  Future<void> fermerAnnonce(String id) async {
    annonces = [
      for (final a in annonces)
        if (a.id != id) a,
    ];
    _notifier();
    try {
      await api.appel('POST', '/v1/annonces/$id/fermeture');
      await base.ecrireCopie('annonces', [
        for (final a in annonces) {'id': a.id, 'texte': a.texte},
      ], DateTime.now());
    } catch (e) {
      debugPrint('Fermeture de l\'annonce : $e');
    }
  }

  // ------------------------------------------------------------ navigation

  /// « Envoi message – Début de navigation » (RG-NAV-08).
  Future<NavigationLocale> demarrer({
    required BateauNl bateau,
    required int personnesABord,
    required List<String> personnesAlertees,
    List<String>? personnesSms,
    List<Map<String, Object?>>? casesAmis,
    String? destination,
    PositionGps? destinationPosition,
    ParametresGeneraux? parametres,
    String? chefDeBord,
    Future<PositionGps?> Function()? surCarte,
  }) async {
    // Le serveur n'accepte que les téléphones enregistrés du compte : nouvel
    // essai quand l'enregistrement a échoué.
    if (erreurEnregistrement != null && !compteEnAttente) {
      await enregistrerTelephone();
    }
    final n = await conduite.demarrer(
      bateau: bateau,
      personnesABord: personnesABord,
      // RG-PRM-14 : délai réglé dans « Paramètres ».
      frequenceSecondes:
          this.parametres?.frequenceSecondes ?? frequenceParDefautSecondes,
      personnesAlertees: personnesAlertees,
      personnesSms: personnesSms,
      casesAmis: casesAmis,
      destination: destination,
      destinationPosition: destinationPosition,
      parametres: parametres,
      quota: quota,
      chefDeBord: chefDeBord,
      surCarte: surCarte,
    );
    await session.retenirNombrePersonnes(personnesABord);
    unawaited(actualiser());
    // RG-NAV-58 : couverture de l'opérateur gardée autour du départ.
    unawaited(garderCouverture(n.journal.firstOrNull?.position));
    return n;
  }

  // ------------------------------------------------ couverture du réseau

  /// Trimestre des cartes de l'Arcep, lu au dernier accès au serveur.
  String? get trimestreCouverture => session.trimestreCouverture;

  /// Au démarrage d'une navigation, avec Internet : garde sur le téléphone
  /// la couverture de l'opérateur réglé ([ReseauTelephone]) dans un rayon de
  /// 30 km autour du départ, pour l'afficher ensuite sans réseau (RG-NAV-58,
  /// D-380) ; Orange quand l'opérateur est inconnu (D-391). Rien sans position ; aucun
  /// avertissement, même dans une zone mal couverte.
  Future<void> garderCouverture(PositionGps? depart) async {
    if (depart == null || _horsConnexion) return;
    final reseau = reseauCouverture;
    try {
      await lireTrimestreCouverture(depart.latitude, depart.longitude);
      await tuilesCouverture.preparer();
      // Internet et appels et SMS : la carte de « Instruments » dessine
      // les deux sans réseau (RG-NAV-65, D-21dec26-09:06-603).
      for (final usage in const [usageInternet, usageSms]) {
        await tuilesCouverture.garder(
          operateur: reseau.code,
          usage: usage,
          latitude: depart.latitude,
          longitude: depart.longitude,
        );
      }
    } catch (e) {
      debugPrint('Couverture autour du départ : $e');
    }
  }

  /// Trimestre des cartes, lu par `GET /v1/couverture` ; hors connexion, le
  /// dernier connu reste.
  Future<void> lireTrimestreCouverture(
    double latitude,
    double longitude,
  ) async {
    try {
      final r = await api.appelObjet(
        'GET',
        '/v1/couverture',
        parametres: {'latitude': '$latitude', 'longitude': '$longitude'},
      );
      final t = r['trimestre'];
      if (t is String && t.isNotEmpty && t != session.trimestreCouverture) {
        await session.retenirTrimestreCouverture(t);
        _notifier();
      }
    } catch (e) {
      debugPrint('Trimestre de la couverture : $e');
    }
  }

  /// Couverture de chaque réseau disponible au point (`GET /v1/couverture/point`,
  /// ) : (nom, niveau Internet, niveau appels et SMS) ; niveaux
  /// `aucune`, `limitee`, `bonne`, `tres_bonne`. Lève [HorsConnexion] ou
  /// [ErreurApi].
  Future<List<(String, String, String)>> couvertureAuPoint(
    double latitude,
    double longitude,
  ) async {
    final r = await api.appelObjet(
      'GET',
      '/v1/couverture/point',
      parametres: {
        'latitude': latitude.toStringAsFixed(5),
        'longitude': longitude.toStringAsFixed(5),
      },
    );
    return [
      for (final o in (r['reseaux'] as List?) ?? const [])
        if (o is Map) ('${o['nom']}', '${o['internet']}', '${o['appelsSms']}'),
    ];
  }

  /// Contacts relus avec le curseur `depuis`, qui ne rend que les changements (RG-CTC-03).
  Future<void> _actualiserContacts(DateTime maintenant) async {
    final curseur =
        (await base.lireCopie('contacts.curseur'))?.valeur as String?;
    final r = await api.appelObjet(
      'GET',
      '/v1/contacts',
      parametres: {'depuis': ?curseur},
    );
    final parId = <String, Object?>{
      if (curseur != null)
        for (final c
            in ((await base.lireCopie('contacts'))?.valeur as List?) ??
                const [])
          if (c is Map && c['id'] is String) c['id'] as String: c,
    };
    for (final c in (r['contacts'] as List?) ?? const []) {
      if (c is Map && c['id'] is String) parId[c['id'] as String] = c;
    }
    for (final id in (r['supprimes'] as List?) ?? const []) {
      parId.remove(id);
    }
    await base.ecrireCopie('contacts', parId.values.toList(), maintenant);
    if (r['curseur'] is String) {
      await base.ecrireCopie('contacts.curseur', r['curseur'], maintenant);
    }
  }

  // ------------------------------------------------------------ comptes et sessions

  /// Nom de l'endroit choisi sur une carte pour la destination
  /// (`GET /v1/lieu`, RG-NAV-04, D-331) : géocodage inverse fait par le
  /// serveur ; vide quand le point n'a pas de nom (en mer). Lève
  /// [HorsConnexion] ou [ErreurApi].
  Future<String?> nomDuLieu(double latitude, double longitude) async {
    final r = await api.appelObjet(
      'GET',
      '/v1/lieu',
      parametres: {
        'latitude': latitude.toStringAsFixed(5),
        'longitude': longitude.toStringAsFixed(5),
      },
    );
    final nom = (r['nom'] as String?)?.trim();
    return nom == null || nom.isEmpty ? null : nom;
  }

  /// Sites météo communs à tous les navigateurs (`GET /v1/sites-meteo`,
  /// RG-NAV-45, D-338), liens prêts à ouvrir à [p]. Lève [HorsConnexion] ou
  /// [ErreurApi].
  Future<List<SiteMeteo>> sitesMeteo(PositionGps? p) async {
    final r = await api.appel(
      'GET',
      '/v1/sites-meteo',
      parametres: p == null
          ? null
          : {
              'latitude': p.latitude.toStringAsFixed(5),
              'longitude': p.longitude.toStringAsFixed(5),
            },
    );
    return [
      for (final s in (r as List?) ?? const [])
        if (s is Map) ?SiteMeteo.depuisJson(s),
    ];
  }

  /// Nouveau site météo, enregistré si son adresse répond 200
  /// (`POST /v1/sites-meteo`).
  Future<void> ajouterSiteMeteo(String nom, String adresse) => api.appel(
    'POST',
    '/v1/sites-meteo',
    json: {'nom': nom, 'adresse': adresse},
  );

  /// Site ouvert par « Météo », réglé dans « Paramètres » et gardé par le
  /// serveur pour le compte (`PUT /v1/sites-meteo/{id}/choix`, D-346).
  Future<void> choisirSiteMeteo(String id) =>
      api.appel('PUT', '/v1/sites-meteo/$id/choix');

  /// Adresse ouverte par « Météo » à [p] : le site du compte, null si le
  /// serveur n'en donne pas. Lève [HorsConnexion] ou [ErreurApi].
  Future<String?> lienMeteo(PositionGps? p) async {
    for (final s in await sitesMeteo(p)) {
      if (s.choisi) return s.lien;
    }
    return null;
  }

  /// Version en vigueur de l'avertissement bêta (`GET /v1/avertissement`, RG-CPT-06).
  Future<String> versionAvertissement() async {
    final a = await api.appelObjet(
      'GET',
      '/v1/avertissement',
      authentifie: false,
    );
    return (a['version'] as String?) ?? '';
  }

  /// Connexion par e-mail (ou nom du compte, RG-CPT-16) et mot de passe
  /// (RG-CPT-02, RG-CPT-12). Lève
  /// [ErreurApi] (`avertissement_a_accepter`, 428, quand le texte a changé :
  /// rappeler avec [avertissementVersion]) ou [HorsConnexion].
  Future<void> connexion(
    String email,
    String motDePasse, {
    String? avertissementVersion,
  }) async {
    final s = await api.appelObjet(
      'POST',
      '/v1/sessions',
      authentifie: false,
      json: {
        'email': email.trim(),
        'motDePasse': motDePasse,
        'avertissementVersion': ?avertissementVersion,
      },
    );
    // Connexion par le nom (RG-CPT-16) : le compte se reconnaît à l'adresse
    // rendue par le serveur (RG-CPT-13) ; ancien serveur : l'identifiant saisi.
    final adresse = s['email'];
    final parDefaut = await _garderParDefaut();
    await _ouvrirSession(s, adresse is String ? adresse : email);
    await _absorber(parDefaut);
  }

  /// Jeton du compte par défaut de ce téléphone, gardé avant une connexion
  /// à un autre compte (RG-CPT-23).
  String? get _jetonParDefaut => session.ouverte && (profil?.parDefaut ?? false)
      ? session.jetonAcces
      : null;

  /// Avant la connexion à un autre compte : la session du compte par défaut
  /// est gardée de côté sur le téléphone, pour être reprise à la
  /// déconnexion (RG-CPT-23, D-289) ; rend son jeton d'accès.
  Future<String?> _garderParDefaut() async {
    final jeton = _jetonParDefaut;
    if (jeton != null) await session.garderParDefaut();
    return jeton;
  }

  /// Reprend le compte par défaut gardé de côté, s'il y en a un : un seul
  /// compte par défaut par téléphone (RG-CPT-23, D-289). Disparu du serveur
  /// (session refusée), il fait repartir de l'avertissement et d'un nouveau
  /// compte par défaut (RG-CPT-18). Rend vrai si une session est rouverte.
  Future<bool> _reprendreParDefaut() async {
    final compte = await session.reprendreParDefaut();
    if (compte == null) return false;
    final a = session.jetonAcces, r = session.jetonRenouvellement;
    if (a == null || r == null) return false;
    await _ouvrirSession({'jetonAcces': a, 'jetonRenouvellement': r}, compte);
    return true;
  }

  /// Connexion par Google ou par Apple (RG-CPT-02, RG-CPT-11) : la première
  /// crée le compte, avec l'avertissement accepté (428 sinon, comme
  /// [connexion]).
  Future<void> connexionFournisseur(
    String fournisseur,
    String jetonIdentite, {
    String? avertissementVersion,
  }) async {
    final s = await api.appelObjet(
      'POST',
      '/v1/sessions',
      authentifie: false,
      json: {
        'fournisseur': fournisseur,
        'jetonIdentite': jetonIdentite,
        'avertissementVersion': ?avertissementVersion,
      },
    );
    final parDefaut = await _garderParDefaut();
    await _ouvrirSession(
      s,
      _emailDuJeton(jetonIdentite) ?? '$fournisseur:compte',
    );
    await _absorber(parDefaut);
  }

  /// Échec de Google ou d'Apple sur le téléphone, envoyé au journal du
  /// serveur (`POST /v1/sessions/echecs-fournisseur`, RG-CPT-27) ; une
  /// erreur d'envoi est ignorée, sans faire attendre l'écran.
  void signalerEchecFournisseur(EchecFournisseur e) =>
      unawaited(_signalerEchecFournisseur(e));

  Future<void> _signalerEchecFournisseur(EchecFournisseur e) async {
    try {
      await api.appel(
        'POST',
        '/v1/sessions/echecs-fournisseur',
        authentifie: false,
        json: {
          'fournisseur': e.fournisseur,
          'code': e.code,
          'description': e.description,
          'version': versionApplication,
          'plateforme': defaultTargetPlatform.name,
        },
      );
    } catch (_) {}
  }

  /// Adresse e-mail lue dans le jeton d'identité, pour reconnaître un
  /// changement de compte sur le téléphone (D-133) ; le serveur, lui,
  /// vérifie le jeton.
  static String? _emailDuJeton(String jwt) {
    try {
      final p = jwt.split('.')[1];
      final j = jsonDecode(
        utf8.decode(base64Url.decode(base64Url.normalize(p))),
      );
      return j is Map && j['email'] is String ? j['email'] as String : null;
    } catch (_) {
      return null;
    }
  }

  // ------------------------------------------------------------ compte par défaut

  /// Compte par défaut pas encore créé sur le serveur (premier lancement
  /// sans Internet) : « Ajouter un ami » attend le retour du réseau (D-266).
  bool get compteEnAttente =>
      !session.ouverte && session.compteParDefautAttendu;

  /// Sans session, premier lancement (RG-CPT-18, D-279) : aucun compte
  /// protégé n'a été ouvert sur ce téléphone. Un compte par défaut perdu
  /// (session refusée, compte supprimé) ne se reconnecte pas : on repart
  /// de l'avertissement et d'un nouveau compte par défaut.
  bool get premierLancement {
    if (session.ouverte) return false;
    final c = session.compteEmail;
    return c == null || c.startsWith('par-defaut:');
  }

  /// Compte par défaut, sans mot de passe (RG-CPT-18) ; vrai aussi tant
  /// qu'il attend sa création.
  bool get compteParDefaut => compteEnAttente || (profil?.parDefaut ?? false);

  /// Premier lancement, avertissement accepté : le serveur crée d'office un
  /// compte sans e-mail ni mot de passe (`POST /v1/comptes/par-defaut`,
  /// RG-CPT-18). Sans Internet, l'application s'ouvre quand même et le
  /// compte est créé au retour du réseau (D-266). Lève [ErreurApi]
  /// (`trop_de_comptes`, 429).
  Future<void> creerCompteParDefaut() async {
    // Un seul compte par défaut par téléphone : celui gardé de côté est
    // repris (D-289).
    if (await _reprendreParDefaut()) return;
    await session.attendreCompteParDefaut(true);
    await session.tirerBateauParDefaut();
    try {
      await _creerCompteParDefautAttendu();
    } on HorsConnexion {
      sessionExpiree = false;
      _horsConnexion = true;
      _etat = EtatSession.connecte;
      _notifier();
    } on ErreurApi {
      await session.attendreCompteParDefaut(false);
      rethrow;
    }
  }

  Future<void> _creerCompteParDefautAttendu() async {
    final version = await versionAvertissement();
    final s = await api.appelObjet(
      'POST',
      '/v1/comptes/par-defaut',
      authentifie: false,
      json: {
        'avertissementVersion': version,
        'langue': ?session.langue,
        // « Mon bateau » du téléphone, déjà utilisé par la file (D-267).
        'bateauId': ?session.bateauParDefautId,
      },
    );
    await session.attendreCompteParDefaut(false);
    final libelle = s['libelle'];
    await _ouvrirSession(
      s,
      'par-defaut:${libelle is String ? libelle : await session.appareilId()}',
    );
  }

  /// « Protéger mon compte » (RG-CPT-22) : e-mail et mot de passe, ou
  /// identité Google ou Apple ; même compte, aucune donnée ne bouge. Lève
  /// [ErreurApi] (409 `email_deja_utilise_lien_envoye` : un lien de fusion
  /// est parti à cette adresse) ou [HorsConnexion].
  Future<void> protegerCompte({
    String? email,
    String? motDePasse,
    String? fournisseur,
    String? jetonIdentite,
  }) async {
    await api.appel(
      'POST',
      '/v1/compte/protection',
      json: {
        'email': ?email?.trim(),
        'motDePasse': ?motDePasse,
        'fournisseur': ?fournisseur,
        'jetonIdentite': ?jetonIdentite,
      },
    );
    if (email != null) await session.retenirCompte(email.trim().toLowerCase());
    await actualiser();
  }

  /// Nom (et téléphone, facultatif) demandés avant le premier envoi aux
  /// amis d'un compte par défaut (RG-CPT-20).
  Future<void> nommerCompte(String nom, {String? telephone}) async {
    await api.appel(
      'PATCH',
      '/v1/compte',
      json: {
        'nom': nom.trim(),
        if (telephone != null && telephone.trim().isNotEmpty)
          'telephone': telephone.trim(),
      },
    );
    await actualiser();
  }

  /// Vrai si le nom doit être demandé avant un envoi aux amis (RG-CPT-20).
  /// Sans compte encore (premier lancement sans Internet), aucun ami ne
  /// reçoit de message : rien à demander avant le retour du réseau (D-266).
  bool get nomADemander => !compteEnAttente && sansNom;

  /// Compte par défaut sans nom : « Votre nom » dans la boîte du SOS (RG-CPT-20).
  bool get sansNom => compteParDefaut && (profil?.nom.trim().isEmpty ?? true);

  /// Jeton du compte par défaut quitté par une connexion à un autre compte,
  /// quand le navigateur doit choisir entre fusionner et le garder sur le
  /// téléphone (RG-CPT-23).
  String? absorptionAChoisir;

  /// Après la connexion à un autre compte sur un téléphone qui portait un
  /// compte par défaut (RG-CPT-23, D-289) : vide, il reste gardé de côté
  /// sans question ; sinon [absorptionAChoisir] attend le choix. Disparu du
  /// serveur (404) : oublié.
  Future<void> _absorber(String? jetonParDefaut) async {
    if (jetonParDefaut == null) return;
    try {
      final r = await api.appelObjet(
        'POST',
        '/v1/compte/absorption',
        json: {'jetonCompteParDefaut': jetonParDefaut, 'garder': true},
      );
      // Serveur qui ne garde pas (avant D-289) : supprimé, donc oublié.
      if (r['resultat'] == 'supprime') await session.oublierParDefaut();
    } on ErreurApi catch (e) {
      if (e.statut == 409) {
        absorptionAChoisir = jetonParDefaut;
        _notifier();
      } else {
        if (e.statut == 404) await session.oublierParDefaut();
        debugPrint('Compte par défaut : $e');
      }
    } catch (e) {
      debugPrint('Compte par défaut : $e');
    }
  }

  /// Choix du navigateur : `fusionner` (RG-CPT-24, le compte par défaut
  /// disparaît) ou `garder` (gardé de côté, repris à la déconnexion, D-289).
  Future<void> choisirAbsorption(String choix) async {
    final jeton = absorptionAChoisir;
    if (jeton == null) return;
    if (choix == 'fusionner') {
      await api.appel(
        'POST',
        '/v1/compte/absorption',
        json: {'jetonCompteParDefaut': jeton, 'choix': choix},
      );
      await session.oublierParDefaut();
    }
    // `garder` : rien à demander au serveur, il reste gardé de côté.
    absorptionAChoisir = null;
    await actualiser();
  }

  /// Création du compte, avec l'acceptation de l'avertissement bêta (RG-CPT-06) ;
  /// le serveur envoie le lien de confirmation de l'adresse (RG-CPT-09).
  Future<void> creerCompte({
    required String nom,
    required String email,
    required String motDePasse,
    required String avertissementVersion,
    required String langue,
  }) async {
    final s = await api.appelObjet(
      'POST',
      '/v1/comptes',
      authentifie: false,
      json: {
        'nom': nom.trim(),
        'email': email.trim(),
        'motDePasse': motDePasse,
        'langue': langue,
        'avertissementVersion': avertissementVersion,
      },
    );
    final parDefaut = await _garderParDefaut();
    await _ouvrirSession(s, email);
    await _absorber(parDefaut);
  }

  /// « Mot de passe oublié ? » (RG-CPT-10) : même réponse que l'adresse ait un compte ou non.
  Future<void> motDePasseOublie(String email) => api.appel(
    'POST',
    '/v1/compte/mot-de-passe/oubli',
    authentifie: false,
    json: {'email': email.trim()},
  );

  /// « Recevoir un nouveau lien » de confirmation de l'adresse (RG-CPT-09).
  Future<void> renvoyerLienVerification() =>
      api.appel('POST', '/v1/compte/verification/envoi');

  Future<void> _ouvrirSession(Map<String, Object?> s, String email) async {
    final compte = email.trim().toLowerCase();
    if (session.compteEmail != null && session.compteEmail != compte) {
      // Autre compte sur ce téléphone : ses copies locales s'effacent, la file reste (D-133) ;
      // ses modifications de contacts et de paramètres non envoyées aussi (D-136).
      await base.effacerCopies();
      await this.compte.charger();
      await _chargerCopies();
    }
    await session.enregistrer(s);
    await session.retenirCompte(compte);
    sessionExpiree = false;
    _etat = EtatSession.connecte;
    _notifier();
    await enregistrerTelephone();
    await actualiser();
    await _envoyerLangueChoisie();
    unawaited(file.relancer());
  }

  /// Langue choisie sur l'écran de connexion, avant d'avoir une session :
  /// le compte la reçoit pour les SMS, les e-mails et le journal (RG-PRM-04,
  /// D-238).
  Future<void> _envoyerLangueChoisie() async {
    final langue = session.langue;
    if (langue == null || profil?.langue == langue) return;
    try {
      await api.appel('PATCH', '/v1/compte', json: {'langue': langue});
      await actualiser();
    } catch (e) {
      debugPrint('Langue du compte : $e');
    }
  }

  /// Enregistrement du téléphone (`PUT /v1/appareils/{id}`, identifiant tiré
  /// une fois et gardé) : notifications, réseau et démarrage des navigations.
  Future<void> enregistrerTelephone() async {
    final p = plateforme;
    if (p == null) return;
    erreurEnregistrement = null;
    try {
      final id = await session.appareilId();
      await _proposerReseau();
      final reseau = session.reseauTelephone;
      await api.appel(
        'PUT',
        '/v1/appareils/$id',
        json: {
          'plateforme': p,
          'nom': ?nomAppareil,
          'versionApplication': versionApplication,
          'jetonPush': ?await notifications?.jeton(),
          'operateur': ?reseau,
          'secretAppareil': ?await session.secretAppareil(),
        },
      );
      if (reseau != null && !session.reseauEnvoye) {
        await session.reseauTelephoneEnvoye();
      }
    } catch (e) {
      erreurEnregistrement = e;
      debugPrint('Enregistrement du téléphone : $e');
    }
  }

  // ------------------------------------------------------------ bateaux

  // ------------------------------------------------ réseau du téléphone

  /// « Réseau de mon téléphone » (RG-PRM-10, D-379) : le choix gardé sur ce
  /// téléphone ; vide tant que rien n'est réglé (iPhone) ni détecté
  /// (Android).
  /// Opérateur dont la couverture est montrée : celui du téléphone, Orange
  /// quand il est inconnu (RG-NAV-58, D-391).
  ReseauTelephone get reseauCouverture {
    final r = reseauTelephone;
    return r == null || r == ReseauTelephone.inconnu
        ? ReseauTelephone.orange
        : r;
  }

  ReseauTelephone? get reseauTelephone => session.reseauTelephone == null
      ? null
      : ReseauTelephone.depuisCode(session.reseauTelephone);

  /// Réglage choisi dans « Paramètres » : gardé tout de suite, envoyé avec
  /// le téléphone (`operateur` de `PUT /v1/appareils/{id}`), au retour du
  /// réseau s'il n'y en a pas (RG-COM-04).
  Future<void> choisirReseauTelephone(ReseauTelephone reseau) async {
    await session.choisirReseauTelephone(reseau.code);
    _notifier();
    if (_etat == EtatSession.connecte && !_horsConnexion) {
      await enregistrerTelephone();
    }
  }

  /// Android : l'opérateur de la carte SIM des SMS est proposé d'office, une
  /// seule fois, tant que rien n'est choisi (RG-PRM-10, RG-AND-07) ; sans
  /// carte SIM ni opérateur connu, rien n'est proposé. iPhone : le
  /// navigateur choisit.
  Future<void> _proposerReseau() async {
    final t = telephone;
    if (t == null || session.reseauTelephone != null) return;
    try {
      final r = ReseauTelephone.depuisMccMnc(await t.operateurSim());
      if (r != ReseauTelephone.inconnu) {
        await session.choisirReseauTelephone(r.code);
        _notifier();
      }
    } catch (e) {
      debugPrint('Opérateur de la carte SIM : $e');
    }
  }

  /// « Bateaux » de « Paramètres » (RG-BAT-01, D-252) : création
  /// (`POST /v1/bateaux`) ou modification des champs changés
  /// (`PATCH /v1/bateaux/{id}`, `null` efface). Lève
  /// [ErreurApi] ou [HorsConnexion].
  Future<BateauNl> enregistrerBateau(
    String? id,
    Map<String, Object?> champs,
  ) async {
    final r = id == null
        ? await api.appel('POST', '/v1/bateaux', json: champs)
        : await api.appel('PATCH', '/v1/bateaux/$id', json: champs);
    final lu = BateauNl.depuisJson(r);
    if (lu == null) throw const ErreurApi(500, 'erreur_interne', '');
    final b = lu;
    await actualiser();
    return b;
  }

  /// « Supprimer le bateau » (`DELETE /v1/bateaux/{id}`, RG-BAT-07) : sans
  /// [avecNavigations], le serveur refuse un bateau qui a des navigations
  /// (`confirmation_requise`, message à montrer) ; avec, elles sont
  /// supprimées avec lui. Lève [ErreurApi] ou [HorsConnexion].
  Future<void> supprimerBateau(
    String id, {
    bool avecNavigations = false,
  }) async {
    await api.appel(
      'DELETE',
      '/v1/bateaux/$id',
      parametres: avecNavigations ? {'avecNavigations': 'true'} : null,
    );
    await actualiser();
  }

  /// Photo du bateau lue sur le serveur ; vide sans photo ou hors connexion.
  Future<Uint8List?> photoBateau(String id) async {
    try {
      final r = await api.requete('GET', '/v1/bateaux/$id/photo');
      return r.statut == 200 && r.octets.isNotEmpty
          ? Uint8List.fromList(r.octets)
          : null;
    } catch (_) {
      return null;
    }
  }

  /// « Choisir une photo » : image de la galerie envoyée au serveur
  /// (`PUT /v1/bateaux/{id}/photo`, JPEG de 5 Mo au plus) ; vide si
  /// l'utilisateur annule. Lève [ErreurApi] (format refusé) ou
  /// [HorsConnexion].
  Future<Uint8List?> poserPhotoBateau(String id) async {
    final choix = await choisirImage();
    if (choix == null) return null;
    final (octets, type) = choix;
    final r = await api.requete(
      'PUT',
      '/v1/bateaux/$id/photo',
      octets: octets,
      typeContenu: type,
    );
    if (!r.reussie) throw ErreurApi.depuis(r);
    await actualiser();
    return octets;
  }

  // ------------------------------------------------------------ fond d'écran
  /// Fond d'écran du compte (RG-PRM-08) : relu seulement quand sa version
  /// change ; gardé en mémoire (image par défaut au lancement hors
  /// connexion).
  Future<void> _actualiserFond(Object? parametres) async {
    final v = parametres is Map ? parametres['fondEcranVersion'] : null;
    final version = v is String && v.isNotEmpty ? v : null;
    if (version == _versionFond) return;
    if (version == null) {
      fondEcran.value = null;
      _versionFond = null;
      return;
    }
    final r = await api.requete('GET', '/v1/fond-ecran');
    if (r.statut == 200 && r.octets.isNotEmpty) {
      fondEcran.value = Uint8List.fromList(r.octets);
      _versionFond = version;
    } else if (r.statut == 404) {
      fondEcran.value = null;
      _versionFond = null;
    }
  }

  /// « Choisir une image » de « Paramètres » : l'image choisie est envoyée
  /// au serveur, puis montrée ; faux si l'utilisateur annule. Lève
  /// [ErreurApi] (format refusé) ou [HorsConnexion].
  Future<bool> poserFondEcran() async {
    final choix = await choisirImage();
    if (choix == null) return false;
    final (octets, type) = choix;
    final r = await api.requete(
      'PUT',
      '/v1/fond-ecran',
      octets: octets,
      typeContenu: type,
    );
    if (!r.reussie) throw ErreurApi.depuis(r);
    fondEcran.value = octets;
    final p = await api.appelObjet('GET', '/v1/parametres');
    final v = p['fondEcranVersion'];
    _versionFond = v is String ? v : null;
    return true;
  }

  /// « Revenir à l'image par défaut ».
  Future<void> retirerFondEcran() async {
    await api.appel('DELETE', '/v1/fond-ecran');
    fondEcran.value = null;
    _versionFond = null;
  }

  @override
  Future<void> deconnecter() async {
    try {
      await api.requete('DELETE', '/v1/sessions/courante');
    } catch (_) {
      // Hors connexion : la session est oubliée sur le téléphone quand même.
    }
    await session.effacer(); // la file d'attente reste (RG-CPT-08)
    fondEcran.value = null;
    _versionFond = null;
    sessionExpiree = false;
    // Compte par défaut gardé de côté : repris aussitôt (D-289).
    if (await _reprendreParDefaut()) return;
    _etat = EtatSession.deconnecte;
    _notifier();
  }

  /// « Supprimer mon compte » (RG-CPT-14) : le serveur supprime le compte
  /// après le mot de passe, ou le jeton d'identité d'une nouvelle connexion
  /// par Google ou par Apple pour un compte sans mot de passe ; lève
  /// [ErreurApi] (403 : confirmation refusée) ou [HorsConnexion], et rien
  /// n'est effacé. Supprimé : retour à l'écran de connexion et effacement
  /// des données du compte sur le téléphone, file d'attente et fichiers en
  /// attente compris.
  Future<void> supprimerCompte({String? motDePasse}) async {
    // Compte Google ou Apple : simple confirmation, sans nouvelle connexion
    // au fournisseur (D-412).
    await api.appel(
      'POST',
      '/v1/compte/suppression',
      json: {'motDePasse': ?motDePasse},
    );
    await conduite.oublierTerminee();
    for (final e in [
      ...await base.elementsAEnvoyer(),
      ...await base.elementsMisDeCote(),
    ]) {
      final c = e.chemin;
      if (c != null) {
        try {
          await effacerFichier(c);
        } catch (_) {}
      }
    }
    await base.effacerTout();
    await compte.charger();
    await _chargerCopies();
    await session.effacer();
    // RG-CPT-14, D-412 : retour à l'écran de connexion, aussi au lancement
    // suivant, sans compte par défaut recréé ni repris d'office.
    await session.oublierParDefaut();
    await session.retenirCompte(compteSupprime);
    sessionExpiree = false;
    _etat = EtatSession.deconnecte;
    _notifier();
  }

  /// Marque, à la place de l'adresse du dernier compte, d'un compte supprimé
  /// sur ce téléphone : l'écran de connexion, et non le premier lancement
  /// (RG-CPT-14, D-412).
  static const compteSupprime = 'supprime:';

  @override
  void dispose() {
    _ferme = true;
    _minuterieVent?.cancel();
    conduite.dispose();
    journalGps.dispose();
    envoisSms.dispose();
    _fichiersDeposes?.cancel();
    _reseau?.cancel();
    _jetons?.cancel();
    _avis?.cancel();
    file.fermer();
    super.dispose();
  }
}

/// Un site de la liste commune « Météo » (RG-NAV-45).
class SiteMeteo {
  const SiteMeteo({
    required this.id,
    required this.nom,
    required this.lien,
    required this.choix,
    this.choisi = false,
  });

  /// Vide si l'adresse n'est pas celle d'un site Web.
  static SiteMeteo? depuisJson(Map<Object?, Object?> j) {
    final id = j['id'], nom = j['nom'], lien = j['lien'], choix = j['choix'];
    if (id is! String || nom is! String || lien is! String) return null;
    final u = Uri.tryParse(lien);
    if (u == null || (u.scheme != 'https' && u.scheme != 'http')) return null;
    return SiteMeteo(
      id: id,
      nom: nom,
      lien: lien,
      choix: choix is num ? choix.toInt() : 0,
      choisi: j['choisi'] == true,
    );
  }

  final String id;
  final String nom;

  /// Adresse à ouvrir, variables remplacées par le serveur.
  final String lien;

  /// Nombre de navigateurs qui l'ont choisi.
  final int choix;

  /// Ouvert par « Météo » pour ce compte (D-346).
  final bool choisi;

  /// Nom du site Web, affiché sous [nom].
  String get hote => Uri.parse(lien).host.replaceFirst(RegExp(r'^www\.'), '');
}
