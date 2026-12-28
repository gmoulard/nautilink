import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/reel/cap_boussole.dart';

/// Choix de la source du cap (RG-NAV-90, TS-NAV-101, TS-NAV-102).
void main() {
  final t0 = DateTime.utc(2026, 12, 28, 12);
  DateTime a(num s) => t0.add(Duration(milliseconds: (s * 1000).round()));
  const aPlat = (0.0, 0.0, 9.81);

  /// Secondes [de] à [jusqua] : GPS à [v] nœuds route [route], boussole à
  /// [cap].
  void jouer(
    SelectionCap s,
    int de,
    int jusqua, {
    double? v,
    double? route,
    double cap = 0,
    (double, double, double) haut = aPlat,
  }) {
    for (var i = de; i < jusqua; i++) {
      if (v != null) s.ajouterGps(a(i), v, route);
      s.ajouterBoussole(MesureBoussole(a(i), cap, haut));
    }
  }

  group('cap compensé de l’inclinaison', () {
    // Champ au nord magnétique, plongeant, exprimé dans les axes du
    // téléphone.
    test('à plat, haut au nord puis à l’est', () {
      expect(capMagnetique(aPlat, (0, 20, -40)), closeTo(0, 0.1));
      expect(capMagnetique(aPlat, (-20, 0, -40)), closeTo(90, 0.1));
    });
    test('debout, dos au nord', () {
      expect(capMagnetique((0, 9.81, 0), (0, -40, -20)), closeTo(0, 0.1));
      expect(capMagnetique((0, 9.81, 0), (20, -40, 0)), closeTo(270, 0.1));
    });
    test('en paysage debout, dos au nord', () {
      expect(capMagnetique((9.81, 0, 0), (-40, 0, -20)), closeTo(0, 0.1));
    });
    test('sans mesure exploitable', () {
      expect(capMagnetique(aPlat, (0, 0, -40)), isNull);
    });
  });

  test('en attendant le GPS : « Compas non recalé », puis la route', () {
    final s = SelectionCap();
    jouer(s, 0, 3, cap: 50);
    expect(s.choisir(a(2), null, null), (
      degres: 50.0,
      mention: MentionCap.nonRecale,
    ));
    s.ajouterGps(a(3), 4, 200);
    s.ajouterBoussole(MesureBoussole(a(3), 50, aPlat));
    expect(s.choisir(a(3), 4, 200), (
      degres: 200.0,
      mention: MentionCap.aucune,
    ));
  });

  test('sans boussole, l’affichage d’avant', () {
    final s = SelectionCap();
    s.ajouterGps(a(0), 0.2, 90);
    expect(s.choisir(a(0), 0.2, 90), (
      degres: 90.0,
      mention: MentionCap.aucune,
    ));
    expect(s.choisir(a(1), null, null), (
      degres: null,
      mention: MentionCap.aucune,
    ));
  });

  test('écart appris au-dessus de 3 nœuds, appliqué sous 1 nœud', () {
    final s = SelectionCap();
    jouer(s, 0, 40, v: 5, route: 100, cap: 70);
    expect(s.ecart, closeTo(30, 0.5));
    s.ajouterGps(a(40), 0.5, 250);
    s.ajouterBoussole(MesureBoussole(a(40), 70, aPlat));
    final c = s.choisir(a(40), 0.5, 250);
    expect(c.mention, MentionCap.compas);
    expect(c.degres, closeTo(100, 0.5));
  });

  test('pas d’apprentissage à 3 nœuds ni avec une route instable', () {
    final s = SelectionCap();
    jouer(s, 0, 40, v: 3, route: 100, cap: 70);
    expect(s.ecart, isNull);
    final instable = SelectionCap();
    for (var i = 0; i < 30; i++) {
      instable.ajouterGps(a(i), 5, i.isEven ? 100 : 125);
      instable.ajouterBoussole(MesureBoussole(a(i), 70, aPlat));
    }
    expect(instable.ecart, isNull);
  });

  test('entre 1 et 1,5 nœud : le GPS tant qu’il est cohérent', () {
    final s = SelectionCap();
    jouer(s, 0, 30, v: 5, route: 100, cap: 70);
    expect(s.choisir(a(29), 5, 100).mention, MentionCap.aucune);
    jouer(s, 30, 42, v: 1.2, route: 105, cap: 70);
    expect(s.choisir(a(41), 1.2, 105).mention, MentionCap.aucune);
    // Incohérent avec la boussole corrigée (100°).
    jouer(s, 42, 54, v: 1.2, route: 140, cap: 70);
    expect(s.choisir(a(53), 1.2, 140).mention, MentionCap.compas);
    // La boussole reste entre 1 et 1,5 ; retour au GPS au-dessus.
    jouer(s, 54, 66, v: 1.4, route: 100, cap: 70);
    expect(s.choisir(a(65), 1.4, 100).mention, MentionCap.compas);
    expect(s.choisir(a(65), 1.6, 100).mention, MentionCap.aucune);
  });

  test('sans écart appris : les deux doivent tourner du même angle', () {
    final s = SelectionCap();
    jouer(s, 0, 5, v: 2, route: 100, cap: 10);
    expect(s.choisir(a(4), 2, 100).mention, MentionCap.aucune);
    jouer(s, 5, 20, v: 1.2, route: 100, cap: 10);
    expect(s.choisir(a(19), 1.2, 100).mention, MentionCap.aucune);
    jouer(s, 20, 24, v: 1.2, route: 100, cap: 55);
    expect(s.choisir(a(23), 1.2, 100).mention, MentionCap.nonRecale);
  });

  test('GPS de plus de 15 s : boussole', () {
    final s = SelectionCap();
    jouer(s, 0, 20, v: 5, route: 100, cap: 100);
    jouer(s, 20, 40, cap: 100);
    expect(s.choisir(a(39), 5, 100).mention, MentionCap.compas);
  });

  test('téléphone déplacé : écart oublié, pas par une gîte lente', () {
    final s = SelectionCap();
    jouer(s, 0, 30, v: 5, route: 100, cap: 70);
    // Gîte : 40° en 8 secondes.
    for (var i = 30; i < 39; i++) {
      final g = (i - 30) * 5 * 3.14159 / 180;
      s.ajouterBoussole(
        MesureBoussole(a(i), 70, (0, g / (1 + g * g / 6), 1 - g * g / 2)),
      );
    }
    expect(s.ecart, isNotNull);
    // Saisi : debout en une seconde.
    s.ajouterBoussole(MesureBoussole(a(39), 70, (0, 9.81, 0)));
    expect(s.ecart, isNull);
  });
}
