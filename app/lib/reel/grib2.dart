import 'dart:math' as math;
import 'dart:typed_data';

/// Fichier météo GRIB2 importé (RG-NAV-61, RG-NAV-62, D-383), lu sur le
/// téléphone pour s'en servir sans réseau : même lecture que le serveur
/// (`server/grib2.go`, `server/meteo_fichier.go`) : grille régulière en
/// latitude et longitude (modèle 3.0), compression simple (5.0) ou CCSDS
/// (5.42), masque ; vent à 10 m, composantes U et V ou force et direction.

/// Fichier refusé, avec le message affiché (le même que celui du serveur).
class ErreurFichierMeteo implements Exception {
  const ErreurFichierMeteo(this.message);
  final String message;
  static const pasGrib = ErreurFichierMeteo(
    "Le fichier n'est pas un GRIB2 que NautiLink sait lire (grille régulière "
    'en latitude et longitude, compression simple ou CCSDS, comme les '
    'fichiers de Météo-France).',
  );
  static const sansVent = ErreurFichierMeteo(
    'Le fichier ne contient pas de vent à 10 m (composantes U et V, ou force '
    'et direction) avec son heure.',
  );
  @override
  String toString() => message;
}

class _Illisible implements Exception {
  const _Illisible(this.raison);
  final String raison;
  @override
  String toString() => 'GRIB2 : $raison';
}

/// Un champ décodé d'un message GRIB2.
class ChampGrib {
  int discipline = 0, categorie = 0, parametre = 0;
  int ni = 0, nj = 0;
  double la1 = 0, lo1 = 0, di = 0, dj = 0;
  int balayage = 0;
  List<double> valeurs = const [];
  List<bool>? present;
  DateTime? heure, reference;
  int typeNiveau = 255;
  double valeurNiveau = 0;

  ChampGrib copie() => ChampGrib()
    ..discipline = discipline
    ..categorie = categorie
    ..parametre = parametre
    ..ni = ni
    ..nj = nj
    ..la1 = la1
    ..lo1 = lo1
    ..di = di
    ..dj = dj
    ..balayage = balayage
    ..valeurs = valeurs
    ..present = present
    ..heure = heure
    ..reference = reference
    ..typeNiveau = typeNiveau
    ..valeurNiveau = valeurNiveau;

  /// Valeur au point de grille valide le plus proche, à [rayon] points
  /// au plus ; null hors de la grille.
  double? valeurPres(double lat, double lon, int rayon) {
    final dlat = balayage & 0x40 == 0 ? -dj : dj;
    final dlon = balayage & 0x80 != 0 ? -di : di;
    var l = (lon - lo1).remainder(360);
    if (dlon > 0 && l < 0) {
      l += 360;
    } else if (dlon < 0 && l > 0) {
      l -= 360;
    }
    final fi = l / dlon, fj = (lat - la1) / dlat;
    final i0 = fi.round(), j0 = fj.round();
    if (i0 < -rayon || i0 >= ni + rayon || j0 < -rayon || j0 >= nj + rayon) {
      return null;
    }
    var meilleure = double.infinity;
    double? v;
    for (var j = j0 - rayon; j <= j0 + rayon; j++) {
      for (var i = i0 - rayon; i <= i0 + rayon; i++) {
        if (i < 0 || j < 0 || i >= ni || j >= nj) continue;
        final k = j * ni + i;
        if (present != null && !present![k]) continue;
        final dx = (i - fi) * math.cos(lat * math.pi / 180);
        final dy = j - fj;
        final d = dx * dx + dy * dy;
        if (d < meilleure) {
          meilleure = d;
          v = valeurs[k];
        }
      }
    }
    return v;
  }
}

int _u16(Uint8List b, int o) => (b[o] << 8) | b[o + 1];
int _u32(Uint8List b, int o) =>
    b[o] * 0x1000000 + (b[o + 1] << 16) + (b[o + 2] << 8) + b[o + 3];

/// Entier signé de la norme GRIB (bit de signe, puis valeur).
int _signe(int v, int bits) {
  final s = math.pow(2, bits - 1).toInt();
  return v >= s ? -(v - s) : v;
}

String _texte(Uint8List b, int o) => String.fromCharCodes(b, o, o + 4);

/// Champs des messages GRIB2 de [b] ; avec [garder], seuls les champs
/// retenus (discipline, catégorie, paramètre) sont décodés.
List<ChampGrib> lireGrib2(
  Uint8List b, {
  bool Function(int discipline, int categorie, int parametre)? garder,
}) {
  final champs = <ChampGrib>[];
  var messages = 0;
  for (var p = 0; p + 16 <= b.length;) {
    if (_texte(b, p) != 'GRIB') {
      p++;
      continue;
    }
    if (b[p + 7] != 2) throw const _Illisible('édition non prise en charge');
    final total = _u32(b, p + 8) * 0x100000000 + _u32(b, p + 12);
    if (total < 16 || p + total > b.length) {
      throw const _Illisible('message tronqué');
    }
    champs.addAll(
      _lireMessage(Uint8List.sublistView(b, p, p + total), b[p + 6], garder),
    );
    p += total;
    messages++;
  }
  if (messages == 0) throw const _Illisible('aucun message');
  return champs;
}

Duration? _pasEcheance(int u) => switch (u) {
  0 => const Duration(minutes: 1),
  1 => const Duration(hours: 1),
  2 => const Duration(days: 1),
  10 => const Duration(hours: 3),
  11 => const Duration(hours: 6),
  12 => const Duration(hours: 12),
  13 => const Duration(seconds: 1),
  _ => null,
};

List<ChampGrib> _lireMessage(
  Uint8List m,
  int discipline,
  bool Function(int, int, int)? garder,
) {
  final champs = <ChampGrib>[];
  ChampGrib? grille;
  var cat = 0, num = 0;
  Uint8List? sec5;
  List<bool>? masque;
  DateTime? reference, heure;
  var niveau = 255;
  var valeurNiveau = 0.0;
  for (var p = 16; p + 4 <= m.length;) {
    if (_texte(m, p) == '7777') return champs;
    if (p + 5 > m.length) break;
    final l = _u32(m, p);
    if (l < 5 || p + l > m.length) throw const _Illisible('section tronquée');
    final s = Uint8List.sublistView(m, p, p + l);
    switch (s[4]) {
      case 1:
        if (s.length >= 19) {
          reference = DateTime.utc(
            _u16(s, 12),
            s[14],
            s[15],
            s[16],
            s[17],
            s[18],
          );
        }
      case 3:
        grille = _lireGrille(s);
      case 4:
        if (s.length < 11) throw const _Illisible('section 4 tronquée');
        cat = s[9];
        num = s[10];
        heure = null;
        niveau = 255;
        valeurNiveau = 0;
        if (_u16(s, 7) <= 15 && s.length >= 28 && reference != null) {
          final pas = _pasEcheance(s[17]);
          if (pas != null) heure = reference.add(pas * _signe(_u32(s, 18), 32));
          niveau = s[22];
          final v = _u32(s, 24);
          if (v != 0xFFFFFFFF) {
            valeurNiveau =
                _signe(v, 32) / math.pow(10, _signe(s[23], 8)).toDouble();
          }
        }
      case 5:
        sec5 = s;
      case 6:
        if (s.length < 6) throw const _Illisible('section 6 tronquée');
        switch (s[5]) {
          case 255:
            masque = null;
          case 0:
            final g = grille;
            if (g == null) throw const _Illisible('masque avant la grille');
            final n = g.ni * g.nj;
            if (s.length - 6 < (n + 7) ~/ 8) {
              throw const _Illisible('masque tronqué');
            }
            masque = List.generate(
              n,
              (i) => s[6 + i ~/ 8] & (0x80 >> (i % 8)) != 0,
            );
          case 254:
            break;
          default:
            throw const _Illisible('masque non pris en charge');
        }
      case 7:
        final g = grille, s5 = sec5;
        if (garder != null && !garder(discipline, cat, num)) break;
        if (g == null || s5 == null) {
          throw const _Illisible('données sans grille');
        }
        final brutes = _decoderValeurs(s5, Uint8List.sublistView(s, 5));
        final c = g.copie()
          ..discipline = discipline
          ..categorie = cat
          ..parametre = num
          ..heure = heure
          ..reference = reference
          ..typeNiveau = niveau
          ..valeurNiveau = valeurNiveau;
        final n = c.ni * c.nj;
        final valeurs = List<double>.filled(n, 0);
        final mq = masque;
        if (mq == null) {
          if (brutes.length != n) throw const _Illisible('nombre de valeurs');
          valeurs.setAll(0, brutes);
        } else {
          c.present = mq;
          var k = 0;
          for (var i = 0; i < n; i++) {
            if (mq[i]) {
              if (k >= brutes.length) {
                throw const _Illisible('valeurs manquantes');
              }
              valeurs[i] = brutes[k++];
            }
          }
        }
        c.valeurs = valeurs;
        champs.add(c);
    }
    p += l;
  }
  throw const _Illisible('fin « 7777 » absente');
}

ChampGrib _lireGrille(Uint8List s) {
  if (s.length < 72 || _u16(s, 12) != 0) {
    throw const _Illisible('grille non prise en charge');
  }
  int u(int o) => _u32(s, o - 1); // octet o, compté depuis 1
  final g = ChampGrib()
    ..ni = u(31)
    ..nj = u(35);
  var unite = 1e-6;
  final angle = u(39), sub = u(43);
  if (angle != 0 && angle != 0xFFFFFFFF && sub != 0 && sub != 0xFFFFFFFF) {
    unite = angle / sub;
  }
  g
    ..la1 = _signe(u(47), 32) * unite
    ..lo1 = _signe(u(51), 32) * unite
    ..di = u(64) * unite
    ..dj = u(68) * unite
    ..balayage = s[71];
  if (g.ni <= 0 ||
      g.nj <= 0 ||
      g.di <= 0 ||
      g.dj <= 0 ||
      g.balayage & 0x20 != 0) {
    throw const _Illisible('grille non prise en charge');
  }
  return g;
}

/// Valeurs de la section 7 selon la section 5 : Y = (R + X × 2^E) / 10^D.
List<double> _decoderValeurs(Uint8List s5, Uint8List donnees) {
  if (s5.length < 21) throw const _Illisible('section 5 tronquée');
  final n = _u32(s5, 5);
  final modele = _u16(s5, 9);
  final r = ByteData.sublistView(s5, 11, 15).getFloat32(0);
  final e = _signe(_u16(s5, 15), 16), d = _signe(_u16(s5, 17), 16);
  final bits = s5[19];
  List<int> x;
  if (bits == 0) {
    x = List.filled(n, 0);
  } else if (modele == 0) {
    final l = _LecteurBits(donnees);
    x = [for (var i = 0; i < n; i++) l.lire(bits)];
  } else if (modele == 42) {
    if (s5.length < 25) throw const _Illisible('section 5 tronquée');
    x = _decoderAec(donnees, bits, s5[22], _u16(s5, 23), s5[21], n);
  } else {
    throw const _Illisible('compression non prise en charge');
  }
  final echelle = math.pow(2, e).toDouble(), dix = math.pow(10, -d).toDouble();
  return [for (final xi in x) (r + xi * echelle) * dix];
}

/// Lecture bit à bit, poids fort en premier (valeurs de 32 bits au plus,
/// sans opération sur plus de 32 bits, pour le Web aussi).
class _LecteurBits {
  _LecteurBits(this.d);
  final Uint8List d;
  int pos = 0;

  int lire(int n) {
    if (pos + n > d.length * 8) throw const _Illisible('données tronquées');
    var v = 0;
    while (n > 0) {
      final octet = d[pos >> 3];
      final reste = 8 - (pos & 7);
      final pris = math.min(reste, n);
      v = v * (1 << pris) + ((octet >> (reste - pris)) & ((1 << pris) - 1));
      pos += pris;
      n -= pris;
    }
    return v;
  }

  /// Nombre de 0 avant le 1.
  int unaire() {
    var n = 0;
    while (lire(1) == 0) {
      n++;
    }
    return n;
  }
}

/// Décompression CCSDS 121.0-B (celle de libaec), comme `decoderAEC` du
/// serveur.
List<int> _decoderAec(
  Uint8List d,
  int bits,
  int bloc,
  int rsi,
  int drapeaux,
  int n,
) {
  const signe = 1, pretraiteD = 8, restreint = 16, remplirRsi = 32;
  const blocsNulsRo = 5;
  if (bits < 1 || bits > 32 || bloc <= 0 || rsi <= 0 || drapeaux & signe != 0) {
    throw const _Illisible('CCSDS non pris en charge');
  }
  int lgId;
  if (bits > 16) {
    lgId = 5;
  } else if (bits > 8) {
    lgId = 4;
  } else if (drapeaux & restreint != 0 && bits <= 4) {
    lgId = bits <= 2 ? 1 : 2;
  } else {
    lgId = 3;
  }
  final idMax = (1 << lgId) - 1;
  final pretraite = drapeaux & pretraiteD != 0;
  final l = _LecteurBits(d);
  final sortie = <int>[];
  while (sortie.length < n) {
    final tampon = <int>[];
    for (var b = 0; b < rsi && sortie.length + tampon.length < n; b++) {
      final ref = pretraite && b == 0;
      final id = l.lire(lgId);
      if (id == 0) {
        final choix = l.lire(1);
        var debut = 0;
        if (ref) {
          tampon.add(l.lire(bits));
          debut = 1;
        }
        if (choix == 1) {
          for (var i = debut; i < bloc;) {
            final m = l.unaire();
            var beta = (math.sqrt(8 * m + 1).toInt() - 1) ~/ 2;
            while ((beta + 1) * (beta + 2) ~/ 2 <= m) {
              beta++;
            }
            while (beta * (beta + 1) ~/ 2 > m) {
              beta--;
            }
            final d1 = m - beta * (beta + 1) ~/ 2;
            if (i & 1 == 0) {
              tampon.add(beta - d1);
              i++;
            }
            tampon.add(d1);
            i++;
          }
        } else {
          final fs = l.unaire();
          var z = fs + 1;
          if (z == blocsNulsRo) {
            z = math.min(rsi - b, 64 - b % 64);
          } else if (z > blocsNulsRo) {
            z--;
          }
          for (var i = 0; i < z * bloc - debut; i++) {
            tampon.add(0);
          }
          b += z - 1;
        }
      } else if (id == idMax) {
        for (var i = 0; i < bloc; i++) {
          tampon.add(l.lire(bits));
        }
      } else {
        final k = id - 1;
        var debut = 0;
        if (ref) {
          tampon.add(l.lire(bits));
          debut = 1;
        }
        final hauts = [for (var i = debut; i < bloc; i++) l.unaire()];
        for (final h in hauts) {
          tampon.add(h * (1 << k) + l.lire(k));
        }
      }
    }
    if (pretraite && tampon.isNotEmpty) {
      final xmax = math.pow(2, bits).toInt() - 1;
      final med = xmax ~/ 2 + 1;
      var dernier = tampon[0];
      for (var i = 1; i < tampon.length; i++) {
        final dd = tampon[i];
        final demi = (dd >> 1) + (dd & 1);
        final masque = (dernier & med) != 0 ? xmax : 0;
        if (demi <= (masque ^ dernier)) {
          if (dd & 1 == 1) {
            dernier -= (dd + 1) >> 1;
          } else {
            dernier += dd >> 1;
          }
        } else {
          dernier = masque ^ dd;
        }
        tampon[i] = dernier;
      }
    }
    sortie.addAll(tampon);
    if (drapeaux & remplirRsi != 0 && l.pos % 8 != 0) {
      l.pos += 8 - l.pos % 8;
    }
  }
  return sortie.sublist(0, n);
}

/// Vent prévu par un fichier en un point et à une heure (RG-NAV-62).
class VentPrevu {
  const VentPrevu(
    this.vitesseNoeuds,
    this.directionDegres,
    this.heure, [
    this.hauteurVaguesM,
  ]);
  final double vitesseNoeuds;

  /// Hauteur significative des vagues en mètres ; null si le fichier n'en
  /// contient pas (D-390).
  final double? hauteurVaguesM;
  final double directionDegres;

  /// Heure du fichier la plus proche.
  final DateTime heure;
}

class _PasVent {
  _PasVent(this.heure, this.u, this.v);
  final DateTime heure;
  final ChampGrib u, v;
}

/// Le vent à 10 m d'un fichier, heures croissantes.
class VentFichier {
  VentFichier._(this._pas);
  final List<_PasVent> _pas;
  final List<ChampGrib> _vagues = [];
  DateTime? reference;
  double latMin = 90, latMax = -90, lonMin = 360, lonMax = -360;

  DateTime get debut => _pas.first.heure;
  DateTime get fin => _pas.last.heure;

  /// Écart le plus grand entre deux heures du fichier (Q-117).
  static const ecartMax = Duration(hours: 6);
  static const msEnNoeuds = 3600 / 1852;

  /// Lit le vent à 10 m de [b] ; lève [ErreurFichierMeteo].
  static VentFichier lire(Uint8List b) {
    List<ChampGrib> champs;
    try {
      // Seul le vent est décodé : un fichier AROME de 57 Mo porte aussi
      // température, pluie, rafales, etc.
      champs = lireGrib2(
        b,
        garder: (d, c, n) =>
            (d == 0 && c == 2 && n >= 0 && n <= 3) || (d == 10 && c == 0 && n == 3),
      );
    } on _Illisible {
      throw ErreurFichierMeteo.pasGrib;
    } on RangeError {
      throw ErreurFichierMeteo.pasGrib;
    }
    final parHeure = <DateTime, Map<int, ChampGrib>>{};
    final vagues = <ChampGrib>[];
    for (final c in champs) {
      final h = c.heure;
      if (c.discipline == 10 &&
          c.categorie == 0 &&
          c.parametre == 3 &&
          h != null) {
        vagues.add(c);
        continue;
      }
      if (c.discipline != 0 || c.categorie != 2 || h == null) continue;
      if (c.typeNiveau != 255 &&
          !(c.typeNiveau == 103 && (c.valeurNiveau - 10).abs() < 0.01)) {
        continue;
      }
      (parHeure[h] ??= {})[c.parametre] = c;
    }
    final f = VentFichier._([]);
    for (final MapEntry(key: h, value: q) in parHeure.entries) {
      final u = q[2], v = q[3], force = q[1], dir = q[0];
      _PasVent p;
      if (u != null && v != null && _memeGrille(u, v)) {
        p = _PasVent(h, u, v);
      } else if (force != null && dir != null && _memeGrille(force, dir)) {
        final cu = force.copie(), cv = force.copie();
        cu.valeurs = [
          for (var k = 0; k < force.valeurs.length; k++)
            -force.valeurs[k] * math.sin(dir.valeurs[k] * math.pi / 180),
        ];
        cv.valeurs = [
          for (var k = 0; k < force.valeurs.length; k++)
            -force.valeurs[k] * math.cos(dir.valeurs[k] * math.pi / 180),
        ];
        p = _PasVent(h, cu, cv);
      } else {
        continue;
      }
      f._pas.add(p);
      final r = p.u.reference;
      if (r != null && (f.reference == null || r.isAfter(f.reference!))) {
        f.reference = r;
      }
      final (la0, lo0, la1, lo1) = _etendue(p.u);
      f.latMin = math.min(f.latMin, la0);
      f.latMax = math.max(f.latMax, la1);
      f.lonMin = math.min(f.lonMin, lo0);
      f.lonMax = math.max(f.lonMax, lo1);
    }
    if (f._pas.isEmpty) throw ErreurFichierMeteo.sansVent;
    f._pas.sort((a, b) => a.heure.compareTo(b.heure));
    vagues.sort((a, b) => a.heure!.compareTo(b.heure!));
    f._vagues.addAll(vagues);
    return f;
  }

  static bool _memeGrille(ChampGrib a, ChampGrib b) =>
      a.ni == b.ni &&
      a.nj == b.nj &&
      a.la1 == b.la1 &&
      a.lo1 == b.lo1 &&
      a.di == b.di &&
      a.dj == b.dj &&
      a.balayage == b.balayage;

  static (double, double, double, double) _etendue(ChampGrib c) {
    final la2 = c.balayage & 0x40 != 0
        ? c.la1 + (c.nj - 1) * c.dj
        : c.la1 - (c.nj - 1) * c.dj;
    var lo2 = c.balayage & 0x80 != 0
        ? c.lo1 - (c.ni - 1) * c.di
        : c.lo1 + (c.ni - 1) * c.di;
    var lo1 = c.lo1;
    if (lo1 > 180) {
      lo1 -= 360;
      lo2 -= 360;
    }
    return (
      math.min(c.la1, la2),
      math.min(lo1, lo2),
      math.max(c.la1, la2),
      math.max(lo1, lo2),
    );
  }

  /// Vent au point de grille le plus proche (à un pas au plus), entre les
  /// deux heures du fichier qui entourent [t] ; null hors du fichier.
  VentPrevu? ventAu(double lat, double lon, DateTime t) {
    var i = _pas.indexWhere((p) => !p.heure.isBefore(t));
    _PasVent avant, apres;
    if (i >= 0 && _pas[i].heure.isAtSameMomentAs(t)) {
      avant = apres = _pas[i];
    } else if (i <= 0) {
      return null;
    } else {
      avant = _pas[i - 1];
      apres = _pas[i];
      if (apres.heure.difference(avant.heure) > ecartMax) return null;
    }
    final u0 = avant.u.valeurPres(lat, lon, 1);
    final v0 = avant.v.valeurPres(lat, lon, 1);
    final u1 = apres.u.valeurPres(lat, lon, 1);
    final v1 = apres.v.valeurPres(lat, lon, 1);
    if (u0 == null || v0 == null || u1 == null || v1 == null) return null;
    var x = 0.0;
    var proche = avant.heure;
    final d = apres.heure.difference(avant.heure);
    if (d > Duration.zero) {
      x = t.difference(avant.heure).inMicroseconds / d.inMicroseconds;
      if (x >= 0.5) proche = apres.heure;
    }
    final u = u0 + (u1 - u0) * x, v = v0 + (v1 - v0) * x;
    final dir = (math.atan2(-u, -v) * 180 / math.pi + 360) % 360;
    return VentPrevu(
      (math.sqrt(u * u + v * v) * msEnNoeuds * 10).round() / 10,
      dir.roundToDouble() % 360,
      proche,
      _vaguesAu(lat, lon, t),
    );
  }

  /// Hauteur significative des vagues (m, au dixième) au point de grille le
  /// plus proche, entre les deux heures qui entourent [t] ; null si le
  /// fichier n'en a pas ou ne couvre pas ce point (D-390).
  double? _vaguesAu(double lat, double lon, DateTime t) {
    final i = _vagues.indexWhere((c) => !c.heure!.isBefore(t));
    ChampGrib a, b;
    if (i >= 0 && _vagues[i].heure!.isAtSameMomentAs(t)) {
      a = b = _vagues[i];
    } else if (i <= 0) {
      return null;
    } else {
      a = _vagues[i - 1];
      b = _vagues[i];
      if (b.heure!.difference(a.heure!) > ecartMax) return null;
    }
    final h0 = a.valeurPres(lat, lon, 1);
    final h1 = b.valeurPres(lat, lon, 1);
    if (h0 == null || h1 == null) return null;
    if (h0 < 0 || h1 < 0 || h0 > 100 || h1 > 100) return null;
    var x = 0.0;
    final d = b.heure!.difference(a.heure!);
    if (d > Duration.zero) {
      x = t.difference(a.heure!).inMicroseconds / d.inMicroseconds;
    }
    return ((h0 + (h1 - h0) * x) * 10).round() / 10;
  }
}
