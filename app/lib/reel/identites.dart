import 'package:flutter/foundation.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:sign_in_with_apple/sign_in_with_apple.dart';

import '../config.dart';

/// Échec de la connexion par Google ou par Apple sur le téléphone, avant
/// tout appel au serveur : raison donnée par le fournisseur, affichée à
/// l'utilisateur et envoyée au journal du serveur (RG-CPT-27).
class EchecFournisseur implements Exception {
  const EchecFournisseur(this.fournisseur, this.code, this.description);

  final String fournisseur; // google, apple
  final String code;
  final String description;

  /// Raison lisible : code du fournisseur, suivi de sa description.
  String get raison => description.isEmpty ? code : '$code : $description';

  @override
  String toString() => 'EchecFournisseur($fournisseur, $raison)';
}

/// Connexion par Google et par Apple (RG-CPT-02, RG-CPT-11) : le téléphone
/// obtient un jeton d'identité, que le serveur vérifie (`POST /v1/sessions`
/// avec `fournisseur` et `jetonIdentite`). Actives seulement avec leurs
/// identifiants clients, donnés à la construction (`lib/config.dart`).
/// Apple sur Android passe par la page d'Apple et le serveur (D-263).
class Identites {
  const Identites();

  bool get google => kGoogleServeur.isNotEmpty && !kIsWeb;

  /// Apple sur iPhone (connexion du système) et sur Android (page d'Apple
  /// dans le navigateur, retour par le serveur, D-263).
  bool get apple =>
      !kIsWeb &&
      switch (defaultTargetPlatform) {
        TargetPlatform.iOS => kAppleConnexion,
        TargetPlatform.android => kAppleService.isNotEmpty,
        _ => false,
      };

  static bool _googlePret = false;

  /// Jeton d'identité Google. Toute erreur de Google, « annulé » compris
  /// (Android le renvoie aussi pour un refus de configuration, juste après
  /// le choix du compte), devient [EchecFournisseur] avec sa raison.
  Future<String?> jetonGoogle() async {
    final g = GoogleSignIn.instance;
    if (!_googlePret) {
      await g.initialize(
        clientId: kGoogleClientIos.isEmpty ? null : kGoogleClientIos,
        serverClientId: kGoogleServeur,
      );
      _googlePret = true;
    }
    try {
      final compte = await g.authenticate();
      final jeton = compte.authentication.idToken;
      if (jeton == null || jeton.isEmpty) {
        throw const EchecFournisseur('google', 'sansJeton', '');
      }
      return jeton;
    } on GoogleSignInException catch (e) {
      throw EchecFournisseur(
        'google',
        e.code.name,
        [e.description, e.details]
            .whereType<Object>()
            .map((x) => '$x')
            .where((x) => x.isNotEmpty)
            .join(' ; '),
      );
    }
  }

  /// Jeton d'identité Apple ; vide si le navigateur abandonne.
  Future<String?> jetonApple() async {
    try {
      final c = await SignInWithApple.getAppleIDCredential(
        scopes: [
          AppleIDAuthorizationScopes.email,
          AppleIDAuthorizationScopes.fullName,
        ],
        // Android : pas de connexion Apple dans le système ; page d'Apple
        // avec le Services ID, retour par le serveur (D-263).
        webAuthenticationOptions:
            defaultTargetPlatform == TargetPlatform.android
            ? WebAuthenticationOptions(
                clientId: kAppleService,
                redirectUri: kAppleRetourAndroid,
              )
            : null,
      );
      return c.identityToken;
    } on SignInWithAppleAuthorizationException catch (e) {
      if (e.code == AuthorizationErrorCode.canceled) return null;
      throw EchecFournisseur('apple', e.code.name, e.message);
    }
  }
}
