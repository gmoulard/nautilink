import 'dart:async';

import 'package:flutter/foundation.dart';

import 'frequence_gps.dart';

/// Le seul flux continu du GPS de l'application (RG-NAV-70) : `geolocator`
/// n'en donne qu'un, avec les réglages du premier abonné. La navigation
/// ([navigation]) et les écrans en direct ([ecouter]) le partagent ; il est
/// rouvert quand l'intervalle ou le service de premier plan doit changer,
/// et fermé sans abonné.
class FluxGps<T> {
  FluxGps(this.ouvrir);

  /// Ouvre le flux du GPS : une position toutes les [pas], avec le service
  /// de premier plan si [premierPlan] (navigation en cours).
  final Stream<T> Function({required Duration pas, required bool premierPlan})
  ouvrir;

  final _navigation = <StreamController<T>, Duration>{};
  final _ecrans = <StreamController<T>>{};
  StreamSubscription<T>? _abonnement;
  (Duration, bool)? _reglage;
  Future<void> _suite = Future.value();
  bool _ecoute = false;

  /// Positions de la navigation, à la fréquence [frequence] au moins.
  Stream<T> navigation(Duration frequence) =>
      _flux((c) => _navigation[c] = frequence, _navigation.remove);

  /// Positions pour l'affichage en direct : une par [pasGpsRapide] tant
  /// qu'un écran le demande ([ecransGpsRapides]) ; sinon, seulement celles
  /// que la navigation reçoit déjà.
  Stream<T> ecouter() => _flux(_ecrans.add, _ecrans.remove);

  Stream<T> _flux(
    void Function(StreamController<T>) ajouter,
    void Function(StreamController<T>) retirer,
  ) {
    late final StreamController<T> c;
    c = StreamController<T>(
      onListen: () {
        ajouter(c);
        if (!_ecoute) {
          _ecoute = true;
          ecransGpsRapides.addListener(_regler);
        }
        _regler();
      },
      onCancel: () {
        retirer(c);
        if (_navigation.isEmpty && _ecrans.isEmpty && _ecoute) {
          _ecoute = false;
          ecransGpsRapides.removeListener(_regler);
        }
        return _regler();
      },
    );
    return c.stream;
  }

  (Duration, bool)? _voulu() {
    final rapide = _ecrans.isNotEmpty && ecransGpsRapides.value > 0;
    if (_navigation.isEmpty) return rapide ? (pasGpsRapide, false) : null;
    final lent = _navigation.values.reduce((a, b) => a < b ? a : b);
    return (rapide ? pasGpsRapide : lent, true);
  }

  Future<void> _regler() => _suite = _suite.then((_) async {
    final voulu = _voulu();
    if (voulu == _reglage) return;
    _reglage = voulu;
    // Fermé avant d'en ouvrir un autre : sinon `geolocator` rendrait
    // l'ancien, avec ses réglages.
    await _abonnement?.cancel();
    _abonnement = null;
    if (voulu == null) return;
    try {
      _abonnement = ouvrir(pas: voulu.$1, premierPlan: voulu.$2).listen(
        (p) {
          for (final c in [..._navigation.keys, ..._ecrans]) {
            c.add(p);
          }
        },
        onError: (Object e) {
          for (final c in _navigation.keys) {
            c.addError(e);
          }
        },
      );
    } catch (e) {
      debugPrint('Flux du GPS : $e');
      _reglage = null;
    }
  });
}
