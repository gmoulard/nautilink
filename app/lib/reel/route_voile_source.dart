/// Source de la route à la voile de « Carte » (RG-NAV-89) : le serveur, ou le
/// téléphone quand il est injoignable.
library;

import 'dart:async';
import 'dart:math';
import 'dart:ui' as ui;

import 'package:flutter/foundation.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart' show LatLng;

import 'api.dart';
import 'meteo_instant.dart';
import 'route_voile.dart';
import 'tuiles_prechargement.dart';

/// Dalles lues au plus pour un calcul hors ligne.
const _dallesMax = 600;

/// Masques « eau » des dalles gardées par le téléphone sur la zone ; rien
/// n'est téléchargé (conditions d'usage d'OpenStreetMap).
Future<Masques> lireMasques(
  MapCachingProvider cache,
  LatLng de,
  LatLng vers,
) async {
  final masques = <(int, int, int), Uint8List>{};
  if (!cache.isSupported) return masques;
  final repere = Repere(de);
  final (mini, maxi) = zoneRoute(repere.local(vers));
  final no = repere.degres(Point(mini.x, maxi.y));
  final se = repere.degres(Point(maxi.x, mini.y));
  for (var z = zoomMasqueMax; z >= zoomMasqueMin; z--) {
    final (x0, y0) = pixelMonde(no, z);
    final (x1, y1) = pixelMonde(se, z);
    for (var x = x0 ~/ 256; x <= x1 ~/ 256; x++) {
      for (var y = y0 ~/ 256; y <= y1 ~/ 256; y++) {
        if (masques.length >= _dallesMax) return masques;
        try {
          final g = await cache.getTile(
            modeleFondCarte
                .replaceFirst('{z}', '$z')
                .replaceFirst('{x}', '$x')
                .replaceFirst('{y}', '$y'),
          );
          if (g == null) continue;
          final codec = await ui.instantiateImageCodec(g.bytes);
          final image = (await codec.getNextFrame()).image;
          final o = await image.toByteData();
          if (o != null && image.width == 256 && image.height == 256) {
            masques[(z, x, y)] = masqueEau(o.buffer.asUint8List());
          }
          image.dispose();
          codec.dispose();
        } catch (_) {
          // Dalle illisible : comme absente.
        }
      }
    }
  }
  return masques;
}

/// Route de la navigation [id] de [de] à [vers].
Future<RouteVoile> demanderRouteVoile(
  ClientApi api,
  String id,
  LatLng de,
  LatLng vers, {
  MapCachingProvider? cache,
}) async {
  try {
    final r = await api
        .appelObjet(
          'GET',
          '/v1/navigations/$id/route-voile',
          parametres: {
            'latitude': '${de.latitude}',
            'longitude': '${de.longitude}',
            'versLatitude': '${vers.latitude}',
            'versLongitude': '${vers.longitude}',
          },
        )
        .timeout(const Duration(seconds: 70));
    await garderReceptionRoute(r);
    return RouteVoile.depuisJson(r);
  } on HorsConnexion {
    return routeSansReseau(de, vers, cache: cache);
  } on TimeoutException {
    return routeSansReseau(de, vers, cache: cache);
  }
}

/// Calcul sur le téléphone avec le dernier vent reçu.
Future<RouteVoile> routeSansReseau(
  LatLng de,
  LatLng vers, {
  MapCachingProvider? cache,
}) async {
  final recue = await relireReceptionRoute();
  var vent = recue?.vent;
  // La météo de l'instrument, si elle est plus récente.
  final m = derniereMeteoInstant ?? await relireMeteo(DateTime.now());
  final n = m?.ventNoeuds, dir = m?.directionVent;
  if (m != null &&
      n != null &&
      dir != null &&
      (vent == null || m.releveeLe.isAfter(vent.releveLe))) {
    vent = (noeuds: n, direction: dir, releveLe: m.releveeLe);
  }
  final c = cache ?? cacheCarte();
  return compute(routeHorsLigne, (
    de: de,
    vers: vers,
    masques: c == null
        ? <(int, int, int), Uint8List>{}
        : await lireMasques(c, de, vers),
    vent: vent,
    polaire: recue?.polaire ?? 'type',
    vitesses: recue?.vitesses ?? const <double?>[],
  ));
}
