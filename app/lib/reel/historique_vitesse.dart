/// Vitesses filtrées de la navigation en cours (RG-NAV-67, D-443), ou depuis
/// l'ouverture de l'écran « Vitesse & cap » sans navigation,
/// pour le graphe dessiné derrière le chiffre de la vitesse (RG-NAV-44,
/// D-333) : refait à chaque ouverture avec le journal du GPS
/// ([rejouerMesures]), il ne garde que la dernière [duree].
class HistoriqueVitesse {
  HistoriqueVitesse(this.ouverture, {this.duree = dureeMax});

  /// Début de la navigation, ou ouverture de l'écran : début de l'axe du
  /// temps.
  final DateTime ouverture;

  /// Durée gardée et affichée au plus par cet historique.
  final Duration duree;

  /// Durée gardée et affichée au plus pour la vitesse.
  static const dureeMax = Duration(hours: 2);

  /// Durée affichée au moins, pour que l'axe ne soit pas vide à l'ouverture.
  static const dureeMin = Duration(minutes: 1);

  final _mesures = <(DateTime, double)>[];

  /// Nombre de mesures gardées.
  int get length => _mesures.length;

  /// Ajoute la vitesse filtrée [noeuds] vue à l'heure [heure] ; oublie les
  /// mesures de plus de [duree].
  void ajouter(DateTime heure, double noeuds) {
    _mesures.add((heure, noeuds));
    final limite = heure.subtract(duree);
    var n = 0;
    while (n < _mesures.length && _mesures[n].$1.isBefore(limite)) {
      n++;
    }
    if (n > 0) _mesures.removeRange(0, n);
  }

  /// Début de l'axe du temps à l'heure [maintenant] : l'ouverture de
  /// l'écran, au plus [duree] avant, au moins [dureeMin] avant.
  DateTime debut(DateTime maintenant) {
    final ecoulee = maintenant.difference(ouverture);
    if (ecoulee > duree) return maintenant.subtract(duree);
    if (ecoulee < dureeMin) return maintenant.subtract(dureeMin);
    return ouverture;
  }

  /// Courbe lissée entre [debut] et [fin] : l'axe est découpé en [cases]
  /// cases ; chaque case vaut la moyenne de ses mesures, puis une moyenne
  /// glissante sur [lissage] cases de chaque côté adoucit la courbe. Une
  /// case sans mesure (GPS perdu) coupe la courbe : le résultat est une
  /// liste de morceaux, chacun une liste de points (position sur l'axe du
  /// temps de 0 à 1, vitesse en nœuds).
  List<List<(double, double)>> courbe(
    DateTime debut,
    DateTime fin, {
    int cases = 60,
    int lissage = 2,
  }) {
    final duree = fin.difference(debut).inMilliseconds;
    if (duree <= 0 || _mesures.isEmpty) return const [];
    final sommes = List<double>.filled(cases, 0);
    final nombres = List<int>.filled(cases, 0);
    for (final (h, v) in _mesures) {
      final t = h.difference(debut).inMilliseconds / duree;
      if (t < 0 || t > 1) continue;
      final i = (t * cases).floor().clamp(0, cases - 1);
      sommes[i] += v;
      nombres[i]++;
    }
    final morceaux = <List<(double, double)>>[];
    var morceau = <(double, double)>[];
    var valeurs = <double>[];
    var positions = <double>[];
    void fermer() {
      for (var i = 0; i < valeurs.length; i++) {
        var s = 0.0;
        var k = 0;
        for (var j = i - lissage; j <= i + lissage; j++) {
          if (j < 0 || j >= valeurs.length) continue;
          s += valeurs[j];
          k++;
        }
        morceau.add((positions[i], s / k));
      }
      if (morceau.isNotEmpty) morceaux.add(morceau);
      morceau = [];
      valeurs = [];
      positions = [];
    }

    for (var i = 0; i < cases; i++) {
      if (nombres[i] == 0) {
        fermer();
        continue;
      }
      valeurs.add(sommes[i] / nombres[i]);
      positions.add((i + 0.5) / cases);
    }
    fermer();
    return morceaux;
  }

  /// Pas possibles entre deux heures écrites, en minutes.
  static const _pas = [20, 15, 10, 5, 3, 2, 1];

  /// Heures rondes à écrire sous l'axe du temps entre [debut] et [fin]
  /// (D-345) : au moins 5, au plus 8, au plus grand pas qui le permet. Avant
  /// 5 minutes affichées, une par minute ronde passée.
  static List<DateTime> graduations(DateTime debut, DateTime fin) {
    final minutes = fin.difference(debut).inSeconds / 60;
    final pas = _pas.firstWhere((p) => minutes >= 5 * p, orElse: () => 1);
    final premiere = DateTime(
      debut.year,
      debut.month,
      debut.day,
      debut.hour,
      debut.minute - debut.minute % pas,
    );
    final resultat = <DateTime>[];
    for (var h = premiere; !h.isAfter(fin); h = h.add(Duration(minutes: pas))) {
      if (!h.isBefore(debut)) resultat.add(h);
    }
    // Trop serrées : une sur deux.
    if (resultat.length < 9) return resultat;
    return [for (var i = 0; i < resultat.length; i += 2) resultat[i]];
  }
}

/// Routes filtrées des [dureeRoute] dernières minutes, pour la courbe de cap
/// derrière la boussole (RG-NAV-44, D-368). Les routes sont
/// déroulées : en passant par le nord, 359° est suivi de 361° et non de 1°,
/// et la courbe ne traverse pas tout le graphe.
class HistoriqueRoute extends HistoriqueVitesse {
  HistoriqueRoute(super.ouverture) : super(duree: dureeRoute);

  /// Durée gardée et affichée au plus.
  static const dureeRoute = Duration(minutes: 10);

  double? _derniere;

  /// Ajoute la route [degres] (0 à 360) vue à l'heure [heure].
  void ajouterRoute(DateTime heure, double degres) {
    final r = deroulee(degres);
    _derniere = r;
    ajouter(heure, r);
  }

  /// Route [degres] (0 à 360) déroulée au plus près de la dernière ajoutée,
  /// sans l'ajouter : pour placer les barres de la route (D-368).
  double deroulee(double degres) {
    final d = _derniere;
    return d == null ? degres : d + (degres - d + 180) % 360 - 180;
  }
}

/// Heure en hh:mm, heure locale du téléphone (RG-PRM-07).
String heureMinute(DateTime h) {
  String deux(int n) => n.toString().padLeft(2, '0');
  return '${deux(h.hour)}:${deux(h.minute)}';
}
