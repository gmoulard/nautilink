import 'dart:async';
import 'dart:math';

import 'package:flutter/material.dart';

import '../depot/depot.dart';
import '../reel/cap_boussole.dart';
import '../reel/unite_vitesse.dart';
import 'instrument_courbes.dart';
import 'instrument_rose.dart';
import 'mode_nuit.dart';

/// Instrument « Rose & courbes » de « Instruments » (RG-NAV-73 à RG-NAV-75) :
/// en portrait la rose en haut, à sa hauteur de carré, et les courbes sur
/// tout le reste ; en paysage côte à côte à parts égales ; un seul abonnement
/// au GPS. Toucher la rose ou le graphe les met en pleine page (nouveau
/// toucher : retour) ; glisser sur la rose change d'instrument ; sur les
/// courbes, le doigt règle la vue (seul un glissement parti du bord de
/// l'écran change d'instrument, par « Instruments »).
class InstrumentRoseCourbes extends StatefulWidget {
  const InstrumentRoseCourbes({
    super.key,
    required this.positions,
    this.unite = UniteVitesse.noeuds,
    this.ventRecu,
    this.journal,
    this.aller,
    this.boussole,
  });

  final CapBoussole? boussole;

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

  /// Orientation de la rose, gardée d'une page à l'autre.
  final _orientation = ValueNotifier<double>(0);

  @override
  void dispose() {
    _orientation.dispose();
    super.dispose();
  }

  Widget _rose() => InstrumentRose(
    positions: widget.positions,
    mesures: _mesures,
    unite: widget.unite,
    ventRecu: widget.ventRecu,
    journal: widget.journal,
    orientationGardee: _orientation,
    boussole: widget.boussole,
  );

  Widget _courbes(VoidCallback toucher, {Key? key}) => InstrumentCourbes(
    key: key,
    positions: widget.positions,
    mesures: _mesures,
    unite: widget.unite,
    journal: widget.journal,
    onToucher: toucher,
  );

  /// Ouvre [contenu] en pleine page ; il reçoit de quoi la fermer.
  void _pleinePage(Widget Function(VoidCallback fermer) contenu) {
    unawaited(
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (context) => ValueListenableBuilder(
            valueListenable: modeNuit,
            builder: (context, nuit, _) => ThemeNuit(
              child: Scaffold(
                key: const Key('pleine-page'),
                backgroundColor: nuit ? Colors.black : null,
                body: SafeArea(
                  child: contenu(() => Navigator.of(context).pop()),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _partieRose() => GestureDetector(
    key: const Key('partie-rose'),
    behavior: HitTestBehavior.opaque,
    onTap: () => _pleinePage(
      (fermer) => GestureDetector(
        key: const Key('rose-pleine-page'),
        behavior: HitTestBehavior.opaque,
        onTap: fermer,
        child: _rose(),
      ),
    ),
    onHorizontalDragEnd: _glisser,
    child: _rose(),
  );

  @override
  Widget build(BuildContext context) {
    final courbes = _courbes(
      () => _pleinePage(_courbes),
      key: const Key('partie-courbes'),
    );
    if (MediaQuery.orientationOf(context) == Orientation.landscape) {
      return Row(
        children: [
          Expanded(child: _partieRose()),
          Expanded(child: courbes),
        ],
      );
    }
    return LayoutBuilder(
      builder: (context, c) {
        // La rose à sa hauteur de carré, en laissant aux courbes de quoi se
        // lire sur un écran peu haut.
        final cote = min(
          c.maxWidth,
          max(c.maxHeight * 0.45, c.maxHeight - 240),
        );
        return Column(
          children: [
            SizedBox(width: c.maxWidth, height: cote, child: _partieRose()),
            Expanded(child: courbes),
          ],
        );
      },
    );
  }
}
