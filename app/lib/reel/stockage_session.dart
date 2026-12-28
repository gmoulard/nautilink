import 'dart:convert';
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:uuid/uuid.dart';

/// Jetons de la session et identifiant du téléphone, gardés dans les
/// préférences de l'application (RG-CPT-12, D-116) ; sur Android, les jetons
/// sont dans le Keystore, lus en mémoire à l'ouverture (D-432).
///
/// Sur iPhone, les jetons sont aussi gardés dans le trousseau, qui survit à
/// la désinstallation : réinstaller l'application retrouve le compte par
/// défaut (RG-CPT-19).
class StockageSession {
  StockageSession(this._p, {this.trousseau, this.coffre, this.keystore});

  static Future<StockageSession> ouvrir() async {
    final s = StockageSession(
      await SharedPreferences.getInstance(),
      trousseau: !kIsWeb && defaultTargetPlatform == TargetPlatform.iOS
          ? TrousseauIphone()
          : null,
      coffre: kIsWeb ? null : CoffreTelephone(),
      keystore: !kIsWeb && defaultTargetPlatform == TargetPlatform.android
          ? CoffreTelephone()
          : null,
    );
    await s.chargerDuKeystore();
    await s.retrouverDuTrousseau();
    return s;
  }

  final SharedPreferences _p;

  /// Trousseau de l'iPhone ; vide ailleurs.
  final Trousseau? trousseau;

  /// Keystore d'Android ou trousseau de l'iPhone, pour le secret du
  /// téléphone ; vide sur le Web.
  final Trousseau? coffre;

  /// Keystore d'Android, pour les jetons (D-432) ; vide ailleurs.
  final Trousseau? keystore;

  static const _clesJetons = [
    _acces,
    _renouvellement,
    _pdAcces,
    _pdRenouvellement,
  ];

  /// Vrai une fois le Keystore lu ; sinon, les jetons restent dans les
  /// préférences.
  bool _keystoreActif = false;

  /// Jetons lus du Keystore, gardés en mémoire.
  final Map<String, String> _memoire = {};

  /// Lit les jetons du Keystore ; ceux qu'une version précédente avait
  /// laissés dans les préférences y passent, puis en sont retirés (session
  /// reprise après la mise à jour).
  Future<void> chargerDuKeystore() async {
    final k = keystore;
    if (k == null) return;
    try {
      await k.lire(_acces);
    } catch (e) {
      debugPrint('Keystore indisponible, préférences : $e');
      return;
    }
    _keystoreActif = true;
    for (final cle in _clesJetons) {
      try {
        final ancien = _p.getString(cle);
        if (ancien != null) {
          await k.ecrire(cle, ancien);
          await _p.remove(cle);
        }
        final v = await k.lire(cle);
        if (v != null) _memoire[cle] = v;
      } catch (e) {
        debugPrint('Keystore : $e');
      }
    }
  }

  String? _jeton(String cle) =>
      _keystoreActif ? _memoire[cle] : _p.getString(cle);

  Future<void> _garderJeton(String cle, String? v) async {
    final k = keystore;
    if (k == null || !_keystoreActif) {
      v == null ? await _p.remove(cle) : await _p.setString(cle, v);
      return;
    }
    v == null ? _memoire.remove(cle) : _memoire[cle] = v;
    try {
      await k.ecrire(cle, v);
    } catch (e) {
      debugPrint('Keystore : $e');
    }
  }

  /// Jetons du trousseau remis dans les préférences, après une réinstallation.
  Future<void> retrouverDuTrousseau() async {
    final t = trousseau;
    if (t == null) return;
    if (!ouverte) {
      try {
        final a = await t.lire(_acces), r = await t.lire(_renouvellement);
        if (a != null && r != null) {
          await _p.setString(_acces, a);
          await _p.setString(_renouvellement, r);
          final c = await t.lire(_compte);
          if (c != null) await _p.setString(_compte, c);
        }
      } catch (e) {
        debugPrint('Trousseau : $e');
      }
    }
    await _retrouverParDefautDuTrousseau(t);
  }

  Future<void> _retrouverParDefautDuTrousseau(Trousseau t) async {
    if (parDefautGarde) return;
    try {
      final a = await t.lire(_pdAcces), r = await t.lire(_pdRenouvellement);
      final c = await t.lire(_pdCompte);
      if (a == null || r == null || c == null) return;
      await _p.setString(_pdAcces, a);
      await _p.setString(_pdRenouvellement, r);
      await _p.setString(_pdCompte, c);
    } catch (e) {
      debugPrint('Trousseau : $e');
    }
  }

  Future<void> _versTrousseau(String cle, String? valeur) async {
    final t = trousseau;
    if (t == null) return;
    try {
      await t.ecrire(cle, valeur);
    } catch (e) {
      debugPrint('Trousseau : $e');
    }
  }

  /// Compte par défaut à créer au retour du réseau : l'avertissement a été
  /// accepté au premier lancement sans Internet (RG-CPT-18, D-266).
  static const _parDefautAttendu = 'nautilink.compteParDefautAttendu';
  bool get compteParDefautAttendu => _p.getBool(_parDefautAttendu) ?? false;
  Future<void> attendreCompteParDefaut(bool v) async {
    if (v) {
      await _p.setBool(_parDefautAttendu, true);
    } else {
      await _p.remove(_parDefautAttendu);
      await _p.remove(_bateauParDefaut);
    }
  }

  /// Identifiant du bateau « Mon bateau » tiré par le téléphone au premier
  /// lancement, repris par le serveur à la création du compte (D-267).
  static const _bateauParDefaut = 'nautilink.bateauParDefautId';
  String? get bateauParDefautId => _p.getString(_bateauParDefaut);
  Future<String> tirerBateauParDefaut() async {
    final id = bateauParDefautId;
    if (id != null) return id;
    final nouveau = const Uuid().v4();
    await _p.setString(_bateauParDefaut, nouveau);
    return nouveau;
  }

  static const _acces = 'nautilink.jetonAcces';
  static const _renouvellement = 'nautilink.jetonRenouvellement';
  static const _expire = 'nautilink.sessionExpireLe';
  static const _appareil = 'nautilink.appareilId';
  static const _compte = 'nautilink.compteEmail';

  String? get jetonAcces => _jeton(_acces);
  String? get jetonRenouvellement => _jeton(_renouvellement);
  bool get ouverte => jetonAcces != null && jetonRenouvellement != null;

  /// Adresse du dernier compte connecté sur ce téléphone (changement de compte : D-133).
  String? get compteEmail => _p.getString(_compte);
  Future<void> retenirCompte(String email) async {
    await _p.setString(_compte, email);
    await _versTrousseau(_compte, email);
  }

  Future<void> oublierCompte() async {
    await _p.remove(_compte);
    await _versTrousseau(_compte, null);
  }

  /// Enregistre une réponse `Session` du serveur.
  Future<void> enregistrer(Map<String, Object?> session) async {
    final a = session['jetonAcces'], r = session['jetonRenouvellement'];
    if (a is! String || r is! String) {
      throw const FormatException('Session sans jetons');
    }
    await _garderJeton(_acces, a);
    await _garderJeton(_renouvellement, r);
    await _versTrousseau(_acces, a);
    await _versTrousseau(_renouvellement, r);
    final e = session['expireLe'];
    if (e is String) await _p.setString(_expire, e);
  }

  /// Oublie les jetons ; l'identifiant du téléphone et la file d'attente restent (RG-CPT-08).
  Future<void> effacer() async {
    await _garderJeton(_acces, null);
    await _garderJeton(_renouvellement, null);
    await _p.remove(_expire);
    await _versTrousseau(_acces, null);
    await _versTrousseau(_renouvellement, null);
  }

  // Compte par défaut gardé de côté (RG-CPT-23, D-289) : un seul par
  // téléphone, repris à la déconnexion de l'autre compte.
  static const _pdAcces = 'nautilink.parDefaut.jetonAcces';
  static const _pdRenouvellement = 'nautilink.parDefaut.jetonRenouvellement';
  static const _pdCompte = 'nautilink.parDefaut.compte';

  /// Vrai quand un compte par défaut est gardé de côté sur ce téléphone.
  bool get parDefautGarde =>
      _jeton(_pdAcces) != null &&
      _jeton(_pdRenouvellement) != null &&
      _p.getString(_pdCompte) != null;

  /// Jeton d'accès du compte par défaut gardé de côté.
  String? get jetonParDefautGarde => _jeton(_pdAcces);

  /// Garde de côté la session ouverte, celle du compte par défaut, avant la
  /// connexion à un autre compte.
  Future<void> garderParDefaut() async {
    final a = jetonAcces, r = jetonRenouvellement, c = compteEmail;
    if (a == null || r == null || c == null) return;
    for (final (cle, v) in [
      (_pdAcces, a),
      (_pdRenouvellement, r),
      (_pdCompte, c),
    ]) {
      cle == _pdCompte
          ? await _p.setString(cle, v)
          : await _garderJeton(cle, v);
      await _versTrousseau(cle, v);
    }
  }

  /// Reprend le compte par défaut gardé de côté comme session ouverte ;
  /// rend son compte (`par-defaut:<libellé>`), ou null s'il n'y en a pas.
  /// Il cesse d'être gardé de côté : il est la session.
  Future<String?> reprendreParDefaut() async {
    final a = _jeton(_pdAcces), r = _jeton(_pdRenouvellement);
    final c = _p.getString(_pdCompte);
    if (a == null || r == null || c == null) return null;
    await enregistrer({'jetonAcces': a, 'jetonRenouvellement': r});
    await _p.remove(_expire);
    await oublierParDefaut();
    return c;
  }

  /// Oublie le compte par défaut gardé de côté (fusionné, ou disparu).
  Future<void> oublierParDefaut() async {
    for (final cle in [_pdAcces, _pdRenouvellement, _pdCompte]) {
      cle == _pdCompte ? await _p.remove(cle) : await _garderJeton(cle, null);
      await _versTrousseau(cle, null);
    }
  }

  static const _rappel = 'nautilink.rappelPremiereNavigationVu';
  static const _personnes = 'nautilink.personnesABord';

  /// Rappel affiché avant la première navigation sur ce téléphone (RG-NAV-23).
  bool get rappelPremiereNavigationVu => _p.getBool(_rappel) ?? false;
  Future<void> voirRappelPremiereNavigation() => _p.setBool(_rappel, true);

  /// Nombre de personnes à bord de la navigation précédente, 1 la première
  /// fois (RG-NAV-27).
  int get dernierNombrePersonnes => _p.getInt(_personnes) ?? 1;
  Future<void> retenirNombrePersonnes(int n) => _p.setInt(_personnes, n);

  /// Navigation en cours sur ce téléphone, lue après un redémarrage par
  /// `RedemarrageRecepteur.kt` (« flutter.navigation_en_cours », RG-NAV-12).
  static const _navigationEnCours = 'navigation_en_cours';
  bool get navigationEnCours => _p.getBool(_navigationEnCours) ?? false;
  Future<void> marquerNavigationEnCours(bool v) async {
    if (navigationEnCours != v) await _p.setBool(_navigationEnCours, v);
  }

  /// Exclusion de l'optimisation de la batterie déjà proposée, au premier
  /// démarrage d'une navigation (RG-GPS-05).
  static const _batterie = 'nautilink.batterieProposee';
  bool get batterieProposee => _p.getBool(_batterie) ?? false;
  Future<void> proposerBatterie() => _p.setBool(_batterie, true);

  /// iPhone : autorisation « Toujours » déjà demandée, au premier
  /// « Démarrer navigation » réussi (RG-IOS-08, D-21dec26-12:33-725).
  static const _toujours = 'nautilink.toujoursPropose';
  bool get toujoursPropose => _p.getBool(_toujours) ?? false;
  Future<void> proposerToujours() => _p.setBool(_toujours, true);

  /// Langue choisie dans les paramètres ; vide : langue du téléphone (RG-PRM-03).
  static const _langue = 'nautilink.langue';
  String? get langue => _p.getString(_langue);
  Future<void> choisirLangue(String? l) =>
      l == null ? _p.remove(_langue) : _p.setString(_langue, l);

  /// Unité de la vitesse dans « Vitesse & cap » (RG-NAV-47), gardée sur le
  /// téléphone seulement ; vide : les nœuds.
  static const _uniteVitesse = 'nautilink.uniteVitesse';
  String? get uniteVitesse => _p.getString(_uniteVitesse);
  Future<void> choisirUniteVitesse(String code) =>
      _p.setString(_uniteVitesse, code);

  /// Taille maximale du cache des fonds de carte, en Mo (RG-PRM-13), gardée
  /// sur le téléphone seulement ; vide : 500 Mo.
  static const _cacheCarte = 'nautilink.cacheCarteMo';
  int? get cacheCarteMo => _p.getInt(_cacheCarte);
  Future<void> choisirCacheCarteMo(int mo) => _p.setInt(_cacheCarte, mo);

  /// « Réseau de mon téléphone » (RG-PRM-10, D-379) : `orange`, `sfr`,
  /// `bouygues`, `free` ou vide (« Je ne sais pas ») ; absent tant que rien
  /// n'est réglé ni détecté. Gardé aussi sur le serveur, pour ce téléphone ;
  /// [reseauEnvoye] est faux tant que le réglage n'est pas parti (hors
  /// connexion, RG-COM-04).
  static const _reseauTelephone = 'nautilink.reseauTelephone';
  static const _reseauEnvoye = 'nautilink.reseauTelephoneEnvoye';
  String? get reseauTelephone => _p.getString(_reseauTelephone);
  bool get reseauEnvoye => _p.getBool(_reseauEnvoye) ?? true;
  Future<void> choisirReseauTelephone(String code) async {
    await _p.setString(_reseauTelephone, code);
    await _p.setBool(_reseauEnvoye, false);
  }

  Future<void> reseauTelephoneEnvoye() => _p.setBool(_reseauEnvoye, true);

  /// Trimestre des cartes de l'Arcep, lu avec la couverture (« 2026 T2 »),
  /// gardé pour la mention « Source : Arcep, Mon réseau mobile, … » des
  /// cartes sans réseau (RG-NAV-58).
  static const _trimestreCouverture = 'nautilink.trimestreCouverture';
  String? get trimestreCouverture => _p.getString(_trimestreCouverture);
  Future<void> retenirTrimestreCouverture(String t) =>
      _p.setString(_trimestreCouverture, t);

  /// Identifiant du téléphone (`PUT /v1/appareils/{id}`), tiré au hasard à
  /// la première ouverture puis gardé.
  Future<String> appareilId() async {
    final id = _p.getString(_appareil);
    if (id != null) return id;
    final nouveau = const Uuid().v4();
    await _p.setString(_appareil, nouveau);
    return nouveau;
  }

  /// Identifiant neuf après le refus de [refuse] (téléphone resté à un autre
  /// compte sans secret, RG-BAT-04) ; l'identifiant déjà changé est gardé.
  Future<String> renouvelerAppareilId(String refuse) async {
    if (_p.getString(_appareil) == refuse) await _p.remove(_appareil);
    return appareilId();
  }

  /// Secret du téléphone (note de sécurité du 2026-12-18, TODO-5.119) : tiré
  /// au premier lancement, gardé dans le coffre, envoyé seulement à
  /// l'enregistrement du téléphone ; jamais affiché ni journalisé. `null`
  /// sans coffre ou si le coffre ne répond pas.
  static const _secret = 'nautilink.secretAppareil';
  Future<String?> secretAppareil() async {
    final c = coffre;
    if (c == null) return null;
    try {
      final s = await c.lire(_secret);
      if (s != null && s.isNotEmpty) return s;
      final r = Random.secure();
      final nouveau = base64Url
          .encode(List<int>.generate(32, (_) => r.nextInt(256)))
          .replaceAll('=', '');
      await c.ecrire(_secret, nouveau);
      return nouveau;
    } catch (_) {
      return null;
    }
  }
}

/// Coffre de l'appareil pour les jetons (trousseau de l'iPhone).
abstract class Trousseau {
  Future<String?> lire(String cle);

  /// `null` efface.
  Future<void> ecrire(String cle, String? valeur);
}

class TrousseauIphone implements Trousseau {
  static const _s = FlutterSecureStorage(
    iOptions: IOSOptions(accessibility: KeychainAccessibility.first_unlock),
  );

  @override
  Future<String?> lire(String cle) => _s.read(key: cle);

  @override
  Future<void> ecrire(String cle, String? valeur) =>
      valeur == null ? _s.delete(key: cle) : _s.write(key: cle, value: valeur);
}

/// Coffre du téléphone : Keystore d'Android, trousseau de l'iPhone.
class CoffreTelephone implements Trousseau {
  static const _s = FlutterSecureStorage(
    iOptions: IOSOptions(accessibility: KeychainAccessibility.first_unlock),
  );

  @override
  Future<String?> lire(String cle) => _s.read(key: cle);

  @override
  Future<void> ecrire(String cle, String? valeur) =>
      valeur == null ? _s.delete(key: cle) : _s.write(key: cle, value: valeur);
}
