import 'dart:async';

import 'package:flutter/foundation.dart';

/// Fréquence des mesures du GPS dans l'application (RG-NAV-70, D-447) :
/// toutes les [pasGpsRapide] tant qu'un écran « Vitesse & cap »,
/// « Polaire en direct » ou « Carte » (cap) est ouvert, toutes les
/// [pasGpsLent] sinon. Sans effet sur la fréquence d'envoi des positions
/// de la navigation au serveur, qui suit son propre flux.
const pasGpsRapide = Duration(seconds: 5);
const pasGpsLent = Duration(minutes: 5);

/// Nombre d'écrans ouverts qui demandent les mesures rapides.
final ecransGpsRapides = ValueNotifier<int>(0);

/// Intervalle courant entre deux mesures.
Duration pasGps() => ecransGpsRapides.value > 0 ? pasGpsRapide : pasGpsLent;

/// Attend la prochaine mesure, [pasGps] après [derniere] ; l'ouverture ou
/// la fermeture d'un écran rapide recalcule l'attente aussitôt.
Future<void> attendreMesureGps(
  DateTime derniere, {
  DateTime Function()? maintenant,
}) async {
  final now = maintenant ?? DateTime.now;
  while (true) {
    final reste = derniere.add(pasGps()).difference(now());
    if (reste <= Duration.zero) return;
    final fin = Completer<void>();
    void reveil() {
      if (!fin.isCompleted) fin.complete();
    }

    ecransGpsRapides.addListener(reveil);
    final t = Timer(reste, reveil);
    await fin.future;
    t.cancel();
    ecransGpsRapides.removeListener(reveil);
  }
}
