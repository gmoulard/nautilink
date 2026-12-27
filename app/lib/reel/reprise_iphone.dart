import 'package:flutter/services.dart';

/// Reprise d'une navigation sur iPhone (RG-IOS-08, RG-NAV-12,
/// D-21dec26-12:33-725), par le canal natif `fr.nautilink/reprise`
/// (`AppDelegate.swift`) : autorisation de localisation « Toujours », suivi
/// des changements de position importants (environ 500 mètres) pendant une
/// navigation, qui fait relancer l'application par iOS après une fermeture
/// ou un redémarrage, et notification qui invite alors à la rouvrir.
class RepriseIPhone {
  const RepriseIPhone();

  static const _canal = MethodChannel('fr.nautilink/reprise');

  /// « toujours », « utilisation », « refusee » ou « inconnue » (pas encore
  /// demandée).
  Future<String> autorisation() async =>
      await _canal.invokeMethod<String>('autorisation') ?? 'inconnue';

  /// Demande « Toujours » (fenêtre d'iOS, qui ne vient qu'après « Pendant
  /// l'utilisation ») et l'autorisation des notifications ; rend
  /// l'autorisation de localisation obtenue.
  Future<String> demanderToujours() async =>
      await _canal.invokeMethod<String>('demanderToujours') ?? 'inconnue';

  /// Début ([actif] vrai) ou fin d'une navigation sur ce téléphone : suivi
  /// des changements de position importants, avec « Toujours » seulement ;
  /// [titre] et [texte] : notification après une relance (langue de
  /// l'application).
  Future<void> suivre(bool actif, {String titre = '', String texte = ''}) =>
      _canal.invokeMethod<void>('suivre', {
        'actif': actif,
        'titre': titre,
        'texte': texte,
      });

  /// Notification du téléphone, sans serveur : question « Est-ce une
  /// navigation longue ? » hors connexion (RG-NAV-85).
  Future<void> notifier(String titre, String texte) =>
      _canal.invokeMethod<void>('notifier', {'titre': titre, 'texte': texte});

  /// Réglages de NautiLink dans l'application Réglages de l'iPhone.
  Future<void> ouvrirReglages() => _canal.invokeMethod<void>('ouvrirReglages');
}
