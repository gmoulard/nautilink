import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:nautilink/reel/tuiles_prechargement.dart';

void main() {
  test('adresse directe des dalles relayées', () {
    expect(
      adresseDirecteDalle('https://app.nautilink.org/dalles/osm/14/1/2.png'),
      'https://tile.openstreetmap.org/14/1/2.png',
    );
    expect(
      adresseDirecteDalle('https://x/dalles/seamark/14/1/2.png'),
      'https://tiles.openseamap.org/seamark/14/1/2.png',
    );
    expect(adresseDirecteDalle('https://x/api/navigations'), isNull);
  });

  Future<(int, List<String>)> essai(
    int codeServeur, {
    bool panne = false,
  }) async {
    final demandes = <String>[];
    final c = ClientDallesSecours(
      MockClient((r) async {
        demandes.add('${r.url} ${r.headers['User-Agent']}');
        if (r.url.host == 'serveur') {
          if (panne) throw http.ClientException('hors ligne');
          return http.Response('s', codeServeur);
        }
        return http.Response('d', 200);
      }),
    );
    final r = await c.get(Uri.parse('https://serveur/dalles/osm/14/1/2.png'));
    return (r.statusCode, demandes);
  }

  test('dalle du serveur quand il la donne', () async {
    final (code, d) = await essai(200);
    expect(code, 200);
    expect(d, hasLength(1));
  });

  test('dalle directe quand le serveur refuse (503)', () async {
    final (code, d) = await essai(503);
    expect(code, 200);
    expect(d.last, startsWith('https://tile.openstreetmap.org/14/1/2.png'));
    expect(d.last, contains('NautiLink'));
  });

  test('dalle directe quand le serveur ne répond pas', () async {
    final (_, d) = await essai(0, panne: true);
    expect(d.last, startsWith('https://tile.openstreetmap.org/'));
  });

  test('404 du serveur gardé, pas de secours', () async {
    final (code, d) = await essai(404);
    expect(code, 404);
    expect(d, hasLength(1));
  });
}
