import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart' show LatLng;

import '../reel/tuiles_prechargement.dart';
import '../theme.dart';
import 'dashboard.dart' show SeaMap;
import 'suivi_reel.dart' show fondsEnCache;

/// Clé de la copie locale des aperçus du log de nav (RG-NAV-78) : lue hors
/// connexion, réécrite à chaque lecture réussie.
const cleCopieApercus = 'apercus';

/// Aperçus lus de la copie locale ou de `GET /v1/navigations/traces` :
/// `{ "<id navigation>": [[latitude, longitude], ...] }`.
Map<String, List<LatLng>> apercusDepuisJson(Object? json) {
  final r = <String, List<LatLng>>{};
  if (json is! Map) return r;
  for (final e in json.entries) {
    final points = e.value;
    if (e.key is! String || points is! List) continue;
    final l = <LatLng>[];
    for (final p in points) {
      if (p is List && p.length == 2 && p[0] is num && p[1] is num) {
        l.add(LatLng((p[0] as num).toDouble(), (p[1] as num).toDouble()));
      }
    }
    if (l.isNotEmpty) r[e.key as String] = l;
  }
  return r;
}

/// Contraire de [apercusDepuisJson], coordonnées à 5 décimales (environ 1 m).
Map<String, Object> apercusEnJson(Map<String, List<LatLng>> apercus) => {
  for (final e in apercus.entries)
    e.key: [
      for (final p in e.value)
        [
          double.parse(p.latitude.toStringAsFixed(5)),
          double.parse(p.longitude.toStringAsFixed(5)),
        ],
    ],
};

/// Points d'une page de `GET /v1/navigations/traces`, par navigation.
Map<String, List<LatLng>> apercusDeTraces(Object? traces) {
  final r = <String, List<LatLng>>{};
  if (traces is! List) return r;
  for (final t in traces) {
    if (t is! Map || t['id'] is! String) continue;
    final points = t['points'];
    if (points is! List) continue;
    final l = <LatLng>[];
    for (final p in points) {
      if (p is Map && p['latitude'] is num && p['longitude'] is num) {
        l.add(
          LatLng(
            (p['latitude'] as num).toDouble(),
            (p['longitude'] as num).toDouble(),
          ),
        );
      }
    }
    if (l.isNotEmpty) r[t['id'] as String] = l;
  }
  return r;
}

/// Cap, en radians depuis le nord, de la fin de la trace ; 0 sans mouvement.
double capFinTrace(List<LatLng> points) {
  if (points.length < 2) return 0;
  final fin = points.last;
  for (var i = points.length - 2; i >= 0; i--) {
    final dy = fin.latitude - points[i].latitude;
    final dx =
        (fin.longitude - points[i].longitude) *
        math.cos(fin.latitude * math.pi / 180);
    if (dx != 0 || dy != 0) return math.atan2(dx, dy);
  }
  return 0;
}

/// Aperçu de la carte d'une navigation du log de nav (RG-NAV-78) : fond
/// OpenStreetMap et balisage OpenSeaMap (RG-NAV-29), trace en bleu foncé,
/// départ en point bleu, arrivée en flèche. Sans mention des fonds : elle est
/// sur la carte du détail. Ne réagit pas aux gestes : le
/// toucher revient à la carte qui l'entoure.
class ApercuTrace extends StatelessWidget {
  const ApercuTrace({super.key, required this.points});

  final List<LatLng> points;

  @override
  Widget build(BuildContext context) {
    final bounds = LatLngBounds.fromPoints(
      points.length == 1 ? [points.first, points.first] : points,
    );
    return SizedBox(
      height: 170,
      child: IgnorePointer(
        child: FlutterMap(
          options: MapOptions(
            initialCameraFit: CameraFit.bounds(
              bounds: bounds,
              padding: const EdgeInsets.all(28),
              maxZoom: 14,
            ),
            backgroundColor: const Color(0xFFDCEFF8),
            interactionOptions: const InteractionOptions(
              flags: InteractiveFlag.none,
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
            PolylineLayer(
              polylines: [
                Polyline(
                  points: points,
                  strokeWidth: 3,
                  color: const Color(0xFF0B2A5B),
                ),
              ],
            ),
            MarkerLayer(
              markers: [
                Marker(
                  point: points.first,
                  width: 14,
                  height: 14,
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      color: const Color(0xFF1E6FE0),
                      shape: BoxShape.circle,
                      border: Border.all(color: NlColors.white, width: 2),
                    ),
                  ),
                ),
                if (points.length > 1)
                  Marker(
                    point: points.last,
                    width: 26,
                    height: 26,
                    child: Transform.rotate(
                      angle: capFinTrace(points),
                      child: const Icon(
                        Icons.navigation,
                        size: 24,
                        color: Color(0xFF0B2A5B),
                      ),
                    ),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
