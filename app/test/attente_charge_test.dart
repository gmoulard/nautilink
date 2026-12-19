import 'dart:math';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:nautilink/reel/api.dart';
import 'package:nautilink/reel/attente_charge.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:shared_preferences/shared_preferences.dart';

Future<StockageSession> _session() async {
  SharedPreferences.setMockInitialValues({});
  FlutterSecureStorage.setMockInitialValues({});
  return StockageSession.ouvrir();
}

void main() {
  test('Retry-After respecté, avec gigue et plafond (D-460)', () {
    final d = delaiCharge(0, 30, Random(1));
    expect(d.inMilliseconds, inInclusiveRange(30000, 37500));
    expect(delaiCharge(0, null).inSeconds, inInclusiveRange(5, 6));
    expect(delaiCharge(1, null).inSeconds, inInclusiveRange(15, 18));
    expect(delaiCharge(9, null).inSeconds, inInclusiveRange(45, 56));
    expect(delaiCharge(0, 9999), kPlafondCharge);
    expect(lireRetryAfter({'Retry-After': '12'}), 12);
    expect(lireRetryAfter({}), isNull);
  });

  test('503 puis 200 : nouvel essai après l\'attente, sans erreur', () async {
    var appels = 0;
    final attentes = <Duration>[];
    final api = ClientApi(
      base: 'https://essai.example/api',
      session: await _session(),
      client: MockClient((r) async {
        appels++;
        return appels < 3
            ? http.Response('', 503, headers: {'retry-after': '10'})
            : http.Response('{"ok":true}', 200);
      }),
      attendre: (d) async => attentes.add(d),
    );
    final r = await api.requete('GET', '/v1/x');
    expect(r.statut, 200);
    expect(appels, 3);
    expect(attentes, hasLength(2));
    expect(attentes.first.inSeconds, greaterThanOrEqualTo(10));
    expect(attenteServeurCharge.value, isNull);
  });

  test('essais bornés : la réponse 503 est rendue à la fin', () async {
    var appels = 0;
    final api = ClientApi(
      base: 'https://essai.example/api',
      session: await _session(),
      client: MockClient((r) async {
        appels++;
        return http.Response('', 429);
      }),
      attendre: (_) async {},
    );
    final r = await api.requete('POST', '/v1/x', json: {'a': 1});
    expect(r.statut, 429);
    expect(appels, 1 + kEssaisCharge);
  });

  test('le SOS n\'attend pas', () async {
    var appels = 0;
    final api = ClientApi(
      base: 'https://essai.example/api',
      session: await _session(),
      client: MockClient((r) async {
        appels++;
        return http.Response('', 503);
      }),
      attendre: (_) async {},
    );
    await api.requete('POST', '/v1/alertes-sos', json: {});
    expect(appels, 1);
  });
}
