import 'dart:math';

import '../depot/depot.dart';

/// D'où vient la dernière vitesse retenue par le filtre (RG-NAV-75).
enum SourceVitesse { gps, positions }

/// Filtre de la vitesse et de la route de l'écran « Vitesse & cap »
/// (RG-NAV-44, D-320, réglé pour un voilier par D-326) :
///
/// 1. vitesse et route mesurées par le GPS (effet Doppler), plus justes que
///    la distance entre deux positions ; elles sont tirées des positions,
///    sur environ [fenetreSecours], quand le GPS ne donne pas de vitesse,
///    quand son incertitude dépasse [precisionMaxVitesse] ou quand sa
///    vitesse contredit le déplacement ;
/// 2. mesures écartées : déjà vue (même heure ou plus ancienne), position à
///    plus de [precisionMaxMetres], ni vitesse fiable ni déplacement,
///    accélération de plus de [accelerationMax] ; après [rejetsMax]
///    accélérations écartées de suite, la mesure est reprise (le bateau a
///    vraiment changé d'allure) ; aucune vitesse maximale (D-340) ;
/// 3. lissage exponentiel, de constante de temps [tau] ([tauReactif]), qui tient compte de l'intervalle réel entre deux mesures
///    et pondéré par la précision de la vitesse donnée par le GPS (une mesure
///    moins précise que [precisionReferenceVitesse] compte moins) ; sont
///    lissés à la fois la vitesse seule et le vecteur vitesse (composantes
///    nord et est) ;
/// 4. vitesse affichée : la vitesse lissée seule quand la route est stable
///    (pas de sous-estimation quand la route oscille dans la houle), la
///    longueur du vecteur lissé quand la route part dans tous les sens (à
///    l'arrêt, la vitesse tombe vers 0 au lieu de garder le bruit du GPS),
///    un mélange des deux entre [coherenceBasse] et [coherenceHaute] ; la
///    route est la direction du vecteur lissé, juste en passant par le nord ;
/// 5. hystérésis de la route : affichée à partir de [seuilAffichage] nœud,
///    masquée sous [seuilMasquage] nœud ;
/// 6. sans mesure retenue depuis [delaiPeremption], plus rien n'est affiché.
class FiltreVitesseRoute {
  FiltreVitesseRoute({this.tau = tauReactif});

  /// Constante de temps du lissage, en secondes ; peut changer en cours de
  /// route.
  double tau;

  /// Lissage « Réactif » : suit vite les réglages des voiles.
  static const tauReactif = 3.0;

  static const precisionMaxMetres = 20.0;
  static const precisionMaxVitesse = 0.5; // m/s
  static const precisionReferenceVitesse = 0.25; // m/s
  static const accelerationMax = 1.0; // m/s²
  static const rejetsMax = 3;
  static const fenetreSecours = Duration(seconds: 10);
  static const fenetreMax = Duration(seconds: 30);
  static const deplacementMin = 15.0; // mètres
  static const precisionSupposee = 10.0; // position sans incertitude connue
  static const contradictionEcart = 1.0; // m/s
  static const seuilAffichage = 0.5; // nœud
  static const seuilMasquage = 0.3; // nœud
  static const delaiPeremption = Duration(seconds: 15);
  static const coherenceBasse = 0.4;
  static const coherenceHaute = 0.8;

  static const _noeud = 1852 / 3600; // m/s

  double? _nord, _est; // vecteur vitesse lissé, m/s
  double? _vitesse; // vitesse seule lissée, m/s
  DateTime? _heure; // heure de la dernière mesure retenue
  double? _vitesseBrute; // dernière vitesse retenue, m/s
  int _rejets = 0;
  bool _routeAffichee = false;
  /// Positions des [fenetreMax] dernières secondes, dans l'ordre.
  final _positions = <MesureVitesse>[];

  /// Source de la dernière vitesse retenue ; vide avant la première.
  SourceVitesse? get source => _source;
  SourceVitesse? _source;

  /// Heure de la dernière mesure retenue.
  DateTime? get heure => _heure;

  /// Vitesse et route filtrées, sans tenir compte de l'âge de la mesure.
  VitesseRoute get valeur {
    final n = _nord, e = _est;
    if (n == null || e == null) return const VitesseRoute();
    return VitesseRoute(
      vitesseNoeuds: _noeuds(),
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
    final d = _deplacement(m);
    var pv = m.precisionVitesse;
    final fiable =
        m.metresParSeconde >= 0 && (pv == null || pv <= precisionMaxVitesse);
    final contredit =
        d != null &&
        d.confirme &&
        m.metresParSeconde >= 0 &&
        m.metresParSeconde < d.vitesse / 2 &&
        d.vitesse - m.metresParSeconde > contradictionEcart;

    final double v;
    double? cap;
    final SourceVitesse source;
    if (fiable && !contredit) {
      v = m.metresParSeconde;
      cap = m.degres >= 0 ? m.degres : null;
      source = SourceVitesse.gps;
    } else {
      if (d == null) return valeur;
      v = d.vitesse;
      cap = d.cap;
      pv = null; // l'incertitude du GPS ne pèse pas sur cette vitesse
      source = SourceVitesse.positions;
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
    final n0 = _nord, e0 = _est, s0 = _vitesse;
    final rad = cap != null
        ? cap * pi / 180
        : (n0 != null && e0 != null && (n0 != 0 || e0 != 0))
        ? atan2(e0, n0)
        : 0.0;
    final vn = v * cos(rad), ve = v * sin(rad);
    if (n0 == null || e0 == null || s0 == null) {
      _nord = vn;
      _est = ve;
      _vitesse = v;
    } else {
      var a = 1 - exp(-dt / tau);
      // Mesure moins précise que la référence : elle compte moins.
      if (pv != null && pv > precisionReferenceVitesse) {
        final r = precisionReferenceVitesse / pv;
        a *= r * r;
      }
      _nord = n0 + a * (vn - n0);
      _est = e0 + a * (ve - e0);
      _vitesse = s0 + a * (v - s0);
    }
    _heure = m.heure;
    _vitesseBrute = v;
    _source = source;

    final noeuds = _noeuds();
    if (noeuds >= seuilAffichage) {
      _routeAffichee = true;
    } else if (noeuds < seuilMasquage) {
      _routeAffichee = false;
    }
    return valeur;
  }

  /// Vitesse affichée, en nœuds : la vitesse seule lissée quand la route est
  /// stable (cohérence haute), la longueur du vecteur lissé quand elle part
  /// dans tous les sens (cohérence basse, à l'arrêt), un mélange entre les
  /// deux. La cohérence est le rapport entre la longueur du vecteur lissé et
  /// la vitesse seule lissée : 1 si toutes les mesures vont dans le même sens.
  double _noeuds() {
    final n = _nord!, e = _est!, s = _vitesse!;
    final vecteur = sqrt(n * n + e * e);
    if (s <= 0) return vecteur / _noeud;
    final coherence = min(1.0, vecteur / s);
    final poids =
        ((coherence - coherenceBasse) / (coherenceHaute - coherenceBasse))
            .clamp(0.0, 1.0)
            .toDouble();
    return (poids * s + (1 - poids) * vecteur) / _noeud;
  }

  /// Vitesse (m/s) et route tirées du déplacement jusqu'à [m], depuis la
  /// position la plus récente d'au moins [fenetreSecours] dont elle est
  /// assez éloignée pour que ce ne soit pas du bruit ; arrêt (vitesse 0,
  /// sans route) quand rien n'a bougé en [fenetreMax] ; vide si on ne peut
  /// rien dire. « confirme » : des positions intermédiaires montrent une
  /// progression, pas un simple saut du GPS.
  ({double vitesse, double? cap, bool confirme})? _deplacement(
    MesureVitesse m,
  ) {
    if (m.latitude == null || m.longitude == null) return null;
    _positions.removeWhere((p) => m.heure.difference(p.heure) > fenetreMax);
    var immobile = false;
    ({double vitesse, double? cap, bool confirme})? resultat;
    for (var i = _positions.length - 1; i >= 0; i--) {
      final r = _positions[i];
      final duree = m.heure.difference(r.heure);
      if (duree < fenetreSecours) continue;
      final distance = _distance(r, m);
      final seuil = max(
        deplacementMin,
        (r.precisionMetres ?? precisionSupposee) +
            (m.precisionMetres ?? precisionSupposee),
      );
      if (distance < seuil) {
        // Seuil élargi par des positions imprécises : on ne sait pas.
        immobile = duree >= fenetreMax && distance < deplacementMin;
        continue;
      }
      immobile = false;
      // Position la plus proche du milieu de l'intervalle.
      final milieu = r.heure.add(duree ~/ 2);
      MesureVitesse? c;
      for (final p in _positions.skip(i + 1)) {
        if (c == null ||
            p.heure.difference(milieu).abs() <
                c.heure.difference(milieu).abs()) {
          c = p;
        }
      }
      if (c != null &&
          (_distance(r, c) < distance / 4 || _distance(c, m) < distance / 4)) {
        break;
      }
      resultat = (
        vitesse: distance / (duree.inMilliseconds / 1000),
        cap: _cap(r, m),
        confirme: c != null,
      );
      break;
    }
    _positions.add(m);
    if (resultat != null) return resultat;
    return immobile ? (vitesse: 0, cap: null, confirme: false) : null;
  }

  static double _distance(MesureVitesse a, MesureVitesse b) {
    final p1 = a.latitude! * pi / 180, p2 = b.latitude! * pi / 180;
    final dp = p2 - p1;
    final dl = (b.longitude! - a.longitude!) * pi / 180;
    final h =
        sin(dp / 2) * sin(dp / 2) +
        cos(p1) * cos(p2) * sin(dl / 2) * sin(dl / 2);
    return 2 * 6371000 * asin(min(1.0, sqrt(h)));
  }

  static double _cap(MesureVitesse a, MesureVitesse b) {
    final p1 = a.latitude! * pi / 180, p2 = b.latitude! * pi / 180;
    final dl = (b.longitude! - a.longitude!) * pi / 180;
    return _degres(
      atan2(
        sin(dl) * cos(p2),
        cos(p1) * sin(p2) - sin(p1) * cos(p2) * cos(dl),
      ),
    );
  }

  static double _degres(double radians) => (radians * 180 / pi + 360) % 360;
}
