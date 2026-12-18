/// « Réseau de mon téléphone » (RG-PRM-10, D-379) : opérateur du téléphone,
/// pour la couverture du réseau mobile des alertes et des cartes. Gardé par
/// le serveur pour ce téléphone (`operateur` de `PUT /v1/appareils/{id}`,
/// valeurs `orange`, `sfr`, `bouygues`, `free`, les réseaux d'outre-mer de
/// l'Arcep (D-395), vide pour « Je ne sais pas »).
enum ReseauTelephone {
  orange('orange', 'Orange'),
  sfr('sfr', 'SFR'),
  bouygues('bouygues', 'Bouygues Telecom'),
  free('free', 'Free'),
  orca('orca', 'Orange Caraïbe'),
  omt('omt', 'Outremer Telecom'),
  frca('frca', 'Free Caraïbe'),
  dauph('dauph', 'Dauphin Telecom'),
  uts('uts', 'UTS Caraïbe'),
  digic('digic', 'Digicel'),
  srr('srr', 'SFR Réunion-Mayotte'),
  telc('telc', 'Telco OI'),
  maor('maor', 'Maore Mobile'),
  zeop('zeop', 'Zeop mobile'),
  inconnu('', '');

  const ReseauTelephone(this.code, this.nom);

  /// Valeur envoyée au serveur et gardée sur le téléphone ; vide : « Je ne
  /// sais pas ».
  final String code;

  /// Nom de l'opérateur, identique dans toutes les langues ; vide pour
  /// [inconnu], dont le libellé est traduit (`networkUnknown`).
  final String nom;

  /// Tous les réseaux des cartes de l'Arcep (D-378, D-395), métropole puis
  /// outre-mer.
  static const operateurs = [
    orange,
    sfr,
    bouygues,
    free,
    orca,
    omt,
    frca,
    dauph,
    uts,
    digic,
    srr,
    telc,
    maor,
    zeop,
  ];

  static ReseauTelephone depuisCode(String? code) => values.firstWhere(
    (r) => r.code == (code ?? '').trim().toLowerCase(),
    orElse: () => ReseauTelephone.inconnu,
  );

  /// Opérateur d'une carte SIM d'après son code MCC+MNC (« 20801 »), comme
  /// le serveur (`couverture.go`) ; [inconnu] pour un réseau virtuel ou un
  /// code absent.
  static ReseauTelephone depuisMccMnc(String? mccMnc) =>
      switch ((mccMnc ?? '').trim()) {
        '20801' || '20802' || '64700' => orange,
        '20810' || '20811' || '20813' => sfr,
        '20820' || '20821' => bouygues,
        '20815' || '20816' => free,
        '34001' => orca,
        '34002' => omt,
        '34004' => frca,
        '34008' => dauph,
        '34012' => uts,
        '34020' => digic,
        '64710' => srr,
        '64703' || '64702' => telc,
        '64701' => maor,
        '64704' => zeop,
        _ => inconnu,
      };
}
