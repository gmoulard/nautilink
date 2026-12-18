import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/journal_gps.dart';

import 'faux_serveur.dart';

MesureVitesse mesure(int s, {double v = 3}) => MesureVitesse(
  heure: DateTime(2026, 12, 18, 10).add(Duration(seconds: s)),
  metresParSeconde: v,
  degres: 90,
  latitude: 47.38,
  longitude: -2.95 + s / 10000,
  precisionMetres: 5,
);

void main() {
  test(
    'RG-NAV-67 : journal gardé, relu, vidé à la navigation suivante',
    () async {
      final base = BaseMemoire();
      final gps = FauxGps();
      final j = JournalGps(base: base, positions: gps);
      await j.suivre('n1');
      gps.vitesses.add(mesure(1));
      gps.vitesses.add(mesure(2));
      gps.vitesses.add(mesure(2));
      await Future<void>.delayed(Duration.zero);
      expect(j.pour('n1'), hasLength(2));
      expect(j.pour('autre'), isEmpty);
      await j.suivre(null);
      expect(j.pour('n1'), hasLength(2));
      j.dispose();

      // Redémarrage de l'application : journal relu.
      final relu = JournalGps(base: base, positions: gps);
      await relu.suivre('n1');
      expect(relu.pour('n1'), hasLength(2));
      expect(relu.pour('n1').last.longitude, closeTo(-2.9498, 1e-9));

      // Navigation suivante : journal vidé.
      await relu.suivre('n2');
      expect(relu.pour('n2'), isEmpty);
      relu.dispose();
      final encore = JournalGps(base: base, positions: gps);
      await encore.suivre('n1');
      expect(encore.pour('n1'), isEmpty);
      encore.dispose();
    },
  );

  test('rejouerMesures : chaque mesure, puis chaque seconde', () {
    final vues = <int>[];
    final secondes = <DateTime>[];
    rejouerMesures(
      [mesure(0), mesure(2), mesure(10)],
      DateTime(2026, 12, 18, 10, 0, 5),
      ajouter: (m) => vues.add(m.heure.second),
      chaqueSeconde: secondes.add,
    );
    expect(vues, [0, 2, 10]);
    expect(secondes, hasLength(5));
  });
}
