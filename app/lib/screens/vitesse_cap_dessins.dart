import 'dart:math';

import 'package:flutter/material.dart';

import '../reel/historique_vitesse.dart';
import '../reel/unite_vitesse.dart';

/// Couleurs de la boussole et du graphe de « Vitesse & cap » (D-333) : en
/// mode jour, cadran clair au bord turquoise comme une boussole de marine ;
/// en mode nuit, tout en rouge sur fond noir.
class CouleursVitesseCap {
  const CouleursVitesseCap({
    required this.bord,
    required this.cadran,
    required this.graduations,
    required this.lettres,
    required this.aiguille,
    required this.disque,
    required this.chiffre,
    required this.ligne,
    required this.aire,
    required this.grille,
    required this.texteAxe,
    required this.barreGps,
    required this.bordBarreGps,
    required this.barreVitesse,
    required this.fondBarre,
  });

  /// Couleurs du mode jour ; grille, heures et nœuds du graphe de la couleur
  /// [texte] des textes de l'écran, lisible sur son fond, clair ou sombre.
  static CouleursVitesseCap jour(Color texte) => CouleursVitesseCap(
    bord: const Color(0xFF13A6AD),
    cadran: const Color(0xFFF2F5F7),
    graduations: const Color(0xFF2A3A48),
    lettres: const Color(0xFF082B46),
    aiguille: const Color(0xFFD94343),
    disque: Colors.white,
    chiffre: const Color(0xFF082B46),
    ligne: const Color(0xFF7EDDE4),
    aire: const Color(0x337EDDE4),
    grille: texte.withValues(alpha: 0.25),
    texteAxe: texte.withValues(alpha: 0.8),
    barreGps: const Color(0xFFF59E42),
    bordBarreGps: const Color(0xFFC2560A),
    // Texte clair : thème sombre, barre claire elle aussi.
    barreVitesse: texte.computeLuminance() > 0.4
        ? const Color(0xFF7EDDE4)
        : const Color(0xFF0B7F86),
    fondBarre: Colors.transparent,
  );

  /// Couleurs du mode nuit, avec le rouge [rouge].
  static CouleursVitesseCap nuit(Color rouge) => CouleursVitesseCap(
    bord: rouge,
    cadran: Colors.black,
    graduations: rouge.withValues(alpha: 0.8),
    lettres: rouge,
    aiguille: rouge,
    disque: Colors.black,
    chiffre: rouge,
    ligne: rouge,
    aire: rouge.withValues(alpha: 0.18),
    grille: rouge.withValues(alpha: 0.3),
    texteAxe: rouge.withValues(alpha: 0.7),
    barreGps: Colors.black,
    bordBarreGps: rouge,
    barreVitesse: rouge,
    fondBarre: Colors.black,
  );

  final Color bord;
  final Color cadran;
  final Color graduations;
  final Color lettres;
  final Color aiguille;
  final Color disque;
  final Color chiffre;
  final Color ligne;
  final Color aire;
  final Color grille;
  final Color texteAxe;

  /// Petites barres du graphe de la vitesse (D-368).
  final Color barreGps;
  final Color bordBarreGps;
  final Color barreVitesse;
  final Color fondBarre;
}

/// Rayon du disque central, en part du rayon de la boussole.
const _rayonDisque = 96 / 150;

/// Boussole fixe, nord en haut (D-333) : graduations tous les 5°, degrés
/// tous les 30°, lettres N, E, S, W (en anglais dans toutes les langues),
/// une pointe rouge par route de [routes] (aucune pour une route inconnue ;
/// pleine, ou seulement bordée pour le lissage « Stable » en « Mixte »), et
/// au centre, dans un disque, la route en gros ([chiffre]).
class Boussole extends StatelessWidget {
  const Boussole({
    super.key,
    required this.routes,
    required this.chiffre,
    required this.couleurs,
    this.transparente = false,
    this.ventDegres,
  });

  /// Direction d'où vient le vent (degrés vrais) : flèche dans la rose.
  final double? ventDegres;

  /// Cadran et disque un peu transparents, pour voir au travers la courbe
  /// de cap dessinée derrière (pleine page, D-368).
  final bool transparente;

  /// Routes en degrés, chacune avec vrai si sa pointe est seulement bordée.
  final List<(double?, bool)> routes;
  final Widget chiffre;
  final CouleursVitesseCap couleurs;

  @override
  Widget build(BuildContext context) {
    return AspectRatio(
      aspectRatio: 1,
      child: LayoutBuilder(
        builder: (context, c) {
          final cote = min(c.maxWidth, c.maxHeight);
          return Stack(
            alignment: Alignment.center,
            children: [
              CustomPaint(
                size: Size.square(cote),
                painter: _PeintreBoussole(routes, couleurs, transparente, ventDegres),
              ),
              SizedBox(
                width: cote * _rayonDisque * 1.7,
                height: cote * _rayonDisque * 0.9,
                child: FittedBox(fit: BoxFit.contain, child: chiffre),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _PeintreBoussole extends CustomPainter {
  _PeintreBoussole(this.routes, this.c, this.transparente, this.ventDegres);

  final double? ventDegres;

  final List<(double?, bool)> routes;
  final CouleursVitesseCap c;
  final bool transparente;

  @override
  void paint(Canvas canvas, Size size) {
    final r = size.shortestSide / 2;
    final centre = size.center(Offset.zero);
    // Les mesures suivent un dessin de 300 points de côté (rayon 150).
    final k = r / 150;
    Offset point(double degres, double rayon) {
      final a = degres * pi / 180;
      return centre + Offset(sin(a), -cos(a)) * rayon * k;
    }

    // Bord fin, de la même épaisseur que celui du disque (D-345).
    canvas.drawCircle(
      centre,
      143 * k,
      Paint()..color = c.cadran.withValues(alpha: transparente ? 0.4 : 1),
    );
    canvas.drawCircle(
      centre,
      144.5 * k,
      Paint()
        ..color = c.bord
        ..style = PaintingStyle.stroke
        ..strokeWidth = 3 * k,
    );
    final trait = Paint()..color = c.graduations;
    for (var a = 0; a < 360; a += 5) {
      final long = a % 10 == 0;
      trait.strokeWidth = (long ? 1.6 : 1) * k;
      canvas.drawLine(
        point(a * 1.0, 142),
        point(a * 1.0, long ? 131 : 136),
        trait,
      );
    }

    void texte(
      String t,
      Offset o,
      double taille,
      Color couleur, {
      bool serif = false,
    }) {
      final tp = TextPainter(
        text: TextSpan(
          text: t,
          style: TextStyle(
            color: couleur,
            fontSize: taille * k,
            fontWeight: serif ? FontWeight.w600 : FontWeight.normal,
            fontFamily: serif ? 'serif' : null,
          ),
        ),
        textDirection: TextDirection.ltr,
      )..layout();
      tp.paint(canvas, o - Offset(tp.width / 2, tp.height / 2));
    }

    for (var a = 30; a < 360; a += 30) {
      if (a % 90 == 0) continue;
      texte('$a', point(a * 1.0, 120), 12, c.graduations);
    }
    const lettres = {'N': 0.0, 'E': 90.0, 'S': 180.0, 'W': 270.0};
    lettres.forEach(
      (l, a) => texte(l, point(a, 118), 20, c.lettres, serif: true),
    );

    for (final (route, bordee) in routes) {
      if (route == null) continue;
      final a = route * pi / 180;
      final dir = Offset(sin(a), -cos(a));
      final cote = Offset(cos(a), sin(a));
      final pointe = centre + dir * 142 * k;
      final base = centre + dir * 92 * k;
      canvas.drawPath(
        Path()
          ..moveTo(pointe.dx, pointe.dy)
          ..lineTo((base + cote * 10 * k).dx, (base + cote * 10 * k).dy)
          ..lineTo((base - cote * 10 * k).dx, (base - cote * 10 * k).dy)
          ..close(),
        Paint()
          ..color = c.aiguille
          ..style = bordee ? PaintingStyle.stroke : PaintingStyle.fill
          ..strokeWidth = 2.5 * k
          ..strokeJoin = StrokeJoin.round,
      );
    }

    final vent = ventDegres;
    if (vent != null) {
      // Flèche du vent dans la rose : de l'endroit d'où il vient (bord)
      // vers le centre, avec la pointe tournée vers le disque.
      final a = vent * pi / 180;
      final dir = Offset(sin(a), -cos(a));
      final cote = Offset(cos(a), sin(a));
      final queue = centre + dir * 130 * k;
      final pointe = centre + dir * 100 * k;
      final epaule = centre + dir * 112 * k;
      const bleu = Color(0xFF1A73E8);
      canvas.drawLine(
        queue,
        epaule,
        Paint()
          ..color = bleu
          ..strokeWidth = 5 * k
          ..strokeCap = StrokeCap.round,
      );
      canvas.drawPath(
        Path()
          ..moveTo(pointe.dx, pointe.dy)
          ..lineTo((epaule + cote * 9 * k).dx, (epaule + cote * 9 * k).dy)
          ..lineTo((epaule - cote * 9 * k).dx, (epaule - cote * 9 * k).dy)
          ..close(),
        Paint()..color = bleu,
      );
    }

    canvas.drawCircle(
      centre,
      96 * k,
      Paint()..color = c.disque.withValues(alpha: transparente ? 0.65 : 1),
    );
    canvas.drawCircle(
      centre,
      96 * k,
      Paint()
        ..color = c.bord
        ..style = PaintingStyle.stroke
        ..strokeWidth = 3 * k,
    );
  }

  @override
  bool shouldRepaint(_PeintreBoussole old) => true;
}

/// Petite barre horizontale au bord droit du graphe de la vitesse, à la
/// hauteur de [noeuds] (D-368) : « GPS », la vitesse mesurée par le GPS,
/// deux fois plus courte que « Vitesse », la vitesse pondérée du gros
/// chiffre ; seulement bordée ([bordee]) pour le lissage « Stable » en
/// « Mixte ».
class BarreVitesse {
  const BarreVitesse(this.noeuds, {this.gps = false, this.bordee = false});

  final double noeuds;
  final bool gps;
  final bool bordee;

  /// Longueurs et épaisseur, en points.
  static const longueurVitesse = 46.0;
  static const longueurGps = longueurVitesse / 2;
  static const epaisseur = 5.0;

  double get longueur => gps ? longueurGps : longueurVitesse;
}

/// Petite barre au bord droit de la courbe de cap, à la hauteur de la
/// route [degres] (0 à 360) : les mêmes que celles de la vitesse (D-368),
/// « GPS », la route mesurée par le GPS, et « Route », la route filtrée de
/// la boussole.
class BarreRoute extends BarreVitesse {
  /// [noeuds] porte la route en degrés (0 à 360).
  const BarreRoute(super.noeuds, {super.gps, super.bordee});

  double get degres => noeuds;
}

/// Graphe de la vitesse derrière le chiffre (D-333) : temps en abscisse,
/// heures rondes en hh:mm, depuis l'ouverture de l'écran (deux heures au
/// plus) ; vitesse en ordonnée, dans l'unité choisie (RG-NAV-47) ; une
/// courbe lissée par historique de [historiques] (en pointillé pour le
/// lissage « Stable » en « Mixte ») et les petites barres [barres] (D-368).
class GrapheVitesse extends StatelessWidget {
  const GrapheVitesse({
    super.key,
    required this.historiques,
    required this.maintenant,
    required this.couleurs,
    this.unite = UniteVitesse.noeuds,
    this.barres = const [],
  });

  /// Historiques, chacun avec vrai si sa courbe est en pointillé ; ils ont
  /// la même heure d'ouverture.
  final List<(HistoriqueVitesse, bool)> historiques;
  final DateTime maintenant;
  final CouleursVitesseCap couleurs;
  final UniteVitesse unite;
  final List<BarreVitesse> barres;

  @override
  Widget build(BuildContext context) {
    final debut = historiques.first.$1.debut(maintenant);
    final courbes = [
      for (final (h, pointille) in historiques)
        (
          [
            for (final morceau in h.courbe(debut, maintenant))
              [for (final (t, v) in morceau) (t, unite.depuisNoeuds(v))],
          ],
          pointille,
        ),
    ];
    var plusGrande = 0.0;
    for (final (courbe, _) in courbes) {
      for (final morceau in courbe) {
        for (final (_, v) in morceau) {
          plusGrande = max(plusGrande, v);
        }
      }
    }
    for (final b in barres) {
      plusGrande = max(plusGrande, unite.depuisNoeuds(b.noeuds));
    }
    final pas = unite == UniteVitesse.ms && plusGrande <= 5
        ? 1.0
        : plusGrande <= 12
        ? 2.0
        : plusGrande <= 30
        ? 5.0
        : plusGrande <= 80
        ? 10.0
        : 50.0;
    return CustomPaint(
      size: Size.infinite,
      painter: _PeintreGraphe(
        courbes: courbes,
        graduations: HistoriqueVitesse.graduations(debut, maintenant),
        debut: debut,
        fin: maintenant,
        mini: 0,
        maxi: max(pas, ((plusGrande + 1) / pas).ceil() * pas),
        pas: pas,
        libelle: (v) => v.round().toString(),
        barres: [for (final b in barres) (b, unite.depuisNoeuds(b.noeuds))],
        trait: couleurs.ligne,
        aire: true,
        c: couleurs,
      ),
    );
  }
}

/// Graphe de la route des dix dernières minutes, derrière la boussole, avec
/// les deux moitiés comme en pleine page (D-368) : temps en abscisse, route
/// en degrés sur trois chiffres en ordonnée ; une courbe par historique de
/// [historiques] (en pointillé pour le lissage « Stable » en « Mixte ») et
/// les petites barres [barres], placées près de la fin de la courbe.
class GrapheRoute extends StatelessWidget {
  const GrapheRoute({
    super.key,
    required this.historiques,
    required this.maintenant,
    required this.couleurs,
    this.barres = const [],
  });

  final List<(HistoriqueRoute, bool)> historiques;
  final DateTime maintenant;
  final CouleursVitesseCap couleurs;
  final List<BarreRoute> barres;

  @override
  Widget build(BuildContext context) {
    final debut = historiques.first.$1.debut(maintenant);
    final courbes = [
      for (final (h, pointille) in historiques)
        (h.courbe(debut, maintenant), pointille),
    ];
    // Routes des barres déroulées comme la courbe : pas de saut au nord.
    final reference = historiques.first.$1;
    final barresDeroulees = [
      for (final b in barres) (b, reference.deroulee(b.degres)),
    ];
    final (mini, maxi, pas) = echelleRoute([
      for (final (courbe, _) in courbes)
        for (final morceau in courbe)
          for (final (_, v) in morceau) v,
      for (final (_, v) in barresDeroulees) v,
    ]);
    return CustomPaint(
      size: Size.infinite,
      painter: _PeintreGraphe(
        courbes: courbes,
        graduations: HistoriqueVitesse.graduations(debut, maintenant),
        debut: debut,
        fin: maintenant,
        mini: mini,
        maxi: maxi,
        pas: pas,
        libelle: (v) => (v.round() % 360).toString().padLeft(3, '0'),
        barres: barresDeroulees,
        trait: couleurs.bord,
        aire: false,
        c: couleurs,
      ),
    );
  }
}

/// Bas, haut et pas de l'axe de la route (D-368) pour les routes déroulées
/// [routes] : des nombres ronds, six intervalles environ au plus ; sans
/// route, le tour complet.
(double, double, double) echelleRoute(List<double> routes) {
  if (routes.isEmpty) return (0, 360, 90);
  final bas = routes.reduce(min) - 2, haut = routes.reduce(max) + 2;
  final pas = const [10.0, 20.0, 30.0, 45.0, 90.0, 180.0].firstWhere(
    (p) => (haut - bas) / p <= 5,
    orElse: () => ((haut - bas) / 5 / 360).ceil() * 360.0,
  );
  return ((bas / pas).floor() * pas, (haut / pas).ceil() * pas, pas);
}

class _PeintreGraphe extends CustomPainter {
  _PeintreGraphe({
    required this.courbes,
    required this.graduations,
    required this.debut,
    required this.fin,
    required this.mini,
    required this.maxi,
    required this.pas,
    required this.libelle,
    required this.barres,
    required this.trait,
    required this.aire,
    required this.c,
  });

  final List<(List<List<(double, double)>>, bool)> courbes;
  final List<DateTime> graduations;
  final DateTime debut;
  final DateTime fin;

  /// Axe vertical : de [mini] à [maxi], un trait tous les [pas].
  final double mini;
  final double maxi;
  final double pas;
  final String Function(double) libelle;

  /// Petites barres et leur valeur dans l'unité de l'axe.
  final List<(BarreVitesse, double)> barres;

  /// Couleur de la courbe ; [aire] : surface colorée sous la courbe.
  final Color trait;
  final bool aire;
  final CouleursVitesseCap c;

  static const _gauche = 4.0, _haut = 8.0;
  static const _droite = margeDroiteGraphe, _bas = margeBasGraphe;

  @override
  void paint(Canvas canvas, Size size) {
    final x0 = _gauche, x1 = size.width - _droite;
    final y0 = size.height - _bas, yHaut = _haut;
    if (x1 <= x0 || y0 <= yHaut) return;

    double y(double v) => y0 - (v - mini) / (maxi - mini) * (y0 - yHaut);
    double x(double t) => x0 + t * (x1 - x0);

    final grille = Paint()
      ..color = c.grille
      ..strokeWidth = 1;
    void texte(String t, Offset o, {bool centre = false}) {
      final tp = TextPainter(
        text: TextSpan(
          text: t,
          style: TextStyle(color: c.texteAxe, fontSize: 12),
        ),
        textDirection: TextDirection.ltr,
      )..layout();
      tp.paint(canvas, o - Offset(centre ? tp.width / 2 : 0, tp.height / 2));
    }

    for (var v = mini; v <= maxi; v += pas) {
      canvas.drawLine(Offset(x0, y(v)), Offset(x1, y(v)), grille);
      texte(libelle(v), Offset(x1 + 6, y(v)));
    }

    final duree = fin.difference(debut).inMilliseconds;
    final reperes = [
      for (final h in graduations)
        (h, x(h.difference(debut).inMilliseconds / duree)),
    ];
    for (final (_, xx) in reperes) {
      for (var yy = yHaut; yy < y0; yy += 5) {
        canvas.drawLine(Offset(xx, yy), Offset(xx, min(yy + 2, y0)), grille);
      }
    }
    for (final (h, xx) in etiquettesHeures(reperes, x0, x1)) {
      texte(heureMinute(h), Offset(xx, y0 + _bas / 2), centre: true);
    }

    final pinceau = Paint()
      ..color = trait
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2.5
      ..strokeJoin = StrokeJoin.round;
    for (final (courbe, pointille) in courbes) {
      for (final morceau in courbe) {
        final pts = [for (final (t, v) in morceau) Offset(x(t), y(v))];
        final ligne = Path()..moveTo(pts.first.dx, pts.first.dy);
        for (var i = 0; i < pts.length - 1; i++) {
          // Catmull-Rom vers Bézier : courbe lisse passant par les points.
          final p0 = i > 0 ? pts[i - 1] : pts[i];
          final p1 = pts[i], p2 = pts[i + 1];
          final p3 = i + 2 < pts.length ? pts[i + 2] : p2;
          final a = p1 + (p2 - p0) / 6, b = p2 - (p3 - p1) / 6;
          ligne.cubicTo(a.dx, a.dy, b.dx, b.dy, p2.dx, p2.dy);
        }
        if (pointille) {
          canvas.drawPath(_pointille(ligne), pinceau);
          continue;
        }
        if (aire) {
          final surface = Path.from(ligne)
            ..lineTo(pts.last.dx, y0)
            ..lineTo(pts.first.dx, y0)
            ..close();
          canvas.drawPath(surface, Paint()..color = c.aire);
        }
        canvas.drawPath(ligne, pinceau);
      }
    }

    for (final (b, v) in barres) {
      final r = Rect.fromLTWH(
        x1 - b.longueur,
        y(v) - BarreVitesse.epaisseur / 2,
        b.longueur,
        BarreVitesse.epaisseur,
      );
      dessinerBarre(canvas, r, c, gps: b.gps, bordee: b.bordee);
    }
  }

  /// Le tracé [ligne] en tirets de 8 points espacés de 6.
  static Path _pointille(Path ligne) {
    final resultat = Path();
    for (final morceau in ligne.computeMetrics()) {
      for (var d = 0.0; d < morceau.length; d += 14) {
        resultat.addPath(morceau.extractPath(d, d + 8), Offset.zero);
      }
    }
    return resultat;
  }

  @override
  bool shouldRepaint(_PeintreGraphe old) => true;
}

/// Places des heures sous l'axe du temps, entre [gauche] et [droite] : une
/// heure coupée par un bord est retirée s'il en reste au moins 5, sinon
/// écrite juste à côté de son trait (D-345).
List<(DateTime, double)> etiquettesHeures(
  List<(DateTime, double)> reperes,
  double gauche,
  double droite,
) {
  final mini = gauche + 16, maxi = droite - 8;
  final l = [...reperes];
  if (l.length > 5 && l.first.$2 < mini) l.removeAt(0);
  if (l.length > 5 && l.last.$2 > maxi) l.removeLast();
  return [for (final (h, x) in l) (h, x.clamp(mini, maxi))];
}

/// Place des graduations à droite et des heures en bas des graphes.
const margeDroiteGraphe = 30.0, margeBasGraphe = 20.0;

/// Barre d'une vitesse dans [r], sur le graphe ou dans sa légende (D-368).
void dessinerBarre(
  Canvas canvas,
  Rect r,
  CouleursVitesseCap c, {
  required bool gps,
  bool bordee = false,
}) {
  final fond = gps
      ? c.barreGps
      : bordee
      ? c.fondBarre
      : c.barreVitesse;
  canvas.drawRect(r, Paint()..color = fond);
  canvas.drawRect(
    r.deflate(0.75),
    Paint()
      ..color = gps ? c.bordBarreGps : c.barreVitesse
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5,
  );
}

/// Barre de la légende, à la même échelle que sur le graphe : celle du GPS
/// deux fois plus courte.
class BarreLegende extends StatelessWidget {
  const BarreLegende({super.key, required this.gps, required this.couleurs});

  final bool gps;
  final CouleursVitesseCap couleurs;

  @override
  Widget build(BuildContext context) => CustomPaint(
    size: Size(gps ? 9 : 18, 7),
    painter: _PeintreBarre(gps, couleurs),
  );
}

class _PeintreBarre extends CustomPainter {
  _PeintreBarre(this.gps, this.c);

  final bool gps;
  final CouleursVitesseCap c;

  @override
  void paint(Canvas canvas, Size size) =>
      dessinerBarre(canvas, Offset.zero & size, c, gps: gps);

  @override
  bool shouldRepaint(_PeintreBarre old) => old.gps != gps || old.c != c;
}

/// Rose de l'angle du vent réel (RG-NAV-44, D-394) : le bateau vers le haut,
/// une flèche à l'angle d'où vient le vent, positif vers tribord (à droite).
class RoseVent extends StatelessWidget {
  const RoseVent({
    super.key,
    required this.angle,
    required this.couleurs,
    required this.couleurFleche,
    this.taille = 72,
  });

  final double angle;
  final CouleursVitesseCap couleurs;
  final Color couleurFleche;
  final double taille;

  @override
  Widget build(BuildContext context) => CustomPaint(
    size: Size.square(taille),
    painter: _RoseVentPainter(angle, couleurs, couleurFleche),
  );
}

class _RoseVentPainter extends CustomPainter {
  _RoseVentPainter(this.angle, this.couleurs, this.couleurFleche);
  final double angle;
  final CouleursVitesseCap couleurs;
  final Color couleurFleche;

  @override
  void paint(Canvas canvas, Size size) {
    final k = size.width / 200;
    canvas.translate(size.width / 2, size.height / 2);
    canvas.scale(k);
    canvas.drawCircle(
      Offset.zero,
      90,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 4
        ..color = couleurs.bord,
    );
    canvas.drawPath(
      Path()
        ..moveTo(0, -40)
        ..lineTo(14, 25)
        ..lineTo(0, 15)
        ..lineTo(-14, 25)
        ..close(),
      Paint()..color = couleurs.graduations.withValues(alpha: 0.6),
    );
    canvas.rotate(angle * pi / 180);
    final p = Paint()
      ..color = couleurFleche
      ..strokeWidth = 10
      ..strokeCap = StrokeCap.butt;
    canvas.drawLine(const Offset(0, -88), const Offset(0, -50), p);
    canvas.drawPath(
      Path()
        ..moveTo(-9, -60)
        ..lineTo(0, -45)
        ..lineTo(9, -60)
        ..close(),
      p..style = PaintingStyle.fill,
    );
  }

  @override
  bool shouldRepaint(_RoseVentPainter o) =>
      o.angle != angle ||
      o.couleurs != couleurs ||
      o.couleurFleche != couleurFleche;
}
