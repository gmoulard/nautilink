import '../depot/depot.dart';

/// D'où vient la vitesse affichée (RG-NAV-44).
enum SourceVitesse { gps }

/// Vitesse et route affichées en direct (RG-NAV-44) : celles de la dernière
/// mesure du GPS, telles quelles. Ni lissage, ni tri des mesures, ni calcul
/// d'après les positions ; une mesure de plus de [delaiPeremption] n'est plus
/// affichée.
class FiltreVitesseRoute {
  static const delaiPeremption = Duration(seconds: 15);

  MesureVitesse? _mesure;

  /// Source de la dernière vitesse ; vide avant la première.
  SourceVitesse? get source => _mesure == null ? null : SourceVitesse.gps;

  /// Heure de la dernière mesure.
  DateTime? get heure => _mesure?.heure;

  /// Dernière vitesse et route, sans tenir compte de l'âge de la mesure.
  /// Android rend 0 quand le GPS n'a pas de cap : un cap 0 à vitesse nulle
  /// vaut « inconnu ».
  VitesseRoute get valeur {
    final m = _mesure;
    if (m == null) return const VitesseRoute();
    final sansCap = m.degres < 0 || (m.degres == 0 && m.metresParSeconde <= 0);
    return VitesseRoute(
      vitesseNoeuds: m.metresParSeconde * 3600 / 1852,
      routeDegres: sansCap ? null : m.degres % 360,
    );
  }

  /// Valeur à l'heure [maintenant] : vide si la mesure est trop ancienne.
  VitesseRoute valeurA(DateTime maintenant) {
    final h = heure;
    if (h == null || maintenant.difference(h) > delaiPeremption) {
      return const VitesseRoute();
    }
    return valeur;
  }

  /// Retient une mesure du GPS qui donne une vitesse, si elle est plus
  /// récente que la précédente.
  VitesseRoute ajouter(MesureVitesse m) {
    final avant = heure;
    if (m.metresParSeconde >= 0 && (avant == null || m.heure.isAfter(avant))) {
      _mesure = m;
    }
    return valeur;
  }
}
