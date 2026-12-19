import 'dart:math';

import 'package:flutter/foundation.dart';

/// Serveur très chargé (D-460, RG-NAV-73) : réponses `503` et
/// `429` avec `Retry-After`. Valeurs de l'étude du banc d'essai : 5 s, 15 s,
/// 45 s, au plus 5 minutes, avec une part de hasard.

/// Nombre de nouveaux essais après le premier refus.
const int kEssaisCharge = 3;

/// Plafond d'une attente.
const Duration kPlafondCharge = Duration(minutes: 5);

const List<int> _paliers = [5, 15, 45];

/// Attente avant le nouvel essai numéro [essai] (0 pour le premier) :
/// `Retry-After` (secondes) s'il est donné, sinon 5 s, 15 s, 45 s ; plus 0 à
/// 25 % de hasard, bornée par [kPlafondCharge].
Duration delaiCharge(int essai, int? retryAfter, [Random? hasard]) {
  final base = retryAfter != null && retryAfter > 0
      ? retryAfter
      : _paliers[min(essai, _paliers.length - 1)];
  final gigue = (hasard ?? Random()).nextDouble() * 0.25;
  final ms = (base * 1000 * (1 + gigue)).round();
  final d = Duration(milliseconds: ms);
  return d > kPlafondCharge ? kPlafondCharge : d;
}

/// Valeur de `Retry-After` en secondes (nombre entier ; une date est ignorée).
int? lireRetryAfter(Map<String, String> entetes) {
  for (final e in entetes.entries) {
    if (e.key.toLowerCase() == 'retry-after') {
      return int.tryParse(e.value.trim());
    }
  }
  return null;
}

/// Réponse de surcharge : à attendre puis réessayer.
bool estSurcharge(int statut) => statut == 503 || statut == 429;

/// Secondes restantes avant le nouvel essai, `null` hors attente : affiché en
/// bandeau « Serveur très chargé, nouvel essai dans <durée> ».
final ValueNotifier<int?> attenteServeurCharge = ValueNotifier<int?>(null);
