import 'dart:async';
import 'dart:io' show Platform;

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import 'frequence_gps.dart';

/// Seuils de l'alarme de batterie, en pour cent (RG-NAV-76).
const seuilsBatterie = [30, 20, 10, 5];

/// Seuils franchis en descendant (RG-NAV-76, D-21dec26-13:41-932) : une
/// alarme par seuil, rien à la remontée de la charge. [deja] garde les
/// seuils déjà signalés ; un seuil redevient possible quand la charge
/// repasse 5 points au-dessus (recharge), pas pour un point de variation.
class SeuilsBatterie {
  final deja = <int>{};

  /// Niveau lu ; rend le seuil à signaler (le plus bas franchi), ou null.
  int? lire(int niveau) {
    deja.removeWhere((s) => niveau >= s + 5);
    final franchis = seuilsBatterie
        .where((s) => niveau <= s && !deja.contains(s))
        .toList();
    if (franchis.isEmpty) return null;
    deja.addAll(franchis);
    return franchis.reduce((a, b) => a < b ? a : b);
  }
}

/// Charge de la batterie en pour cent, par le canal `fr.nautilink/batterie`
/// (`MainActivity.kt`, `AppDelegate.swift`) ; null si elle est inconnue.
Future<int?> lireBatterie() async {
  try {
    final n = await const MethodChannel('fr.nautilink/batterie')
        .invokeMethod<int>('niveau');
    return n == null || n < 0 ? null : n;
  } on Object catch (e) {
    debugPrint('Batterie : $e');
    return null;
  }
}

/// Tant qu'un écran lit le GPS souvent ([ecransGpsRapides], RG-NAV-70), la
/// charge est relue toutes les [pas] ; un seuil franchi appelle [alerter]
/// (RG-NAV-76). Application mobile seulement : sans effet dans les essais
/// sauf si [actif] est forcé.
class SurveillanceBatterie {
  SurveillanceBatterie({
    required this.alerter,
    Future<int?> Function()? lire,
    this.pas = const Duration(minutes: 1),
    bool? actif,
  }) : lire = lire ?? lireBatterie,
       actif = actif ?? (!kIsWeb && (Platform.isAndroid || Platform.isIOS));

  final Future<void> Function(int seuil) alerter;
  final Future<int?> Function() lire;
  final Duration pas;
  final bool actif;
  final seuils = SeuilsBatterie();
  Timer? _minuterie;
  bool _alerte = false;

  void demarrer() {
    if (!actif) return;
    ecransGpsRapides.addListener(_changer);
    _changer();
  }

  void arreter() {
    ecransGpsRapides.removeListener(_changer);
    _minuterie?.cancel();
    _minuterie = null;
  }

  void _changer() {
    if (ecransGpsRapides.value > 0) {
      if (_minuterie != null) return;
      _minuterie = Timer.periodic(pas, (_) => verifier());
      unawaited(verifier());
    } else {
      _minuterie?.cancel();
      _minuterie = null;
    }
  }

  /// Une lecture ; une alarme à la fois.
  Future<void> verifier() async {
    if (_alerte || ecransGpsRapides.value == 0) return;
    final n = await lire();
    if (n == null || ecransGpsRapides.value == 0) return;
    final s = seuils.lire(n);
    if (s == null) return;
    _alerte = true;
    try {
      await alerter(n);
    } finally {
      _alerte = false;
    }
  }
}
