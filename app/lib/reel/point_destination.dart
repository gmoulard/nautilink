import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:latlong2/latlong.dart' show LatLng;

import 'unite_vitesse.dart';

/// Point de destination de « Carte » (RG-NAV-82) : un seul, gardé tant que
/// l'application reste ouverte.
final pointDestination = ValueNotifier<LatLng?>(null);

double _rad(double d) => d * pi / 180;

/// Cap initial (degrés vrais, 0 à 360) et distance (milles marins) par le
/// grand cercle de [de] vers [vers].
({double cap, double milles}) capEtDistance(LatLng de, LatLng vers) {
  final p1 = _rad(de.latitude), p2 = _rad(vers.latitude);
  final dp = p2 - p1, dl = _rad(vers.longitude - de.longitude);
  final h = pow(sin(dp / 2), 2) + cos(p1) * cos(p2) * pow(sin(dl / 2), 2);
  final metres = 2 * 6371000 * asin(min(1, sqrt(h)));
  final cap = atan2(
    sin(dl) * cos(p2),
    cos(p1) * sin(p2) - sin(p1) * cos(p2) * cos(dl),
  );
  return (cap: (cap * 180 / pi + 360) % 360, milles: metres / 1852);
}

/// Étiquette du trait : « 25° · 3,3 M » ; la distance suit l'unité de vitesse
/// choisie (milles, kilomètres ou miles terrestres).
String etiquetteCapDistance(
  double cap,
  double milles,
  UniteVitesse unite, {
  bool virgule = true,
}) {
  final (d, u) = switch (unite) {
    UniteVitesse.noeuds => (milles, 'M'),
    UniteVitesse.kmh || UniteVitesse.ms => (milles * 1.852, 'km'),
    UniteVitesse.mph => (milles * 1852 / 1609.344, 'mi'),
  };
  var t = d.toStringAsFixed(1);
  if (virgule) t = t.replaceAll('.', ',');
  return '${cap.round() % 360}° · $t $u';
}
