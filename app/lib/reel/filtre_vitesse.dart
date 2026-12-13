import 'dart:math';

import '../depot/depot.dart';

/// Filtre de la vitesse et de la route de l'écran « Vitesse & cap »
/// (RG-NAV-44, D-320) :
///
/// 1. vitesse et route mesurées par le GPS (effet Doppler), plus justes que
///    la distance entre deux positions ; ce calcul n'est fait qu'en secours,
///    quand le GPS ne donne pas de vitesse, sur au moins [fenetreSecours] ;
/// 2. mesures écartées : déjà vue (même heure ou plus ancienne), position à
///    plus de [precisionMaxMetres], vitesse à plus de [precisionMaxVitesse],
///    accélération impossible pour un bateau (plus de [accelerationMax]) ;
///    après [rejetsMax] accélérations écartées de suite, la mesure est
///    reprise (le bateau a vraiment changé d'allure) ;
/// 3. lissage exponentiel du vecteur vitesse (composantes nord et est), de
///    constante de temps [tau], qui tient compte de l'intervalle réel entre
///    deux mesures : la route reste juste en passant par le nord, et la
///    vitesse tombe vers 0 à l'arrêt au lieu de garder le bruit du GPS ;
/// 4. hystérésis de la route : affichée à partir de [seuilAffichage] nœud,
///    masquée sous [seuilMasquage] nœud ;
/// 5. sans mesure retenue depuis [delaiPeremption], plus rien n'est affiché.
class FiltreVitesseRoute {
  FiltreVitesseRoute({this.tau = 3});

  /// Constante de temps du lissage, en secondes.
  final double tau;

  static const precisionMaxMetres = 20.0;
  static const precisionMaxVitesse = 1.0; // m/s
  static const accelerationMax = 2.0; // m/s²
  static const rejetsMax = 3;
  static const fenetreSecours = Duration(seconds: 10);
  static const seuilAffichage = 0.5; // nœud
  static const seuilMasquage = 0.3; // nœud
  static const delaiPeremption = Duration(seconds: 15);

  static const _noeud = 1852 / 3600; // m/s

  double? _nord, _est; // vecteur vitesse lissé, m/s
  DateTime? _heure; // heure de la dernière mesure retenue
  double? _vitesseBrute; // dernière vitesse retenue, m/s
  int _rejets = 0;
  bool _routeAffichee = false;
  MesureVitesse? _reference; // point de départ du calcul de secours

  /// Heure de la dernière mesure retenue.
  DateTime? get heure => _heure;

  /// Vitesse et route filtrées, sans tenir compte de l'âge de la mesure.
  VitesseRoute get valeur {
    final n = _nord, e = _est;
    if (n == null || e == null) return const VitesseRoute();
    final noeuds = sqrt(n * n + e * e) / _noeud;
    return VitesseRoute(
      vitesseNoeuds: noeuds,
      routeDegres: _routeAffichee ? _degres(atan2(e, n)) : null,
    );
  }

  /// Valeur à l'heure [maintenant] : vide si la dernière mesure retenue a
  /// plus de [delaiPeremption] (GPS perdu).
  VitesseRoute valeurA(DateTime maintenant) {
    final h = _heure;
    if (h == null || maintenant.difference(h) > delaiPeremption) {
      return const VitesseRoute();
    }
    return valeur;
  }

  /// Ajoute une mesure du GPS et rend la valeur filtrée.
  VitesseRoute ajouter(MesureVitesse m) {
    final avant = _heure;
    if (avant != null && !m.heure.isAfter(avant)) return valeur;
    if ((m.precisionMetres ?? 0) > precisionMaxMetres) return valeur;
    final pv = m.precisionVitesse;
    if (pv != null && pv > precisionMaxVitesse) return valeur;

    final double v;
    double? cap;
    if (m.metresParSeconde >= 0) {
      v = m.metresParSeconde;
      cap = m.degres >= 0 ? m.degres : null;
      _reference = null; // le secours repartira de la prochaine position
    } else {
      final s = _secours(m);
      if (s == null) return valeur;
      v = s.$1;
      cap = s.$2;
    }

    final dt = avant == null
        ? 0.0
        : m.heure.difference(avant).inMilliseconds / 1000;
    final vb = _vitesseBrute;
    if (vb != null && dt > 0 && (v - vb).abs() / dt > accelerationMax) {
      if (_rejets < rejetsMax) {
        _rejets++;
        return valeur;
      }
    }
    _rejets = 0;

    // Route inconnue : la direction lissée, sinon le nord (vitesse faible).
    final n0 = _nord, e0 = _est;
    final rad = cap != null
        ? cap * pi / 180
        : (n0 != null && e0 != null && (n0 != 0 || e0 != 0))
        ? atan2(e0, n0)
        : 0.0;
    final vn = v * cos(rad), ve = v * sin(rad);
    if (n0 == null || e0 == null) {
      _nord = vn;
      _est = ve;
    } else {
      final a = 1 - exp(-dt / tau);
      _nord = n0 + a * (vn - n0);
      _est = e0 + a * (ve - e0);
    }
    _heure = m.heure;
    _vitesseBrute = v;

    final noeuds = sqrt(_nord! * _nord! + _est! * _est!) / _noeud;
    if (noeuds >= seuilAffichage) {
      _routeAffichee = true;
    } else if (noeuds < seuilMasquage) {
      _routeAffichee = false;
    }
    return valeur;
  }

  /// Vitesse (m/s) et route (degrés) tirées de deux positions séparées d'au
  /// moins [fenetreSecours] ; vide tant que la fenêtre n'est pas atteinte.
  (double, double)? _secours(MesureVitesse m) {
    final la = m.latitude, lo = m.longitude;
    if (la == null || lo == null) return null;
    final r = _reference;
    if (r == null || r.latitude == null || r.longitude == null) {
      _reference = m;
      return null;
    }
    final duree = m.heure.difference(r.heure);
    if (duree < fenetreSecours) return null;
    _reference = m;
    final p1 = r.latitude! * pi / 180, p2 = la * pi / 180;
    final dp = p2 - p1;
    final dl = (lo - r.longitude!) * pi / 180;
    final h =
        sin(dp / 2) * sin(dp / 2) +
        cos(p1) * cos(p2) * sin(dl / 2) * sin(dl / 2);
    final distance = 2 * 6371000 * asin(min(1.0, sqrt(h)));
    final cap = atan2(
      sin(dl) * cos(p2),
      cos(p1) * sin(p2) - sin(p1) * cos(p2) * cos(dl),
    );
    return (distance / (duree.inMilliseconds / 1000), _degres(cap));
  }

  static double _degres(double radians) => (radians * 180 / pi + 360) % 360;
}
