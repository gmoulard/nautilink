import 'package:flutter/services.dart';

/// Réglages du téléphone Android, par le canal natif `fr.nautilink/telephone`
/// (`MainActivity.kt`) : exclusion de l'optimisation de la batterie et marque
/// du téléphone (RG-GPS-05), autorisation des notifications (Android 13 et
/// plus : notification du service de localisation et de la navigation).
class TelephoneAndroid {
  const TelephoneAndroid();

  static const _canal = MethodChannel('fr.nautilink/telephone');

  Future<bool> batterieExclue() async =>
      await _canal.invokeMethod<bool>('batterieExclue') ?? false;

  /// Ouvre la demande d'exclusion de l'optimisation de la batterie.
  Future<bool> demanderExclusionBatterie() async =>
      await _canal.invokeMethod<bool>('demanderExclusionBatterie') ?? false;

  /// Marque du téléphone, en minuscules (« samsung », « xiaomi »…).
  Future<String> fabricant() async =>
      (await _canal.invokeMethod<String>('fabricant') ?? '').toLowerCase();

  /// Code MCC+MNC de la carte SIM des SMS (RG-AND-07, « 20801 » pour
  /// Orange), sans autorisation : vide sans carte SIM ou sans réseau.
  Future<String> operateurSim() async =>
      await _canal.invokeMethod<String>('operateurSim') ?? '';

  Future<bool> notificationsAutorisees() async =>
      await _canal.invokeMethod<bool>('notificationsAutorisees') ?? true;

  Future<bool> demanderNotifications() async =>
      await _canal.invokeMethod<bool>('demanderNotifications') ?? false;

  /// Notification du téléphone, sans serveur : question « Est-ce une
  /// navigation longue ? » hors connexion (RG-NAV-85).
  Future<void> notifier(String titre, String texte) =>
      _canal.invokeMethod<void>('notifier', {'titre': titre, 'texte': texte});
}

/// Marque dont les réglages propres peuvent couper l'enregistrement des
/// positions écran éteint (RG-GPS-05, étude GPS en arrière-plan § 3) :
/// `samsung`, `xiaomi`, sinon vide (texte général).
String? marqueBatterie(String fabricant) {
  if (fabricant.contains('samsung')) return 'samsung';
  for (final m in const ['xiaomi', 'redmi', 'poco']) {
    if (fabricant.contains(m)) return 'xiaomi';
  }
  return null;
}
