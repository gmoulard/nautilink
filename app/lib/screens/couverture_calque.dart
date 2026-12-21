import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';

import '../reel/couverture_tuiles.dart';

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

/// Calques de la couverture, dessinés comme sur la carte publique
/// (RG-NAV-64) : les dalles de l'Arcep servent de masque ; un voile de la
/// couleur de l'opérateur (≈ 6,5 % où il y a du réseau, la moitié par usage)
/// et des hachures fines (trait de 1,3 px environ tous les 16 px, opacité
/// 0,33) : `\` pour Internet, `/` pour appels et SMS, croisées pour les deux.
List<Widget> calquesCouverture(CouvertureCarte c) => [
  for (final (usage, fournisseur) in [
    (usageInternet, c.internet),
    (usageSms, c.sms),
  ])
    TileLayer(
      key: Key('carte-couverture-$usage'),
      urlTemplate: '{z}/{x}/{y}',
      tileProvider: fournisseur,
      minNativeZoom: zoomMin,
      maxNativeZoom: zoomMax,
      minZoom: zoomMin.toDouble(),
      tileBuilder: (context, tuile, _) =>
          _hachurer(tuile, c.couleur, usage == usageInternet),
    ),
];

/// Écart horizontal entre deux traits : 256 / 11 px, pour un motif continu
/// d'une dalle à l'autre (≈ 16,5 px entre deux traits).
const double _pas = 256 / 11;

Widget _hachurer(Widget tuile, Color couleur, bool internet) {
  final trait = couleur.withValues(alpha: 0.33);
  final voile = couleur.withValues(alpha: 0.0325);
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
      [trait, trait, voile, voile],
      [0, f, f, 1],
      TileMode.repeated,
    ),
    child: tuile,
  );
}
