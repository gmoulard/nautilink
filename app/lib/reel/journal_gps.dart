import 'dart:async';

import 'package:flutter/foundation.dart';

import '../depot/depot.dart';
import 'base_locale.dart';

/// Journal des mesures du GPS de la navigation en cours (RG-NAV-67, D-443) :
/// toutes les mesures reçues pendant la navigation, écran ouvert ou non,
/// gardées sur le téléphone (relues après un redémarrage de l'application)
/// et jamais envoyées. « Vitesse & cap » et « Polaire en direct » en
/// refont leurs historiques à l'ouverture ; « Carte » en trace le trajet
/// (RG-NAV-68). Le journal repart de zéro seulement quand une autre
/// navigation commence.
class JournalGps extends ChangeNotifier {
  JournalGps({
    required this.base,
    required this.positions,
    this.pasEcriture = const Duration(seconds: 30),
  });

  final BaseLocale base;
  final SourcePosition positions;

  /// Intervalle d'écriture du journal sur le téléphone, d'après l'heure des
  /// mesures.
  final Duration pasEcriture;

  static const cle = 'journal_gps';

  String? _id;
  final _mesures = <MesureVitesse>[];
  StreamSubscription<MesureVitesse>? _abonnement;
  DateTime? _ecritLe;
  bool _modifie = false;
  bool _ferme = false;
  Future<void> _suite = Future.value();

  /// Navigation du journal.
  String? get navigationId => _id;

  /// Mesures de la navigation [id], dans l'ordre ; vide pour une autre.
  List<MesureVitesse> pour(String? id) =>
      id != null && id == _id ? List.unmodifiable(_mesures) : const [];

  /// Suit la navigation en cours [id] (vide : aucune) : une autre navigation
  /// vide le journal ; sans navigation, l'écoute s'arrête et le journal reste
  /// jusqu'à la suivante.
  Future<void> suivre(String? id) => _suite = _suite.then((_) => _suivre(id));

  Future<void> _suivre(String? id) async {
    if (_ferme) return;
    if (id == null) {
      await _arreter();
      return;
    }
    if (id != _id) {
      await _arreter();
      _id = id;
      _mesures.clear();
      final lu = (await base.lireCopie(cle))?.valeur;
      if (lu is Map && lu['id'] == id) {
        _mesures.addAll(_lire(lu['mesures']));
      } else {
        _modifie = true;
        await garder();
      }
      if (_ferme) return;
      notifyListeners();
    }
    _abonnement ??= positions.mesuresVitesse().listen(ajouter);
  }

  /// Ajoute une mesure ; une mesure pas plus récente que la dernière est
  /// déjà connue.
  void ajouter(MesureVitesse m) {
    if (_id == null || _ferme) return;
    if (_mesures.isNotEmpty && !m.heure.isAfter(_mesures.last.heure)) return;
    _mesures.add(m);
    _modifie = true;
    final ecrit = _ecritLe;
    if (ecrit == null || m.heure.difference(ecrit) >= pasEcriture) {
      _ecritLe = m.heure;
      unawaited(garder());
    }
    notifyListeners();
  }

  /// Écrit le journal sur le téléphone s'il a changé.
  Future<void> garder() async {
    if (!_modifie || _id == null) return;
    _modifie = false;
    await base.ecrireCopie(cle, {
      'id': _id,
      'mesures': [
        for (final m in _mesures)
          [
            m.heure.millisecondsSinceEpoch,
            m.metresParSeconde,
            m.degres,
            m.latitude,
            m.longitude,
            m.precisionMetres,
            m.precisionVitesse,
          ],
      ],
    }, DateTime.now());
  }

  static List<MesureVitesse> _lire(Object? brut) {
    double? d(Object? v) => (v as num?)?.toDouble();
    return [
      if (brut is List)
        for (final l in brut)
          if (l is List && l.length >= 7 && l[0] is int)
            MesureVitesse(
              heure: DateTime.fromMillisecondsSinceEpoch(l[0] as int),
              metresParSeconde: d(l[1]) ?? -1,
              degres: d(l[2]) ?? -1,
              latitude: d(l[3]),
              longitude: d(l[4]),
              precisionMetres: d(l[5]),
              precisionVitesse: d(l[6]),
            ),
    ];
  }

  Future<void> _arreter() async {
    await _abonnement?.cancel();
    _abonnement = null;
    await garder();
  }

  @override
  void dispose() {
    _ferme = true;
    unawaited(_abonnement?.cancel());
    super.dispose();
  }
}

/// Rejoue [mesures] seconde par seconde jusqu'à [fin] : [ajouter] reçoit
/// chaque mesure, puis [chaqueSeconde] chaque seconde ronde à partir de
/// [depuis] (la première mesure s'il est vide), comme la minuterie des
/// écrans (RG-NAV-67).
void rejouerMesures(
  List<MesureVitesse> mesures,
  DateTime fin, {
  required void Function(MesureVitesse) ajouter,
  required void Function(DateTime) chaqueSeconde,
  DateTime? depuis,
  Duration pas = const Duration(seconds: 1),
}) {
  if (mesures.isEmpty) return;
  var i = 0;
  var t = mesures.first.heure;
  if (depuis != null && depuis.isAfter(t)) t = depuis;
  while (t.isBefore(fin)) {
    while (i < mesures.length && !mesures[i].heure.isAfter(t)) {
      ajouter(mesures[i++]);
    }
    chaqueSeconde(t);
    t = t.add(pas);
  }
  while (i < mesures.length) {
    ajouter(mesures[i++]);
  }
}
