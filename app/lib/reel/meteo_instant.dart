/// Météo à la position du bateau et pression du téléphone, pour l'instrument
/// « Météo » (RG-NAV-83).
library;

import 'package:sensors_plus/sensors_plus.dart';

/// Pression à une heure, en hPa.
typedef Pression = ({DateTime heure, double hpa});

/// Ce que le serveur a relevé à la position ; la température manque quand la
/// source ne la donne pas.
class MeteoInstant {
  const MeteoInstant({
    required this.releveeLe,
    this.temperatureAir,
    this.pressions = const [],
    this.ventNoeuds,
    this.rafalesNoeuds,
    this.directionVent,
    this.modeleVent,
    this.hauteurVagues,
    this.etatMer,
    this.modeleVagues,
    this.heurePrevision,
  });

  factory MeteoInstant.depuisJson(Map<String, Object?> j) => MeteoInstant(
    releveeLe:
        DateTime.tryParse(j['releveeLe'] as String? ?? '') ?? DateTime.now(),
    temperatureAir: (j['temperatureAirCelsius'] as num?)?.toDouble(),
    pressions: [
      for (final p
          in (j['pressions'] as List? ?? const []).cast<Map<String, Object?>>())
        (
          heure: DateTime.parse(p['heure'] as String),
          hpa: (p['pressionHpa'] as num).toDouble(),
        ),
    ],
    ventNoeuds: (j['ventVitesseNoeuds'] as num?)?.toDouble(),
    rafalesNoeuds: (j['ventRafalesNoeuds'] as num?)?.toDouble(),
    directionVent: (j['ventDirectionDegres'] as num?)?.round(),
    modeleVent: j['modeleVent'] as String?,
    hauteurVagues: (j['hauteurVaguesMetres'] as num?)?.toDouble(),
    etatMer: j['etatMer'] as String?,
    modeleVagues: j['modeleVagues'] as String?,
    heurePrevision: DateTime.tryParse(j['heurePrevision'] as String? ?? ''),
  );

  final DateTime releveeLe;
  final double? temperatureAir;

  /// Une par heure, des 3 dernières heures à l'heure du relevé.
  final List<Pression> pressions;

  /// Vent en nœuds, direction d'où il vient, hauteur significative des
  /// vagues et état de la mer (en français, comme le donne le serveur).
  final double? ventNoeuds, rafalesNoeuds, hauteurVagues;
  final int? directionVent;
  final String? modeleVent, etatMer, modeleVagues;
  final DateTime? heurePrevision;
}

/// Pression du baromètre du téléphone, en hPa ; erreur sans capteur.
Stream<double> pressionsReelles() =>
    barometerEventStream(samplingPeriod: SensorInterval.normalInterval)
        .map((e) => e.pressure);

/// Mesures du capteur, une par 10 minutes au plus, sur 3 heures, gardées tant
/// que l'application reste ouverte.
final historiquePression = <Pression>[];

/// Dernier relevé reçu, montré quand le réseau manque.
MeteoInstant? derniereMeteoInstant;

/// Tendance d'une pression sur 3 heures (seuils de 1 et 4 hPa, hypothèse par
/// défaut, à confirmer).
enum Tendance { stable, hausseLente, hausseRapide, baisseLente, baisseRapide }

Tendance tendanceDe(double ecartHpa) {
  final a = ecartHpa.abs();
  if (a < 1) return Tendance.stable;
  if (ecartHpa > 0) {
    return a >= 4 ? Tendance.hausseRapide : Tendance.hausseLente;
  }
  return a >= 4 ? Tendance.baisseRapide : Tendance.baisseLente;
}

/// Écart en 3 heures d'une série : dernière valeur moins celle d'il y a 3
/// heures (à 10 minutes près) ; nul si la série ne remonte pas si loin.
double? ecartSur3Heures(List<Pression> serie) {
  if (serie.length < 2) return null;
  final fin = serie.last;
  final cible = fin.heure.subtract(const Duration(hours: 3));
  for (final p in serie) {
    final d = p.heure.difference(cible);
    if (d.inMinutes.abs() <= 10) return fin.hpa - p.hpa;
  }
  return null;
}
