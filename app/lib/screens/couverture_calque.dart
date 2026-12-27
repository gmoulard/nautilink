import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';

import '../reel/couverture_tuiles.dart';
import '../reel/depot_reel.dart';

/// Couleur du calque de chaque opérateur, la même que sur la carte publique
/// (RG-NAV-64, `couleursReseaux` du serveur) ; réseaux d'outre-mer : celle
/// de l'opérateur de métropole du même groupe, sinon gris-vert.
Color couleurOperateur(String code) => switch (code) {
  'orange' || 'orca' => const Color(0xFFFF7900),
  'sfr' || 'srr' => const Color(0xFFE2001A),
  'bouygues' => const Color(0xFF0077C8),
  'free' || 'frca' => const Color(0xFF5B2A86),
  _ => const Color(0xFF2E7D6B),
};

/// Vert du bouton de la couverture sur la carte de « Instruments »
/// (RG-NAV-65) : celui de l'ancien bouton vert « Instruments ».
const vertCouverture = Color(0xFF2E7D32);

/// Couverture de l'opérateur du téléphone à dessiner sur une carte : un
/// fournisseur de dalles par usage (gardées au départ, lues sans réseau,
/// RG-NAV-58) et la couleur de l'opérateur.
class CouvertureCarte {
  const CouvertureCarte({
    required this.internet,
    required this.sms,
    required this.couleur,
  });
  final TileProvider internet, sms;
  final Color couleur;
}

/// Opacité du voile de la couverture, la même que sur le Web (RG-NAV-64).
const double opaciteVoile = 0.065;

/// Calques de la couverture, dessinés comme sur la carte publique
/// (RG-NAV-64) : les dalles de l'Arcep servent de masque. Un voile de la
/// couleur de l'opérateur (6,5 %) couvre l'union des zones Internet et
/// appels et SMS, sans être plus foncé là où elles se recouvrent
/// (D-21dec26-09:32-534) : les deux usages y sont peints en couleur pleine
/// puis l'ensemble est rendu à 6,5 % d'un seul tenant. Par-dessus, des
/// hachures fines (trait de 1,3 px environ tous les 16 px, opacité 0,33) :
/// `\` pour Internet, `/` pour appels et SMS, croisées pour les deux.
List<Widget> calquesCouverture(CouvertureCarte c) {
  final usages = [(usageInternet, c.internet), (usageSms, c.sms)];
  TileLayer couche(TileProvider fournisseur, Key cle, TileBuilder dessin) =>
      TileLayer(
        key: cle,
        urlTemplate: '{z}/{x}/{y}',
        tileProvider: fournisseur,
        minNativeZoom: zoomMin,
        maxNativeZoom: zoomMax,
        minZoom: zoomMin.toDouble(),
        tileBuilder: dessin,
      );
  return [
    Opacity(
      key: const Key('carte-couverture-voile'),
      opacity: opaciteVoile,
      child: Stack(
        children: [
          for (final (usage, fournisseur) in usages)
            couche(
              fournisseur,
              Key('carte-couverture-voile-$usage'),
              (context, tuile, _) => _remplir(tuile, c.couleur),
            ),
        ],
      ),
    ),
    for (final (usage, fournisseur) in usages)
      couche(
        fournisseur,
        Key('carte-couverture-$usage'),
        (context, tuile, _) =>
            _hachurer(tuile, c.couleur, usage == usageInternet),
      ),
  ];
}

/// Zone couverte de la dalle peinte en couleur pleine : le voile est
/// appliqué une seule fois à l'union des deux usages.
Widget _remplir(Widget tuile, Color couleur) => ColorFiltered(
  colorFilter: ColorFilter.mode(couleur, BlendMode.srcIn),
  child: tuile,
);

/// Écart horizontal entre deux traits : 256 / 11 px, pour un motif continu
/// d'une dalle à l'autre (≈ 16,5 px entre deux traits).
const double _pas = 256 / 11;

Widget _hachurer(Widget tuile, Color couleur, bool internet) {
  final trait = couleur.withValues(alpha: 0.33);
  // Entre les traits, rien : le voile est un calque à part (union).
  final vide = couleur.withValues(alpha: 0);
  // Fraction de la période occupée par le trait (1,3 px sur ≈ 16,5 px).
  final f = 1.3 / (_pas / math.sqrt2);
  return ShaderMask(
    blendMode: BlendMode.srcIn,
    shaderCallback: (_) => ui.Gradient.linear(
      Offset.zero,
      // Perpendiculaire aux traits : `\` va vers (1, 1), donc (1, −1).
      internet
          ? const Offset(_pas / 2, -_pas / 2)
          : const Offset(_pas / 2, _pas / 2),
      [trait, trait, vide, vide],
      [0, f, f, 1],
      TileMode.repeated,
    ),
    child: tuile,
  );
}

/// Couverture de l'opérateur du téléphone, Orange s'il est inconnu, lue sur
/// le téléphone dans les 30 km du départ (RG-NAV-58, RG-NAV-65).
CouvertureCarte couvertureDuTelephone(DepotReel depot) {
  final op = depot.reseauCouverture.code;
  return CouvertureCarte(
    internet: depot.tuilesCouverture.fournisseur(op, usageInternet),
    sms: depot.tuilesCouverture.fournisseur(op, usageSms),
    couleur: couleurOperateur(op),
  );
}

/// Petit bouton vert de la couverture (RG-NAV-58, RG-NAV-65), de la même
/// largeur que « Recentrer » : une antenne en traits ; [actif] : couverture
/// affichée.
class BoutonCouverture extends StatelessWidget {
  const BoutonCouverture({
    super.key,
    required this.actif,
    required this.onPressed,
    required this.libelle,
    this.heroTag,
  });
  final bool actif;
  final VoidCallback onPressed;
  final String libelle;
  final Object? heroTag;

  @override
  Widget build(BuildContext context) => FloatingActionButton.small(
    heroTag: heroTag,
    tooltip: libelle,
    backgroundColor: vertCouverture,
    foregroundColor: Colors.white,
    onPressed: onPressed,
    child: Semantics(
      label: libelle,
      toggled: actif,
      child: const CustomPaint(
        size: Size(22, 22),
        painter: AntenneCouverture(),
      ),
    ),
  );
}

/// Petite antenne en traits du bouton de la couverture : un mât et deux
/// paires d'ondes.
class AntenneCouverture extends CustomPainter {
  const AntenneCouverture();

  @override
  void paint(Canvas canvas, Size size) {
    final k = size.width / 24;
    final p = Paint()
      ..color = Colors.white
      ..strokeWidth = 2 * k
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round;
    final c = Offset(12 * k, 9 * k);
    canvas.drawLine(c, Offset(12 * k, 22 * k), p);
    canvas.drawCircle(c, 1.5 * k, p);
    for (final r in [5.0, 9.0]) {
      final rect = Rect.fromCircle(center: c, radius: r * k);
      canvas.drawArc(rect, math.pi * 0.75, math.pi * 0.5, false, p);
      canvas.drawArc(rect, -math.pi * 0.25, math.pi * 0.5, false, p);
    }
  }

  @override
  bool shouldRepaint(AntenneCouverture old) => false;
}
