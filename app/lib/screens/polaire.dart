import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../l10n/app_localizations.dart';
import '../reel/depot_reel.dart';

/// Polaire des vitesses d'un bateau sous son « Log de nav de `<navigateur>`
/// sur `<bateau>` » (RG-NAV-52, D-371, TODO-5.91) : lue dans l'API
/// (`GET /v1/bateaux/{bateauId}/polaire`, calculée par le serveur) et
/// dessinée comme l'exemple choisi par l'utilisateur, avec la même géométrie
/// que le PDF et l'Application web (`server/polaire.go`) : demi-cercle, vent
/// réel en haut, cercles de vitesse en nœuds, rayons des allures nommés, une
/// courbe par force de vent avec sa légende ; puis la mention de ses limites.

/// Une case de 10° d'une courbe.
class PointPolaire {
  const PointPolaire(this.angleDegres, this.vitesseNoeuds);
  final int angleDegres;
  final double vitesseNoeuds;
}

/// Une courbe par force de vent.
class CourbePolaire {
  const CourbePolaire(this.forceNoeuds, this.points);
  final int forceNoeuds;
  final List<PointPolaire> points;
}

/// Polaire d'un bateau (schéma `Polaire`).
class Polaire {
  const Polaire(this.courbes);
  final List<CourbePolaire> courbes;

  static Polaire depuisJson(Map<String, Object?> j) {
    final courbes = <CourbePolaire>[];
    for (final c in (j['courbes'] as List?) ?? const []) {
      if (c is! Map) continue;
      final f = c['forceNoeuds'];
      if (f is! num) continue;
      final pts = <PointPolaire>[];
      for (final p in (c['points'] as List?) ?? const []) {
        if (p is! Map) continue;
        final a = p['angleDegres'], v = p['vitesseNoeuds'];
        if (a is num && v is num) pts.add(PointPolaire(a.toInt(), v.toDouble()));
      }
      pts.sort((a, b) => a.angleDegres.compareTo(b.angleDegres));
      courbes.add(CourbePolaire(f.toInt(), pts));
    }
    return Polaire(courbes);
  }
}

/// Chemin de l'API de la polaire du bateau [bateauId].
String cheminPolaire(String bateauId) => '/v1/bateaux/$bateauId/polaire';

/// Angles des allures (RG-NAV-52).
const anglesAllures = [40, 45, 55, 80, 90, 130, 180];

/// Couleurs des forces de vent, celles du serveur.
const couleursForces = {
  6: Color(0xFF4FA3D9),
  8: Color(0xFF1F6FB5),
  10: Color(0xFF2E9E6A),
  12: Color(0xFF78AA28),
  16: Color(0xFFE0A030),
  20: Color(0xFFD2603A),
  25: Color(0xFFA03070),
};

const _couleurRayon = Color(0xFFE07B39);

/// Pas des cercles de vitesse et cercle le plus grand, comme le serveur :
/// tous les 1, 2 ou 5 nœuds jusqu'au-dessus de la plus grande vitesse
/// (4 nœuds au moins).
(int pas, int haut) echellePolaire(Polaire p) {
  var maxi = 4.0;
  for (final c in p.courbes) {
    for (final pt in c.points) {
      maxi = math.max(maxi, pt.vitesseNoeuds);
    }
  }
  final pas = maxi > 12 ? 5 : (maxi > 6 ? 2 : 1);
  return (pas, (maxi / pas).ceil() * pas);
}

/// Polaire du bateau [bateauId], lue dans l'API ; rien tant qu'elle n'est
/// pas reçue, ni sans réseau.
class PolaireDuBateau extends StatefulWidget {
  const PolaireDuBateau({super.key, required this.depot, required this.bateauId});

  final DepotReel depot;
  final String bateauId;

  @override
  State<PolaireDuBateau> createState() => _PolaireDuBateauState();
}

class _PolaireDuBateauState extends State<PolaireDuBateau> {
  Polaire? _polaire;

  @override
  void initState() {
    super.initState();
    _charger();
  }

  Future<void> _charger() async {
    if (widget.depot.horsConnexion) return;
    try {
      final j = await widget.depot.api.appelObjet(
        'GET',
        cheminPolaire(widget.bateauId),
      );
      if (mounted) setState(() => _polaire = Polaire.depuisJson(j));
    } catch (e) {
      debugPrint('Polaire : $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = _polaire;
    if (p == null) return const SizedBox.shrink();
    return DessinPolaire(polaire: p);
  }
}

/// Titre, dessin, légende et mention de la polaire [polaire].
class DessinPolaire extends StatelessWidget {
  const DessinPolaire({super.key, required this.polaire});

  final Polaire polaire;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final theme = Theme.of(context);
    final allures = [
      l.polarCloseHauledTight,
      l.polarCloseHauled,
      l.polarCloseReach,
      l.polarReach,
      l.polarBeamReach,
      l.polarBroadReach,
      l.polarRunning,
    ];
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(l.polarTitle, style: theme.textTheme.titleSmall),
          const SizedBox(height: 8),
          Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 420),
              child: AspectRatio(
                aspectRatio: 420 / 530,
                child: CustomPaint(
                  key: const Key('polaire'),
                  painter: PeintrePolaire(
                    polaire: polaire,
                    ventReel: l.polarTrueWind,
                    allures: allures,
                    vitesse: (n) => n == 1 ? l.polarSpeedOne : l.polarSpeed(n),
                    texte: theme.colorScheme.onSurface,
                    cercle: theme.colorScheme.outlineVariant,
                  ),
                ),
              ),
            ),
          ),
          Wrap(
            spacing: 16,
            runSpacing: 4,
            children: [
              for (final c in polaire.courbes)
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Container(
                      width: 20,
                      height: 3,
                      color: couleursForces[c.forceNoeuds] ?? theme.colorScheme.primary,
                    ),
                    const SizedBox(width: 4),
                    Text(l.polarForce(c.forceNoeuds)),
                  ],
                ),
            ],
          ),
          const SizedBox(height: 4),
          Text(l.polarNote, style: theme.textTheme.bodySmall),
        ],
      ),
    );
  }
}

/// Dessin de la polaire, dans un repère de 420 × 530 mis à l'échelle.
class PeintrePolaire extends CustomPainter {
  PeintrePolaire({
    required this.polaire,
    required this.ventReel,
    required this.allures,
    required this.vitesse,
    required this.texte,
    required this.cercle,
  });

  final Polaire polaire;
  final String ventReel;
  final List<String> allures;
  final String Function(int noeuds) vitesse;
  final Color texte;
  final Color cercle;

  static const _largeur = 420.0, _x0 = 52.0, _r = 220.0, _hautAxe = 44.0;

  @override
  void paint(Canvas canvas, Size size) {
    final k = size.width / _largeur;
    canvas.scale(k);
    const y0 = _hautAxe + 10 + _r;
    Offset en(double angle, double r) {
      final a = angle * math.pi / 180;
      return Offset(_x0 + r * math.sin(a), y0 - r * math.cos(a));
    }

    void ecrire(String s, Offset o, {double taille = 10, bool gras = false, String ancre = 'start'}) {
      final tp = TextPainter(
        text: TextSpan(
          text: s,
          style: TextStyle(
            color: texte,
            fontSize: taille,
            fontWeight: gras ? FontWeight.bold : FontWeight.normal,
          ),
        ),
        textDirection: TextDirection.ltr,
      )..layout();
      var x = o.dx;
      if (ancre == 'end') x -= tp.width;
      if (ancre == 'middle') x -= tp.width / 2;
      tp.paint(canvas, Offset(x, o.dy - tp.height * 0.8));
    }

    final (pas, haut) = echellePolaire(polaire);
    final echelle = _r / haut;
    final trait = Paint()
      ..style = PaintingStyle.stroke
      ..strokeJoin = StrokeJoin.round
      ..strokeCap = StrokeCap.round;
    // cercles de vitesse
    for (var s = pas; s <= haut; s += pas) {
      final r = s * echelle;
      canvas.drawArc(
        Rect.fromCircle(center: const Offset(_x0, y0), radius: r),
        -math.pi / 2,
        math.pi,
        false,
        trait
          ..color = cercle
          ..strokeWidth = 0.8,
      );
      ecrire(vitesse(s), Offset(_x0 - 6, y0 - r + 4), ancre: 'end');
      ecrire(vitesse(s), Offset(_x0 - 6, y0 + r + 4), ancre: 'end');
    }
    // rayons des allures
    for (var i = 0; i < anglesAllures.length; i++) {
      final a = anglesAllures[i];
      if (a == 180) continue;
      canvas.drawLine(
        const Offset(_x0, y0),
        en(a.toDouble(), _r + 4),
        trait
          ..color = _couleurRayon
          ..strokeWidth = 0.9,
      );
      final q = en(a.toDouble(), _r + 8);
      ecrire('$a° ${allures[i]}', Offset(q.dx + 2, q.dy + 4), taille: 11);
    }
    // axe du vent : vent réel en haut, vent arrière en bas
    const bas = y0 + _r + 10;
    canvas.drawLine(
      const Offset(_x0, _hautAxe),
      const Offset(_x0, bas),
      trait
        ..color = texte
        ..strokeWidth = 1.4,
    );
    final fleche = Path()
      ..moveTo(_x0, 20)
      ..lineTo(_x0, _hautAxe - 2)
      ..moveTo(_x0 - 6, _hautAxe - 10)
      ..lineTo(_x0, _hautAxe - 2)
      ..lineTo(_x0 + 6, _hautAxe - 10);
    canvas.drawPath(
      fleche,
      trait
        ..color = _couleurRayon
        ..strokeWidth = 2.4,
    );
    ecrire(ventReel, const Offset(_x0, 14), taille: 12, gras: true, ancre: 'middle');
    ecrire('180° ${allures[6]}', const Offset(_x0, bas + 16), taille: 12, gras: true);
    // une courbe par force, coupée là où une case manque
    for (final c in polaire.courbes) {
      final coul = couleursForces[c.forceNoeuds] ?? texte;
      var morceau = <Offset>[];
      void fin() {
        if (morceau.length == 1) {
          canvas.drawCircle(morceau.first, 3, Paint()..color = coul);
        } else if (morceau.length > 1) {
          canvas.drawPath(
            Path()..addPolygon(morceau, false),
            trait
              ..color = coul
              ..strokeWidth = 2.2,
          );
        }
        morceau = <Offset>[];
      }

      var precedent = -100;
      for (final pt in c.points) {
        if (pt.angleDegres - precedent > 10) fin();
        morceau.add(en(pt.angleDegres.toDouble(), pt.vitesseNoeuds * echelle));
        precedent = pt.angleDegres;
      }
      fin();
    }
  }

  @override
  bool shouldRepaint(PeintrePolaire old) =>
      old.polaire != polaire || old.texte != texte || old.cercle != cercle;
}
