import 'package:flutter/material.dart';

/// Logo officiel de Google (« G » multicolore) ou d'Apple (pomme noire) sur
/// les boutons « Continuer avec Google » et « Continuer avec Apple »
/// (RG-CPT-02, RG-CPT-11). Images dans `assets/identites/` (1x, 2x, 3x).
/// Atténué quand le bouton est désactivé.
class LogoIdentite extends StatelessWidget {
  const LogoIdentite(this.fournisseur, {super.key, this.actif = true});

  /// 'google' ou 'apple'.
  final String fournisseur;
  final bool actif;

  @override
  Widget build(BuildContext context) {
    return Opacity(
      opacity: actif ? 1 : 0.38,
      child: Image.asset(
        'assets/identites/$fournisseur.png',
        width: 22,
        height: 22,
        excludeFromSemantics: true,
      ),
    );
  }
}
