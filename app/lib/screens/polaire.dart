import 'dart:math';

import 'package:flutter/material.dart';

import '../l10n/app_localizations.dart';
import '../reel/api.dart';
import '../reel/depot_reel.dart';
import '../theme.dart';

/// Polaire des vitesses (RG-NAV-52, D-372) : « Polaire du bateau » sous
/// chaque log de nav, « Polaire de la navigation » sur l'écran de détail
/// d'une navigation terminée. Lue dans l'API (`GET …/polaire`) et dessinée
/// comme celle de l'Application web : cercle entier, vent réel en haut,
/// tribord amures à droite, bâbord amures à gauche, une courbe par force de
/// vent, lissée, coupée là où les cases manquent.

/// Polaire reçue du serveur (schéma `Polaire`).
class DonneesPolaire {
  const DonneesPolaire({
    required this.pourcentage,
    required this.voilures,
    required this.points,
    required this.courbes,
  });
  final bool pourcentage;
  final List<String> voilures;
  final int points;
  final List<CourbePolaire> courbes;

  static DonneesPolaire depuisJson(Map<String, Object?> j) => DonneesPolaire(
    pourcentage: j['unite'] == 'pourcentage',
    voilures: [
      for (final v in (j['voilures'] as List?) ?? const [])
        if (v is String) v,
    ],
    points: (j['points'] as num?)?.toInt() ?? 0,
    courbes: [
      for (final c in (j['courbes'] as List?) ?? const [])
        if (c is Map) CourbePolaire.depuisJson(c),
    ],
  );

  /// Plus grande valeur dessinée ; 0 sans aucune case.
  double get maximum {
    var m = 0.0;
    for (final c in courbes) {
      for (final v in [...c.tribord, ...c.babord]) {
        if (v != null && v > m) m = v;
      }
    }
    return m;
  }
}

class CourbePolaire {
  const CourbePolaire({
    required this.force,
    required this.tribord,
    required this.babord,
  });
  final double force;

  /// Cases de 5° (36, D-462), de 0 à 180° ; le serveur d'avant en donnait 18
  /// de 10° : la largeur d'une case est 180 / nombre de cases ; nulle : pas
  /// assez de points.
  final List<double?> tribord;
  final List<double?> babord;

  static List<double?> _cases(Object? l) {
    final n = l is List ? max(18, l.length) : 18;
    final r = List<double?>.filled(n, null);
    if (l is List) {
      for (var i = 0; i < l.length; i++) {
        final v = l[i];
        if (v is num) r[i] = v.toDouble();
      }
    }
    return r;
  }

  static CourbePolaire depuisJson(Map j) => CourbePolaire(
    force: (j['forceNoeuds'] as num?)?.toDouble() ?? 0,
    tribord: _cases(j['tribord']),
    babord: _cases(j['babord']),
  );
}

/// Forces classiques et leurs couleurs, dans l'ordre fixe de l'Application
/// web (server/polaire.go) ; forces de la navigation : par rang.
const forcesClassiques = [6.0, 8.0, 10.0, 12.0, 16.0, 20.0, 25.0];
const couleursPolaire = [
  Color(0xFF257DE0),
  Color(0xFFF47230),
  Color(0xFF00B894),
  Color(0xFFF2A600),
  Color(0xFFEE7FAC),
  Color(0xFF008A17),
  Color(0xFF6A4CE2),
  Color(0xFFEC4647),
];

Color couleurForce(double force, int rang, bool forcesNavigation) {
  if (!forcesNavigation) {
    final i = forcesClassiques.indexOf(force);
    if (i >= 0) return couleursPolaire[i];
  }
  return couleursPolaire[rang % couleursPolaire.length];
}

/// Rayons des allures nommés (RG-NAV-52).
const anglesAllures = [40.0, 45.0, 55.0, 80.0, 90.0, 130.0, 180.0];

/// Allures de « Polaire en direct » (RG-NAV-71, D-453) : limites des
/// secteurs, puis noms au milieu de leur secteur (bout au vent et vent
/// arrière, sur l'axe, sont écrits en haut et en bas).
const limitesAlluresDirectes = [30.0, 45.0, 60.0, 90.0, 110.0, 140.0, 160.0];
const alluresDirectes = [
  (37.5, '30–45°'),
  (52.5, '45–60°'),
  (90.0, '90°'),
  (125.0, '110–140°'),
  (150.0, '140–160°'),
];

/// Pas des cercles gradués : 1, 2 ou 5 nœuds ; 10, 20, 25 ou 50 %.
double pasGraduation(double max, bool pourcentage) {
  final pas = pourcentage ? [10.0, 20.0, 25.0, 50.0] : [1.0, 2.0, 5.0, 10.0];
  for (final p in pas) {
    if (max / p <= 5) return p;
  }
  return pas.last;
}

/// Bloc de la polaire, avec ses trois choix : « Nœuds » / « % du vent »,
/// « Forces classiques » / « Forces de la navigation », voilure.
class PolaireVitesses extends StatefulWidget {
  const PolaireVitesses({
    super.key,
    required this.depot,
    required this.chemin,
    this.titre,
    this.masquerSiVide = false,
    this.suite,
  });
  final DepotReel depot;

  /// Navigation terminée (RG-NAV-72, D-452) : rien, pas même le titre ni
  /// [suite], tant que la polaire n'a aucune case (pas assez de points).
  final bool masquerSiVide;

  /// Sous la polaire, montré avec elle (« Rejouer la polaire »).
  final Widget? suite;

  /// `/v1/bateaux/{id}/polaire` ou `/v1/navigations/{id}/polaire`.
  final String chemin;

  /// Titre au-dessus des choix ; nul sous un titre repliable.
  final String? titre;

  @override
  State<PolaireVitesses> createState() => _PolaireVitessesState();
}

class _PolaireVitessesState extends State<PolaireVitesses> {
  bool pourcentage = false, forcesNavigation = false;
  String voilure = '';
  DonneesPolaire? polaire;
  List<String> voilures = const [];
  bool erreur = false;
  int _demande = 0;

  @override
  void initState() {
    super.initState();
    _charger();
  }

  @override
  void didUpdateWidget(PolaireVitesses avant) {
    super.didUpdateWidget(avant);
    if (avant.chemin != widget.chemin) _charger();
  }

  Future<void> _charger() async {
    final n = ++_demande;
    setState(() => erreur = false);
    try {
      final r = await widget.depot.api.appelObjet(
        'GET',
        widget.chemin,
        parametres: {
          if (pourcentage) 'unite': 'pourcentage',
          if (forcesNavigation) 'forces': 'navigation',
          if (voilure.isNotEmpty) 'voilure': voilure,
        },
      );
      if (!mounted || n != _demande) return;
      final p = DonneesPolaire.depuisJson(r);
      setState(() {
        polaire = p;
        // Voilures de toute la polaire, gardées quand une voilure est choisie.
        if (voilure.isEmpty || p.voilures.length > voilures.length) {
          voilures = p.voilures;
        }
      });
    } on HorsConnexion {
      if (mounted && n == _demande) setState(() => erreur = true);
    } on ErreurApi {
      if (mounted && n == _demande) setState(() => erreur = true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final p = polaire;
    final petit = Theme.of(context).textTheme.bodySmall;
    if (widget.masquerSiVide &&
        voilure.isEmpty &&
        (erreur || p == null || p.maximum <= 0)) {
      return const SizedBox.shrink();
    }
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (widget.titre case final t?) ...[
            Text(t, style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
          ],
          Wrap(
            spacing: 8,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              SegmentedButton<bool>(
                key: const Key('polaire-unite'),
                showSelectedIcon: false,
                segments: [
                  ButtonSegment(value: false, label: Text(l.polarKnots)),
                  ButtonSegment(value: true, label: Text(l.polarPercent)),
                ],
                selected: {pourcentage},
                onSelectionChanged: (s) {
                  pourcentage = s.first;
                  _charger();
                },
              ),
              SegmentedButton<bool>(
                key: const Key('polaire-forces'),
                showSelectedIcon: false,
                segments: [
                  ButtonSegment(
                    value: false,
                    label: Text(l.polarClassicForces),
                  ),
                  ButtonSegment(value: true, label: Text(l.polarVoyageForces)),
                ],
                selected: {forcesNavigation},
                onSelectionChanged: (s) {
                  forcesNavigation = s.first;
                  _charger();
                },
              ),
              if (voilures.isNotEmpty)
                DropdownButton<String>(
                  key: const Key('polaire-voilure'),
                  value: voilures.contains(voilure) ? voilure : '',
                  items: [
                    DropdownMenuItem(value: '', child: Text(l.polarAllSails)),
                    for (final v in voilures)
                      DropdownMenuItem(value: v, child: Text(v)),
                  ],
                  onChanged: (v) {
                    voilure = v ?? '';
                    _charger();
                  },
                ),
            ],
          ),
          const SizedBox(height: 8),
          if (erreur)
            Text(l.polarUnavailable, key: const Key('polaire-erreur'))
          else if (p == null)
            const Center(child: CircularProgressIndicator())
          else if (p.maximum <= 0)
            Text(l.polarEmpty, key: const Key('polaire-vide'))
          else ...[
            DessinPolaire(polaire: p, forcesNavigation: forcesNavigation),
            Wrap(
              spacing: 12,
              runSpacing: 4,
              children: [
                for (final (i, c) in p.courbes.indexed)
                  Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Container(
                        width: 18,
                        height: 3,
                        color: couleurForce(c.force, i, forcesNavigation),
                      ),
                      const SizedBox(width: 4),
                      Text(
                        '${_nombre(c.force)} ${l.polarKnotsShort}',
                        style: petit,
                      ),
                    ],
                  ),
              ],
            ),
          ],
          if (p != null && !erreur) ...[
            const SizedBox(height: 6),
            Text(l.polarNote(p.points), style: petit),
          ],
          if (p != null && !erreur && p.maximum > 0)
            TableauOptimal(polaire: p),
          ?widget.suite,
        ],
      ),
    );
  }
}

String _nombre(double v) =>
    v == v.roundToDouble() ? v.toInt().toString() : v.toString();

/// Dessin de la polaire, carré, à la largeur disponible.
class DessinPolaire extends StatelessWidget {
  const DessinPolaire({
    super.key,
    required this.polaire,
    required this.forcesNavigation,
    this.echelleFixe,
    this.trainee = const [],
    this.moment,
    this.horloge,
    this.direct = false,
  });
  final DonneesPolaire polaire;
  final bool forcesNavigation;

  /// Polaire en direct : allures de D-453 au lieu de celles de RG-NAV-52.
  final bool direct;
  final double? echelleFixe;
  final List<PointTrace> trainee;
  final PointTrace? moment;
  final String? horloge;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final nuit = estNuit(context);
    final texte = Theme.of(context).colorScheme.onSurface;
    return AspectRatio(
      aspectRatio: 1,
      child: CustomPaint(
        key: const Key('polaire-dessin'),
        painter: PeintrePolaire(
          polaire: polaire,
          forcesNavigation: forcesNavigation,
          textes: (
            ventReel: l.polarTrueWind,
            tribord: l.polarStarboard,
            babord: l.polarPort,
            unite: polaire.pourcentage ? '%' : l.polarKnotsShort,
            allures: direct
                ? [
                    l.allureHeadToWind,
                    l.allureCloseHauled,
                    l.allureCloseReach,
                    l.allureBeamReach,
                    l.allureBroadReach,
                    l.allureDeepReach,
                    l.allureRunning,
                  ]
                : [
                    l.pointCloseHauledTight,
                    l.pointCloseHauled,
                    l.pointCloseReach,
                    l.pointBeamReachOpen,
                    l.pointBeam,
                    l.pointBroadReach,
                    l.pointRunning,
                  ],
          ),
          direct: direct,
          texte: nuit ? rougeNuit : texte,
          police: Theme.of(context).textTheme.bodySmall ?? const TextStyle(),
          trait: nuit
              ? rougeNuit.withValues(alpha: 0.35)
              : texte.withValues(alpha: 0.18),
          nuit: nuit,
          echelleFixe: echelleFixe,
          trainee: trainee,
          moment: moment,
          horloge: horloge,
        ),
      ),
    );
  }
}

/// Point posé sur la polaire en direct (RG-NAV-63) : traînée et point du
/// moment ; [age] de 0 (maintenant) à 1 (il y a 10 minutes).
typedef PointTrace = ({double angle, double valeur, bool tribord, double age});

typedef TextesPolaire = ({
  String ventReel,
  String tribord,
  String babord,
  String unite,
  List<String> allures,
});

class PeintrePolaire extends CustomPainter {
  PeintrePolaire({
    required this.polaire,
    required this.forcesNavigation,
    required this.textes,
    required this.texte,
    required this.trait,
    required this.nuit,
    this.police = const TextStyle(),
    this.echelleFixe,
    this.trainee = const [],
    this.moment,
    this.horloge,
    this.direct = false,
  });
  final DonneesPolaire polaire;

  /// Allures de « Polaire en direct » (D-453).
  final bool direct;

  /// Polaire en direct (RG-NAV-63) : échelle gardée pendant l'animation,
  /// points des 10 dernières minutes, point du moment en rouge, heure.
  final double? echelleFixe;
  final List<PointTrace> trainee;
  final PointTrace? moment;
  final String? horloge;

  /// Police du thème de l'application.
  final TextStyle police;
  final bool forcesNavigation;
  final TextesPolaire textes;
  final Color texte, trait;

  /// Mode nuit : courbes en rouge, plus ou moins sombres, pour ne rien
  /// éclairer (RG-NAV-46).
  final bool nuit;

  @override
  void paint(Canvas canvas, Size size) {
    final cote = size.shortestSide;
    final centre = size.center(Offset.zero) + Offset(0, cote * 0.02);
    final rayon = cote * 0.32;
    final plusGrand = max(polaire.maximum, echelleFixe ?? 0);
    if (plusGrand <= 0) {
      // Sans point : le cercle seul, comme sur l'Application web.
      canvas.drawCircle(
        centre,
        rayon,
        Paint()
          ..color = trait
          ..style = PaintingStyle.stroke
          ..strokeWidth = 1,
      );
      return;
    }
    final pas = pasGraduation(plusGrand, polaire.pourcentage);
    final echelle = pas * (plusGrand / pas).ceil();
    double r(double v) => v / echelle * rayon;
    Offset xy(double angle, double v, bool tribord) {
      final a = angle * pi / 180;
      final x = r(v) * sin(a);
      return centre + Offset(tribord ? x : -x, -r(v) * cos(a));
    }

    final taille = max(9.0, cote / 38);
    void ecrire(
      String t,
      Offset o, {
      TextAlign aligne = TextAlign.center,
      bool gras = false,
    }) {
      final tp = TextPainter(
        text: TextSpan(
          text: t,
          style: police.copyWith(
            color: texte,
            fontSize: taille,
            height: 1.1,
            fontWeight: gras ? FontWeight.w600 : FontWeight.normal,
          ),
        ),
        textAlign: aligne,
        textDirection: TextDirection.ltr,
      )..layout();
      final dx = switch (aligne) {
        TextAlign.left => 0.0,
        TextAlign.right => tp.width,
        _ => tp.width / 2,
      };
      // Gardé dans le dessin : un écran de téléphone est étroit.
      final x = (o.dx - dx)
          .clamp(0.0, max(0.0, size.width - tp.width))
          .toDouble();
      tp.paint(canvas, Offset(x, o.dy - tp.height / 2));
    }

    final grille = Paint()
      ..color = trait
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1;
    for (var v = pas; v <= echelle + 1e-9; v += pas) {
      canvas.drawCircle(centre, r(v), grille);
      ecrire(
        '${_nombre(v)} ${textes.unite}',
        centre - Offset(0, r(v) + taille * 0.7),
      );
    }
    if (direct) {
      final pointille = Paint()
        ..color = trait
        ..strokeWidth = 1;
      for (final a in limitesAlluresDirectes) {
        for (final tri in [true, false]) {
          // Pointillé : 12 tirets le long du rayon.
          final bout = xy(a, echelle, tri);
          for (var k = 0; k < 12; k++) {
            canvas.drawLine(
              Offset.lerp(centre, bout, k / 12)!,
              Offset.lerp(centre, bout, (k + .5) / 12)!,
              pointille,
            );
          }
        }
      }
      for (final (i, (a, angle)) in alluresDirectes.indexed) {
        ecrire('${textes.allures[i + 1]}\n$angle', xy(a, echelle * 1.16, true));
      }
    } else {
      for (final (i, a) in anglesAllures.indexed) {
        for (final tri in [true, false]) {
          canvas.drawLine(centre, xy(a, echelle, tri), grille);
        }
        if (a == 45 || a == 180) continue;
        // Nom sur deux lignes, centré au bout du rayon : tient sur un
        // téléphone étroit.
        ecrire(
          '${textes.allures[i]}\n${a.toInt()}°',
          xy(a, echelle * 1.16, true) +
              Offset(0, a == 80 ? -taille * 0.7 : (a == 90 ? taille * 0.7 : 0)),
        );
      }
    }
    ecrire(
      direct
          ? '▼ ${textes.ventReel} · ${textes.allures[0]} 0°'
          : '▼ ${textes.ventReel}',
      centre - Offset(0, rayon + taille * 2.4),
      gras: true,
    );
    ecrire(textes.allures[6], centre + Offset(0, rayon + taille * 1.4));
    ecrire(
      '${textes.tribord} →',
      Offset(size.width - 2, taille),
      aligne: TextAlign.right,
    );
    ecrire('← ${textes.babord}', Offset(2, taille), aligne: TextAlign.left);

    for (final (rang, c) in polaire.courbes.indexed) {
      var couleur = couleurForce(c.force, rang, forcesNavigation);
      if (nuit) {
        couleur = rougeNuit.withValues(
          alpha: 0.4 + 0.6 * (rang + 1) / polaire.courbes.length,
        );
      }
      final ligne = Paint()
        ..color = couleur
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2
        ..strokeCap = StrokeCap.round
        ..strokeJoin = StrokeJoin.round;
      final point = Paint()..color = couleur;
      for (final tri in [true, false]) {
        final vals = tri ? c.tribord : c.babord;
        for (final m in morceaux(vals)) {
          final pts = [for (final k in m) xy((k + 0.5) * 180 / vals.length, vals[k]!, tri)];
          canvas.drawPath(cheminLisse(pts), ligne);
          for (final q in pts) {
            canvas.drawCircle(q, 3, point);
          }
        }
      }
    }

    // Polaire en direct : traînée, plus pâle avec l'âge, puis le point du
    // moment (RG-NAV-63).
    final encre = nuit ? rougeNuit : texte;
    for (final p in trainee) {
      canvas.drawCircle(
        xy(p.angle, p.valeur, p.tribord),
        4,
        Paint()..color = encre.withValues(alpha: 0.1 + 0.7 * (1 - p.age)),
      );
    }
    if (moment case final m?) {
      final o = xy(m.angle, m.valeur, m.tribord);
      final rouge = nuit ? rougeNuit : const Color(0xFFEC4647);
      canvas.drawCircle(o, 12, Paint()..color = rouge.withValues(alpha: 0.25));
      canvas.drawCircle(o, 6, Paint()..color = rouge);
      canvas.drawCircle(
        o,
        6,
        Paint()
          ..color = nuit ? Colors.black : Colors.white
          ..style = PaintingStyle.stroke
          ..strokeWidth = 1.5,
      );
    }
    if (horloge case final h?) {
      final tp = TextPainter(
        text: TextSpan(
          text: h,
          style: police.copyWith(
            color: texte,
            fontSize: taille * 2,
            fontWeight: FontWeight.bold,
            fontFeatures: const [FontFeature.tabularFigures()],
          ),
        ),
        textDirection: TextDirection.ltr,
      )..layout();
      tp.paint(
        canvas,
        Offset(size.width - tp.width - 2, size.height - tp.height - 2),
      );
    }
  }

  @override
  bool shouldRepaint(PeintrePolaire old) =>
      old.polaire != polaire ||
      old.forcesNavigation != forcesNavigation ||
      old.texte != texte ||
      old.nuit != nuit ||
      old.echelleFixe != echelleFixe ||
      old.trainee != trainee ||
      old.moment != moment ||
      old.horloge != horloge;
}

/// Suites de cases consécutives qui ont une valeur.
List<List<int>> morceaux(List<double?> vals) {
  final r = <List<int>>[];
  var cour = <int>[];
  for (var i = 0; i < vals.length; i++) {
    if (vals[i] == null) {
      if (cour.isNotEmpty) r.add(cour);
      cour = [];
    } else {
      cour.add(i);
    }
  }
  if (cour.isNotEmpty) r.add(cour);
  return r;
}

/// Courbe de Catmull-Rom qui passe par [pts], comme l'Application web.
Path cheminLisse(List<Offset> pts) {
  final p = Path()..moveTo(pts.first.dx, pts.first.dy);
  for (var i = 0; i + 1 < pts.length; i++) {
    final p0 = pts[max(i - 1, 0)], p1 = pts[i], p2 = pts[i + 1];
    final p3 = pts[min(i + 2, pts.length - 1)];
    final c1 = p1 + (p2 - p0) / 6;
    final c2 = p2 - (p3 - p1) / 6;
    p.cubicTo(c1.dx, c1.dy, c2.dx, c2.dy, p2.dx, p2.dy);
  }
  return p;
}


/// Valeurs optimales d'une courbe de force, d'un côté (RG-NAV-74, D-462) :
/// meilleur angle de remontée (VMG = V × cos a) et de descente
/// (V × cos (180° − a)), avec leur vitesse en nœuds.
typedef Optimum = ({double angle, double vitesse});

({Optimum? remontee, Optimum? descente}) optimaux(
  CourbePolaire c,
  bool tribord,
  bool pourcentage,
) {
  final v = tribord ? c.tribord : c.babord;
  final n = v.length;
  Optimum? haut, bas;
  var mh = 0.0, mb = 0.0;
  for (var i = 0; i < n; i++) {
    final x = v[i];
    if (x == null) continue;
    // Une valeur n'est donnée que si une case voisine a des points.
    final voisine =
        (i > 0 && v[i - 1] != null) || (i + 1 < n && v[i + 1] != null);
    if (!voisine) continue;
    final angle = (i + 0.5) * 180 / n;
    final nds = pourcentage ? x * c.force / 100 : x;
    final r = angle * pi / 180;
    final vmg = nds * cos(r);
    if (vmg > mh) {
      mh = vmg;
      haut = (angle: angle, vitesse: nds);
    }
    if (-vmg > mb) {
      mb = -vmg;
      bas = (angle: angle, vitesse: nds);
    }
  }
  return (remontee: haut, descente: bas);
}

String _un(double v) => v.toStringAsFixed(1).replaceAll('.', ',');

String _angleTxt(double a) =>
    a == a.roundToDouble() ? '${a.toInt()}°' : '${_un(a)}°';

/// Tableau des valeurs optimales sous le dessin de la polaire : par force
/// et par côté, meilleur angle de remontée et de descente, puis la vitesse
/// optimale de chaque case de 5° (RG-NAV-74).
class TableauOptimal extends StatelessWidget {
  const TableauOptimal({super.key, required this.polaire});
  final DonneesPolaire polaire;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final petit = Theme.of(context).textTheme.bodySmall;
    String cellule(Optimum? o) =>
        o == null ? '–' : '${_angleTxt(o.angle)} · ${_un(o.vitesse)} ${l.polarKnotsShort}';
    final lignes = <TableRow>[
      TableRow(
        children: [
          for (final t in ['', '', l.polarUpwind, l.polarDownwind])
            Padding(
              padding: const EdgeInsets.all(2),
              child: Text(t, style: petit?.copyWith(fontWeight: FontWeight.bold)),
            ),
        ],
      ),
      for (final c in polaire.courbes)
        for (final tri in [true, false])
          () {
            final o = optimaux(c, tri, polaire.pourcentage);
            return TableRow(
              children: [
                for (final t in [
                  tri ? '${_nombre(c.force)} ${l.polarKnotsShort}' : '',
                  tri ? l.polarStarboard : l.polarPort,
                  cellule(o.remontee),
                  cellule(o.descente),
                ])
                  Padding(
                    padding: const EdgeInsets.all(2),
                    child: Text(t, style: petit),
                  ),
              ],
            );
          }(),
    ];
    final n = polaire.courbes.fold<int>(
      0,
      (m, c) => max(m, max(c.tribord.length, c.babord.length)),
    );
    final cases = [
      for (var i = 0; i < n; i++)
        if (polaire.courbes.any(
          (c) =>
              (i < c.tribord.length && c.tribord[i] != null) ||
              (i < c.babord.length && c.babord[i] != null),
        ))
          i,
    ];
    String val(List<double?> v, int i) =>
        i < v.length && v[i] != null ? _un(v[i]!) : '–';
    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            l.polarOptimalTitle,
            style: Theme.of(context).textTheme.titleSmall,
          ),
          const SizedBox(height: 4),
          Table(
            key: const Key('polaire-optimaux'),
            defaultColumnWidth: const IntrinsicColumnWidth(),
            children: lignes,
          ),
          ExpansionTile(
            key: const Key('polaire-vitesses-angle'),
            tilePadding: EdgeInsets.zero,
            title: Text(l.polarSpeedByAngle, style: petit),
            children: [
              SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                child: Table(
                  defaultColumnWidth: const IntrinsicColumnWidth(),
                  children: [
                    TableRow(
                      children: [
                        const SizedBox.shrink(),
                        for (final c in polaire.courbes)
                          Padding(
                            padding: const EdgeInsets.all(2),
                            child: Text(
                              '${_nombre(c.force)} ${l.polarKnotsShort}',
                              style: petit?.copyWith(
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                          ),
                      ],
                    ),
                    for (final i in cases)
                      TableRow(
                        children: [
                          Padding(
                            padding: const EdgeInsets.all(2),
                            child: Text(
                              _angleTxt((i + 0.5) * 180 / n),
                              style: petit,
                            ),
                          ),
                          for (final c in polaire.courbes)
                            Padding(
                              padding: const EdgeInsets.all(2),
                              child: Text(
                                '${val(c.tribord, i)} / ${val(c.babord, i)}',
                                style: petit,
                              ),
                            ),
                        ],
                      ),
                  ],
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
