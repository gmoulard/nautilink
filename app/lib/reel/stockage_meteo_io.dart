import 'dart:io';
import 'dart:typed_data';

import 'package:path_provider/path_provider.dart';

import 'stockage_meteo.dart';

StockageMeteo stockageTelephone() => StockageMeteoDossier(
  () async =>
      '${(await getApplicationDocumentsDirectory()).path}/fichiers_meteo',
);

/// Fichiers rangés dans un dossier, un par identifiant.
class StockageMeteoDossier implements StockageMeteo {
  StockageMeteoDossier(this.dossier);
  final Future<String> Function() dossier;

  Future<File> _f(String id) async {
    final d = Directory(await dossier());
    await d.create(recursive: true);
    return File('${d.path}/$id.grib2');
  }

  @override
  Future<void> ecrire(String id, List<int> octets) async =>
      (await _f(id)).writeAsBytes(octets, flush: true);

  @override
  Future<Uint8List?> lire(String id) async {
    final f = await _f(id);
    return await f.exists() ? f.readAsBytes() : null;
  }

  @override
  Future<void> effacer(String id) async {
    final f = await _f(id);
    if (await f.exists()) await f.delete();
  }
}
