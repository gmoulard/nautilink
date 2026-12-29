import 'dart:async';
import 'dart:math';

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart' show LatLng;

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/cap_boussole.dart';
import '../reel/filtre_vitesse.dart';
import '../reel/frequence_gps.dart';
import '../reel/point_destination.dart';
import '../reel/route_voile.dart';
import '../reel/tuiles_prechargement.dart';
import '../reel/unite_vitesse.dart';
import '../theme.dart';
import 'couverture_calque.dart';
import 'dashboard.dart' show SeaMap;
import 'mode_nuit.dart';
import 'suivi_reel.dart' show MentionCarte, fondsEnCache;

/// Carte plein écran du bouton « Carte » (RG-NAV-65, D-421) : point bleu de
/// la position actuelle, trait rouge vers le cap (route lissée « Réactif »)
/// qui sort de l'écran, carte recentrée à la demande (« Recentrer », D-442), nord en haut, zoom par
/// pincement, double toucher et boutons + et −, « Retour » en bas à droite.
/// Point de destination (RG-NAV-82) : toucher prolongé ou bouton drapeau,
/// trait bleu avec le cap et la distance, glissé pour le déplacer.
class CarteCapScreen extends StatefulWidget {
  const CarteCapScreen({
    this.boussole,
    super.key,
    required this.positions,
    this.journal,
    this.retour = true,
    this.couverture,
    this.unite = UniteVitesse.noeuds,
    this.route,
  });

  /// Route à la voile jusqu'au point de destination (RG-NAV-89) ; nulle
  /// sans serveur.
  final Future<RouteVoile> Function(LatLng de, LatLng vers)? route;

  /// Cap à la boussole (RG-NAV-90) ; vide : réglage désactivé.
  final CapBoussole? boussole;

  final SourcePosition positions;

  /// Unité de vitesse choisie : celle de la distance au point (RG-NAV-82).
  final UniteVitesse unite;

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

  void _tournerCap() => setState(() {});

  void _actualiser() {
    _demanderRoute();
    if (mounted) setState(() {});
  }

  /// Route à la voile (RG-NAV-89) : redemandée quand le point change, après
  /// 0,2 mille ou 5 minutes.
  RouteVoile? _route;
  bool _calcul = false, _echec = false;
  LatLng? _routeVers, _routeDe;
  DateTime? _routeLe;
  int _numero = 0;
  Timer? _attente;

  void _demanderRoute() {
    final demander = widget.route;
    if (demander == null) return;
    final de = _point, vers = pointDestination.value;
    if (de == null || vers == null) {
      _attente?.cancel();
      _numero++;
      _route = null;
      _routeVers = null;
      _calcul = _echec = false;
      return;
    }
    final le = _routeLe;
    if (vers == _routeVers &&
        le != null &&
        DateTime.now().difference(le) < const Duration(minutes: 5) &&
        capEtDistance(_routeDe!, de).milles <= 0.2) {
      return;
    }
    if (vers != _routeVers) {
      _route = null;
      _echec = false;
      _calcul = true;
    }
    _routeVers = vers;
    _routeDe = de;
    _routeLe = DateTime.now();
    final n = ++_numero;
    _attente?.cancel();
    // Attente : le drapeau qu'on glisse ne lance pas un calcul par pixel.
    _attente = Timer(const Duration(milliseconds: 800), () async {
      RouteVoile? r;
      try {
        r = await demander(de, vers);
      } catch (_) {
        r = null;
      }
      if (!mounted || n != _numero) return;
      setState(() {
        _calcul = false;
        _route = r;
        _echec = r == null;
        // Nouvel essai au plus tôt dans 30 secondes après un échec.
        if (r == null) {
          _routeLe = DateTime.now().subtract(
            const Duration(minutes: 4, seconds: 30),
          );
        }
      });
    });
  }

  /// Ce qu'on dit de la route ; null sans point de destination.
  String? _infosRoute(AppLocalizations l, bool virgule) {
    if (_calcul) return l.routeComputing;
    if (_echec) return l.routeError;
    final r = _route;
    if (r == null) return null;
    final horsLigne = r.horsLigne ? '\n${l.routeOffline}' : '';
    final vent = r.vent;
    final ligneVent = vent == null
        ? ''
        : '\n${l.routeWind} : ${vent.noeuds.round()} kn, ${vent.direction}° '
              '(${_heure(vent.releveLe)})';
    if (r.statut != 'ok') {
      final m = switch (r.statut) {
        'sans_vent' => l.routeNoWind,
        'vent_faible' => l.routeLightWind,
        'sans_cotes' => l.routeNoCoast,
        'trop_loin' => l.routeTooFar,
        'depart_a_terre' => l.routeStartOnLand,
        'arrivee_a_terre' => l.routeEndOnLand,
        'inatteignable' => l.routeUnreachable,
        _ => l.routeError,
      };
      return '$m$horsLigne';
    }
    final distance = etiquetteCapDistance(
      0,
      r.milles,
      widget.unite,
      virgule: virgule,
    ).split(' · ').last;
    final duree = r.minutes >= 60
        ? '${r.minutes ~/ 60} h ${(r.minutes % 60).toString().padLeft(2, '0')}'
        : '${r.minutes} min';
    return '${l.routeTitle} : $distance · $duree · ${l.routeTacks} : ${r.virements}'
        '\n${r.polaire == 'bateau' ? l.routePolarBoat : l.routePolarGeneric}'
        '$ligneVent$horsLigne\n${l.routeDepthsWarning}';
  }

  String _heure(DateTime d) {
    final t = d.toLocal();
    return '${t.hour.toString().padLeft(2, '0')}:${t.minute.toString().padLeft(2, '0')}';
  }

  /// Pose ou retire le point (bouton drapeau) : au centre de la carte.
  void _drapeau() {
    if (pointDestination.value != null) {
      pointDestination.value = null;
    } else if (_prete) {
      pointDestination.value = _carte.camera.center;
    }
  }

  @override
  void initState() {
    super.initState();
    pointDestination.addListener(_actualiser);
    modeNuit.addListener(_actualiser);
    widget.boussole?.addListener(_tournerCap);
    ecransGpsRapides.value++; // RG-NAV-70, D-447
    _abonnement = widget.positions.mesuresVitesse().listen((m) {
      _filtre.ajouter(m);
      final la = m.latitude, lo = m.longitude;
      if (!mounted) return;
      setState(() {
        if (la != null && lo != null) _point = LatLng(la, lo);
        _cap = _filtre.valeurA(m.heure).routeDegres;
        _demanderRoute();
      });
      // D-442 : la carte ne se recentre plus d'elle-même (« Recentrer »).
    });
  }

  @override
  void dispose() {
    _attente?.cancel();
    pointDestination.removeListener(_actualiser);
    modeNuit.removeListener(_actualiser);
    widget.boussole?.removeListener(_tournerCap);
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
    final destination = pointDestination.value;
    final nuit = modeNuit.value;
    // Même choix du cap que les autres instruments (RG-NAV-90).
    final v = _filtre.valeurA(DateTime.now());
    final choisi = widget.boussole?.choisir(
      DateTime.now(),
      v.vitesseNoeuds,
      v.routeDegres,
    );
    final cap = choisi == null ? _cap : choisi.degres;
    final mention = switch (choisi?.mention) {
      MentionCap.compas => l.compassMention,
      MentionCap.nonRecale => l.compassNotAligned,
      _ => null,
    };
    // Cinq boutons de la même couleur (RG-NAV-65).
    final fond = nuit ? rougeNuit : NlColors.button;
    final encre = nuit ? Colors.black : Colors.white;
    final virgule = Localizations.localeOf(context).languageCode != 'en';
    return Scaffold(
      backgroundColor: fondDeCarte(),
      body: Stack(
        children: [
          if (p == null)
            Center(
              child: Text(
                l.mapWaitingPosition,
                key: const Key('carte-attente'),
                style: TextStyle(
                  color: modeNuit.value ? rougeNuit : Colors.black87,
                  fontSize: 18,
                ),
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
                backgroundColor: fondDeCarte(),
                onMapReady: () => _prete = true,
                onLongPress: (_, ou) => pointDestination.value = ou,
                interactionOptions: const InteractionOptions(
                  flags: InteractiveFlag.all & ~InteractiveFlag.rotate,
                ),
              ),
              children: [
                if (SeaMap.tilesEnabled) ...[
                  TileLayer(
                    urlTemplate: modeleFondCarte,
                    tileBuilder: tuileNuit,
                    tileProvider: fondsEnCache(),
                    userAgentPackageName: 'fr.nautilink.nautilink',
                  ),
                  TileLayer(
                    urlTemplate: modeleBaliseCarte,
                    tileBuilder: tuileNuit,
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
                        color: modeNuit.value ? rougeNuit : NlColors.ink,
                      ),
                    ],
                  ),
                _TraitCap(point: p, cap: cap),
                if (destination != null)
                  _TraitDestination(
                    point: p,
                    destination: destination,
                    efface: (_route?.points.length ?? 0) > 1,
                  ),
                if (_route case final r? when r.points.length > 1)
                  PolylineLayer(
                    key: const Key('carte-route'),
                    polylines: [
                      Polyline(
                        points: r.points,
                        strokeWidth: 3.5,
                        color: nuit ? rougeNuit : bleuDestination,
                        pattern: StrokePattern.dashed(segments: const [9, 8]),
                      ),
                    ],
                  ),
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
                    if (destination != null) ...[
                      Marker(
                        key: const Key('carte-destination-marque'),
                        point: destination,
                        width: 48,
                        height: 48,
                        child: const _Drapeau(),
                      ),
                      Marker(
                        point: _milieu(p, destination),
                        width: 140,
                        height: 30,
                        child: IgnorePointer(
                          child: Center(
                            child: _Etiquette(() {
                              final c = capEtDistance(p, destination);
                              return etiquetteCapDistance(
                                c.cap,
                                c.milles,
                                widget.unite,
                                virgule: virgule,
                              );
                            }()),
                          ),
                        ),
                      ),
                    ],
                  ],
                ),
                MentionCarte(nuit: modeNuit.value),
              ],
            ),
          if (_infosRoute(l, virgule) case final texte?)
            SafeArea(
              child: Align(
                alignment: Alignment.topCenter,
                child: IgnorePointer(
                  child: Container(
                    margin: const EdgeInsets.all(8),
                    padding: const EdgeInsets.symmetric(
                      horizontal: 10,
                      vertical: 6,
                    ),
                    decoration: BoxDecoration(
                      color: (nuit ? Colors.black : Colors.white).withValues(
                        alpha: 0.9,
                      ),
                      borderRadius: BorderRadius.circular(10),
                    ),
                    child: Text(
                      texte,
                      key: const Key('carte-route-infos'),
                      style: TextStyle(
                        fontSize: 13,
                        color: nuit ? rougeNuit : NlColors.ink,
                      ),
                    ),
                  ),
                ),
              ),
            ),
          if (p != null && mention != null)
            SafeArea(
              child: Align(
                alignment: Alignment.bottomLeft,
                child: Container(
                  margin: const EdgeInsets.fromLTRB(12, 12, 12, 40),
                  padding: const EdgeInsets.symmetric(
                    horizontal: 10,
                    vertical: 4,
                  ),
                  decoration: BoxDecoration(
                    color: nuit ? Colors.black : Colors.white,
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Text(
                    mention,
                    key: const Key('carte-compas'),
                    style: TextStyle(
                      fontWeight: FontWeight.bold,
                      color: nuit ? rougeNuit : NlColors.ink,
                    ),
                  ),
                ),
              ),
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
                      // RG-NAV-65 : couverture du réseau du téléphone, de la
                      // couleur des autres boutons ; liseré quand affichée.
                      if (widget.couverture != null) ...[
                        FloatingActionButton.small(
                          key: const Key('carte-couverture'),
                          heroTag: 'carte-couverture',
                          tooltip: l.mapCoverage,
                          backgroundColor: fond,
                          foregroundColor: encre,
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(12),
                            side: _couverture
                                ? BorderSide(color: encre, width: 3)
                                : BorderSide.none,
                          ),
                          onPressed: () =>
                              setState(() => _couverture = !_couverture),
                          child: Semantics(
                            label: l.mapCoverage,
                            toggled: _couverture,
                            child: const CustomPaint(
                              size: Size(22, 22),
                              painter: AntenneCouverture(),
                            ),
                          ),
                        ),
                        const SizedBox(height: 8),
                      ],
                      // RG-NAV-82 : poser le point au centre, ou le retirer.
                      FloatingActionButton.small(
                        key: const Key('carte-drapeau'),
                        heroTag: 'carte-drapeau',
                        tooltip: destination == null
                            ? l.mapPointAdd
                            : l.mapPointRemove,
                        backgroundColor: fond,
                        foregroundColor: encre,
                        onPressed: _drapeau,
                        child: Icon(
                          destination == null ? Icons.flag : Icons.close,
                        ),
                      ),
                      const SizedBox(height: 8),
                      // D-442 : recentrer à la demande sur la position.
                      FloatingActionButton.small(
                        key: const Key('carte-recentrer'),
                        heroTag: 'carte-recentrer',
                        backgroundColor: fond,
                        foregroundColor: encre,
                        tooltip: l.mapRecenter,
                        onPressed: _recentrer,
                        child: const Icon(Icons.my_location),
                      ),
                      const SizedBox(height: 8),
                      FloatingActionButton.small(
                        key: const Key('carte-plus'),
                        heroTag: 'carte-plus',
                        backgroundColor: fond,
                        foregroundColor: encre,
                        onPressed: () => _zoomer(1),
                        child: const Icon(Icons.add),
                      ),
                      const SizedBox(height: 8),
                      FloatingActionButton.small(
                        key: const Key('carte-moins'),
                        heroTag: 'carte-moins',
                        backgroundColor: fond,
                        foregroundColor: encre,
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

/// Milieu du trait vers le point, pour son étiquette.
LatLng _milieu(LatLng a, LatLng b) =>
    LatLng((a.latitude + b.latitude) / 2, (a.longitude + b.longitude) / 2);

/// Trait bleu du bateau au point de destination (RG-NAV-82).
class _TraitDestination extends StatelessWidget {
  const _TraitDestination({
    required this.point,
    required this.destination,
    this.efface = false,
  });
  final LatLng point;

  /// Pâli derrière la route à la voile, qu'il cacherait.
  final bool efface;
  final LatLng destination;

  @override
  Widget build(BuildContext context) => PolylineLayer(
    key: const Key('carte-destination-trait'),
    polylines: [
      Polyline(
        points: [point, destination],
        strokeWidth: 5,
        color: efface
            ? bleuDestination.withValues(alpha: 0.3)
            : bleuDestination,
        strokeCap: StrokeCap.round,
      ),
    ],
  );
}

/// Bleu du trait, du drapeau et de l'étiquette.
const bleuDestination = Color(0xFF1565C0);

/// Drapeau du point : glissé, il déplace le point.
class _Drapeau extends StatelessWidget {
  const _Drapeau();

  @override
  Widget build(BuildContext context) {
    final camera = MapCamera.of(context);
    // Le doigt posé sur le drapeau n'est pas pour la carte (sinon elle
    // glisserait à sa place) : geste pris aussitôt, mouvements suivis.
    return RawGestureDetector(
      behavior: HitTestBehavior.opaque,
      gestures: {
        EagerGestureRecognizer:
            GestureRecognizerFactoryWithHandlers<EagerGestureRecognizer>(
              EagerGestureRecognizer.new,
              (_) {},
            ),
      },
      child: Listener(
        key: const Key('carte-destination'),
        behavior: HitTestBehavior.opaque,
        onPointerMove: (e) {
          final p = pointDestination.value;
          if (p == null) return;
          pointDestination.value = camera.screenOffsetToLatLng(
            camera.latLngToScreenOffset(p) + e.delta,
          );
        },
        child: const Stack(
          alignment: Alignment.center,
          children: [
            Positioned(
              left: 18,
              top: 0,
              child: Icon(Icons.flag, color: bleuDestination, size: 26),
            ),
            Icon(Icons.circle, color: bleuDestination, size: 14),
          ],
        ),
      ),
    );
  }
}

class _Etiquette extends StatelessWidget {
  const _Etiquette(this.texte);
  final String texte;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
    decoration: BoxDecoration(
      color: bleuDestination,
      borderRadius: BorderRadius.circular(13),
    ),
    child: Text(
      texte,
      key: const Key('carte-destination-etiquette'),
      maxLines: 1,
      style: const TextStyle(
        color: Colors.white,
        fontSize: 13,
        fontWeight: FontWeight.w600,
      ),
    ),
  );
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
