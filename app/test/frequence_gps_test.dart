import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/reel/frequence_gps.dart';

void main() {
  test('RG-NAV-70 : 5 secondes sur les écrans rapides, 5 minutes ailleurs', () {
    expect(pasGps(), const Duration(minutes: 5));
    ecransGpsRapides.value++;
    expect(pasGps(), const Duration(seconds: 5));
    ecransGpsRapides.value--;
    expect(pasGps(), const Duration(minutes: 5));
  });

  test(
    "RG-NAV-70 : l'ouverture d'un écran rapide raccourcit l'attente",
    () async {
      final debut = DateTime.now();
      final attente = attendreMesureGps(
        debut.subtract(const Duration(seconds: 10)),
      );
      ecransGpsRapides.value++;
      await attente.timeout(const Duration(seconds: 2));
      ecransGpsRapides.value--;
    },
  );
}
