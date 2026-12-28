import 'dart:async';
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:sensors_plus/sensors_plus.dart';

import '../depot/depot.dart';
import 'filtre_vitesse.dart';

/// Une mesure de la boussole : cap magnétique du téléphone, en degrés, et
/// verticale (accéléromètre) dans les axes du téléphone.
class MesureBoussole {
  const MesureBoussole(this.heure, this.cap, this.verticale);
  final DateTime heure;
  final double cap;
  final (double, double, double) verticale;
}

/// Mention sous le cap (RG-NAV-90) : aucune quand le cap est la route du GPS.
enum MentionCap { aucune, compas, nonRecale }

/// Cap affiché et sa mention.
typedef CapAffiche = ({double? degres, MentionCap mention});

/// Écart signé de [a] à [b], de −180° à 180°.
double ecartAngles(double a, double b) {
  final d = ((a - b) % 360 + 360) % 360;
  return d > 180 ? d - 360 : d;
}

(double, double, double) _unite((double, double, double) v) {
  final n = sqrt(v.$1 * v.$1 + v.$2 * v.$2 + v.$3 * v.$3);
  return n == 0 ? (0, 0, 0) : (v.$1 / n, v.$2 / n, v.$3 / n);
}

(double, double, double) _croix(
  (double, double, double) a,
  (double, double, double) b,
) => (
  a.$2 * b.$3 - a.$3 * b.$2,
  a.$3 * b.$1 - a.$1 * b.$3,
  a.$1 * b.$2 - a.$2 * b.$1,
);

/// Cap magnétique compensé de l'inclinaison, d'après la verticale [haut]
/// (accéléromètre) et le champ magnétique [champ], dans les axes du téléphone
/// (x à droite, y en haut, z hors de l'écran). La direction visée est le haut
/// du téléphone posé à plat, son dos quand il est debout (Q ouverte). Vide
/// quand la mesure ne permet pas de calculer.
double? capMagnetique(
  (double, double, double) haut,
  (double, double, double) champ,
) {
  final u = _unite(haut);
  final est = _croix(_unite(champ), u);
  if (sqrt(est.$1 * est.$1 + est.$2 * est.$2 + est.$3 * est.$3) < 0.05) {
    return null;
  }
  final e = _unite(est);
  final n = _croix(u, e);
  final avant = (0.0, 1 - u.$1.abs(), -1.0);
  double scalaire((double, double, double) v) =>
      avant.$1 * v.$1 + avant.$2 * v.$2 + avant.$3 * v.$3;
  final x = scalaire(e), y = scalaire(n);
  if (x.abs() < 0.2 && y.abs() < 0.2) return null;
  return (atan2(x, y) * 180 / pi + 360) % 360;
}

/// Choix de la source du cap (RG-NAV-90) : route du GPS ou boussole corrigée
/// de l'écart appris. Sans capteur ni horloge : tout vient des appels.
class SelectionCap {
  static const passageBoussole = 1.0; // nœuds
  static const retourGps = 1.5;
  static const apprentissage = 3.0;
  static const ecartGps = 20.0; // degrés
  static const ecartBoussole = 30.0;
  static const fenetre = Duration(seconds: 10);
  static const dureeEcart = 30.0; // secondes

  /// Téléphone déplacé (question ouverte) : en moins de [delaiDeplacement],
  /// verticale tournée de plus de [deplacementVerticale] ou cap de plus de
  /// [deplacementCap].
  static const delaiDeplacement = Duration(seconds: 2);
  static const deplacementVerticale = 30.0;
  static const deplacementCap = 60.0;

  /// Sans mesure depuis ce temps, la boussole est tenue pour absente.
  static const delaiBoussole = Duration(seconds: 3);

  final _gps = <({DateTime t, double v, double? route})>[];
  final _boussole =
      <({DateTime t, double cap, (double, double, double) haut})>[];
  double? _ecart;
  double _appris = 0; // secondes
  DateTime? _dernierAppris;
  bool _surBoussole = true;

  /// Écart appris entre la route du GPS et la boussole ; vide : non recalé.
  double? get ecart => _ecart;

  void ajouterGps(DateTime t, double? vitesseNoeuds, double? route) {
    if (vitesseNoeuds == null) return;
    if (_gps.isNotEmpty && !t.isAfter(_gps.last.t)) return;
    _gps.add((t: t, v: vitesseNoeuds, route: route));
    // Une mesure de plus est gardée pour couvrir toute la fenêtre.
    while (_gps.length > 1 && t.difference(_gps[1].t) >= fenetre) {
      _gps.removeAt(0);
    }
  }

  void ajouterBoussole(MesureBoussole m) {
    final avant = _boussole.isEmpty ? null : _boussole.last;
    if (avant != null && !m.heure.isAfter(avant.t)) return;
    var cap = m.cap;
    var haut = _unite(m.verticale);
    if (avant != null &&
        m.heure.difference(avant.t) < const Duration(seconds: 1)) {
      // Lissage d'environ une demi-seconde contre le bruit des capteurs.
      final a = min(1.0, m.heure.difference(avant.t).inMicroseconds / 500000);
      cap = (avant.cap + ecartAngles(cap, avant.cap) * a) % 360;
      haut = _unite((
        avant.haut.$1 + (haut.$1 - avant.haut.$1) * a,
        avant.haut.$2 + (haut.$2 - avant.haut.$2) * a,
        avant.haut.$3 + (haut.$3 - avant.haut.$3) * a,
      ));
    }
    if (_deplace(m.heure, cap, haut)) {
      _oublier();
      _boussole.clear();
    }
    _boussole.add((t: m.heure, cap: cap, haut: haut));
    while (_boussole.length > 1 &&
        m.heure.difference(_boussole[1].t) >= fenetre) {
      _boussole.removeAt(0);
    }
    _apprendre(m.heure, cap);
  }

  bool _deplace(DateTime t, double cap, (double, double, double) haut) {
    for (final b in _boussole.reversed) {
      if (t.difference(b.t) > delaiDeplacement) break;
      final cos_ =
          b.haut.$1 * haut.$1 + b.haut.$2 * haut.$2 + b.haut.$3 * haut.$3;
      if (acos(cos_.clamp(-1, 1)) * 180 / pi > deplacementVerticale ||
          ecartAngles(cap, b.cap).abs() > deplacementCap) {
        return true;
      }
    }
    return false;
  }

  void _oublier() {
    _ecart = null;
    _appris = 0;
    _dernierAppris = null;
  }

  bool _gpsRecent(DateTime t) =>
      _gps.isNotEmpty &&
      t.difference(_gps.last.t) <= FiltreVitesseRoute.delaiPeremption;

  /// Moins de [ecartGps] d'écart entre les routes du GPS des 10 dernières
  /// secondes.
  bool _routeStable(DateTime t) {
    final routes = [
      for (final g in _gps)
        if (t.difference(g.t) <= fenetre && g.route != null) g.route!,
    ];
    for (var i = 0; i < routes.length; i++) {
      for (var j = i + 1; j < routes.length; j++) {
        if (ecartAngles(routes[i], routes[j]).abs() >= ecartGps) return false;
      }
    }
    return true;
  }

  void _apprendre(DateTime t, double cap) {
    final g = _gps.isEmpty ? null : _gps.last;
    final route = g?.route;
    // Stable : des mesures sur presque toute la fenêtre.
    if (g == null ||
        route == null ||
        g.v <= apprentissage ||
        t.difference(g.t) > const Duration(seconds: 3) ||
        t.difference(_gps.first.t) < const Duration(seconds: 8) ||
        !_routeStable(t)) {
      _dernierAppris = null;
      return;
    }
    final dt = _dernierAppris == null
        ? 0.1
        : t.difference(_dernierAppris!).inMicroseconds / 1e6;
    _dernierAppris = t;
    _appris = min(dureeEcart, _appris + dt);
    final mesure = ecartAngles(route, cap);
    final e = _ecart;
    _ecart = e == null
        ? mesure
        : e + ecartAngles(mesure, e) * min(1.0, dt / _appris);
  }

  bool _coherent(DateTime t, double route) {
    if (!_routeStable(t)) return false;
    final cap = _boussole.last.cap;
    final e = _ecart;
    if (e != null) return ecartAngles(route, cap + e).abs() < ecartBoussole;
    // Sans écart appris : les deux ont tourné du même angle.
    final avant = _gps.where(
      (g) => t.difference(g.t) <= fenetre && g.route != null,
    );
    if (avant.isEmpty) return true;
    final g = avant.first;
    final b = _boussole.firstWhere(
      (b) => !b.t.isBefore(g.t),
      orElse: () => _boussole.last,
    );
    return ecartAngles(
          ecartAngles(route, g.route!),
          ecartAngles(cap, b.cap),
        ).abs() <=
        ecartBoussole;
  }

  /// Cap à afficher à [t], d'après la vitesse et la route du GPS affichées
  /// (vides si la mesure a plus de 15 s).
  CapAffiche choisir(DateTime t, double? vitesseNoeuds, double? route) {
    final boussole =
        _boussole.isNotEmpty && t.difference(_boussole.last.t) <= delaiBoussole;
    final v = vitesseNoeuds;
    if (v == null || route == null || !_gpsRecent(t) || v < passageBoussole) {
      _surBoussole = true;
    } else if (v > retourGps) {
      _surBoussole = false;
    } else if (!_surBoussole && boussole && !_coherent(t, route)) {
      _surBoussole = true;
    }
    if (!_surBoussole || !boussole) {
      return (degres: route, mention: MentionCap.aucune);
    }
    final e = _ecart;
    return (
      degres: (_boussole.last.cap + (e ?? 0)) % 360,
      mention: e == null ? MentionCap.nonRecale : MentionCap.compas,
    );
  }
}

/// Canal de l'iPhone : champ magnétique calibré par CoreMotion
/// (`ios/Runner/AppDelegate.swift`), `sensors_plus` n'y donnant que le champ
/// brut.
const _champIphone = EventChannel('fr.nautilink/champ-magnetique');

/// Mesures de la boussole du téléphone ; rien sans capteur.
Stream<MesureBoussole> boussoleDuTelephone() {
  late final StreamController<MesureBoussole> c;
  final abonnements = <StreamSubscription<Object?>>[];
  (double, double, double)? haut;
  void champ(double x, double y, double z) {
    final h = haut;
    if (h == null) return;
    final cap = capMagnetique(h, (x, y, z));
    if (cap != null) c.add(MesureBoussole(DateTime.now(), cap, h));
  }

  void erreur(Object e) => debugPrint('Boussole : $e');
  c = StreamController<MesureBoussole>(
    onListen: () {
      if (kIsWeb) return;
      try {
        abonnements.add(
          accelerometerEventStream(samplingPeriod: SensorInterval.uiInterval)
              .listen((a) => haut = (a.x, a.y, a.z), onError: erreur),
        );
        if (defaultTargetPlatform == TargetPlatform.iOS) {
          abonnements.add(
            _champIphone.receiveBroadcastStream().listen((v) {
              final l = v as List<Object?>;
              champ(l[0]! as double, l[1]! as double, l[2]! as double);
            }, onError: erreur),
          );
        } else {
          abonnements.add(
            magnetometerEventStream(samplingPeriod: SensorInterval.uiInterval)
                .listen((m) => champ(m.x, m.y, m.z), onError: erreur),
          );
        }
      } catch (e) {
        erreur(e);
      }
    },
    onCancel: () {
      for (final a in abonnements) {
        unawaited(a.cancel());
      }
      abonnements.clear();
    },
  );
  return c.stream;
}

/// Cap à la boussole de « Instruments » (RG-NAV-90) : écoute la boussole et
/// les positions que le GPS donne déjà (sans en changer la fréquence), tant
/// que « Instruments » est ouvert ; prévient ses écrans.
class CapBoussole extends ChangeNotifier {
  CapBoussole(SourcePosition positions, {Stream<MesureBoussole>? boussole}) {
    _gps = positions.mesuresVitesse().listen((m) {
      _filtre.ajouter(m);
      final v = _filtre.valeur;
      _selection.ajouterGps(m.heure, v.vitesseNoeuds, v.routeDegres);
      notifyListeners();
    }, onError: (Object e) => debugPrint('Cap à la boussole : $e'));
    _abonnement = (boussole ?? boussoleDuTelephone()).listen((m) {
      _selection.ajouterBoussole(m);
      final p = _prevenu;
      if (p == null ||
          m.heure.difference(p) >= const Duration(milliseconds: 200)) {
        _prevenu = m.heure;
        notifyListeners();
      }
    }, onError: (Object e) => debugPrint('Boussole : $e'));
  }

  final _selection = SelectionCap();
  final _filtre = FiltreVitesseRoute();
  late final StreamSubscription<MesureVitesse> _gps;
  late final StreamSubscription<MesureBoussole> _abonnement;
  DateTime? _prevenu;

  CapAffiche choisir(DateTime t, double? vitesseNoeuds, double? route) =>
      _selection.choisir(t, vitesseNoeuds, route);

  @override
  void dispose() {
    unawaited(_gps.cancel());
    unawaited(_abonnement.cancel());
    super.dispose();
  }
}
