import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/reel/journal_affiche.dart';

void main() {
  test('RG-JRN-13 : positions automatiques répétées cachées', () {
    const e = [
      ('1', 'position_automatique', 'A'),
      ('2', 'position_automatique', 'A'),
      ('3', 'position_automatique', 'B'),
      ('4', 'note', null),
      ('5', 'position_automatique', 'B'),
      ('6', 'position_automatique', 'B'),
      ('7', 'position_automatique', null),
      ('8', 'position_automatique', null),
    ];
    expect(journalAffiche(e, (x) => x.$2, (x) => x.$3).map((x) => x.$1), [
      '1',
      '3',
      '4',
    ]);
  });

  test('RG-JRN-13 : la météo entre deux positions ne les fait pas voir', () {
    const e = [
      ('d', 'debut', 'A'),
      ('m1', 'meteo', null),
      ('p1', 'position_automatique', 'A'),
      ('m2', 'meteo', null),
      ('p2', 'position_automatique', null),
      ('p3', 'position_automatique', 'B'),
    ];
    expect(journalAffiche(e, (x) => x.$2, (x) => x.$3).map((x) => x.$1), [
      'd',
      'm1',
      'm2',
      'p3',
    ]);
  });
}
