import 'dart:async';
import 'dart:math';

import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart' show LatLng;

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/filtre_vitesse.dart';
import '../reel/frequence_gps.dart';
import '../reel/tuiles_prechargement.dart';
import '../theme.dart';
import 'couverture_calque.dart';
import 'dashboard.dart' show SeaMap;
import 'suivi_reel.dart' show MentionCarte, fondsEnCache;

/// Carte plein écran du bouton « Carte » (RG-NAV-65, D-421) : point bleu de
/// la position actuelle, trait rouge vers le cap (route lissée « Réactif »)
/// qui sort de l'écran, carte recentrée à la demande (« Recentrer », D-442), nord en haut, zoom par
/// pincement, double toucher et boutons + et −, « Retour » en bas à droite.
class CarteCapScreen extends StatefulWidget {
  const CarteCapScreen({
    super.key,
    required this.positions,
    this.journal,
    this.retour = true,
    this.couverture,
  });
  final SourcePosition positions;

  /// Faux dans « Instruments » (RG-NAV-73) : pas de « Retour », c'est la
  /// flèche de la ligne du haut.
  final bool retour;

  /// Mesures du GPS de la navigation en cours : trajet déjà fait, tracé
  /// sur la carte (RG-NAV-68) ; vide sans navigation.
  final List<MesureVitesse> Function()? journal;

  /// Couverture du réseau de l'opérateur du téléphone (RG-NAV-65) : petit
  /// bouton vert au-dessus de « Recentrer » ; aucun bouton sans elle.
  final CouvertureCarte? couverture;

  @override
  State<CarteCapScreen> createState() => _CarteCapScreenState();
}

class _CarteCapScreenState extends State<CarteCapScreen> {
  final _carte = MapController();
  final _filtre = FiltreVitesseRoute();
  StreamSubscription<MesureVitesse>? _abonnement;
  LatLng? _point;
  double? _cap;
  bool _prete = false;

  /// Couverture affichée ; masquée à l'ouverture (RG-NAV-65).
  bool _couverture = false;

  @override
  void initState() {
    super.initState();
    ecransGpsRapides.value++; // RG-NAV-70, D-447
    _abonnement = widget.positions.mesuresVitesse().listen((m) {
      _filtre.ajouter(m);
      final la = m.latitude, lo = m.longitude;
      if (!mounted) return;
      setState(() {
        if (la != null && lo != null) _point = LatLng(la, lo);
        _cap = _filtre.valeurA(m.heure).routeDegres;
      });
      // D-442 : la carte ne se recentre plus d'elle-même (« Recentrer »).
    });
  }

  @override
  void dispose() {
    ecransGpsRapides.value--;
    unawaited(_abonnement?.cancel());
    super.dispose();
  }

  /// Trajet de la navigation : positions du journal du GPS, puis la
  /// position du moment (RG-NAV-68).
  List<LatLng> _trajet() => [
    for (final m in widget.journal?.call() ?? const <MesureVitesse>[])
      if (m.latitude != null && m.longitude != null)
        LatLng(m.latitude!, m.longitude!),
    ?_point,
  ];

  void _recentrer() {
    final p = _point;
    if (p != null && _prete) _carte.move(p, _carte.camera.zoom);
  }

  void _zoomer(double pas) {
    final c = _carte.camera;
    _carte.move(c.center, (c.zoom + pas).clamp(2, 18).toDouble());
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final p = _point;
    return Scaffold(
      backgroundColor: const Color(0xFFDCEFF8),
      body: Stack(
        children: [
          if (p == null)
            Center(
              child: Text(
                l.mapWaitingPosition,
                key: const Key('carte-attente'),
                style: const TextStyle(color: Colors.black87, fontSize: 18),
              ),
            )
          else
            FlutterMap(
              key: const Key('carte-cap'),
              mapController: _carte,
              options: MapOptions(
                initialCenter: p,
                initialZoom: 13,
                minZoom: 2,
                maxZoom: 18,
                backgroundColor: const Color(0xFFDCEFF8),
                onMapReady: () => _prete = true,
                interactionOptions: const InteractionOptions(
                  flags: InteractiveFlag.all & ~InteractiveFlag.rotate,
                ),
              ),
              children: [
                if (SeaMap.tilesEnabled) ...[
                  TileLayer(
                    urlTemplate: modeleFondCarte,
                    tileProvider: fondsEnCache(),
                    userAgentPackageName: 'fr.nautilink.nautilink',
                  ),
                  TileLayer(
                    urlTemplate: modeleBaliseCarte,
                    tileProvider: fondsEnCache(),
                    userAgentPackageName: 'fr.nautilink.nautilink',
                  ),
                ],
                if (_couverture && widget.couverture != null)
                  ...calquesCouverture(widget.couverture!),
                if (_trajet() case final t when t.length > 1)
                  PolylineLayer(
                    polylines: [
                      Polyline(
                        points: t,
                        strokeWidth: 3.5,
                        color: NlColors.ink,
                      ),
                    ],
                  ),
                _TraitCap(point: p, cap: _cap),
                MarkerLayer(
                  markers: [
                    Marker(
                      point: p,
                      width: 22,
                      height: 22,
                      child: Container(
                        key: const Key('carte-point'),
                        decoration: BoxDecoration(
                          color: Colors.blue,
                          shape: BoxShape.circle,
                          border: Border.all(color: Colors.white, width: 3),
                        ),
                      ),
                    ),
                  ],
                ),
                const MentionCarte(),
              ],
            ),
          SafeArea(
            child: Align(
              alignment: Alignment.bottomRight,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(12, 12, 12, 28),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    if (p != null) ...[
                      // RG-NAV-65 : couverture du réseau du téléphone,
                      // petit bouton vert de la même largeur.
                      if (widget.couverture != null) ...[
                        FloatingActionButton.small(
                          key: const Key('carte-couverture'),
                          heroTag: 'carte-couverture',
                          tooltip: l.mapCoverage,
                          backgroundColor: vertCouverture,
                          foregroundColor: Colors.white,
                          onPressed: () =>
                              setState(() => _couverture = !_couverture),
                          child: Semantics(
                            label: l.mapCoverage,
                            toggled: _couverture,
                            child: const CustomPaint(
                              size: Size(22, 22),
                              painter: _Antenne(),
                            ),
                          ),
                        ),
                        const SizedBox(height: 8),
                      ],
                      // D-442 : recentrer à la demande sur la position.
                      FloatingActionButton.small(
                        key: const Key('carte-recentrer'),
                        heroTag: 'carte-recentrer',
                        tooltip: l.mapRecenter,
                        onPressed: _recentrer,
                        child: const Icon(Icons.my_location),
                      ),
                      const SizedBox(height: 8),
                      FloatingActionButton.small(
                        key: const Key('carte-plus'),
                        heroTag: 'carte-plus',
                        onPressed: () => _zoomer(1),
                        child: const Icon(Icons.add),
                      ),
                      const SizedBox(height: 8),
                      FloatingActionButton.small(
                        key: const Key('carte-moins'),
                        heroTag: 'carte-moins',
                        onPressed: () => _zoomer(-1),
                        child: const Icon(Icons.remove),
                      ),
                      const SizedBox(height: 16),
                    ],
                    if (widget.retour)
                      FilledButton(
                        key: const Key('carte-retour'),
                        style: FilledButton.styleFrom(
                          backgroundColor: NlColors.accent,
                        ),
                        onPressed: () => Navigator.of(context).pop(),
                        child: Text(l.back),
                      ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Trait rouge du cap, calculé en coordonnées écran : depuis le point, assez
/// long pour sortir de l'écran à tout zoom ; rien sans cap (à l'arrêt).
class _TraitCap extends StatelessWidget {
  const _TraitCap({required this.point, required this.cap});
  final LatLng point;
  final double? cap;

  @override
  Widget build(BuildContext context) {
    final c = cap;
    if (c == null) return const SizedBox.shrink();
    final camera = MapCamera.of(context);
    final depart = camera.latLngToScreenOffset(point);
    return IgnorePointer(
      child: CustomPaint(
        key: const Key('carte-trait'),
        size: Size.infinite,
        painter: _Trait(depart, c),
      ),
    );
  }
}

class _Trait extends CustomPainter {
  _Trait(this.depart, this.cap);
  final Offset depart;
  final double cap;

  @override
  void paint(Canvas canvas, Size size) {
    final longueur = (size.width + size.height) * 2 + depart.distance;
    final a = cap * pi / 180;
    final fin = depart + Offset(sin(a), -cos(a)) * longueur;
    canvas.drawLine(
      depart,
      fin,
      Paint()
        ..color = Colors.red
        ..strokeWidth = 6
        ..strokeCap = StrokeCap.round,
    );
  }

  @override
  bool shouldRepaint(_Trait old) => old.depart != depart || old.cap != cap;
}

/// Petite antenne en traits du bouton de la couverture : un mât et deux
/// paires d'ondes.
class _Antenne extends CustomPainter {
  const _Antenne();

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
      canvas.drawArc(rect, pi * 0.75, pi * 0.5, false, p);
      canvas.drawArc(rect, -pi * 0.25, pi * 0.5, false, p);
    }
  }

  @override
  bool shouldRepaint(_Antenne old) => false;
}
