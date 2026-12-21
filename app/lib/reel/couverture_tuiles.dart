import 'dart:math' as math;

import 'package:flutter_map/flutter_map.dart';

import 'couverture_tuiles_web.dart'
    if (dart.library.io) 'couverture_tuiles_io.dart'
    as impl;

/// Dalles de la couverture du réseau mobile (RG-NAV-58, D-380, D-381) :
/// dalles PNG de l'Arcep préparées par le serveur, `racine/couverture/operateur/usage/z/x/y.png` (`usage` : `internet` ou `sms`), aux
/// zooms [zoomMin] à [zoomMax]. Sans session, avec un cache d'un mois ; ce
/// sont celles de NautiLink, pas d'OpenStreetMap : leur garde sur le
/// téléphone est permise.
const zoomMin = 5, zoomMax = 13;

/// Rayon, en kilomètres, des dalles gardées autour du départ au démarrage
/// d'une navigation (RG-NAV-58).
const rayonGardeKm = 30.0;

/// Usage « Internet » des dalles ; la couche des cartes de l'application ne
/// montre que celui-là, comme les cartes du Web.
const usageInternet = 'internet';

/// Usage « appels et SMS » des dalles, dessiné seulement sur la carte de
/// « Instruments » (RG-NAV-65).
const usageSms = 'sms';

/// Modèle d'adresse des dalles des trous de réseau vécus (RG-NAV-60, D-382),
/// cases de 100 m, à partir du zoom 8 ; recomptées chaque heure, jamais
/// gardées sur le téléphone.
String modeleTrous(String racine) => '$racine/couverture/trous/{z}/{x}/{y}.png';

abstract class TuilesCouverture {
  /// Adresse du serveur, sans `/couverture` (`https://…/nautilink`).
  String get racine;

  /// Prépare le stockage du téléphone ; sans effet ailleurs.
  Future<void> preparer();

  /// Modèle d'adresse de la couche, pour `TileLayer.urlTemplate`.
  String modele(String operateur, String usage) =>
      '$racine/couverture/$operateur/$usage/{z}/{x}/{y}.png';

  /// Fournisseur de dalles de la couche : une dalle gardée sur le téléphone
  /// est lue sans réseau, sinon elle vient du serveur.
  TileProvider fournisseur(String operateur, String usage);

  /// Garde les dalles de [operateur] dans [rayonKm] autour du point, aux
  /// zooms [zoomMin] à [zoomMax], pour les afficher sans réseau. Rend le
  /// nombre de dalles gardées ; rien sur le Web.
  Future<int> garder({
    required String operateur,
    required String usage,
    required double latitude,
    required double longitude,
    double rayonKm = rayonGardeKm,
  });

  /// Stockage du téléphone (dossier de l'application) ; aucun sur le Web.
  factory TuilesCouverture.telephone(String racine) =>
      impl.tuilesTelephone(racine);
}

/// Sans garde sur le téléphone : toutes les dalles viennent du serveur (Web,
/// essais).
class TuilesAbsentes implements TuilesCouverture {
  const TuilesAbsentes([this.racine = '']);

  @override
  final String racine;

  @override
  Future<void> preparer() async {}

  @override
  String modele(String operateur, String usage) =>
      '$racine/couverture/$operateur/$usage/{z}/{x}/{y}.png';

  @override
  TileProvider fournisseur(String operateur, String usage) =>
      NetworkTileProvider();

  @override
  Future<int> garder({
    required String operateur,
    required String usage,
    required double latitude,
    required double longitude,
    double rayonKm = rayonGardeKm,
  }) async => 0;
}

/// Colonne de la dalle qui contient la longitude [lon], au zoom [z].
int colonneDalle(double lon, int z) {
  final n = 1 << z;
  return math.min(math.max((((lon + 180) / 360) * n).floor(), 0), n - 1);
}

/// Ligne de la dalle qui contient la latitude [lat], au zoom [z] (projection
/// de Mercator, comme OpenStreetMap).
int ligneDalle(double lat, int z) {
  final n = 1 << z;
  final l = math.min(math.max(lat, -85.0511), 85.0511) * math.pi / 180;
  final y = (1 - math.log(math.tan(l) + 1 / math.cos(l)) / math.pi) / 2;
  return math.min(math.max((y * n).floor(), 0), n - 1);
}

/// Dalles `(z, x, y)` qui couvrent le carré de [rayonKm] autour du point,
/// pour les zooms de [de] à [a] compris.
List<(int, int, int)> dallesAutour(
  double lat,
  double lon,
  double rayonKm, {
  int de = zoomMin,
  int a = zoomMax,
}) {
  final dLat = rayonKm / 111.32;
  final dLon =
      rayonKm /
      (111.32 * math.cos(math.min(math.max(lat, -85.0), 85.0) * math.pi / 180));
  final dalles = <(int, int, int)>[];
  for (var z = de; z <= a; z++) {
    final x0 = colonneDalle(lon - dLon, z), x1 = colonneDalle(lon + dLon, z);
    final y0 = ligneDalle(lat + dLat, z), y1 = ligneDalle(lat - dLat, z);
    for (var x = x0; x <= x1; x++) {
      for (var y = y0; y <= y1; y++) {
        dalles.add((z, x, y));
      }
    }
  }
  return dalles;
}
