import 'dart:math';

import 'package:flutter/material.dart';

import '../reel/historique_vitesse.dart';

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
  });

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
                painter: _PeintreBoussole(routes, couleurs),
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
  _PeintreBoussole(this.routes, this.c);

  final List<(double?, bool)> routes;
  final CouleursVitesseCap c;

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
    canvas.drawCircle(centre, 146 * k, Paint()..color = c.bord);
    canvas.drawCircle(centre, 143 * k, Paint()..color = c.cadran);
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

    canvas.drawCircle(centre, 96 * k, Paint()..color = c.disque);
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

/// Graphe de la vitesse derrière le chiffre (D-333) : temps en abscisse,
/// heures rondes en hh:mm, depuis l'ouverture de l'écran (deux heures au
/// plus) ; vitesse en nœuds en ordonnée ; une courbe lissée par historique
/// de [historiques] (en pointillé pour le lissage « Stable » en « Mixte »).
class GrapheVitesse extends StatelessWidget {
  const GrapheVitesse({
    super.key,
    required this.historiques,
    required this.maintenant,
    required this.couleurs,
  });

  /// Historiques, chacun avec vrai si sa courbe est en pointillé ; ils ont
  /// la même heure d'ouverture.
  final List<(HistoriqueVitesse, bool)> historiques;
  final DateTime maintenant;
  final CouleursVitesseCap couleurs;

  @override
  Widget build(BuildContext context) {
    final debut = historiques.first.$1.debut(maintenant);
    return CustomPaint(
      size: Size.infinite,
      painter: _PeintreGraphe(
        courbes: [
          for (final (h, pointille) in historiques)
            (h.courbe(debut, maintenant), pointille),
        ],
        graduations: HistoriqueVitesse.graduations(debut, maintenant),
        debut: debut,
        fin: maintenant,
        c: couleurs,
      ),
    );
  }
}

class _PeintreGraphe extends CustomPainter {
  _PeintreGraphe({
    required this.courbes,
    required this.graduations,
    required this.debut,
    required this.fin,
    required this.c,
  });

  final List<(List<List<(double, double)>>, bool)> courbes;
  final List<DateTime> graduations;
  final DateTime debut;
  final DateTime fin;
  final CouleursVitesseCap c;

  static const _gauche = 4.0, _droite = 30.0, _haut = 8.0, _bas = 20.0;

  @override
  void paint(Canvas canvas, Size size) {
    final x0 = _gauche, x1 = size.width - _droite;
    final y0 = size.height - _bas, yHaut = _haut;
    if (x1 <= x0 || y0 <= yHaut) return;

    var plusGrande = 0.0;
    for (final (courbe, _) in courbes) {
      for (final m in courbe) {
        for (final (_, v) in m) {
          plusGrande = max(plusGrande, v);
        }
      }
    }
    final pasV = plusGrande <= 12
        ? 2.0
        : plusGrande <= 30
        ? 5.0
        : plusGrande <= 80
        ? 10.0
        : 50.0;
    final maxV = max(pasV, ((plusGrande + 1) / pasV).ceil() * pasV);
    double y(double v) => y0 - v / maxV * (y0 - yHaut);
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

    for (var v = 0.0; v <= maxV; v += pasV) {
      canvas.drawLine(Offset(x0, y(v)), Offset(x1, y(v)), grille);
      texte(v.round().toString(), Offset(x1 + 6, y(v)));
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

    final trait = Paint()
      ..color = c.ligne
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
          canvas.drawPath(_pointille(ligne), trait);
          continue;
        }
        final aire = Path.from(ligne)
          ..lineTo(pts.last.dx, y0)
          ..lineTo(pts.first.dx, y0)
          ..close();
        canvas.drawPath(aire, Paint()..color = c.aire);
        canvas.drawPath(ligne, trait);
      }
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
