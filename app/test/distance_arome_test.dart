import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/data.dart';
import 'package:nautilink/depot/modeles.dart';
import 'package:nautilink/reel/conduite.dart';

/// Distance parcourue et « Prévision AROME » de l'écran de navigation
/// (RG-NAV-10, RG-NAV-37, D-232).
void main() {
  PositionGps p(double lat, double lon) => PositionGps(
    latitude: lat,
    longitude: lon,
    heureAcquisition: DateTime(2026, 12, 5),
  );

  NavigationLocale nav(List<EvenementLocal> journal) => NavigationLocale(
    id: 'n1',
    nom: 'Canette — 2026-12-05 07:52',
    bateauId: 'b1',
    bateauNom: 'Canette',
    debut: DateTime(2026, 12, 5, 7, 52),
    personnesABord: 2,
    journal: journal,
  );

  test('distance : somme des écarts entre positions du journal', () {
    // 1 minute de latitude = 1 mille ; une note sans position est ignorée.
    final n = nav([
      EvenementLocal(
        id: 'a',
        type: 'debut',
        heure: DateTime(2026, 12, 5, 8),
        position: p(43, 6),
      ),
      EvenementLocal(
        id: 'b',
        type: 'note',
        heure: DateTime(2026, 12, 5, 8, 10),
      ),
      EvenementLocal(
        id: 'c',
        type: 'position_automatique',
        heure: DateTime(2026, 12, 5, 8, 30),
        position: p(43 + 1 / 60, 6),
      ),
      EvenementLocal(
        id: 'd',
        type: 'position_manuelle',
        heure: DateTime(2026, 12, 5, 9),
        position: p(43 + 2 / 60, 6),
      ),
    ]);
    expect(n.distanceParcourue / 1852, closeTo(2, 0.01));
    expect(n.dernierePositionConnue!.latitude, closeTo(43.0333, 0.001));
  });

  test('distance nulle et pas de position sans journal', () {
    final n = nav([]);
    expect(n.distanceParcourue, 0);
    expect(n.dernierePositionConnue, isNull);
  });

  test('adresse Windy du modèle AROME', () {
    expect(
      aromeUrl(43.1, 5.9),
      'https://www.windy.com/?arome,43.1000,5.9000,9',
    );
    expect(aromeUrl(null, null), 'https://www.windy.com/?arome,46.6,2.4,5');
  });
}
