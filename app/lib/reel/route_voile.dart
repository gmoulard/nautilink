/// Route à la voile de « Carte » (RG-NAV-89). En ligne, le serveur la calcule
/// (`server/route_voile.go`) ; hors ligne, le même calcul est refait ici,
/// avec les images de carte gardées par le téléphone (eau reconnue à sa
/// couleur), le dernier vent et la dernière polaire reçus. Les valeurs sont
/// des hypothèses à confirmer, les mêmes que celles du serveur.
library;

import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:latlong2/latlong.dart' show LatLng;
import 'package:shared_preferences/shared_preferences.dart';

const margeCoteMilles = 0.1;
const rayonSansMarge = 0.3;
const ventMinimalNoeuds = 2.0;
const _angleMinimalPres = 30.0;
const distanceMaxMilles = 30.0;
const _vitesseMinimale = 0.3;
const _noeudsMaxGrille = 120000;

const _typeAngles = <double>[40, 52, 60, 75, 90, 110, 120, 135, 150, 165, 180];
const _typeVitesses = [4.6, 5.4, 5.7, 6.0, 6.1, 6.2, 6.1, 5.6, 4.9, 4.3, 4.0];
const _typeForces = <double>[2, 4, 6, 8, 12, 16, 20, 25, 40];
const _typeFacteurs = [0.2, 0.4, 0.62, 0.78, 1.0, 1.1, 1.15, 1.18, 1.18];

double _interpoler(List<double> x, List<double> y, double v) {
  if (v <= x.first) return y.first;
  for (var i = 1; i < x.length; i++) {
    if (v <= x[i]) {
      return y[i - 1] + (v - x[i - 1]) / (x[i] - x[i - 1]) * (y[i] - y[i - 1]);
    }
  }
  return y.last;
}

/// Polaire type, une valeur par case de 10° (nulle trop près du vent).
List<double?> vitessesPolaireType(double vent) {
  final f = _interpoler(_typeForces, _typeFacteurs, vent);
  return [
    for (var i = 0; i < 18; i++)
      i * 10 + 5 < _typeAngles.first
          ? null
          : _interpoler(_typeAngles, _typeVitesses, i * 10 + 5.0) * f,
  ];
}

double _vitesseAngle(List<double?> v, double a) {
  final x = <double>[], y = <double>[];
  for (var i = 0; i < v.length; i++) {
    final s = v[i];
    if (s != null) {
      x.add(i * 10 + 5.0);
      y.add(s);
    }
  }
  if (x.isEmpty || a < _angleMinimalPres || a < x.first - 5) return 0;
  return _interpoler(x, y, a);
}

/// Milles, X vers l'est, Y vers le nord.
typedef Vec = Point<double>;

double _croix(Vec a, Vec b) => a.x * b.y - a.y * b.x;
double _scalaire(Vec a, Vec b) => a.x * b.x + a.y * b.y;
double _cap(Vec v) => (atan2(v.x, v.y) * 180 / pi + 360) % 360;
Vec _unitaire(double cap) => Vec(sin(cap * pi / 180), cos(cap * pi / 180));
Vec _fois(Vec a, double k) => Vec(a.x * k, a.y * k);
double _angle(double ventDe, double cap) {
  final d = (ventDe - cap) % 360;
  return d <= 180 ? d : 360 - d;
}

/// Polaire orientée par le vent : vitesse utile (bords compris) au
/// demi-degré et les deux caps à tenir.
class Manoeuvre {
  Manoeuvre(List<double?> v, this.ventDe) {
    final pts = <Vec>[];
    for (var c = 0; c < 360; c++) {
      final s = _vitesseAngle(v, _angle(ventDe, c.toDouble()));
      if (s >= _vitesseMinimale) pts.add(_fois(_unitaire(c.toDouble()), s));
    }
    final env = _enveloppe(pts);
    for (var i = 0; i < 720; i++) {
      final u = _unitaire(i / 2);
      for (var j = 0; j < env.length; j++) {
        final p = env[j], q = env[(j + 1) % env.length];
        final d = _croix(u, q - p);
        if (d.abs() < 1e-12) continue;
        final s = _croix(p, q - p) / d, l = _croix(p, u) / d;
        if (s <= _vitesses[i] || l < -1e-9 || l > 1 + 1e-9) continue;
        _vitesses[i] = s;
        _p[i] = p;
        _q[i] = q;
      }
      final s = _vitesses[i];
      if (s > 0) {
        final p = _p[i], q = _q[i];
        if (_vitesseAngle(v, _angle(ventDe, i / 2)) >= 0.99 * s ||
            _scalaire(p, q) >= cos(8 * pi / 180) * p.magnitude * q.magnitude) {
          _p[i] = _q[i] = _fois(u, s);
        }
      }
    }
  }

  final double ventDe;
  final _vitesses = Float64List(720);
  final _p = List<Vec>.filled(720, const Vec(0, 0));
  final _q = List<Vec>.filled(720, const Vec(0, 0));

  int _indice(Vec d) => (_cap(d) * 2).round() % 720;

  /// Heures pour aller en ligne droite de [d], bords compris.
  double duree(Vec d) {
    final s = _vitesses[_indice(d)];
    return s <= 0 ? double.infinity : d.magnitude / s;
  }
}

List<Vec> _enveloppe(List<Vec> p) {
  if (p.length < 3) return const [];
  p.sort((a, b) => a.x != b.x ? a.x.compareTo(b.x) : a.y.compareTo(b.y));
  final h = <Vec>[];
  var liste = p;
  for (var tour = 0; tour < 2; tour++) {
    final debut = h.length;
    for (final q in liste) {
      while (h.length >= debut + 2 &&
          _croix(h.last - h[h.length - 2], q - h[h.length - 2]) <= 0) {
        h.removeLast();
      }
      h.add(q);
    }
    h.removeLast();
    liste = liste.reversed.toList();
  }
  return h;
}

/// La route ne traverse que ce qui est libre.
abstract class Obstacles {
  bool libre(Vec a, Vec b);
}

/// Projection locale autour du départ.
class Repere {
  Repere(this.depart) : k = cos(depart.latitude * pi / 180);
  final LatLng depart;
  final double k;

  Vec local(LatLng p) => Vec(
    (p.longitude - depart.longitude) * 60 * k,
    (p.latitude - depart.latitude) * 60,
  );
  LatLng degres(Vec p) =>
      LatLng(depart.latitude + p.y / 60, depart.longitude + p.x / 60 / k);
}

/// Dalle de carte réduite à « eau ou non », 256 × 256.
typedef Masques = Map<(int, int, int), Uint8List>;

const zoomMasqueMax = 14;
const zoomMasqueMin = 11;

/// Eau du rendu standard d'OpenStreetMap (#aad3df), d'après des pixels RGBA.
Uint8List masqueEau(Uint8List rgba) {
  final m = Uint8List(rgba.length ~/ 4);
  for (var i = 0; i < m.length; i++) {
    if ((rgba[4 * i] - 170).abs() <= 6 &&
        (rgba[4 * i + 1] - 211).abs() <= 6 &&
        (rgba[4 * i + 2] - 223).abs() <= 6) {
      m[i] = 1;
    }
  }
  return m;
}

/// Pixel d'un point au zoom [z].
(double, double) pixelMonde(LatLng p, int z) {
  final monde = 256.0 * (1 << z);
  final s = sin(p.latitude.clamp(-85.0, 85.0) * pi / 180);
  return (
    (p.longitude + 180) / 360 * monde,
    (0.5 - log((1 + s) / (1 - s)) / (4 * pi)) * monde,
  );
}

/// Eau d'après les images gardées : la plus détaillée l'emporte ; sans image,
/// rien n'est supposé être de l'eau.
class CarteImages implements Obstacles {
  CarteImages(this.masques, this.repere, this.but);
  final Masques masques;
  final Repere repere;
  final Vec but;

  /// null : aucune image en ce point.
  bool? eau(Vec p) {
    final ll = repere.degres(p);
    for (var z = zoomMasqueMax; z >= zoomMasqueMin; z--) {
      final (x, y) = pixelMonde(ll, z);
      final px = x.floor(), py = y.floor();
      final m = masques[(z, px ~/ 256, py ~/ 256)];
      if (m != null) return m[(py % 256) * 256 + px % 256] == 1;
    }
    return null;
  }

  @override
  bool libre(Vec a, Vec b) {
    final d = b - a;
    final l = d.magnitude;
    if (l == 0) return eau(a) == true;
    final n = (l / 0.003).ceil();
    final travers = Vec(-d.y / l, d.x / l);
    for (var i = 0; i <= n; i++) {
      final p = a + _fois(d, i / n);
      if (eau(p) != true) return false;
      // Marge de côté, loin des deux bouts.
      if (i % 6 == 0 &&
          p.magnitude > rayonSansMarge &&
          p.distanceTo(but) > rayonSansMarge) {
        for (final k in const [-1.0, -0.5, 0.5, 1.0]) {
          if (eau(p + _fois(travers, k * margeCoteMilles)) != true) {
            return false;
          }
        }
      }
    }
    return true;
  }
}

class _Tas {
  final _t = <(double, double, int, int)>[];
  bool get vide => _t.isEmpty;

  void ajouter((double, double, int, int) n) {
    _t.add(n);
    var i = _t.length - 1;
    while (i > 0) {
      final p = (i - 1) ~/ 2;
      if (_t[p].$1 <= n.$1) break;
      _t[i] = _t[p];
      i = p;
    }
    _t[i] = n;
  }

  (double, double, int, int) retirer() {
    final tete = _t.first, fin = _t.removeLast();
    if (_t.isNotEmpty) {
      var i = 0;
      while (true) {
        var c = 2 * i + 1;
        if (c >= _t.length) break;
        if (c + 1 < _t.length && _t[c + 1].$1 < _t[c].$1) c++;
        if (fin.$1 <= _t[c].$1) break;
        _t[i] = _t[c];
        i = c;
      }
      _t[i] = fin;
    }
    return tete;
  }
}

const _voisins = [
  (1, 0), (-1, 0), (0, 1), (0, -1), (1, 1), (1, -1), (-1, 1), (-1, -1), //
  (2, 1), (2, -1), (-2, 1), (-2, -1), (1, 2), (1, -2), (-1, 2), (-1, -2),
];

/// Plus court chemin (en temps) de l'origine à [but] ; null : inatteignable.
List<Vec>? _chemin(Manoeuvre m, Obstacles o, Vec but, Vec mini, Vec maxi) {
  const depart = Vec(0.0, 0.0);
  if (o.libre(depart, but)) return [depart, but];
  var pas = max(0.06, min(0.25, but.magnitude / 150));
  pas = max(
    pas,
    sqrt((maxi.x - mini.x) * (maxi.y - mini.y) / _noeudsMaxGrille),
  );
  Vec pos((int, int) k) => Vec(k.$1 * pas, k.$2 * pas);
  final couts = <(int, int), double>{(0, 0): 0};
  final peres = <(int, int), (int, int)>{};
  final fermes = <(int, int)>{};
  final tas = _Tas()..ajouter((m.duree(but), 0, 0, 0));
  var meilleur = double.infinity;
  (int, int)? fin;
  while (!tas.vide) {
    final n = tas.retirer();
    if (n.$1 >= meilleur) break;
    final k = (n.$3, n.$4);
    if (!fermes.add(k)) continue;
    final p = pos(k), cout = couts[k]!;
    final reste = but - p;
    if (reste.magnitude <= 3 * pas) {
      final t = cout + m.duree(reste);
      if (t < meilleur && o.libre(p, but)) {
        meilleur = t;
        fin = k;
      }
    }
    for (final d in _voisins) {
      final v = (k.$1 + d.$1, k.$2 + d.$2);
      final q = pos(v);
      if (q.x < mini.x || q.y < mini.y || q.x > maxi.x || q.y > maxi.y) {
        continue;
      }
      final c = cout + m.duree(q - p);
      if (fermes.contains(v) ||
          c >= (couts[v] ?? double.infinity) ||
          !o.libre(p, q)) {
        continue;
      }
      couts[v] = c;
      peres[v] = k;
      tas.ajouter((c + m.duree(but - q), c, v.$1, v.$2));
    }
  }
  if (fin == null) return null;
  final chemin = <Vec>[];
  for (var k = fin; k != (0, 0); k = peres[k]!) {
    chemin.add(pos(k));
  }
  chemin.add(depart);
  final droit = [...chemin.reversed, but];
  final court = [depart];
  for (var i = 0; i < droit.length - 1;) {
    var j = droit.length - 1;
    while (j > i + 1 && !o.libre(droit[i], droit[j])) {
      j--;
    }
    court.add(droit[j]);
    i = j;
  }
  return court;
}

/// Points à suivre de [a] (exclu) à [b], avec le moins de bords possible.
List<Vec>? _bords(Manoeuvre m, Obstacles o, Vec a, Vec b) {
  final d = b - a;
  final i = m._indice(d);
  final p = m._p[i], q = m._q[i];
  final den = _croix(p, q);
  if (p == q || den.abs() < 1e-12) return [b];
  final tp = _croix(d, q) / den, tq = _croix(p, d) / den;
  if (tp <= 1e-9 || tq <= 1e-9) return [b];
  for (var n = 1; n <= 64; n *= 2) {
    if (n > 1 && min(tp * p.magnitude, tq * q.magnitude) / n < 0.02) break;
    for (final premier in [_fois(p, tp), _fois(q, tq)]) {
      final r = <Vec>[];
      var de = a;
      var ok = true;
      for (var k = 0; k < n && ok; k++) {
        final milieu = a + _fois(d, k / n) + _fois(premier, 1 / n);
        final vers = k == n - 1 ? b : a + _fois(d, (k + 1) / n);
        ok = o.libre(de, milieu) && o.libre(milieu, vers);
        r.addAll([milieu, vers]);
        de = vers;
      }
      if (ok) return r;
    }
  }
  return null;
}

/// Route de l'origine à [but] ; null : inatteignable.
List<Vec>? calculerRoute(
  Manoeuvre m,
  Obstacles o,
  Vec but,
  Vec mini,
  Vec maxi,
) {
  final chemin = _chemin(m, o, but, mini, maxi);
  if (chemin == null) return null;
  final r = [chemin.first];
  for (var i = 1; i < chemin.length; i++) {
    final s = _bords(m, o, chemin[i - 1], chemin[i]);
    if (s == null) return null;
    r.addAll(s);
  }
  return r;
}

({double milles, double heures, int virements}) bilanRoute(
  Manoeuvre m,
  List<Vec> r,
) {
  var milles = 0.0, heures = 0.0, cote = 0.0;
  var virements = 0;
  for (var i = 1; i < r.length; i++) {
    final d = r[i] - r[i - 1];
    if (d.magnitude < 1e-6) continue;
    milles += d.magnitude;
    heures += m.duree(d);
    final s = sin((_cap(d) - m.ventDe) * pi / 180);
    if (s.abs() < 0.02) continue;
    if (cote != 0 && s * cote < 0) virements++;
    cote = s;
  }
  return (milles: milles, heures: heures, virements: virements);
}

typedef VentRoute = ({double noeuds, int direction, DateTime releveLe});

/// Route rendue par le serveur ou calculée sur le téléphone ; [points]
/// seulement avec le statut « ok ».
class RouteVoile {
  const RouteVoile({
    required this.statut,
    this.points = const [],
    this.milles = 0,
    this.minutes = 0,
    this.virements = 0,
    this.polaire,
    this.vitesses = const [],
    this.vent,
    this.horsLigne = false,
  });

  factory RouteVoile.depuisJson(Map<String, Object?> j) {
    final v = j['vent'];
    return RouteVoile(
      statut: j['statut'] as String? ?? 'erreur',
      points: [
        for (final p in (j['points'] as List? ?? const []).cast<List>())
          LatLng((p[0] as num).toDouble(), (p[1] as num).toDouble()),
      ],
      milles: (j['milles'] as num?)?.toDouble() ?? 0,
      minutes: (j['dureeMinutes'] as num?)?.round() ?? 0,
      virements: (j['virements'] as num?)?.round() ?? 0,
      polaire: j['polaire'] as String?,
      vitesses: [
        for (final s in (j['vitessesNoeuds'] as List? ?? const []))
          (s as num?)?.toDouble(),
      ],
      vent: v is Map
          ? (
              noeuds: (v['noeuds'] as num).toDouble(),
              direction: (v['directionDegres'] as num).round(),
              releveLe:
                  DateTime.tryParse(v['releveLe'] as String? ?? '') ??
                  DateTime.now(),
            )
          : null,
    );
  }

  final String statut;
  final List<LatLng> points;
  final double milles;
  final int minutes, virements;

  /// « bateau » ou « type ».
  final String? polaire;
  final List<double?> vitesses;
  final VentRoute? vent;
  final bool horsLigne;
}

const _cle = 'route_voile_reception';

/// Garde vent et polaire de la dernière réponse du serveur, pour le calcul
/// hors ligne.
Future<void> garderReceptionRoute(Map<String, Object?> reponse) async {
  if (reponse['vent'] == null || reponse['vitessesNoeuds'] == null) return;
  try {
    final p = await SharedPreferences.getInstance();
    await p.setString(
      _cle,
      jsonEncode({
        for (final k in const ['vent', 'polaire', 'vitessesNoeuds'])
          k: reponse[k],
      }),
    );
  } catch (_) {
    // Préférences indisponibles : pas de vent gardé.
  }
}

Future<RouteVoile?> relireReceptionRoute() async {
  try {
    final p = await SharedPreferences.getInstance();
    final t = p.getString(_cle);
    if (t == null) return null;
    return RouteVoile.depuisJson(jsonDecode(t) as Map<String, Object?>);
  } catch (_) {
    return null;
  }
}

/// Rectangle de recherche hors ligne autour du départ et de l'arrivée.
(Vec, Vec) zoneRoute(Vec but) {
  final marge = max(2.0, but.magnitude * 0.4);
  return (
    Vec(min(0, but.x) - marge, min(0, but.y) - marge),
    Vec(max(0, but.x) + marge, max(0, but.y) + marge),
  );
}

/// Ce qu'il faut pour le calcul hors ligne, envoyable à un isolat.
typedef DemandeHorsLigne = ({
  LatLng de,
  LatLng vers,
  Masques masques,
  VentRoute? vent,
  String polaire,
  List<double?> vitesses,
});

/// Route hors ligne ; la polaire du bateau gardée sert, sinon la polaire type
/// à la force du vent.
RouteVoile routeHorsLigne(DemandeHorsLigne d) {
  final vent = d.vent;
  RouteVoile refus(String statut) =>
      RouteVoile(statut: statut, vent: vent, horsLigne: true);
  final repere = Repere(d.de);
  final but = repere.local(d.vers);
  if (but.magnitude > distanceMaxMilles) return refus('trop_loin');
  if (vent == null) return refus('sans_vent');
  if (vent.noeuds < ventMinimalNoeuds) return refus('vent_faible');
  final carte = CarteImages(d.masques, repere, but);
  final eauDepart = carte.eau(const Vec(0.0, 0.0)), eauBut = carte.eau(but);
  if (eauDepart == null || eauBut == null) return refus('sans_cotes');
  if (!eauDepart) return refus('depart_a_terre');
  if (!eauBut) return refus('arrivee_a_terre');
  final bateau = d.polaire == 'bateau' && d.vitesses.isNotEmpty;
  final m = Manoeuvre(
    bateau ? d.vitesses : vitessesPolaireType(vent.noeuds),
    vent.direction.toDouble(),
  );
  final (mini, maxi) = zoneRoute(but);
  final chemin = calculerRoute(m, carte, but, mini, maxi);
  if (chemin == null) return refus('inatteignable');
  final b = bilanRoute(m, chemin);
  return RouteVoile(
    statut: 'ok',
    points: [for (final p in chemin) repere.degres(p)],
    milles: b.milles,
    minutes: (b.heures * 60).round(),
    virements: b.virements,
    polaire: bateau ? 'bateau' : 'type',
    vent: vent,
    horsLigne: true,
  );
}
