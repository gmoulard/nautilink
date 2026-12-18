import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/painting.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:http/http.dart' as http;
import 'package:path_provider/path_provider.dart';

import 'couverture_tuiles.dart';

TuilesCouverture tuilesTelephone(String racine) => TuilesCouvertureDossier(
  racine: racine,
  dossier: () async =>
      '${(await getApplicationSupportDirectory()).path}/couverture',
);

/// Dalles de couverture gardées dans un dossier de l'application, une par
/// fichier (`<dossier>/<operateur>/<usage>/<z>/<x>/<y>.png`), lues sans
/// réseau (RG-NAV-58). Une dalle de plus de 60 jours est reprise : les cartes
/// de l'Arcep changent chaque trimestre.
class TuilesCouvertureDossier implements TuilesCouverture {
  TuilesCouvertureDossier({
    required this.racine,
    required this.dossier,
    http.Client? client,
    this.simultanees = 4,
  }) : _client = client ?? http.Client();

  @override
  final String racine;
  final Future<String> Function() dossier;
  final http.Client _client;

  /// Téléchargements en même temps pour [garder].
  final int simultanees;

  String? _dossier;

  static const _validite = Duration(days: 60);

  @override
  Future<void> preparer() async {
    if (_dossier != null) return;
    try {
      _dossier = await dossier();
    } catch (e) {
      debugPrint('Dossier des dalles de couverture : $e');
    }
  }

  File? _fichier(String operateur, String usage, int z, int x, int y) {
    final d = _dossier;
    return d == null ? null : File('$d/$operateur/$usage/$z/$x/$y.png');
  }

  @override
  String modele(String operateur, String usage) =>
      '$racine/couverture/$operateur/$usage/{z}/{x}/{y}.png';

  @override
  TileProvider fournisseur(String operateur, String usage) =>
      _FournisseurDalles(this, operateur, usage);

  @override
  Future<int> garder({
    required String operateur,
    required String usage,
    required double latitude,
    required double longitude,
    double rayonKm = rayonGardeKm,
  }) async {
    await preparer();
    if (_dossier == null) return 0;
    final file = dallesAutour(latitude, longitude, rayonKm).iterator;
    var gardees = 0;
    Future<void> travailleur() async {
      while (true) {
        if (!file.moveNext()) return;
        final (z, x, y) = file.current;
        final f = _fichier(operateur, usage, z, x, y)!;
        try {
          if (f.existsSync() &&
              DateTime.now().difference(f.lastModifiedSync()) < _validite) {
            gardees++;
            continue;
          }
          final r = await _client
              .get(
                Uri.parse('$racine/couverture/$operateur/$usage/$z/$x/$y.png'),
              )
              .timeout(const Duration(seconds: 20));
          if (r.statusCode != 200) continue; // pas de dalle : hors couverture
          await f.parent.create(recursive: true);
          await f.writeAsBytes(r.bodyBytes, flush: true);
          gardees++;
        } catch (e) {
          // Plus de réseau : les dalles déjà gardées restent.
          debugPrint('Dalle de couverture $z/$x/$y : $e');
        }
      }
    }

    await Future.wait([for (var i = 0; i < simultanees; i++) travailleur()]);
    return gardees;
  }
}

/// Dalle lue sur le téléphone si elle y est, sinon sur le serveur.
class _FournisseurDalles extends TileProvider {
  _FournisseurDalles(this._dalles, this._operateur, this._usage);
  final TuilesCouvertureDossier _dalles;
  final String _operateur, _usage;

  @override
  ImageProvider getImage(TileCoordinates coordinates, TileLayer options) {
    final f = _dalles._fichier(
      _operateur,
      _usage,
      coordinates.z,
      coordinates.x,
      coordinates.y,
    );
    if (f != null && f.existsSync()) return FileImage(f);
    return NetworkImage(
      '${_dalles.racine}/couverture/$_operateur/$_usage/${coordinates.z}/${coordinates.x}/${coordinates.y}.png',
    );
  }
}
