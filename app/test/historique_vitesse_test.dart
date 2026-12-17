import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/reel/historique_vitesse.dart';
import 'package:nautilink/screens/vitesse_cap_dessins.dart';

/// Graphe de la vitesse de « Vitesse & cap » (RG-NAV-44, D-333).
void main() {
  final ouverture = DateTime(2026, 12, 15, 14, 5, 20);

  test('axe du temps : depuis l\'ouverture, de 1 minute à 2 h', () {
    final h = HistoriqueVitesse(ouverture);
    expect(
      h.debut(ouverture.add(const Duration(seconds: 10))),
      ouverture.add(const Duration(seconds: 10)).subtract(
        const Duration(minutes: 1),
      ),
    );
    expect(h.debut(ouverture.add(const Duration(minutes: 37))), ouverture);
    final tard = ouverture.add(const Duration(hours: 3));
    expect(h.debut(tard), tard.subtract(const Duration(hours: 2)));
  });

  test('mesures de plus de 2 h oubliées', () {
    final h = HistoriqueVitesse(ouverture);
    for (var s = 0; s <= 3 * 3600; s += 60) {
      h.ajouter(ouverture.add(Duration(seconds: s)), 5);
    }
    expect(h.length, 121);
  });

  test('courbe lissée, coupée là où le GPS manque', () {
    final h = HistoriqueVitesse(ouverture);
    final fin = ouverture.add(const Duration(minutes: 60));
    for (var s = 0; s < 3600; s++) {
      // Pas de mesure entre la 20e et la 30e minute.
      if (s >= 1200 && s < 1800) continue;
      h.ajouter(ouverture.add(Duration(seconds: s)), s.isEven ? 4 : 6);
    }
    final courbe = h.courbe(ouverture, fin);
    expect(courbe, hasLength(2));
    for (final morceau in courbe) {
      for (final (t, v) in morceau) {
        expect(t, inInclusiveRange(0, 1));
        // Le bruit 4 / 6 est lissé autour de 5.
        expect(v, closeTo(5, 0.01));
      }
    }
    expect(courbe.first.first.$1, lessThan(courbe.last.first.$1));
  });

  test('sans mesure, pas de courbe', () {
    final h = HistoriqueVitesse(ouverture);
    final fin = ouverture.add(const Duration(minutes: 5));
    expect(h.courbe(ouverture, fin), isEmpty);
  });

  test('heures rondes en hh:mm selon la durée affichée', () {
    List<String> heures(int minutes) => HistoriqueVitesse.graduations(
      ouverture,
      ouverture.add(Duration(minutes: minutes)),
    ).map(heureMinute).toList();
    // Cinq premières minutes : les minutes passées.
    expect(heures(1), ['14:06']);
    expect(heures(3), ['14:06', '14:07', '14:08']);
    expect(heures(5), ['14:06', '14:07', '14:08', '14:09', '14:10']);
    expect(heures(15), ['14:06', '14:09', '14:12', '14:15', '14:18']);
    expect(heures(37), hasLength(7));
    expect(heures(80), ['14:15', '14:30', '14:45', '15:00', '15:15']);
    expect(heures(120), [
      '14:20',
      '14:40',
      '15:00',
      '15:20',
      '15:40',
      '16:00',
    ]);
    expect(heureMinute(DateTime(2026, 1, 1, 9, 5)), '09:05');
  });

  test('toujours 5 à 8 heures affichées après 5 minutes, jamais coupées ni '
      'superposées (D-345)', () {
    for (var s = 300; s <= 3 * 3600; s += 41) {
      final h = HistoriqueVitesse(ouverture);
      final fin = ouverture.add(Duration(seconds: s));
      final debut = h.debut(fin);
      final duree = fin.difference(debut).inMilliseconds;
      final e = etiquettesHeures(
        [
          for (final g in HistoriqueVitesse.graduations(debut, fin))
            (g, 4 + 326 * g.difference(debut).inMilliseconds / duree),
        ],
        4,
        330,
      );
      expect(e.length, inInclusiveRange(5, 8), reason: 'à $s s');
      for (var i = 0; i < e.length; i++) {
        expect(e[i].$2, inInclusiveRange(20, 322));
        if (i > 0) expect(e[i].$2 - e[i - 1].$2, greaterThan(34));
      }
    }
  });

  group('courbe de cap (D-368)', () {
    test('dix dernières minutes seulement', () {
      final h = HistoriqueRoute(ouverture);
      for (var s = 0; s <= 1800; s += 60) {
        h.ajouterRoute(ouverture.add(Duration(seconds: s)), 45);
      }
      expect(h.length, 11);
      final fin = ouverture.add(const Duration(minutes: 30));
      expect(h.debut(fin), fin.subtract(const Duration(minutes: 10)));
    });

    test('route déroulée en passant par le nord', () {
      final h = HistoriqueRoute(ouverture);
      for (var s = 0; s < 600; s++) {
        h.ajouterRoute(
          ouverture.add(Duration(seconds: s)),
          s.isEven ? 358 : 2,
        );
      }
      final fin = ouverture.add(const Duration(minutes: 10));
      final points = h.courbe(ouverture, fin).expand((m) => m);
      expect(points, isNotEmpty);
      for (final (_, v) in points) {
        expect(v, closeTo(360, 1));
      }
    });

    test('échelle : nombres ronds autour des routes', () {
      expect(echelleRoute([22, 48]), (20, 50, 10));
      expect(echelleRoute([]), (0, 360, 90));
      final (bas, haut, pas) = echelleRoute([-400, 2000]);
      expect(bas, lessThanOrEqualTo(-400));
      expect(haut, greaterThanOrEqualTo(2000));
      expect((haut - bas) / pas, lessThanOrEqualTo(7));
    });
  });
}
