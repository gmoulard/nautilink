import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/reel/historique_vitesse.dart';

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
    expect(heures(15), ['14:10', '14:15', '14:20']);
    expect(heures(37), ['14:10', '14:20', '14:30', '14:40']);
    expect(heures(80), ['14:15', '14:30', '14:45', '15:00', '15:15']);
    expect(heures(120), ['14:30', '15:00', '15:30', '16:00']);
    expect(heureMinute(DateTime(2026, 1, 1, 9, 5)), '09:05');
  });
}
