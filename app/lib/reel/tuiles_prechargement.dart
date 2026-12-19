import 'dart:async';
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:http/http.dart' as http;

import '../config.dart';

/// Préchargement des fonds de carte au démarrage de l'application mobile
/// (RG-PRM-13, D-445, D-446) : dalles OpenStreetMap et OpenSeaMap, prises
/// au serveur NautiLink seulement, à [rayonPrechargementMilles] autour de
/// la position actuelle, au zoom le plus précis ([zoomMaxPrechargement]),
/// téléchargées en
/// arrière-plan quand elles manquent au cache ou n'y sont plus fraîches
/// (demande conditionnelle : le serveur ne renvoie que ce qui a changé).

/// Taille maximale du cache des fonds de carte, en Mo (RG-PRM-13, D-445) :
/// lue dans « Paramètres » au démarrage de l'application.
int tailleCacheCarteMo = tailleCacheCarteParDefautMo;
const tailleCacheCarteParDefautMo = 500;

/// Tailles proposées dans « Paramètres ».
const taillesCacheCarteMo = [100, 250, 500, 1000, 2000];

/// Cache disque des fonds de carte (RG-PRM-13, D-445) : les dalles sont
/// gardées sans limite de temps, les moins récemment écrites sortent
/// quand la taille maximale est dépassée (au démarrage suivant) ; une
/// dalle de plus de 30 jours est redemandée au serveur quand le réseau
/// est là, et reste affichée sans réseau. Sur le Web, rien : c'est le
/// cache du navigateur.
MapCachingProvider? cacheCarte() => kIsWeb
    ? null
    : BuiltInMapCachingProvider.getOrCreateInstance(
        overrideFreshAge: const Duration(days: 30),
        maxCacheSize: tailleCacheCarteMo * 1024 * 1024,
      );

const rayonPrechargementMilles = 5.0;
const zoomMinPrechargement = 14;
const zoomMaxPrechargement = 14;

/// Racine du serveur NautiLink, qui relaie les dalles de carte (D-446,
/// RG-NAV-69) : jamais de demande directe à OpenStreetMap ni à OpenSeaMap.
final racineCarte = kApiUrl.replaceFirst(RegExp(r'/api$'), '');

/// Fond OpenStreetMap et balisage OpenSeaMap, relayés par le serveur.
final modeleFondCarte = '$racineCarte/dalles/osm/{z}/{x}/{y}.png';
final modeleBaliseCarte = '$racineCarte/dalles/seamark/{z}/{x}/{y}.png';

/// Fonds de carte de l'application (mêmes adresses que les cartes).
final modelesFondsCarte = [modeleFondCarte, modeleBaliseCarte];

/// En-tête des demandes, le même que les cartes (`userAgentPackageName`).
const agentCarte = 'flutter_map (fr.nautilink.nautilink)';

int _dalleX(double lon, int z) =>
    ((lon + 180) / 360 * (1 << z)).floor().clamp(0, (1 << z) - 1);

int _dalleY(double lat, int z) {
  final r = lat.clamp(-85.0, 85.0) * pi / 180;
  return ((1 - log(tan(r) + 1 / cos(r)) / pi) / 2 * (1 << z)).floor().clamp(
    0,
    (1 << z) - 1,
  );
}

/// Dalles (zoom, x, y) qui couvrent le carré de [milles] autour du point.
List<(int, int, int)> dallesAutour(
  double latitude,
  double longitude, {
  double milles = rayonPrechargementMilles,
  int zoomMin = zoomMinPrechargement,
  int zoomMax = zoomMaxPrechargement,
}) {
  final dLat = milles / 60;
  final dLon = milles / 60 / max(cos(latitude * pi / 180), 0.05);
  return [
    for (var z = zoomMin; z <= zoomMax; z++)
      for (
        var x = _dalleX(longitude - dLon, z);
        x <= _dalleX(longitude + dLon, z);
        x++
      )
        for (
          var y = _dalleY(latitude + dLat, z);
          y <= _dalleY(latitude - dLat, z);
          y++
        )
          (z, x, y),
  ];
}

/// Télécharge, [simultanes] à la fois, les dalles autour du point qui
/// manquent à [cache] ou n'y sont plus fraîches ; rend le nombre de dalles
/// écrites. Une erreur (pas de réseau, serveur) passe à la suivante.
Future<int> prechargerTuiles({
  required double latitude,
  required double longitude,
  required MapCachingProvider cache,
  required http.Client client,
  int simultanes = 2,
}) async {
  if (!cache.isSupported) return 0;
  final adresses = [
    for (final m in modelesFondsCarte)
      for (final (z, x, y) in dallesAutour(latitude, longitude))
        m
            .replaceFirst('{z}', '$z')
            .replaceFirst('{x}', '$x')
            .replaceFirst('{y}', '$y'),
  ];
  var suivante = 0, ecrites = 0;
  Future<void> travailler() async {
    while (suivante < adresses.length) {
      if (await _une(adresses[suivante++], cache, client)) ecrites++;
    }
  }

  await Future.wait([for (var i = 0; i < simultanes; i++) travailler()]);
  return ecrites;
}

/// Date au format des en-têtes HTTP (RFC 7231), sans `dart:io`, absent du
/// Web.
String dateHttp(DateTime d) {
  final u = d.toUtc();
  const jours = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
  const mois = [
    'Jan',
    'Feb',
    'Mar',
    'Apr',
    'May',
    'Jun',
    'Jul',
    'Aug',
    'Sep',
    'Oct',
    'Nov',
    'Dec',
  ];
  String n(int v) => v.toString().padLeft(2, '0');
  return '${jours[u.weekday - 1]}, ${n(u.day)} ${mois[u.month - 1]} ${u.year} '
      '${n(u.hour)}:${n(u.minute)}:${n(u.second)} GMT';
}

Future<bool> _une(
  String adresse,
  MapCachingProvider cache,
  http.Client client,
) async {
  try {
    CachedMapTile? gardee;
    try {
      gardee = await cache.getTile(adresse);
    } catch (_) {
      gardee = null;
    }
    if (gardee != null && !gardee.metadata.isStale) return false;
    final r = await client
        .get(
          Uri.parse(adresse),
          headers: {
            'User-Agent': agentCarte,
            'If-None-Match': ?gardee?.metadata.etag,
            if (gardee?.metadata.lastModified case final d?)
              'If-Modified-Since': dateHttp(d),
          },
        )
        .timeout(const Duration(seconds: 30));
    CachedMapTileMetadata meta;
    try {
      meta = CachedMapTileMetadata.fromHttpHeaders(r.headers);
    } catch (_) {
      // En-têtes incomplets (sans date) : fraîche 7 jours.
      meta = CachedMapTileMetadata(
        staleAt: DateTime.timestamp().add(const Duration(days: 7)),
        lastModified: null,
        etag: r.headers['etag'],
      );
    }
    if (r.statusCode == 304 && gardee != null) {
      await cache.putTile(url: adresse, metadata: meta);
      return true;
    }
    if (r.statusCode != 200 || r.bodyBytes.isEmpty) return false;
    await cache.putTile(url: adresse, metadata: meta, bytes: r.bodyBytes);
    return true;
  } catch (_) {
    return false;
  }
}

/// Adresse directe chez OpenStreetMap ou OpenSeaMap d'une dalle relayée
/// par le serveur (D-450) ; `null` pour toute autre adresse.
String? adresseDirecteDalle(String adresse) {
  final m = RegExp(r'/dalles/(osm|seamark)/(\d+)/(\d+)/(\d+)\.png$')
      .firstMatch(adresse);
  if (m == null) return null;
  final chemin = '${m[2]}/${m[3]}/${m[4]}.png';
  return m[1] == 'osm'
      ? 'https://tile.openstreetmap.org/$chemin'
      : 'https://tiles.openseamap.org/seamark/$chemin';
}

/// Client des cartes de l'application mobile (D-450, RG-NAV-69) : demande
/// la dalle au serveur NautiLink ; quand il la refuse (503, plafond) ou ne
/// répond pas, la télécharge directement chez OpenStreetMap ou OpenSeaMap,
/// en s'identifiant. La dalle ainsi obtenue va dans le cache du téléphone
/// (sous l'adresse du serveur) et n'est jamais envoyée au serveur. Le
/// préchargement n'utilise pas ce client : il passe par le serveur seul.
class ClientDallesSecours extends http.BaseClient {
  ClientDallesSecours([http.Client? interne])
    : _interne = interne ?? http.Client();
  final http.Client _interne;

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    final directe = adresseDirecteDalle(request.url.toString());
    if (directe == null || request is! http.Request) {
      return _interne.send(request);
    }
    try {
      final r = await _interne
          .send(_copie(request, request.url))
          .timeout(const Duration(seconds: 15));
      if (r.statusCode < 500) return r;
      await r.stream.drain<void>();
    } catch (_) {}
    return _interne.send(_copie(request, Uri.parse(directe)));
  }

  http.Request _copie(http.Request r, Uri url) => http.Request(r.method, url)
    ..headers.addAll(r.headers)
    ..headers['User-Agent'] = agentDirect
    ..bodyBytes = r.bodyBytes;

  @override
  void close() => _interne.close();
}

/// Identification de NautiLink auprès des serveurs de dalles (D-450).
const agentDirect = 'NautiLink/1.0 (+https://nautilink.org; $agentCarte)';
