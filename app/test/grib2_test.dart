import 'dart:convert';
import 'dart:io';
import 'dart:math' as math;
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/reel/grib2.dart';

/// Message GRIB2 d'un champ (compression simple, 16 bits), comme
/// `grib2Simple` des essais du serveur, avec l'heure de calcul [ref],
/// l'échéance en heures et le niveau 10 m.
Uint8List grib2Vent(
  int num,
  DateTime ref,
  int echeance,
  double la1,
  double lo1,
  List<double> valeurs, {
  int discipline = 0,
  int cat = 2,
  double pas = 0.1,
  int ni = 3,
  int nj = 3,
}) {
  List<int> sec(int n, List<int> corps) {
    final s = Uint8List(5 + corps.length);
    final b = ByteData.sublistView(s);
    b.setUint32(0, 5 + corps.length);
    s[4] = n;
    s.setAll(5, corps);
    return s;
  }

  int signe(double v) {
    final x = (v * 1e6).round();
    return x < 0 ? (-x) | 0x80000000 : x;
  }

  final s1 = Uint8List(16);
  final b1 = ByteData.sublistView(s1);
  b1.setUint16(7, ref.year);
  s1[9] = ref.month;
  s1[10] = ref.day;
  s1[11] = ref.hour;
  s1[12] = ref.minute;
  final g = Uint8List(67);
  final bg = ByteData.sublistView(g);
  bg.setUint32(30 - 5, ni);
  bg.setUint32(34 - 5, nj);
  bg.setUint32(46 - 5, signe(la1));
  bg.setUint32(50 - 5, signe(lo1));
  bg.setUint32(63 - 5, (pas * 1e6).round());
  bg.setUint32(67 - 5, (pas * 1e6).round());
  final s4 = Uint8List(29);
  final b4 = ByteData.sublistView(s4);
  s4[4] = cat;
  s4[5] = num;
  s4[12] = 1; // heures
  b4.setUint32(13, echeance);
  s4[17] = 103;
  s4[18] = 0;
  b4.setUint32(19, 10);
  const dec = 1;
  final f = math.pow(10, dec);
  final r = (valeurs.reduce(math.min) * f).floorToDouble();
  final s5 = Uint8List(16);
  final b5 = ByteData.sublistView(s5);
  b5.setUint32(0, valeurs.length);
  b5.setFloat32(6, r);
  b5.setUint16(12, dec);
  s5[14] = 16;
  final donnees = Uint8List(2 * valeurs.length);
  final bd = ByteData.sublistView(donnees);
  for (var i = 0; i < valeurs.length; i++) {
    bd.setUint16(2 * i, (valeurs[i] * f - r).round());
  }
  final m = <int>[
    ...sec(1, s1),
    ...sec(3, g),
    ...sec(4, s4),
    ...sec(5, s5),
    ...sec(6, [255]),
    ...sec(7, donnees),
    ...'7777'.codeUnits,
  ];
  final t = Uint8List(16 + m.length);
  t.setAll(0, 'GRIB'.codeUnits);
  t[6] = discipline;
  t[7] = 2;
  ByteData.sublistView(t).setUint32(12, 16 + m.length);
  t.setAll(16, m);
  return t;
}

List<double> neuf(double v) => List.filled(9, v);

Uint8List joindre(List<Uint8List> l) =>
    Uint8List.fromList([for (final x in l) ...x]);

void main() {
  test('CCSDS : mêmes valeurs qu\'eccodes (fichier d\'essai du serveur)', () {
    final b = File('../server/testdata/mfwam-essai-ccsds.grib2')
        .readAsBytesSync();
    final refs = jsonDecode(
      File('../server/testdata/mfwam-essai-ccsds.json').readAsStringSync(),
    ) as List;
    final champs = lireGrib2(b);
    expect(champs.length, refs.length);
    for (var k = 0; k < champs.length; k++) {
      final c = champs[k];
      final r = refs[k] as Map;
      expect(
        (c.discipline, c.categorie, c.parametre, c.ni, c.nj),
        (10, 0, 3, r['ni'], r['nj']),
      );
      final valeurs = r['valeurs'] as List;
      for (var i = 0; i < valeurs.length; i++) {
        final v = valeurs[i] as num?;
        final present = c.present == null || c.present![i];
        expect(present, v != null, reason: 'champ $k, point $i');
        if (v != null) {
          expect(c.valeurs[i], closeTo(v, 1e-5), reason: 'champ $k, point $i');
        }
      }
    }
  });

  final ref = DateTime.utc(2026, 12, 17, 6);

  test('vent U et V : heures, zone, vent entre deux heures, hors fichier', () {
    final f = VentFichier.lire(
      joindre([
        grib2Vent(2, ref, 0, 47.8, -3.5, neuf(0)),
        grib2Vent(3, ref, 0, 47.8, -3.5, neuf(-5)),
        grib2Vent(2, ref, 1, 47.8, -3.5, neuf(5)),
        grib2Vent(3, ref, 1, 47.8, -3.5, neuf(0)),
      ]),
    );
    expect(f.debut, ref);
    expect(f.fin, ref.add(const Duration(hours: 1)));
    expect(f.reference, ref);
    expect(f.latMin, closeTo(47.6, 1e-6));
    expect(f.lonMax, closeTo(-3.3, 1e-6));
    final a = f.ventAu(47.7, -3.4, ref)!;
    expect(a.directionDegres, 0);
    expect(a.vitesseNoeuds, closeTo(9.7, 0.05));
    final b = f.ventAu(47.7, -3.4, ref.add(const Duration(minutes: 45)))!;
    expect(b.directionDegres, inInclusiveRange(280, 295));
    expect(b.heure, ref.add(const Duration(hours: 1)));
    expect(f.ventAu(47.7, -3.4, ref.add(const Duration(hours: 2))), isNull);
    expect(f.ventAu(45, -3.4, ref), isNull);
  });

  test('vent en force et direction ; heures trop espacées', () {
    final f = VentFichier.lire(
      joindre([
        grib2Vent(1, ref, 0, 47.8, -3.5, neuf(10)),
        grib2Vent(0, ref, 0, 47.8, -3.5, neuf(250)),
        grib2Vent(1, ref, 12, 47.8, -3.5, neuf(10)),
        grib2Vent(0, ref, 12, 47.8, -3.5, neuf(250)),
      ]),
    );
    final v = f.ventAu(47.7, -3.4, ref)!;
    expect(v.directionDegres, 250);
    expect(v.vitesseNoeuds, closeTo(19.4, 0.05));
    expect(f.ventAu(47.7, -3.4, ref.add(const Duration(hours: 6))), isNull);
  });

  test('fichiers refusés avec un message', () {
    expect(
      () => VentFichier.lire(Uint8List.fromList(utf8.encode('pas un GRIB'))),
      throwsA(ErreurFichierMeteo.pasGrib),
    );
    expect(
      () => VentFichier.lire(
        grib2Vent(1, ref, 0, 47.8, -3.5, neuf(1013), cat: 3),
      ),
      throwsA(ErreurFichierMeteo.sansVent),
    );
  });
}
