import 'dart:async';

import 'package:flutter/foundation.dart';

import '../depot/depot.dart';
import 'api.dart';
import 'base_locale.dart';
import 'file_attente.dart';
import 'grib2.dart';
import 'stockage_meteo.dart';

/// Un fichier météo d'un bateau, connu du téléphone (schéma `FichierMeteo`).
class FichierMeteo {
  FichierMeteo({
    required this.id,
    required this.bateauId,
    required this.nom,
    required this.taille,
    required this.debut,
    required this.fin,
    required this.latMin,
    required this.latMax,
    required this.lonMin,
    required this.lonMax,
    required this.importeLe,
    this.reference,
    this.envoye = false,
  });

  final String id, bateauId, nom;
  final int taille;
  final DateTime debut, fin, importeLe;
  final DateTime? reference;
  final double latMin, latMax, lonMin, lonMax;

  /// Reçu par le serveur ; faux tant qu'il attend dans la file.
  bool envoye;

  factory FichierMeteo.depuisJson(Map j, String bateauId, {bool? envoye}) {
    DateTime h(Object? v) => DateTime.parse(v as String).toUtc();
    double n(Object? v) => (v as num).toDouble();
    return FichierMeteo(
      id: j['id'] as String,
      bateauId: (j['bateauId'] as String?) ?? bateauId,
      nom: j['nom'] as String,
      taille: (j['taille'] as num).toInt(),
      debut: h(j['debut']),
      fin: h(j['fin']),
      latMin: n(j['latMin']),
      latMax: n(j['latMax']),
      lonMin: n(j['lonMin']),
      lonMax: n(j['lonMax']),
      importeLe: h(j['importeLe']),
      reference: j['reference'] == null ? null : h(j['reference']),
      envoye: envoye ?? (j['envoye'] as bool? ?? true),
    );
  }

  Map<String, Object?> versJson() => {
    'id': id,
    'bateauId': bateauId,
    'nom': nom,
    'taille': taille,
    'debut': debut.toIso8601String(),
    'fin': fin.toIso8601String(),
    'latMin': latMin,
    'latMax': latMax,
    'lonMin': lonMin,
    'lonMax': lonMax,
    'importeLe': importeLe.toIso8601String(),
    if (reference != null) 'reference': reference!.toIso8601String(),
    'envoye': envoye,
  };

  /// Le point et l'heure sont dans la zone et les heures du fichier (à un
  /// degré près pour la zone, le vent étant pris à un pas de grille).
  bool couvre(double lat, double lon, DateTime t) =>
      !t.isBefore(debut) &&
      !t.isAfter(fin) &&
      lat >= latMin - 1 &&
      lat <= latMax + 1 &&
      [0, 360, -360].any((d) => lon + d >= lonMin - 1 && lon + d <= lonMax + 1);
}

/// Fichiers météo des bateaux (RG-NAV-57, RG-NAV-58, D-377) : import sur le
/// téléphone, lu tout de suite, gardé pour s'en servir sans réseau et
/// envoyé au serveur par la file d'attente, comme les photos ; fichiers
/// importés ailleurs (Application web) copiés sur le téléphone.
class FichiersMeteo extends ChangeNotifier {
  FichiersMeteo({
    required this.api,
    required this.base,
    required this.file,
    StockageMeteo? stockage,
    DateTime Function()? horloge,
  }) : stockage = stockage ?? StockageMeteo.telephone(),
       _horloge = horloge ?? DateTime.now {
    file.lireFichierMeteo = (id) async =>
        (await this.stockage.lire(id)) ?? (throw StateError('fichier absent'));
    _envois = file.reussis
        .where((e) => e.operation == 'fichier_meteo')
        .listen((e) => unawaited(_recu(e.id)));
  }

  /// Lecture d'un fichier, hors du fil de l'écran (un fichier AROME de
  /// 57 Mo prend plusieurs secondes) ; remplaçable pour les essais.
  static Future<VentFichier> Function(Uint8List) lireVent = (b) =>
      compute(VentFichier.lire, b);

  final ClientApi api;
  final BaseLocale base;
  final FileAttente file;
  final StockageMeteo stockage;
  final DateTime Function() _horloge;
  StreamSubscription<EnvoiReussi>? _envois;

  static const _cle = 'fichiers_meteo';

  /// Taille la plus grande d'un fichier (Q-112).
  static const tailleMax = 80 << 20; // D-381

  List<FichierMeteo>? _fichiers;
  final _lus = <String, VentFichier>{};
  final _ordreLus = <String>[];
  final _enLecture = <String>{};

  Future<List<FichierMeteo>> _tous() async {
    if (_fichiers != null) return _fichiers!;
    final c = (await base.lireCopie(_cle))?.valeur;
    _fichiers = [
      if (c is List)
        for (final x in c)
          if (x is Map) FichierMeteo.depuisJson(x, ''),
    ];
    return _fichiers!;
  }

  Future<void> _garder() async => base.ecrireCopie(_cle, [
    for (final f in _fichiers ?? const <FichierMeteo>[]) f.versJson(),
  ], _horloge());

  /// Charge la liste gardée sur le téléphone (au lancement).
  Future<void> charger() async {
    await _tous();
    notifyListeners();
  }

  /// Fichiers du bateau, la prévision la plus récente d'abord (celle qui
  /// l'emporte) ; vide avant [charger].
  List<FichierMeteo> du(String bateauId) {
    final l = [
      for (final f in _fichiers ?? const <FichierMeteo>[])
        if (f.bateauId == bateauId) f,
    ];
    l.sort((a, b) {
      final c = (b.reference ?? b.importeLe).compareTo(
        a.reference ?? a.importeLe,
      );
      return c != 0 ? c : b.importeLe.compareTo(a.importeLe);
    });
    return l;
  }

  /// Importe [octets] pour le bateau : lu tout de suite (refus avec le
  /// message de [ErreurFichierMeteo]), gardé, puis envoyé par la file.
  Future<FichierMeteo> importer(
    String bateauId,
    String nom,
    Uint8List octets,
  ) async {
    if (octets.length > tailleMax) {
      throw const ErreurFichierMeteo(
        'Fichier météo trop gros (80 Mo au plus).',
      );
    }
    final v = await lireVent(octets);
    final f = FichierMeteo(
      id: file.nouvelId(),
      bateauId: bateauId,
      nom: nom.split(RegExp(r'[/\\]')).last,
      taille: octets.length,
      debut: v.debut,
      fin: v.fin,
      latMin: v.latMin,
      latMax: v.latMax,
      lonMin: v.lonMin,
      lonMax: v.lonMax,
      importeLe: _horloge().toUtc(),
      reference: v.reference,
    );
    await stockage.ecrire(f.id, octets);
    (await _tous()).add(f);
    await _garder();
    _retenir(f.id, v);
    notifyListeners();
    await file.fichierMeteo(f.id, bateauId, f.nom);
    return f;
  }

  Future<void> _recu(String id) async {
    for (final f in await _tous()) {
      if (f.id == id) f.envoye = true;
    }
    await _garder();
    notifyListeners();
  }

  /// Relit la liste du serveur : les fichiers importés ailleurs sont
  /// copiés sur le téléphone, ceux supprimés ailleurs sont oubliés ; ceux
  /// qui attendent dans la file restent. Sans réseau : rien ne change.
  Future<void> actualiser(String bateauId) async {
    final List<Object?> serveur;
    try {
      final r = await api.appel('GET', '/v1/bateaux/$bateauId/fichiers-meteo');
      if (r is! List) return;
      serveur = r;
    } on HorsConnexion {
      return;
    } on ErreurApi {
      return;
    }
    final tous = await _tous();
    final recus = {
      for (final x in serveur)
        if (x is Map) x['id'] as String: FichierMeteo.depuisJson(x, bateauId),
    };
    for (final f in [...tous]) {
      if (f.bateauId != bateauId || !f.envoye || recus.containsKey(f.id)) {
        continue;
      }
      tous.remove(f);
      _oublier(f.id);
      await stockage.effacer(f.id);
    }
    for (final f in recus.values) {
      final local = tous.where((x) => x.id == f.id).firstOrNull;
      if (local != null) {
        local.envoye = true;
        continue;
      }
      try {
        final r = await api.requete(
          'GET',
          '/v1/bateaux/$bateauId/fichiers-meteo/${f.id}',
        );
        if (r.statut != 200) continue;
        await stockage.ecrire(f.id, r.octets);
        tous.add(f);
      } on HorsConnexion {
        break;
      }
    }
    await _garder();
    notifyListeners();
  }

  /// Supprime le fichier : sur le serveur s'il y est déjà (réseau
  /// nécessaire, sinon [HorsConnexion]), de la file sinon.
  Future<void> supprimer(FichierMeteo f) async {
    if (f.envoye) {
      await api.appel(
        'DELETE',
        '/v1/bateaux/${f.bateauId}/fichiers-meteo/${f.id}',
      );
    } else {
      await file.oublier('fichier_meteo:${f.id}');
    }
    (await _tous()).removeWhere((x) => x.id == f.id);
    _oublier(f.id);
    await stockage.effacer(f.id);
    await _garder();
    notifyListeners();
  }

  /// Vent prévu au point et à l'heure par le fichier le plus récent du
  /// bateau qui les couvre (RG-NAV-58) ; null sans fichier. Un fichier pas
  /// encore lu l'est en arrière-plan, puis l'écran est prévenu.
  VentPrevu? ventPrevu(String bateauId, double lat, double lon, DateTime t) {
    for (final f in du(bateauId)) {
      if (!f.couvre(lat, lon, t)) continue;
      final v = _lus[f.id];
      if (v == null) {
        unawaited(_lire(f.id));
        continue;
      }
      final p = v.ventAu(lat, lon, t);
      if (p != null) return p;
    }
    return null;
  }

  Future<void> _lire(String id) async {
    if (!_enLecture.add(id)) return;
    try {
      final b = await stockage.lire(id);
      if (b == null) return;
      _retenir(id, await lireVent(b));
      notifyListeners();
    } on ErreurFichierMeteo {
      // Fichier abîmé sur le téléphone : ignoré.
    } finally {
      _enLecture.remove(id);
    }
  }

  /// Fichiers lus gardés en mémoire, 4 au plus.
  void _retenir(String id, VentFichier v) {
    _lus[id] = v;
    _ordreLus
      ..remove(id)
      ..add(id);
    while (_ordreLus.length > 4) {
      _lus.remove(_ordreLus.removeAt(0));
    }
  }

  void _oublier(String id) {
    _lus.remove(id);
    _ordreLus.remove(id);
  }

  /// Changement de compte : tout est effacé du téléphone.
  Future<void> effacerTout() async {
    for (final f in await _tous()) {
      await stockage.effacer(f.id);
    }
    _fichiers = [];
    _lus.clear();
    _ordreLus.clear();
    await _garder();
    notifyListeners();
  }

  @override
  void dispose() {
    unawaited(_envois?.cancel());
    super.dispose();
  }
}
