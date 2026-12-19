import 'dart:math';

import '../screens/polaire.dart';

/// Calcul de la polaire sur le téléphone, le même que celui du serveur
/// (`server/polaire.go`, RG-NAV-52) : « Polaire en direct » (RG-NAV-63,
/// D-384) le fait sans réseau, avec les points du GPS du téléphone, et
/// « Rejouer » le refait à chaque image.

/// Un point de la polaire : position retenue (RG-NAV-51).
class PointPolaire {
  const PointPolaire({
    required this.heure,
    required this.angle,
    required this.tribord,
    required this.vent,
    required this.direction,
    required this.vitesse,
    this.voilure = '',
  });

  final DateTime heure;

  /// Angle du vent réel, de 0 à 180°.
  final double angle;

  /// Vent reçu à tribord (tribord amures).
  final bool tribord;

  /// Force du vent réel, en nœuds, et direction d'où il vient.
  final double vent, direction;

  /// Vitesse du bateau, en nœuds.
  final double vitesse;
  final String voilure;

  /// Vitesse en nœuds, ou en % du vent réel.
  double valeur(bool pourcentage) =>
      pourcentage ? (vent > 0 ? 100 * vitesse / vent : 0) : vitesse;

  static PointPolaire? depuisJson(Object? j) {
    if (j is! Map) return null;
    final h = j['heure'] is String ? DateTime.tryParse(j['heure']) : null;
    final a = j['angleDegres'], v = j['ventNoeuds'], s = j['vitesseNoeuds'];
    if (h == null || a is! num || v is! num || s is! num) return null;
    return PointPolaire(
      heure: h.toLocal(),
      angle: a.toDouble(),
      tribord: j['tribord'] == true,
      vent: v.toDouble(),
      direction: (j['directionVentDegres'] as num?)?.toDouble() ?? 0,
      vitesse: s.toDouble(),
      voilure: j['voilure'] as String? ?? '',
    );
  }
}

/// Angle du vent réel et son côté (RG-NAV-51), comme `angleVentReel`.
(double, bool) angleVentReel(double directionVent, double route) {
  var d = (directionVent - route) % 360;
  if (d < 0) d += 360;
  return d <= 180 ? (d, true) : (360 - d, false);
}

const _largeurCase = 5; // D-462, RG-NAV-52
const _nombreCases = 36;
const _pointsMinParCase = 1;
const _centilePolaire = 0.9;

/// Force à laquelle va un point.
double forcePolaire(double vent, bool forcesNavigation) {
  if (forcesNavigation) return max(2, 2 * (vent / 2).roundToDouble());
  var meilleure = forcesClassiques.first, ecart = double.infinity;
  for (final f in forcesClassiques) {
    final e = (vent - f).abs();
    if (e < ecart) {
      meilleure = f;
      ecart = e;
    }
  }
  return meilleure;
}

/// Centile p (0 à 1) par interpolation linéaire, valeurs triées.
double centile(List<double> triees, double p) {
  if (triees.isEmpty) return double.nan;
  final pos = p * (triees.length - 1);
  final i = pos.floor();
  if (i + 1 >= triees.length) return triees.last;
  return triees[i] + (triees[i + 1] - triees[i]) * (pos - i);
}

/// Polaire des points, comme `calculerPolaire` du serveur ; [voilure]
/// vide : toutes.
DonneesPolaire calculerPolaire(
  Iterable<PointPolaire> points, {
  bool pourcentage = false,
  bool forcesNavigation = false,
  String voilure = '',
}) {
  final valeurs = <(double, bool, int), List<double>>{};
  final parForce = <double, int>{};
  final voilures = <String>{};
  var n = 0;
  for (final p in points) {
    if (p.voilure.isNotEmpty) voilures.add(p.voilure);
    if (voilure.isNotEmpty && p.voilure != voilure) continue;
    if (p.vent <= 0 || p.vitesse < 0 || p.angle.isNaN) continue;
    final c = min(p.angle ~/ _largeurCase, _nombreCases - 1);
    final f = forcePolaire(p.vent, forcesNavigation);
    (valeurs[(f, p.tribord, c)] ??= []).add(p.valeur(pourcentage));
    parForce[f] = (parForce[f] ?? 0) + 1;
    n++;
  }
  var forces = parForce.keys.toList();
  if (forcesNavigation && forces.length > couleursPolaire.length) {
    forces.sort(
      (a, b) => parForce[a] != parForce[b]
          ? parForce[b]!.compareTo(parForce[a]!)
          : a.compareTo(b),
    );
    forces = forces.sublist(0, couleursPolaire.length);
  }
  forces.sort();
  double? cas(List<double>? v) {
    if (v == null || v.length < _pointsMinParCase) return null;
    return centile([...v]..sort(), _centilePolaire);
  }

  return DonneesPolaire(
    pourcentage: pourcentage,
    voilures: voilures.toList()..sort(),
    points: n,
    courbes: [
      for (final f in forces)
        CourbePolaire(
          force: f,
          tribord: [
            for (var c = 0; c < _nombreCases; c++) cas(valeurs[(f, true, c)]),
          ],
          babord: [
            for (var c = 0; c < _nombreCases; c++) cas(valeurs[(f, false, c)]),
          ],
        ),
    ],
  );
}

/// Valeur du cercle extérieur pour une plus grande valeur [m].
double echelleDessin(double m, bool pourcentage) {
  final pas = pasGraduation(m, pourcentage);
  return pas * (m / pas).ceil();
}

/// Échelle fixe de toute la navigation (comme `echellePolaireDirecte`) :
/// la plus grande case, ou les points les plus rapides (95e centile) ; 0
/// sans point.
double echellePolaireDirecte(List<PointPolaire> points, bool pourcentage) {
  var m = calculerPolaire(points, pourcentage: pourcentage).maximum;
  final v = [
    for (final p in points)
      if (p.vent > 0) p.valeur(pourcentage),
  ]..sort();
  if (v.isNotEmpty) m = max(m, centile(v, 0.95));
  return m <= 0 ? 0 : echelleDessin(m, pourcentage);
}
