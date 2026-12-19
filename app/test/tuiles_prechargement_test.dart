import 'dart:typed_data';

import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:nautilink/reel/tuiles_prechargement.dart';

class FauxCache implements MapCachingProvider {
  final dalles = <String, CachedMapTile>{};
  @override
  bool get isSupported => true;
  @override
  Future<CachedMapTile?> getTile(String url) async => dalles[url];
  @override
  Future<void> putTile({
    required String url,
    required CachedMapTileMetadata metadata,
    Uint8List? bytes,
  }) async {
    dalles[url] = (bytes: bytes ?? dalles[url]!.bytes, metadata: metadata);
  }
}

void main() {
  test('RG-PRM-13 : dalles à 5 milles, zoom 14 seulement', () {
    final d = dallesAutour(47.38, -2.95);
    expect(d.map((t) => t.$1).toSet(), {14});
    // Environ 19 km de côté : une centaine de dalles.
    expect(d.length, inInclusiveRange(80, 250));
  });

  test('D-446 : dalles demandées au serveur NautiLink seulement', () {
    for (final m in modelesFondsCarte) {
      expect(m, startsWith('$racineCarte/dalles/'));
      expect(m, isNot(contains('openstreetmap.org')));
      expect(m, isNot(contains('openseamap.org')));
    }
  });

  test('RG-PRM-13 : dalles manquantes ou périmées seulement', () async {
    final cache = FauxCache();
    final demandes = <String>[];
    final client = MockClient((r) async {
      demandes.add(r.url.toString());
      if (r.headers['If-None-Match'] == 'v1') {
        return http.Response('', 304, headers: {'cache-control': 'max-age=60'});
      }
      return http.Response.bytes(
        [1, 2, 3],
        200,
        headers: {'cache-control': 'max-age=60', 'etag': 'v1'},
      );
    });
    final n = await prechargerTuiles(
      latitude: 47.38,
      longitude: -2.95,
      cache: cache,
      client: client,
    );
    expect(n, demandes.length);
    expect(cache.dalles, hasLength(n));
    demandes.clear();
    expect(
      await prechargerTuiles(
        latitude: 47.38,
        longitude: -2.95,
        cache: cache,
        client: client,
      ),
      0,
    );
    expect(demandes, isEmpty);
  });

  test('dateHttp', () {
    expect(
      dateHttp(DateTime.utc(2026, 12, 18, 9, 5, 3)),
      'Fri, 18 Dec 2026 09:05:03 GMT',
    );
  });
}
