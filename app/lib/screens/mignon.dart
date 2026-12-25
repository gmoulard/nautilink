import 'dart:async';
import 'dart:math';

import 'package:flutter/material.dart';

import '../depot/depot.dart';
import 'mode_nuit.dart';

/// Les 14 mignons, dans l'ordre de passage, le même que sur l'Application web
/// (RG-NAV-77) ; images tirées de `docs/etudes/mignons.html`.
const mignons = [
  'poulpe',
  'hippocampe',
  'sousmarin',
  'poisson',
  'baleine',
  'tortue',
  'calamar',
  'crevette',
  'oursin',
  'crabe',
  'kitesurf',
  'planche',
  'voilier',
  'plongeur',
];

/// Mignon affiché : un par minute, d'après l'heure UTC, donc le même au même
/// moment sur le téléphone et le Web ; [decalage] compte les touchers de la
/// minute en cours.
String mignonDe(DateTime heure, [int decalage = 0]) =>
    mignons[(heure.millisecondsSinceEpoch ~/ 60000 + decalage) %
        mignons.length];

/// Coupé dans les essais (`flutter_test_config.dart`) : le mignon redessine
/// l'écran sans cesse, et `pumpAndSettle` ne finirait jamais.
bool mignonActif = true;

/// 4 × 6 mm en points logiques (160 par pouce).
const tailleMignon = Size(4 * 160 / 25.4, 6 * 160 / 25.4);

/// Zone de toucher autour du mignon, jamais sur un bouton.
const margeMignon = 6.0;

/// Au-delà de cette part de l'écran, une zone à toucher (carte, instrument)
/// n'est pas un bouton.
const _partMaxBouton = .35;

/// Mignon qui se balade par-dessus tous les écrans de la vraie application
/// (RG-NAV-77) ; la démonstration, figée, n'en a pas (D-144).
class MignonCalque extends StatefulWidget {
  const MignonCalque({super.key, required this.child, this.horloge});
  final Widget child;
  final DateTime Function()? horloge;

  @override
  State<MignonCalque> createState() => _MignonCalqueState();
}

class _MignonCalqueState extends State<MignonCalque> {
  final _contenu = GlobalKey();

  @override
  Widget build(BuildContext context) {
    final depot = DepotScope.of(context);
    final visible =
        mignonActif &&
        !depot.demonstration &&
        (depot.parametres?.mignon ?? true);
    return Stack(
      fit: StackFit.expand,
      children: [
        KeyedSubtree(key: _contenu, child: widget.child),
        if (visible)
          Positioned.fill(
            child: _Mignon(
              contenu: _contenu,
              horloge: widget.horloge ?? DateTime.now,
            ),
          ),
      ],
    );
  }
}

class _Etat {
  const _Etat(this.position, this.nom, this.gauche);

  /// Coin haut gauche ; nul quand aucune place n'est libre.
  final Offset? position;
  final String nom;
  final bool gauche;

  @override
  bool operator ==(Object other) =>
      other is _Etat &&
      other.position == position &&
      other.nom == nom &&
      other.gauche == gauche;

  @override
  int get hashCode => Object.hash(position, nom, gauche);
}

class _Mignon extends StatefulWidget {
  const _Mignon({required this.contenu, required this.horloge});
  final GlobalKey contenu;
  final DateTime Function() horloge;

  @override
  State<_Mignon> createState() => _MignonState();
}

class _MignonState extends State<_Mignon> with WidgetsBindingObserver {
  static const _pas = Duration(milliseconds: 66);
  final _hasard = Random();
  late final _etat = ValueNotifier(
    _Etat(null, mignonDe(widget.horloge()), false),
  );
  Timer? _minuteur;
  Offset? _position;
  late double _angle = _hasard.nextDouble() * 2 * pi;
  List<Rect> _boutons = const [];
  Rect _zone = Rect.zero;
  int _tic = 0;
  int _pause = 0;
  int _decalage = 0;
  int _minute = 0;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _minute = widget.horloge().millisecondsSinceEpoch ~/ 60000;
    _demarrer();
  }

  void _demarrer() {
    _minuteur ??= Timer.periodic(_pas, (_) => _avancer());
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState s) {
    if (s == AppLifecycleState.resumed) {
      _demarrer();
    } else {
      _minuteur?.cancel();
      _minuteur = null;
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _minuteur?.cancel();
    _etat.dispose();
    super.dispose();
  }

  bool get _immobile =>
      MediaQuery.disableAnimationsOf(context) ||
      View.of(context).platformDispatcher.accessibilityFeatures.reduceMotion;

  /// Boutons de l'écran affiché, dans les coordonnées du calque.
  List<Rect> _releverBoutons() {
    final racine = widget.contenu.currentContext;
    final calque = context.findRenderObject();
    if (racine == null || calque is! RenderBox || !calque.hasSize) {
      return const [];
    }
    final surfaceMax = calque.size.width * calque.size.height * _partMaxBouton;
    final rects = <Rect>[];
    void visiter(Element e) {
      if (_estBouton(e.widget)) {
        final boite = e.findRenderObject();
        if (boite is RenderBox && boite.attached && boite.hasSize) {
          final r = MatrixUtils.transformRect(
            boite.getTransformTo(null),
            Offset.zero & boite.size,
          ).shift(-calque.localToGlobal(Offset.zero));
          if (r.width * r.height < surfaceMax && !r.isEmpty) rects.add(r);
        }
      }
      // Écrans recouverts laissés de côté.
      e.debugVisitOnstageChildren(visiter);
    }

    (racine as Element).debugVisitOnstageChildren(visiter);
    return rects;
  }

  static bool _estBouton(Widget w) =>
      w is ButtonStyleButton ||
      w is IconButton ||
      w is Switch ||
      w is Checkbox ||
      w is Radio ||
      w is Slider ||
      w is TextField ||
      (w is InkResponse &&
          (w.onTap != null || w.onLongPress != null || w.onTapDown != null)) ||
      (w is GestureDetector &&
          (w.onTap != null || w.onLongPress != null || w.onTapUp != null));

  bool _libre(Offset p) {
    final r = (p & tailleMignon).inflate(margeMignon);
    if (r.left < _zone.left ||
        r.top < _zone.top ||
        r.right > _zone.right ||
        r.bottom > _zone.bottom) {
      return false;
    }
    return !_boutons.any(r.overlaps);
  }

  Offset? _placeLibre() {
    final l = _zone.width - tailleMignon.width;
    final h = _zone.height - tailleMignon.height;
    if (l <= 0 || h <= 0) return null;
    for (var i = 0; i < 200; i++) {
      final p = _zone.topLeft.translate(
        _hasard.nextDouble() * l,
        _hasard.nextDouble() * h,
      );
      if (_libre(p)) return p;
    }
    return null;
  }

  void _avancer() {
    if (!mounted) return;
    final media = MediaQuery.of(context);
    final zone = media.padding.deflateRect(Offset.zero & media.size);
    _zone = Rect.fromLTRB(
      zone.left,
      zone.top,
      zone.right,
      min(zone.bottom, media.size.height - media.viewInsets.bottom),
    );
    if (_tic++ % 4 == 0) _boutons = _releverBoutons();
    final minute = widget.horloge().millisecondsSinceEpoch ~/ 60000;
    if (minute != _minute) {
      _minute = minute;
      _decalage = 0;
    }
    var p = _position;
    if (p == null || !_libre(p)) {
      p = _placeLibre();
    } else if (!_immobile) {
      if (_pause > 0) {
        _pause--;
      } else {
        _angle += (_hasard.nextDouble() - .5) * .5;
        const v = 1.3;
        final dx = cos(_angle) * v, dy = sin(_angle) * v;
        if (_libre(p.translate(dx, dy))) {
          p = p.translate(dx, dy);
        } else if (_libre(p.translate(-dx, dy))) {
          _angle = pi - _angle;
          p = p.translate(-dx, dy);
        } else if (_libre(p.translate(dx, -dy))) {
          _angle = -_angle;
          p = p.translate(dx, -dy);
        } else {
          _angle += pi;
        }
        if (_hasard.nextDouble() < .015) _pause = 10 + _hasard.nextInt(20);
      }
    }
    _position = p;
    _etat.value = _Etat(
      p,
      mignonDe(widget.horloge(), _decalage),
      cos(_angle) < 0,
    );
  }

  /// Toucher : le mignon suivant, sur cet appareil, jusqu'à la minute suivante.
  void _suivant() {
    _decalage++;
    _etat.value = _Etat(
      _position,
      mignonDe(widget.horloge(), _decalage),
      _etat.value.gauche,
    );
  }

  @override
  Widget build(BuildContext context) => ValueListenableBuilder(
    valueListenable: _etat,
    builder: (context, etat, _) => Stack(
      children: [
        if (etat.position case final p?)
          Positioned(
            left: p.dx - margeMignon,
            top: p.dy - margeMignon,
            width: tailleMignon.width + 2 * margeMignon,
            height: tailleMignon.height + 2 * margeMignon,
            child: GestureDetector(
              key: const Key('mignon'),
              // Les glissements passent au travers, vers la page dessous.
              behavior: HitTestBehavior.translucent,
              excludeFromSemantics: true,
              onTap: _suivant,
              child: IgnorePointer(
                child: Padding(
                  padding: const EdgeInsets.all(margeMignon),
                  child: ValueListenableBuilder(
                    valueListenable: modeNuit,
                    builder: (context, nuit, image) => nuit
                        ? ColorFiltered(colorFilter: _rouge, child: image)
                        : image!,
                    child: Transform.flip(
                      flipX: etat.gauche,
                      child: Image.asset(
                        'assets/mignons/${etat.nom}.png',
                        key: Key('mignon-${etat.nom}'),
                        excludeFromSemantics: true,
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
      ],
    ),
  );
}

/// Mode nuit (RG-NAV-46) : rien de blanc ni de clair, le mignon passe au rouge.
const _rouge = ColorFilter.matrix([
  .21, .72, .07, 0, 0, //
  0, 0, 0, 0, 0,
  0, 0, 0, 0, 0,
  0, 0, 0, 1, 0,
]);
