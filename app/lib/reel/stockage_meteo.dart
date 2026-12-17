import 'dart:typed_data';

import 'stockage_meteo_web.dart'
    if (dart.library.io) 'stockage_meteo_io.dart'
    as impl;

/// Où le téléphone garde les fichiers météo importés (RG-NAV-61) : dossier
/// de l'application, pour s'en servir sans réseau ; en mémoire sur le Web.
abstract class StockageMeteo {
  Future<void> ecrire(String id, List<int> octets);
  Future<Uint8List?> lire(String id);
  Future<void> effacer(String id);

  /// Stockage du téléphone (dossier `fichiers_meteo` de l'application).
  factory StockageMeteo.telephone() => impl.stockageTelephone();
}

/// En mémoire : Web et essais.
class StockageMeteoMemoire implements StockageMeteo {
  final _f = <String, Uint8List>{};
  @override
  Future<void> ecrire(String id, List<int> octets) async =>
      _f[id] = Uint8List.fromList(octets);
  @override
  Future<Uint8List?> lire(String id) async => _f[id];
  @override
  Future<void> effacer(String id) async => _f.remove(id);
}
