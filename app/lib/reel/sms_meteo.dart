import 'dart:async';

import 'package:flutter/foundation.dart';

import 'api.dart';
import 'base_locale.dart';
import 'conduite.dart';
import 'sms.dart';
import 'sms_navigation.dart';

/// SMS météo du début attendu pour une navigation démarrée sur ce téléphone
/// (RG-SMS-10) : destinataires du SMS de début, gardés au démarrage.
class AttenteMeteo {
  const AttenteMeteo({
    required this.navigationId,
    required this.bateauNom,
    required this.destinataires,
  });

  final String navigationId;
  final String bateauNom;
  final List<DestinataireSms> destinataires;

  Map<String, Object?> versJson() => {
    'navigationId': navigationId,
    'bateauNom': bateauNom,
    'destinataires': [
      for (final d in destinataires)
        {'numero': d.numero, 'contactId': ?d.contactId},
    ],
  };

  static AttenteMeteo? depuisJson(Object? j) {
    if (j is! Map || j['navigationId'] is! String) return null;
    return AttenteMeteo(
      navigationId: j['navigationId'] as String,
      bateauNom: (j['bateauNom'] as String?) ?? '',
      destinataires: [
        for (final d in (j['destinataires'] as List?) ?? const [])
          if (d is Map && d['numero'] is String)
            DestinataireSms(
              d['numero'] as String,
              contactId: d['contactId'] as String?,
            ),
      ],
    );
  }
}

/// SMS météo du début (RG-SMS-10, D-198) : au démarrage, la navigation est
/// gardée sur le téléphone (elle survit à une fermeture de l'application et
/// à la fin de la navigation) ; à chaque relecture du serveur, et toutes les
/// [pas] tant qu'il en reste, le téléphone lit la navigation
/// (`GET /v1/navigations/{id}`). Dès que la météo du départ y est, le SMS
/// part, sans limite de temps, puis l'attente est retirée ; « Météo
/// indisponible » : rien, attente retirée. Attente retirée aussi quand le
/// serveur ne relèvera plus la météo : navigation sans météo commencée
/// depuis plus de [fenetreReleve] (le serveur ne relève que les
/// navigations commencées depuis moins de 2 heures, RG-NAV-38), ou
/// navigation introuvable alors que son démarrage n'est plus dans la file.
class SmsMeteoDebut {
  SmsMeteoDebut({
    required this.base,
    required this.sms,
    required this.lire,
    required this.demarrageEnFile,
    DateTime Function()? maintenant,
    this.pas,
  }) : _maintenant = maintenant ?? DateTime.now;

  final BaseLocale base;
  final SmsNavigation sms;

  /// Lecture de la navigation sur le serveur ; lève [ErreurApi].
  final Future<Map<String, Object?>> Function(String navigationId) lire;

  /// Vrai tant que le démarrage de la navigation attend dans la file.
  final Future<bool> Function(String navigationId) demarrageEnFile;
  final DateTime Function() _maintenant;

  /// Intervalle des lectures tant qu'une météo est attendue ; vide : pas de
  /// minuterie (essais).
  final Duration? pas;

  static const fenetreReleve = Duration(hours: 3);
  static const _cle = 'sms_meteo_debut';

  List<AttenteMeteo>? _attentes;
  Timer? _minuterie;
  bool _enCours = false;

  Future<List<AttenteMeteo>> _lire() async => _attentes ??= [
    for (final j in ((await base.lireCopie(_cle))?.valeur as List?) ?? const [])
      ?AttenteMeteo.depuisJson(j),
  ];

  Future<void> _garder(List<AttenteMeteo> l) async {
    await base.ecrireCopie(_cle, [
      for (final a in l) a.versJson(),
    ], _maintenant());
    if (l.isEmpty) {
      _minuterie?.cancel();
      _minuterie = null;
    } else if (pas != null && _minuterie == null) {
      _minuterie = Timer.periodic(pas!, (_) => unawaited(verifier()));
    }
  }

  /// Navigations dont la météo du début est attendue.
  Future<List<AttenteMeteo>> attentes() async =>
      List.unmodifiable(await _lire());

  /// Au démarrage d'une navigation sur Android, après le SMS de début : ses
  /// destinataires (amis si le type « Début » est prévu, et le navigateur en
  /// copie, RG-SMS-02, RG-SMS-08) recevront le SMS météo ; aucun sans ami.
  Future<void> attendre(
    NavigationLocale n,
    List<DestinataireSms> destinataires,
  ) async {
    if (!sms.disponible ||
        !sms.canal.propose('meteo') ||
        n.rejointe ||
        destinataires.isEmpty) {
      return;
    }
    final l = await _lire();
    l.removeWhere((a) => a.navigationId == n.id);
    l.add(
      AttenteMeteo(
        navigationId: n.id,
        bateauNom: n.bateauNom,
        destinataires: destinataires,
      ),
    );
    await _garder(l);
  }

  /// Lit chaque navigation attendue et envoie le SMS météo dès que la
  /// météo du départ est relevée.
  Future<void> verifier() async {
    if (_enCours) return;
    _enCours = true;
    try {
      final l = await _lire();
      if (l.isEmpty) return;
      for (final a in [...l]) {
        if (!await _traiter(a)) continue;
        l.remove(a);
        await _garder(l);
      }
      if (_minuterie == null && l.isNotEmpty) await _garder(l);
    } finally {
      _enCours = false;
    }
  }

  /// Vrai quand l'attente est terminée.
  Future<bool> _traiter(AttenteMeteo a) async {
    final Map<String, Object?> n;
    try {
      n = await lire(a.navigationId);
    } on ErreurApi catch (e) {
      return e.statut == 404 && !await demarrageEnFile(a.navigationId);
    } catch (e) {
      debugPrint('Météo du début ${a.navigationId} : $e');
      return false;
    }
    final m = n['meteoDepart'];
    if (m is Map) {
      final meteo = m.cast<String, Object?>();
      if (avecMeteo(meteo)) {
        final i = await sms.meteoDebut(
          a.navigationId,
          a.bateauNom,
          a.destinataires,
          meteo,
        );
        debugPrint('SMS météo du début ${a.navigationId} : $i');
      }
      return true;
    }
    final debut = DateTime.tryParse('${n['debut']}');
    return debut != null && _maintenant().difference(debut) > fenetreReleve;
  }

  /// Fermeture du dépôt ou déconnexion (base locale effacée) : attentes
  /// oubliées, relues dans la base à la prochaine vérification.
  void fermer() {
    _minuterie?.cancel();
    _minuterie = null;
    _attentes = null;
  }
}
