import 'dart:async';
import 'dart:math';

import 'package:flutter/material.dart';

import '../data.dart' show fmtTime;
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/api.dart';
import '../reel/depot_reel.dart';
import '../reel/filtre_vitesse.dart';
import '../reel/frequence_gps.dart';
import '../reel/journal_gps.dart';
import '../reel/polaire_calcul.dart';
import '../theme.dart' show estNuit, rougeNuit;
import 'bord.dart';
import 'mode_nuit.dart';
import 'polaire.dart';
import 'vitesse_cap.dart';

/// Écran « Polaire en direct » (RG-NAV-63, D-384) : la polaire de la
/// navigation, mise à jour en direct, avec la traînée des 10 dernières
/// minutes et le point du moment, pour régler les voiles. Points du serveur
/// (relus toutes les 30 secondes) et, pendant la navigation, points du GPS
/// du téléphone toutes les 5 secondes, lissés comme « Vitesse & cap » ;
/// ceux-là restent sur le téléphone, sans réseau. « Rejouer » montre la
/// construction de la polaire en 10 secondes. Sur une navigation terminée :
/// « Rejouer la polaire », sans GPS.
class PolaireDirecteScreen extends StatelessWidget {
  const PolaireDirecteScreen({
    super.key,
    required this.depot,
    required this.navigationId,
    this.enCours = true,
    this.rejouer = false,
    this.maintenant = DateTime.now,
    this.ecranAllume = garderEcranAllume,
  });

  final DepotReel depot;
  final String navigationId;

  /// Navigation en cours sur ce téléphone : GPS et lissage ; sinon,
  /// navigation terminée ou suivie : points du serveur seulement.
  final bool enCours;

  /// « Rejouer la polaire » : le rejeu part à l'ouverture.
  final bool rejouer;
  final DateTime Function() maintenant;
  final Future<void> Function(bool) ecranAllume;

  @override
  Widget build(BuildContext context) =>
      ThemeNuit(child: _PolaireDirecte(ecran: this));
}

/// Choix techniques de D-384.
const traineePolaire = Duration(minutes: 10);
const pasPointTelephone = Duration(seconds: 5);
const dureeRejeu = Duration(seconds: 10);
const _relecture = Duration(seconds: 30);

class _PolaireDirecte extends StatefulWidget {
  const _PolaireDirecte({required this.ecran});
  final PolaireDirecteScreen ecran;

  @override
  State<_PolaireDirecte> createState() => _PolaireDirecteState();
}

class _PolaireDirecteState extends State<_PolaireDirecte>
    with SingleTickerProviderStateMixin {
  PolaireDirecteScreen get e => widget.ecran;
  DepotReel get depot => e.depot;

  List<PointPolaire> _serveur = const [];
  Allures? _allures; // RG-NAV-71, du serveur, gardées sans réseau
  bool _info = false;
  DateTime? _debut, _fin;
  bool _charge = false;
  bool pourcentage = false;
  late Lissage _lissage = Lissage.depuisCode(depot.lissage);
  late final _filtre = FiltreVitesseRoute(tau: _tau(_lissage));
  StreamSubscription<MesureVitesse>? _abonnement;
  MesureVitesse? _mesure;
  Timer? _tic, _relire;
  late final AnimationController _rejeu = AnimationController(
    vsync: this,
    duration: dureeRejeu,
  )..addListener(() => setState(() {}));

  static double _tau(Lissage l) => l == Lissage.stable
      ? FiltreVitesseRoute.tauStable
      : FiltreVitesseRoute.tauReactif; // « Mixte » : « Réactif » (D-384)

  List<PointPolaire> get _telephone =>
      depot.pointsPolaireTelephone[e.navigationId] ?? const [];

  @override
  void initState() {
    super.initState();
    ecransGpsRapides.value++; // RG-NAV-70, D-447
    unawaited(e.ecranAllume(true));
    unawaited(_charger());
    _relire = Timer.periodic(_relecture, (_) => unawaited(_charger()));
    if (e.enCours) {
      _abonnement = depot.positions.mesuresVitesse().listen((m) {
        _filtre.ajouter(m);
        _mesure = m;
      });
      _tic = Timer.periodic(pasPointTelephone, (_) => _ajouterPoint());
    }
  }

  @override
  void dispose() {
    ecransGpsRapides.value--;
    unawaited(e.ecranAllume(false));
    unawaited(_abonnement?.cancel());
    _tic?.cancel();
    _relire?.cancel();
    _rejeu.dispose();
    super.dispose();
  }

  Future<void> _charger() async {
    try {
      final r = await depot.api.appelObjet(
        'GET',
        '/v1/navigations/${e.navigationId}/polaire/points',
      );
      if (!mounted) return;
      final pts = [
        for (final p in (r['points'] as List?) ?? const [])
          ?PointPolaire.depuisJson(p),
      ];
      setState(() {
        _serveur = pts;
        _allures = Allures.depuisJson(r['allures']) ?? _allures;
        _debut = DateTime.tryParse('${r['debut']}')?.toLocal();
        _fin = DateTime.tryParse('${r['fin']}')?.toLocal();
        _charge = true;
        _rejouerJournal();
      });
    } on HorsConnexion {
      if (mounted) setState(() => _charge = _rejouerJournalPuisVrai());
    } on ErreurApi {
      if (mounted) setState(() => _charge = _rejouerJournalPuisVrai());
    }
  }

  /// Vent du moment (RG-NAV-63) : vent saisi, sinon le
  /// dernier vent de Météo-France reçu du serveur.
  (double, double)? _vent(DateTime t, double? lat, double? lon) {
    final n = depot.conduite.enCours;
    if (n == null) return null;
    if (n.ventSaisi case final v? when v.valableA(t)) {
      return (v.vitesseNoeuds, v.directionDegres);
    }
    if (_serveur.lastOrNull case final p?) return (p.vent, p.direction);
    return null;
  }

  /// Point du moment d'après le GPS du téléphone ; vide au moteur, sans
  /// vitesse ou sans vent.
  PointPolaire? _pointGps(
    DateTime t, [
    FiltreVitesseRoute? filtre,
    MesureVitesse? mesure,
  ]) {
    final n = depot.conduite.enCours;
    if (n == null || n.id != e.navigationId || n.moteur) return null;
    final v = (filtre ?? _filtre).valeurA(t);
    final vitesse = v.vitesseNoeuds, route = v.routeDegres;
    if (vitesse == null || route == null) return null;
    final m = mesure ?? _mesure;
    final vent = _vent(t, m?.latitude, m?.longitude);
    if (vent == null || vent.$1 <= 0) return null;
    final (angle, tribord) = angleVentReel(vent.$2, route);
    return PointPolaire(
      heure: t,
      angle: angle,
      tribord: tribord,
      vent: vent.$1,
      direction: vent.$2,
      vitesse: vitesse,
      voilure: n.voilure.join(', '),
    );
  }

  bool _journalRejoue = false;

  bool _rejouerJournalPuisVrai() {
    _rejouerJournal();
    return true;
  }

  /// Points du téléphone refaits avec toutes les mesures du GPS de la
  /// navigation, écran ouvert ou non (RG-NAV-67), une fois le vent du
  /// serveur lu ; le vent du moment sert à tous les points.
  void _rejouerJournal() {
    if (_journalRejoue || !e.enCours) return;
    _journalRejoue = true;
    final mesures = depot.journalGps.pour(e.navigationId);
    if (mesures.isEmpty) return;
    final filtre = FiltreVitesseRoute(tau: _tau(_lissage));
    MesureVitesse? derniere;
    final points = <PointPolaire>[];
    rejouerMesures(
      mesures,
      e.maintenant(),
      pas: pasPointTelephone,
      ajouter: (m) {
        filtre.ajouter(m);
        _filtre.ajouter(m);
        derniere = m;
      },
      chaqueSeconde: (t) {
        if (_pointGps(t, filtre, derniere) case final p?) points.add(p);
      },
    );
    _mesure ??= derniere;
    depot.pointsPolaireTelephone[e.navigationId] = points;
  }

  void _ajouterPoint() {
    final p = _pointGps(e.maintenant());
    if (p != null) {
      (depot.pointsPolaireTelephone[e.navigationId] ??= []).add(p);
    }
    if (mounted && !_rejeu.isAnimating) setState(() {});
  }

  List<PointPolaire> get _points =>
      [..._serveur, ..._telephone]..sort((a, b) => a.heure.compareTo(b.heure));

  void _rejouer() {
    if (_points.isEmpty) return;
    _rejeu.forward(from: 0);
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final nuit = estNuit(context);
    final points = _points;
    final maintenant = e.maintenant();
    final fin = e.enCours
        ? maintenant
        : (_fin ?? points.lastOrNull?.heure ?? maintenant);
    final debut = points.firstOrNull?.heure ?? _debut ?? fin;
    final enRejeu = _rejeu.isAnimating;
    final t = enRejeu
        ? debut.add(
            Duration(
              microseconds:
                  (fin.difference(debut).inMicroseconds * _rejeu.value).round(),
            ),
          )
        : fin;
    if (e.rejouer &&
        _charge &&
        !_rejeu.isAnimating &&
        _rejeu.value == 0 &&
        points.isNotEmpty) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted && _rejeu.value == 0) _rejouer();
      });
    }

    final vus = [
      for (final p in points)
        if (!p.heure.isAfter(t)) p,
    ];
    final polaire = calculerPolaire(vus, pourcentage: pourcentage);
    var echelle = echellePolaireDirecte(points, pourcentage);
    final recents = [
      for (final p in vus)
        if (t.difference(p.heure) < traineePolaire && p.vent > 0) p,
    ];
    PointTrace trace(PointPolaire p) => (
      angle: p.angle,
      valeur: p.valeur(pourcentage),
      tribord: p.tribord,
      age:
          (t.difference(p.heure).inMilliseconds / traineePolaire.inMilliseconds)
              .clamp(0.0, 1.0),
    );
    // Point du moment : la mesure du GPS en direct, sinon le dernier point.
    final direct = !enRejeu && e.enCours ? _pointGps(maintenant) : null;
    final moment = direct ?? recents.lastOrNull;
    final trainee = [
      for (final p in recents)
        if (!identical(p, moment)) trace(p),
    ];
    for (final p in [...recents, ?moment]) {
      echelle = max(echelle, p.valeur(pourcentage));
    }
    final allures = _allures;
    if (allures != null) echelle = max(echelle, allures.maximum(pourcentage));
    if (echelle > 0) echelle = echelleDessin(echelle, pourcentage);

    final texte = nuit ? rougeNuit : Theme.of(context).colorScheme.onSurface;
    final petit = Theme.of(context).textTheme.bodySmall?.copyWith(color: texte);
    return Scaffold(
      backgroundColor: nuit ? Colors.black : null,
      appBar: AppBar(
        title: Text(l.livePolar),
        actions: [
          if (e.enCours)
            const Padding(
              padding: EdgeInsets.only(right: 8),
              child: BoutonModeNuit(taille: 40),
            ),
        ],
      ),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.all(12),
          children: [
            Wrap(
              spacing: 8,
              runSpacing: 8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                SegmentedButton<bool>(
                  key: const Key('polaire-direct-unite'),
                  showSelectedIcon: false,
                  // Mode nuit : rien de clair (RG-NAV-46).
                  style: nuit
                      ? SegmentedButton.styleFrom(
                          backgroundColor: Colors.black,
                          foregroundColor: rougeNuit,
                          selectedBackgroundColor: rougeNuit.withValues(
                            alpha: 0.3,
                          ),
                          selectedForegroundColor: rougeNuit,
                          side: const BorderSide(color: rougeNuit),
                        )
                      : null,
                  segments: [
                    ButtonSegment(value: false, label: Text(l.polarKnots)),
                    ButtonSegment(value: true, label: Text(l.polarPercent)),
                  ],
                  selected: {pourcentage},
                  onSelectionChanged: (s) =>
                      setState(() => pourcentage = s.first),
                ),
                if (e.enCours)
                  OutlinedButton(
                    key: const Key('polaire-direct-lissage'),
                    onPressed: () {
                      setState(() {
                        _lissage =
                            Lissage.values[(_lissage.index + 1) %
                                Lissage.values.length];
                        _filtre.tau = _tau(_lissage);
                      });
                      unawaited(depot.choisirLissage(_lissage.name));
                    },
                    child: Text(switch (_lissage) {
                      Lissage.reactif => l.smoothingReactive,
                      Lissage.stable => l.smoothingStable,
                      Lissage.mixte => l.smoothingMixed,
                    }),
                  ),
              ],
            ),
            const SizedBox(height: 8),
            // Sans point, le cercle de la polaire reste dessiné, avec le
            // texte au centre, comme sur l'Application web.
            Stack(
              alignment: Alignment.center,
              children: [
                DessinPolaire(
                  key: const Key('polaire-direct'),
                  polaire: polaire,
                  forcesNavigation: false,
                  echelleFixe: echelle,
                  trainee: trainee,
                  moment: moment == null ? null : trace(moment),
                  horloge: fmtTime(t),
                  direct: true,
                ),
                if (allures != null)
                  Positioned.fill(
                    child: CustomPaint(
                      key: const Key('polaire-allures'),
                      painter: PeintreAllures(
                        allures: allures,
                        pourcentage: pourcentage,
                        plusGrand: max(polaire.maximum, echelle),
                        nuit: nuit,
                      ),
                    ),
                  ),
                if (polaire.courbes.isEmpty &&
                    allures == null &&
                    trainee.isEmpty &&
                    moment == null)
                  Text(
                    l.polarEmpty,
                    key: const Key('polaire-direct-vide'),
                    textAlign: TextAlign.center,
                    style: petit,
                  ),
              ],
            ),
            // Performance réelle (RG-NAV-74) : vitesse du moment en % de la
            // polaire du bateau, à l'angle et à la force du moment.
            if (_pourcentageBateau(allures, direct ?? recents.lastOrNull)
                case final pc?)
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Text(
                  l.polarBoatPercent(pc.round().toString()),
                  key: const Key('polaire-pourcentage-bateau'),
                  textAlign: TextAlign.center,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
            // D-387 : « Moteur », « Voilure », « Vent » (RG-NAV-53), sous la
            // polaire, pour le navigateur de la navigation en cours.
            if (e.enCours)
              ListenableBuilder(
                listenable: depot.conduite,
                builder: (context, _) => switch (depot.conduite.enCours) {
                  final n? when n.id == e.navigationId && !n.rejointe =>
                    Padding(
                      padding: const EdgeInsets.only(top: 8),
                      child: BoutonsBord(depot: depot, n: n),
                    ),
                  _ => const SizedBox.shrink(),
                },
              ),
            const SizedBox(height: 8),
            // « Rejouer » et « Info » (RG-NAV-71), même largeur.
            Row(
              children: [
                Expanded(
                  child: FilledButton.icon(
                    key: const Key('polaire-rejouer'),
                    icon: const Icon(Icons.replay),
                    label: Text(l.replay),
                    onPressed: points.isEmpty || enRejeu ? null : _rejouer,
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: FilledButton.icon(
                    key: const Key('polaire-info'),
                    icon: const Icon(Icons.info_outline),
                    label: Text(l.polarInfo),
                    onPressed: () => setState(() => _info = !_info),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Text(
              '${e.enCours ? l.livePolarHelp : l.replayPolarHelp} ${l.polarPoints(points.length)}',
              key: const Key('polaire-direct-aide'),
              style: petit,
            ),
            if (_info) ...[
              const SizedBox(height: 8),
              Text(
                l.polarAllures,
                key: const Key('polaire-explication'),
                style: petit,
              ),
              const SizedBox(height: 8),
              // Tableau des allures (RG-NAV-71, D-453).
              Table(
                key: const Key('polaire-tableau-allures'),
                columnWidths: const {
                  0: IntrinsicColumnWidth(),
                  1: IntrinsicColumnWidth(),
                },
                children: [
                  for (final (nom, angle, description) in [
                    (
                      l.allureColumn,
                      l.allureAngleColumn,
                      l.allureDescriptionColumn,
                    ),
                    (l.allureHeadToWind, '0°', l.allureHeadToWindHelp),
                    (l.allureCloseHauled, '30° – 45°', l.allureCloseHauledHelp),
                    (l.allureCloseReach, '45° – 60°', l.allureCloseReachHelp),
                    (l.allureBeamReach, '90°', l.allureBeamReachHelp),
                    (l.allureBroadReach, '110° – 140°', l.allureBroadReachHelp),
                    (l.allureDeepReach, '140° – 160°', l.allureDeepReachHelp),
                    (l.allureRunning, '180°', l.allureRunningHelp),
                  ])
                    TableRow(
                      children: [
                        for (final c in [nom, angle, description])
                          Padding(
                            padding: const EdgeInsets.fromLTRB(0, 2, 8, 2),
                            child: Text(
                              c,
                              style: nom == l.allureColumn
                                  ? petit?.copyWith(fontWeight: FontWeight.w600)
                                  : petit,
                            ),
                          ),
                      ],
                    ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// Allures du bateau (RG-NAV-71, D-451) : calculées par le serveur d'après
/// la polaire du bateau, pour le vent du moment.
class Allures {
  const Allures({
    required this.force,
    required this.vitesses,
    required this.remontee,
    required this.descente,
    this.descenteTribord = 0,
    this.descenteBabord = 0,
  });
  final double force, remontee, descente;

  /// Destination connue (D-453) : meilleur VMG vers elle, tribord et bâbord
  /// amures ; 0 des deux côtés : descente vers le vent arrière.
  final double descenteTribord, descenteBabord;

  double descenteDe(bool tribord) => descenteTribord > 0 || descenteBabord > 0
      ? (tribord ? descenteTribord : descenteBabord)
      : descente;
  final List<double?> vitesses;

  static Allures? depuisJson(Object? j) {
    if (j is! Map || j['forceNoeuds'] is! num) return null;
    return Allures(
      force: (j['forceNoeuds'] as num).toDouble(),
      vitesses: [
        for (final v in (j['vitessesNoeuds'] as List?) ?? const [])
          (v as num?)?.toDouble(),
      ],
      remontee: (j['remonteeDegres'] as num?)?.toDouble() ?? 0,
      descente: (j['descenteDegres'] as num?)?.toDouble() ?? 0,
      descenteTribord: (j['descenteTribordDegres'] as num?)?.toDouble() ?? 0,
      descenteBabord: (j['descenteBabordDegres'] as num?)?.toDouble() ?? 0,
    );
  }

  double valeur(double v, bool pourcentage) =>
      pourcentage ? (force > 0 ? 100 * v / force : 0) : v;

  double maximum(bool pourcentage) => vitesses.fold(
    0.0,
    (m, v) => v == null ? m : max(m, valeur(v, pourcentage)),
  );
}

/// Dessin des allures par-dessus la polaire, même géométrie que
/// PeintrePolaire : vitesses optimales en pointillé, remontée en vert,
/// descente en orange, des deux côtés.
class PeintreAllures extends CustomPainter {
  PeintreAllures({
    required this.allures,
    required this.pourcentage,
    required this.plusGrand,
    required this.nuit,
  });
  final Allures allures;
  final bool pourcentage, nuit;
  final double plusGrand;

  @override
  void paint(Canvas canvas, Size size) {
    if (plusGrand <= 0) return;
    final cote = size.shortestSide;
    final centre = size.center(Offset.zero) + Offset(0, cote * 0.02);
    final rayon = cote * 0.32;
    final pas = pasGraduation(plusGrand, pourcentage);
    final echelle = pas * (plusGrand / pas).ceil();
    Offset xy(double angle, double v, bool tribord) {
      final a = angle * pi / 180, r = v / echelle * rayon;
      return centre + Offset((tribord ? 1 : -1) * r * sin(a), -r * cos(a));
    }

    final courbe = Paint()
      ..color = nuit ? rougeNuit : const Color(0xFF5B6B7A)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5;
    for (final tribord in [true, false]) {
      Offset? avant;
      for (var i = 0; i < allures.vitesses.length; i++) {
        final v = allures.vitesses[i];
        if (v == null) {
          avant = null;
          continue;
        }
        final p = xy((i + 0.5) * 180 / allures.vitesses.length, allures.valeur(v, pourcentage), tribord);
        // Pointillé : une moitié de segment sur deux.
        if (avant != null) {
          canvas.drawLine(avant, Offset.lerp(avant, p, .5)!, courbe);
        }
        avant = p;
      }
      for (final (angle, couleur) in [
        (allures.remontee, const Color(0xFF1E9E5A)),
        (allures.descenteDe(tribord), const Color(0xFFE08A00)),
      ]) {
        if (angle <= 0) continue;
        canvas.drawLine(
          centre,
          xy(angle, echelle, tribord),
          Paint()
            ..color = nuit ? rougeNuit : couleur
            ..strokeWidth = 2.5,
        );
      }
    }
  }

  @override
  bool shouldRepaint(PeintreAllures old) =>
      old.allures != allures ||
      old.pourcentage != pourcentage ||
      old.plusGrand != plusGrand ||
      old.nuit != nuit;
}


/// Vitesse du point en % de la valeur de la polaire du bateau à son angle
/// (case de [allures], pour la force la plus proche) ; nulle sans polaire
/// ou sans valeur à cet angle (RG-NAV-74).
double? _pourcentageBateau(Allures? allures, PointPolaire? p) {
  if (allures == null || p == null || allures.vitesses.isEmpty) return null;
  final n = allures.vitesses.length;
  final i = min((p.angle * n / 180).floor(), n - 1);
  final ref = allures.vitesses[i];
  if (ref == null || ref <= 0) return null;
  return 100 * p.vitesse / ref;
}
