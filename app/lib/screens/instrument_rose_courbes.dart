import 'dart:async';

import 'package:flutter/material.dart';

import '../depot/depot.dart';
import '../reel/unite_vitesse.dart';
import 'instrument_courbes.dart';
import 'instrument_rose.dart';

/// Instrument « Rose & courbes » de « Instruments » (RG-NAV-73 à RG-NAV-75,
/// D-20dec26-20:07-940) : la rose en haut et les courbes dessous, à parts
/// égales, côte à côte en paysage, sur une seule page et avec un seul
/// abonnement au GPS. Toucher ou glisser sur la rose change d'instrument ;
/// sur les courbes, le doigt règle la vue (seul un glissement parti du bord
/// de l'écran change d'instrument, par « Instruments »).
class InstrumentRoseCourbes extends StatefulWidget {
  const InstrumentRoseCourbes({
    super.key,
    required this.positions,
    this.unite = UniteVitesse.noeuds,
    this.ventRecu,
    this.journal,
    this.aller,
  });

  final SourcePosition positions;
  final UniteVitesse unite;
  final Map<String, Object?>? Function()? ventRecu;
  final List<MesureVitesse> Function()? journal;

  /// Instrument suivant (1) ou précédent (−1).
  final void Function(int pas)? aller;

  @override
  State<InstrumentRoseCourbes> createState() => _InstrumentRoseCourbesState();
}

class _InstrumentRoseCourbesState extends State<InstrumentRoseCourbes> {
  /// Un seul abonnement au GPS pour les deux parties, arrêté quand elles
  /// le quittent.
  late final Stream<MesureVitesse> _mesures = widget.positions
      .mesuresVitesse()
      .asBroadcastStream(onCancel: (s) => unawaited(s.cancel()));

  void _glisser(DragEndDetails d) {
    final v = d.primaryVelocity ?? 0;
    if (v < -250) {
      widget.aller?.call(1);
    } else if (v > 250) {
      widget.aller?.call(-1);
    }
  }

  @override
  Widget build(BuildContext context) {
    final paysage = MediaQuery.orientationOf(context) == Orientation.landscape;
    final parties = [
      Expanded(
        child: GestureDetector(
          key: const Key('partie-rose'),
          behavior: HitTestBehavior.opaque,
          onTap: () => widget.aller?.call(1),
          onHorizontalDragEnd: _glisser,
          child: InstrumentRose(
            positions: widget.positions,
            mesures: _mesures,
            unite: widget.unite,
            ventRecu: widget.ventRecu,
            journal: widget.journal,
          ),
        ),
      ),
      Expanded(
        child: InstrumentCourbes(
          key: const Key('partie-courbes'),
          positions: widget.positions,
          mesures: _mesures,
          unite: widget.unite,
          journal: widget.journal,
          onToucher: () => widget.aller?.call(1),
        ),
      ),
    ];
    return paysage ? Row(children: parties) : Column(children: parties);
  }
}
