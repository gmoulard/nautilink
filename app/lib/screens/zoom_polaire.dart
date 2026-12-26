import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';

/// Zoom d'une polaire (RG-NAV-84) : pincer à deux doigts, double toucher,
/// déplacement de l'image agrandie ; un double toucher ramène à la taille
/// d'origine. Le zoom est gardé quand le dessin change (polaire en direct).
class ZoomPolaire extends StatefulWidget {
  const ZoomPolaire({super.key, required this.child});
  final Widget child;

  @override
  State<ZoomPolaire> createState() => _ZoomPolaireState();
}

class _ZoomPolaireState extends State<ZoomPolaire> {
  final _vue = TransformationController();
  Offset _toucher = Offset.zero;
  int _doigts = 0;
  bool _agrandie = false;

  @override
  void initState() {
    super.initState();
    _vue.addListener(_suivre);
  }

  @override
  void dispose() {
    _vue.dispose();
    super.dispose();
  }

  void _suivre() {
    final agrandie = _vue.value.getMaxScaleOnAxis() > 1.01;
    if (agrandie != _agrandie) setState(() => _agrandie = agrandie);
  }

  void _doubleToucher() {
    _vue.value = _agrandie
        ? Matrix4.identity()
        : (Matrix4.identity()
            ..translateByDouble(-_toucher.dx, -_toucher.dy, 0, 1)
            ..scaleByDouble(2, 2, 1, 1));
  }

  void _compter(int pas) => setState(() => _doigts += pas);

  @override
  Widget build(BuildContext context) {
    final media = MediaQuery.of(context);
    // Image agrandie ou deux doigts posés : le geste va au zoom avant le
    // défilement de la page.
    final prioritaire = _agrandie || _doigts > 1;
    return Listener(
      onPointerDown: (_) => _compter(1),
      onPointerUp: (_) => _compter(-1),
      onPointerCancel: (_) => _compter(-1),
      child: MediaQuery(
        data: media.copyWith(
          gestureSettings: prioritaire
              ? const DeviceGestureSettings(touchSlop: 4)
              : media.gestureSettings,
        ),
        child: GestureDetector(
          onDoubleTapDown: (d) => _toucher = d.localPosition,
          onDoubleTap: _doubleToucher,
          child: InteractiveViewer(
            key: const Key('polaire-zoom'),
            transformationController: _vue,
            maxScale: 6,
            child: widget.child,
          ),
        ),
      ),
    );
  }
}
