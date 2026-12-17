/// Unité de la vitesse dans « Vitesse & cap » (RG-NAV-47, D-368), choisie
/// dans « Paramètres » et gardée sur le téléphone ; les nœuds par défaut.
/// Les vitesses restent en nœuds dans le reste de l'application.
enum UniteVitesse {
  noeuds('kn', 1),
  kmh('km/h', 1.852),
  ms('m/s', 1852 / 3600),
  mph('mph', 1852 / 1609.344);

  const UniteVitesse(this.code, this.facteur);

  /// Valeur gardée sur le téléphone, et symbole affiché sauf pour les
  /// nœuds, écrits en toutes lettres dans la langue de l'application.
  final String code;

  /// Nombre d'unités dans un nœud.
  final double facteur;

  double depuisNoeuds(double noeuds) => noeuds * facteur;

  /// Nom affiché ; [noeuds] est le mot « nœuds » dans la langue.
  String nom(String noeuds) => this == UniteVitesse.noeuds ? noeuds : code;

  static UniteVitesse depuisCode(String? code) => values.firstWhere(
    (u) => u.code == code,
    orElse: () => UniteVitesse.noeuds,
  );
}
