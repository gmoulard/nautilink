import 'dart:async' show StreamSubscription, unawaited;
import 'dart:io';

import 'package:audioplayers/audioplayers.dart';
import 'package:flutter/material.dart';
import 'package:geolocator/geolocator.dart' as geo;
import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart' show Distance, LatLng;
import 'package:path_provider/path_provider.dart';

import '../reel/journal_affiche.dart';
import '../reel/sms_navigation.dart' show etatMerTraduit;
import '../reel/tuiles_prechargement.dart';
import '../data.dart';
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/couverture_tuiles.dart';
import '../reel/depot_reel.dart';
import '../reel/reseau_telephone.dart';
import '../reel/suivi.dart';
import '../theme.dart';
import 'photo_plein_ecran.dart';
import 'pied.dart';
import 'dashboard.dart' show SeaMap;
import 'navigation.dart' show fmtSeconds;

/// Icône et titre d'un événement du journal (RG-JRN-06), les mêmes sur
/// l'écran de la navigation en cours et sur le récapitulatif d'une
/// navigation terminée ou suivie (« Paramètres navigation » : RG-NAV-42,
/// D-221).
(IconData, String) iconeTitreEvenement(AppLocalizations l, String type) =>
    switch (type) {
      'debut' => (Icons.flag_outlined, l.eventStart),
      'position_automatique' => (Icons.place_outlined, l.eventAutoPosition),
      'position_manuelle' => (Icons.place_outlined, l.eventManualPosition),
      'note' || 'ajout' => (Icons.edit_note, l.eventNote),
      'photo' => (Icons.photo_outlined, l.eventPhoto),
      'note_vocale' => (Icons.mic_none, l.eventVoice),
      'incident' => (Icons.report_problem_outlined, l.eventIncident),
      'parametres' => (Icons.tune, l.voyageParams),
      'sos' => (Icons.sos, l.eventSos),
      'fin' => (Icons.sports_score, l.eventEnd),
      'meteo' => (Icons.air, l.eventWeather),
      _ => (Icons.circle_outlined, type),
    };

/// Vent d'un élément « Météo » du journal (RG-NAV-57) : « Vent 12 nœuds,
/// rafales 18 nœuds, 250° — Météo-France » ; null sans vent.
String? texteMeteoJournal(AppLocalizations l, Map<String, Object?>? v) {
  final f = v?['vitesseNoeuds'] as num?;
  final d = v?['directionDegres'] as num?;
  if (f == null || d == null) return null;
  final r = v!['rafalesNoeuds'] as num?;
  final t = r == null
      ? l.weatherLogWindNoGusts('${f.round()}', '${d.round()}')
      : l.weatherLogWind('${f.round()}', '${r.round()}', '${d.round()}');
  final s = v['source'] as String?;
  return s == null || s.isEmpty ? t : '$t — $s';
}

/// Dernier vent reçu pendant la navigation (RG-NAV-56, D-373, D-401), sur
/// deux lignes : « Vent 12 nœuds, rafales 18 nœuds, 250° (ouest-sud-ouest) »
/// puis « Arome 17 déc 10:25 » ou « Mer peu agitée 0,6 m MFWAM 17 déc
/// 10:25 » (D-449). La première ligne a des formes
/// plus courtes, pour une largeur moindre (D-420) : direction abrégée
/// (« OSO »), puis nœuds abrégés (« nd »).
class TexteDernierVent {
  const TexteDernierVent(this.formes, this.source);

  /// Première ligne, de la plus longue à la plus courte.
  final List<String> formes;

  /// Seconde ligne : source, modèle et date de la prévision.
  final String source;

  /// Forme la plus longue, sur deux lignes.
  @override
  String toString() => '${formes.first}\n$source';
}

/// Dernier vent reçu mis en texte (RG-NAV-56) ; null sans vent.
TexteDernierVent? texteDernierVent(AppLocalizations l, Object? v) {
  if (v is! Map) return null;
  final m = Map<String, Object?>.from(v);
  final d = m['directionDegres'] as num?;
  final h = DateTime.tryParse('${m['heurePrevision']}');
  final f = m['vitesseNoeuds'] as num?;
  if (f == null || d == null || h == null) return null;
  final r = m['rafalesNoeuds'] as num?;
  final (force, deg) = ('${f.round()}', '${d.round()}');
  final vent = r == null
      ? l.weatherLogWindNoGusts(force, deg)
      : l.weatherLogWind(force, '${r.round()}', deg);
  final ventCourt = r == null
      ? l.latestWindShortNoGusts(force, deg)
      : l.latestWindShort(force, '${r.round()}', deg);
  final i = ((d % 360) / 22.5).round() % 16;
  final abrege = l.compassPoints.split(',')[i];
  final enClair = l.compassPointsFull.split(',')[i];
  final local = h.toLocal();
  final mois = l.monthsShort.split(',')[local.month - 1];
  // Seconde ligne : état de la mer et son modèle, sinon le modèle du vent,
  // puis l'heure (D-449).
  final modele = nomModele((m['modele'] as String?) ?? '');
  final hv = m['hauteurVaguesMetres'] as num?;
  final etat = m['etatMer'] as String?;
  final langue = l.localeName;
  var hauteur = hv?.toStringAsFixed(1) ?? '';
  if (langue != 'en') hauteur = hauteur.replaceFirst('.', ',');
  final source = hv != null && etat != null && etat.isNotEmpty
      ? '${l.seaStateLine(etatMerTraduit(etat, langue), hauteur)} MFWAM'
      : modele.isEmpty
      ? ((m['source'] as String?) ?? 'Météo-France')
      : modele;
  // « {vent} ({direction}) », puis la source à la ligne.
  List<String> lignes(String vent, String cardinal) => l
      .latestWind(
        vent,
        cardinal,
        '${local.day} $mois ${fmtTime(local)}',
        source,
      )
      .split('\n');
  final complet = lignes(vent, enClair);
  return TexteDernierVent([
    complet.first,
    lignes(vent, abrege).first,
    lignes(ventCourt, abrege).first,
  ], complet.last);
}

/// Dernier vent reçu sur deux lignes, sans retour à la ligne de plus
/// (D-420) : la première ligne prend la plus longue de ses formes qui tient
/// dans la largeur, sans réduire la police ; si même la plus courte ne tient
/// pas (très grande police du téléphone), elle est réduite, comme la
/// seconde ligne.
class LignesDernierVent extends StatelessWidget {
  const LignesDernierVent(
    this.texte, {
    super.key,
    this.alignement = CrossAxisAlignment.center,
  });

  final TexteDernierVent texte;
  final CrossAxisAlignment alignement;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, c) {
      final style = DefaultTextStyle.of(context).style;
      final echelle = MediaQuery.textScalerOf(context);
      final sens = Directionality.of(context);
      bool tient(String t) {
        final p = TextPainter(
          text: TextSpan(text: t, style: style),
          textDirection: sens,
          textScaler: echelle,
          maxLines: 1,
        )..layout();
        final largeur = p.width;
        p.dispose();
        return largeur <= c.maxWidth;
      }

      final premiere = texte.formes.firstWhere(
        tient,
        orElse: () => texte.formes.last,
      );
      Widget ligne(String t) => FittedBox(
        fit: BoxFit.scaleDown,
        child: Text(t, maxLines: 1, softWrap: false),
      );
      return Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: alignement,
        children: [ligne(premiere), ligne(texte.source)],
      );
    },
  );
}

/// Nom du modèle de Météo-France tel qu'affiché : « Arome », « Arpège
/// Europe » (D-401).
String nomModele(String m) =>
    m.replaceAll('AROME', 'Arome').replaceAll('ARPEGE', 'Arpège');

/// Vue ami de la vraie application, sur Android et iPhone (RG-IOS-05,
/// RG-AND-09) : page d'une navigation avec la carte, en lecture seule
/// (§6.2, §6.4, RG-PAR-07, RG-PAR-08), ouverte depuis « Navigations
/// enregistrées » (D-234).

/// Page d'une navigation, en lecture seule : informations, fiche du bateau,
/// carte et tracé, journal avec photos et notes vocales, alertes SOS,
/// amis ; mise à jour pendant une navigation en cours.
class NavigationSuivieScreen extends StatefulWidget {
  const NavigationSuivieScreen({
    super.key,
    required this.navigationId,
    this.pas = const Duration(seconds: 30),
  });
  final String navigationId;
  final Duration? pas;

  @override
  State<NavigationSuivieScreen> createState() => _NavigationSuivieScreenState();
}

class _NavigationSuivieScreenState extends State<NavigationSuivieScreen> {
  SuiviNavigation? suivi;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (suivi != null) return;
    final d = DepotScope.of(context) as DepotReel;
    suivi = SuiviNavigation(
      api: d.api,
      navigationId: widget.navigationId,
      pas: widget.pas,
    )..charger();
  }

  @override
  void dispose() {
    suivi?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final s = suivi!;
    return ListenableBuilder(
      listenable: s,
      builder: (context, _) {
        final d = s.detail;
        if (s.chargement) {
          return Scaffold(
            appBar: AppBar(),
            body: const PageAvecPied(child: CircularProgressIndicator()),
          );
        }
        if (d == null) {
          return Scaffold(
            appBar: AppBar(),
            body: PageAvecPied(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Text(l.followLoadError),
              ),
            ),
          );
        }
        final r = d.resume;
        String info(String t, String? v) => '$t : ${v ?? '—'}';
        final fiche = d.fiche;
        return Scaffold(
          appBar: AppBar(title: Text(r.nom)),
          body: RefreshIndicator(
            onRefresh: s.actualiser,
            child: ListView(
              physics: const AlwaysScrollableScrollPhysics(),
              padding: const EdgeInsets.all(16),
              children: [
                if (r.enCours)
                  Text(
                    l.live,
                    key: const Key('follow-live'),
                    style: const TextStyle(
                      color: NlColors.alert,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                Text(info(l.boat, r.bateauNom)),
                Text(info(l.infoNavigator, d.navigateur?.nom)),
                Text(info(l.infoDeparture, fmtDate(l, r.debut.toLocal()))),
                Text(info(l.infoDeparturePlace, d.lieuDepart)),
                if (d.destination != null)
                  Text(info(l.infoDestination, d.destination)),
                if (r.fin != null) ...[
                  Text(info(l.infoArrival, fmtDate(l, r.fin!.toLocal()))),
                  Text(info(l.infoArrivalPlace, d.lieuArrivee)),
                ],
                if (r.dureeMinutes != null)
                  Text(
                    info(
                      l.infoDuration,
                      fmtDuration(l, Duration(minutes: r.dureeMinutes!)),
                    ),
                  ),
                if (r.distanceMetres != null)
                  Text(
                    info(
                      l.infoDistance,
                      l.distanceNm(fmtMilles(l, r.distanceMetres!)),
                    ),
                  ),
                if (d.personnesABord != null)
                  Text(info(l.personsOnBoard, '${d.personnesABord}')),
                // RG-NAV-56 : dernier vent reçu, pour les amis aussi.
                if (r.enCours)
                  if (texteDernierVent(l, d.brut['dernierVent']) case final t?)
                    LignesDernierVent(
                      t,
                      key: const Key('follow-latest-wind'),
                      alignement: CrossAxisAlignment.start,
                    ),
                const SizedBox(height: 12),
                SizedBox(
                  height: 260,
                  child: CarteSuivi(
                    trace: s.trace,
                    enCours: r.enCours,
                    retards: s.indicesEnRetard,
                    reduite: true,
                  ),
                ),
                const SizedBox(height: 16),
                // RG-PAR-08 : fiche du bateau et amis.
                if (fiche != null) FicheBateauSuivi(fiche: fiche),
                // D-176, D-186 : une seule liste « Amis ».
                if (d.amis.isNotEmpty) AmisSuivi(amis: d.amis),
                if (s.alertes.isNotEmpty) AlertesSosSuivi(alertes: s.alertes),
                const SizedBox(height: 16),
                Text(l.logbook, style: Theme.of(context).textTheme.titleMedium),
                SelectionArea(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      for (final e in journalAffiche(
                        s.journal,
                        (e) => e.type,
                        (e) => e.lieu,
                      ).reversed)
                        EvenementSuiviTile(evenement: e, suivi: s),
                    ],
                  ),
                ),
                const PiedDePage(),
              ],
            ),
          ),
        );
      },
    );
  }
}

/// Fiche du bateau d'une navigation (RG-PAR-08), repliée.
class FicheBateauSuivi extends StatelessWidget {
  const FicheBateauSuivi({super.key, required this.fiche, this.titre});
  final Map<String, Object?> fiche;

  /// Titre de la rubrique, « Fiche du bateau » par défaut.
  final String? titre;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return ExpansionTile(
      key: const Key('follow-boat'),
      tilePadding: EdgeInsets.zero,
      title: Text(titre ?? l.followBoatSheet),
      children: [
        for (final (t, k, u) in [
          (l.boatLength, 'longueurPieds', ' ${l.unitFeet}'),
          (l.boatWidth, 'largeurMetres', ' m'),
          (l.boatRegistration, 'immatriculation', ''),
          (l.boatHomePort, 'portAttache', ''),
          (l.boatEngine, 'moteur', ''),
          (l.boatDraft, 'tirantEauMetres', ' m'),
        ])
          if (fiche[k] != null)
            ListTile(
              dense: true,
              title: Text(t),
              trailing: Text('${fiche[k]}$u'),
            ),
      ],
    );
  }
}

/// Amis d'une navigation, une seule liste (D-176, D-186).
class AmisSuivi extends StatelessWidget {
  const AmisSuivi({super.key, required this.amis});
  final List<PersonneSuivi> amis;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return ExpansionTile(
      key: const Key('follow-friends'),
      tilePadding: EdgeInsets.zero,
      title: Text('${l.followFollowers} (${amis.length})'),
      children: [
        for (final p in amis)
          ListTile(
            dense: true,
            title: Text(p.nom),
            subtitle: p.telephone == null ? null : Text(p.telephone!),
          ),
      ],
    );
  }
}

/// Alertes SOS d'une navigation : heure, problème et position.
class AlertesSosSuivi extends StatelessWidget {
  const AlertesSosSuivi({super.key, required this.alertes});
  final List<AlerteSuivie> alertes;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return Column(
      key: const Key('follow-sos'),
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const SizedBox(height: 8),
        Text(
          l.followSosAlerts,
          style: Theme.of(context).textTheme.titleMedium
              ?.copyWith(color: NlColors.alert),
        ),
        for (final a in alertes)
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.sos, color: NlColors.alert),
            title: Text(fmtDate(l, a.heure)),
            subtitle: Text(
              [
                if (a.probleme != null) a.probleme!,
                if (a.position != null)
                  '${a.position!.latitude.toStringAsFixed(5)}, ${a.position!.longitude.toStringAsFixed(5)}',
              ].join('\n'),
            ),
          ),
      ],
    );
  }
}

/// Tronçon du tracé, en trait plein ou en pointillé (RG-NAV-59).
typedef TraitTrace = ({List<LatLng> points, bool enRetard});

/// Découpe le tracé en tronçons : celui qui mène à une position arrivée en
/// retard ([retards] : rangs de ces positions dans [pts], RG-NAV-59) est en
/// pointillé, les autres en trait plein ; les tronçons voisins du même style
/// sont réunis.
List<TraitTrace> traitsDuTrace(List<LatLng> pts, Set<int> retards) {
  final traits = <TraitTrace>[];
  var depart = 0;
  bool? style;
  for (var i = 1; i < pts.length; i++) {
    final tard = retards.contains(i);
    if (style != null && tard != style) {
      traits.add((points: pts.sublist(depart, i), enRetard: style));
      depart = i - 1;
    }
    style = tard;
  }
  if (style != null) {
    traits.add((points: pts.sublist(depart), enRetard: style));
  }
  return traits;
}

TileProvider? _fonds;

/// Fournisseur de dalles des fonds de carte, avec le cache de [cacheCarte] :
/// les dalles déjà vues ne sont pas retéléchargées.
TileProvider fondsEnCache() => _fonds ??= NetworkTileProvider(
  cachingProvider: cacheCarte(),
  httpClient: ClientDallesSecours(),
);

/// Teintes des niveaux de la couche « Couverture » (légende de la carte du
/// Web : `style.css`, `.pastille.tres-bonne`, `.bonne`, `.limitee`).
const couleurTresBonne = Color(0xFF1B7F3B);
const couleurBonne = Color(0xFF5DB8E6);
const couleurLimitee = Color(0xFFF2C14E);

/// Cases « Réseau souvent absent » (`.pastille.reseau-absent`).
const couleurTrou = Color(0x99D62828);

/// Carte de la navigation : tracé, dernière position (cahier des charges §6.2),
/// fonds OpenStreetMap et OpenSeaMap. Le bouton « Couverture » ajoute la
/// couverture du réseau mobile de l'opérateur du téléphone, d'après les
/// cartes théoriques de l'Arcep (RG-NAV-58) ; masquée à chaque ouverture.
/// Le tronçon qui mène à une position arrivée en retard est en pointillé,
/// avec sa légende (RG-NAV-59).
class CarteSuivi extends StatefulWidget {
  const CarteSuivi({
    super.key,
    required this.trace,
    required this.enCours,
    this.retards = const {},
    this.reduite = false,
  });
  final List<PositionGps> trace;
  final bool enCours;

  /// Petite carte d'une page (D-422, RG-NAV-66) : ni boutons ni légende,
  /// seulement la mention des fonds ; un toucher l'ouvre en plein écran,
  /// où boutons et légende restent.
  final bool reduite;

  /// Rangs, dans [trace], des positions arrivées en retard.
  final Set<int> retards;

  @override
  State<CarteSuivi> createState() => _CarteSuiviState();
}

class _CarteSuiviState extends State<CarteSuivi> {
  bool couche = false;
  TileProvider? _fournisseur;
  String? _operateurDuFournisseur;

  /// Dépôt de la vraie application ; vide dans la démonstration. [ecoute] :
  /// la carte est redessinée quand le dépôt change (opérateur choisi,
  /// trimestre lu).
  DepotReel? _depot({bool ecoute = false}) {
    final d = ecoute
        ? context.dependOnInheritedWidgetOfExactType<DepotScope>()?.notifier
        : context.getInheritedWidgetOfExactType<DepotScope>()?.notifier;
    return d is DepotReel ? d : null;
  }

  LatLng? _choisi;
  List<(String, String, String)>? _reseaux;
  bool _erreurPoint = false;
  int _demande = 0;

  /// Un toucher pose un point : coordonnées et couverture de chaque réseau
  /// disponible à cet endroit.
  Future<void> _poser(LatLng q) async {
    final n = ++_demande;
    setState(() {
      _choisi = q;
      _reseaux = null;
      _erreurPoint = false;
    });
    final depot = _depot();
    if (depot == null) return;
    try {
      final r = await depot.couvertureAuPoint(q.latitude, q.longitude);
      if (!mounted || n != _demande) return;
      setState(() => _reseaux = r);
    } catch (_) {
      if (!mounted || n != _demande) return;
      setState(() => _erreurPoint = true);
    }
  }

  String _niveau(AppLocalizations l, String n) => switch (n) {
    'tres_bonne' => l.coverageVeryGood,
    'bonne' => l.coverageGood,
    'limitee' => l.coverageLimited,
    _ => l.coverageLevelNone,
  };

  /// Ouvre la carte pleine page avec la position et le cap du bateau.
  void _maPosition() => Navigator.of(context)
      .push(MaterialPageRoute<void>(builder: (_) => const MaPositionScreen()));

  void _basculer() {
    setState(() => couche = !couche);
    final p = widget.trace.lastOrNull;
    if (couche && p != null) {
      unawaited(_depot()?.lireTrimestreCouverture(p.latitude, p.longitude));
    }
  }

  /// Fournisseur de dalles de la couche, gardé tant que l'opérateur ne
  /// change pas (un nouveau fournisseur rechargerait toutes les dalles).
  TileProvider _dalles(DepotReel depot, String operateur) {
    if (_fournisseur == null || _operateurDuFournisseur != operateur) {
      _fournisseur = depot.tuilesCouverture.fournisseur(
        operateur,
        usageInternet,
      );
      _operateurDuFournisseur = operateur;
    }
    return _fournisseur!;
  }

  /// Plein écran de la petite carte (D-422) : même carte, boutons et
  /// légende compris, « Retour » en bas à droite.
  void _pleinEcran() {
    final l = AppLocalizations.of(context);
    unawaited(
      Navigator.of(context).push<void>(
        MaterialPageRoute(
          builder: (c) => _avecDepot(
            Scaffold(
              body: Stack(
                children: [
                  Positioned.fill(
                    child: CarteSuivi(
                      key: const Key('follow-map-full'),
                      trace: widget.trace,
                      enCours: widget.enCours,
                      retards: widget.retards,
                    ),
                  ),
                  SafeArea(
                    child: Align(
                      alignment: Alignment.bottomRight,
                      child: Padding(
                        padding: const EdgeInsets.fromLTRB(12, 12, 12, 28),
                        child: FilledButton(
                          key: const Key('follow-map-back'),
                          onPressed: () => Navigator.of(c).pop(),
                          child: Text(l.back),
                        ),
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  /// Le plein écran garde le dépôt de la page (couverture, opérateur).
  Widget _avecDepot(Widget w) {
    final d = context.getInheritedWidgetOfExactType<DepotScope>()?.notifier;
    return d == null ? w : DepotScope(depot: d, child: w);
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final trace = widget.trace;
    final pts = [for (final p in trace) LatLng(p.latitude, p.longitude)];
    if (pts.isEmpty) {
      return Center(child: Text(l.followNoPosition));
    }
    final bounds = LatLngBounds.fromPoints(
      pts.length == 1 ? [pts.first, pts.first] : pts,
    );
    Widget point(Color c, {bool anneau = false}) => DecoratedBox(
      decoration: BoxDecoration(
        color: c,
        shape: BoxShape.circle,
        border: anneau ? Border.all(color: NlColors.white, width: 4) : null,
      ),
    );
    final depot = _depot(ecoute: true);
    final reseau = depot?.reseauTelephone;
    final inconnu = reseau == null || reseau == ReseauTelephone.inconnu;
    // Opérateur inconnu : couche d'Orange (RG-NAV-58, D-391).
    final operateur = inconnu ? ReseauTelephone.orange : reseau;
    final retards = widget.retards;
    return ClipRRect(
      borderRadius: BorderRadius.circular(14),
      child: FlutterMap(
        key: const Key('follow-map'),
        options: MapOptions(
          initialCameraFit: CameraFit.bounds(
            bounds: bounds,
            padding: const EdgeInsets.all(36),
            maxZoom: 14,
          ),
          backgroundColor: const Color(0xFFDCEFF8),
          onTap: (_, q) => widget.reduite ? _pleinEcran() : _poser(q),
        ),
        children: [
          if (SeaMap.tilesEnabled) ...[
            TileLayer(
              urlTemplate: modeleFondCarte,
              tileProvider: fondsEnCache(),
              userAgentPackageName: 'fr.nautilink.nautilink',
            ),
            TileLayer(
              urlTemplate: modeleBaliseCarte,
              tileProvider: fondsEnCache(),
              userAgentPackageName: 'fr.nautilink.nautilink',
            ),
            if (couche && depot != null)
              Opacity(
                key: const Key('coverage-layer'),
                opacity: .7,
                child: TileLayer(
                  urlTemplate: depot.tuilesCouverture.modele(
                    operateur.code,
                    usageInternet,
                  ),
                  tileProvider: _dalles(depot, operateur.code),
                  userAgentPackageName: 'fr.nautilink.nautilink',
                  minNativeZoom: zoomMin,
                  maxNativeZoom: zoomMax,
                ),
              ),
            // RG-NAV-60 : cases « Réseau souvent absent », avec la couche.
            if (couche && depot != null)
              TileLayer(
                key: const Key('gaps-layer'),
                urlTemplate: modeleTrous(depot.tuilesCouverture.racine),
                userAgentPackageName: 'fr.nautilink.nautilink',
              ),
          ],
          PolylineLayer(
            polylines: [
              for (final t in traitsDuTrace(pts, retards))
                if (t.enRetard)
                  Polyline(
                    points: t.points,
                    strokeWidth: 3.5,
                    color: NlColors.ink,
                    pattern: StrokePattern.dashed(segments: const [8, 8]),
                  )
                else
                  Polyline(
                    points: t.points,
                    strokeWidth: 3.5,
                    color: NlColors.ink,
                  ),
            ],
          ),
          MarkerLayer(
            markers: [
              Marker(
                point: pts.first,
                width: 16,
                height: 16,
                child: point(NlColors.ink),
              ),
              Marker(
                point: pts.last,
                width: 22,
                height: 22,
                child: point(
                  widget.enCours ? NlColors.alert : NlColors.accent,
                  anneau: true,
                ),
              ),
              if (_choisi != null)
                Marker(
                  point: _choisi!,
                  width: 40,
                  height: 40,
                  alignment: Alignment.topCenter,
                  child: const Icon(
                    Icons.place,
                    color: NlColors.alert,
                    size: 40,
                  ),
                ),
            ],
          ),
          if (!widget.reduite && (couche || retards.isNotEmpty))
            Align(
              alignment: Alignment.bottomCenter,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(6, 0, 6, 32),
                child: _LegendeCarte(
                  couche: couche,
                  operateur: operateur,
                  inconnu: inconnu,
                  enRetard: retards.isNotEmpty,
                  trimestre: depot?.trimestreCouverture,
                ),
              ),
            ),
          const MentionCarte(),
          if (_choisi != null && !widget.reduite)
            Align(
              alignment: Alignment.topLeft,
              child: Padding(
                padding: const EdgeInsets.all(8),
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 230),
                  child: Card(
                    key: const Key('point-info'),
                    margin: EdgeInsets.zero,
                    child: Padding(
                      padding: const EdgeInsets.all(8),
                      child: DefaultTextStyle.merge(
                        style: const TextStyle(fontSize: 11),
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              '${_choisi!.latitude.toStringAsFixed(5)}, '
                              '${_choisi!.longitude.toStringAsFixed(5)}',
                              style: const TextStyle(
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                            if (_erreurPoint)
                              Text(l.coveragePointNone)
                            else if (_reseaux != null && _reseaux!.isEmpty)
                              Text(l.coveragePointNone)
                            else
                              for (final o in _reseaux ?? const [])
                                Text(
                                  '${o.$1} — ${l.coverageUseInternet} : '
                                  '${_niveau(l, o.$2)} · '
                                  '${l.coverageUseSms} : ${_niveau(l, o.$3)}',
                                ),
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          if (!widget.reduite)
            Align(
              alignment: Alignment.topRight,
              child: Padding(
                padding: const EdgeInsets.all(8),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    if (depot != null)
                      FilledButton.tonalIcon(
                        key: const Key('coverage-toggle'),
                        onPressed: _basculer,
                        icon: const Icon(Icons.signal_cellular_alt, size: 18),
                        label: Text(couche ? l.coverageHide : l.coverageButton),
                      ),
                    FilledButton.icon(
                      key: const Key('my-position'),
                      style: FilledButton.styleFrom(
                        backgroundColor: const Color(0xFF1A73E8),
                        foregroundColor: Colors.white,
                      ),
                      onPressed: _maPosition,
                      icon: const Icon(Icons.my_location, size: 18),
                      label: Text(l.mapMyPosition),
                    ),
                  ],
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// Légende de la carte (RG-NAV-58, RG-NAV-59) : niveaux de la couverture,
/// source de l'Arcep et mise en garde quand la couche est affichée ; tronçons
/// en retard en pointillé.
class _LegendeCarte extends StatelessWidget {
  const _LegendeCarte({
    required this.couche,
    required this.operateur,
    required this.inconnu,
    required this.enRetard,
    required this.trimestre,
  });
  final bool couche;
  final ReseauTelephone? operateur;
  final bool inconnu;
  final bool enRetard;
  final String? trimestre;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    const style = TextStyle(fontSize: 10, color: NlColors.ink);
    Widget pastille(Color c) => Container(
      width: 10,
      height: 10,
      decoration: BoxDecoration(color: c, shape: BoxShape.circle),
    );
    Widget niveau(Color c, String texte) => Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        pastille(c),
        const SizedBox(width: 3),
        Text(texte, style: style),
      ],
    );
    return DecoratedBox(
      key: const Key('map-legend'),
      decoration: BoxDecoration(
        color: NlColors.white.withValues(alpha: .85),
        borderRadius: BorderRadius.circular(10),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (couche && operateur != null) ...[
              Wrap(
                alignment: WrapAlignment.center,
                spacing: 8,
                children: [
                  niveau(couleurTresBonne, l.coverageVeryGood),
                  niveau(couleurBonne, l.coverageGood),
                  niveau(couleurLimitee, l.coverageLimited),
                  Text(l.coverageNone, style: style),
                ],
              ),
              Text(
                trimestre == null || trimestre!.isEmpty
                    ? l.coverageSourceNoQuarter
                    : l.coverageSource(trimestre!),
                key: const Key('coverage-source'),
                textAlign: TextAlign.center,
                style: style,
              ),
              Text(
                l.coverageDisclaimer,
                textAlign: TextAlign.center,
                style: style,
              ),
            ],
            if (couche)
              Row(
                key: const Key('gaps-legend'),
                mainAxisSize: MainAxisSize.min,
                children: [
                  pastille(couleurTrou),
                  const SizedBox(width: 3),
                  Flexible(child: Text(l.networkGapsLegend, style: style)),
                ],
              ),
            if (couche && inconnu)
              Text(
                l.coverageNoOperator,
                key: const Key('coverage-no-operator'),
                textAlign: TextAlign.center,
                style: style,
              ),
            if (enRetard)
              Text(
                '┄┄ ${l.lateSegments}',
                key: const Key('late-legend'),
                textAlign: TextAlign.center,
                style: style,
              ),
          ],
        ),
      ),
    );
  }
}

/// Mention des fonds de carte, sur toutes les cartes (RG-NAV-29, D-180) :
/// « Fond de carte © les contributeurs d'OpenStreetMap · balisage ©
/// OpenSeaMap », en bas de la carte, sur un fond clair arrondi.
class MentionCarte extends StatelessWidget {
  const MentionCarte({super.key});

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.bottomCenter,
    child: Padding(
      padding: const EdgeInsets.all(6),
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: NlColors.white.withValues(alpha: .85),
          borderRadius: BorderRadius.circular(10),
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
          child: Text(
            AppLocalizations.of(context).mapAttribution,
            key: const Key('map-attribution'),
            textAlign: TextAlign.center,
            style: const TextStyle(fontSize: 10, color: NlColors.ink),
          ),
        ),
      ),
    ),
  );
}

/// Ligne du journal : photo affichée, ouverte en grand au toucher
/// (RG-JRN-12), note vocale à écouter (RG-JRN-03).
class EvenementSuiviTile extends StatefulWidget {
  const EvenementSuiviTile({
    super.key,
    required this.evenement,
    required this.suivi,
  });
  final EvenementSuivi evenement;
  final SuiviNavigation suivi;

  @override
  State<EvenementSuiviTile> createState() => _EvenementSuiviTileState();
}

class _EvenementSuiviTileState extends State<EvenementSuiviTile> {
  Future<dynamic>? photo;
  AudioPlayer? lecteur;
  bool lecture = false;

  @override
  void initState() {
    super.initState();
    final e = widget.evenement;
    if (e.type == 'photo' && e.fichierRecu) {
      photo = widget.suivi.fichier(e.id);
    }
  }

  @override
  void dispose() {
    lecteur?.dispose();
    super.dispose();
  }

  /// Note vocale : fichier lu sur le serveur, écrit dans le cache, puis joué.
  Future<void> _ecouter() async {
    if (lecture) {
      await lecteur?.stop();
      setState(() => lecture = false);
      return;
    }
    final o = await widget.suivi.fichier(widget.evenement.id);
    if (o == null || !mounted) return;
    try {
      final dir = await getTemporaryDirectory();
      final f = File('${dir.path}/vocal-${widget.evenement.id}.m4a');
      await f.writeAsBytes(o);
      final p = lecteur ??= AudioPlayer();
      p.onPlayerComplete.listen((_) {
        if (mounted) setState(() => lecture = false);
      });
      await p.play(DeviceFileSource(f.path));
      if (mounted) setState(() => lecture = true);
    } catch (e) {
      debugPrint('Note vocale : $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final e = widget.evenement;
    final (icone, titre) = iconeTitreEvenement(l, e.type);
    final p = e.position;
    final meteo = e.type == 'meteo' ? texteMeteoJournal(l, e.vent) : null;
    // Position automatique sur une seule ligne : heure, lieu, position
    // (TODO-6.74).
    final auto = e.type == 'position_automatique';
    final ligne = [
      fmtTime(e.heure),
      if (auto && e.lieu != null) e.lieu!,
      if (auto && p != null)
        '${p.latitude.toStringAsFixed(5)}, ${p.longitude.toStringAsFixed(5)}',
      if (!auto) titre,
    ].join(' · ');
    final details = [
      ?meteo,
      if (e.texte != null && e.texte!.isNotEmpty) e.texte!,
      if (!auto && e.lieu != null) e.lieu!,
      if (!auto && p != null)
        '${p.latitude.toStringAsFixed(5)}, ${p.longitude.toStringAsFixed(5)}',
      if (e.dureeSecondes != null) fmtSeconds(e.dureeSecondes!),
      if (e.type == 'note_vocale' && e.fichierEfface) l.mediaErased,
    ];
    final sos = e.type == 'sos';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        ListTile(
          contentPadding: EdgeInsets.zero,
          leading: Icon(icone, color: sos ? NlColors.alert : NlColors.teal),
          title: Text(
            ligne,
            style: TextStyle(
              fontWeight: FontWeight.w600,
              color: sos ? NlColors.alert : null,
            ),
          ),
          subtitle: details.isEmpty ? null : Text(details.join('\n')),
          trailing: e.type == 'note_vocale'
              ? (e.fichierRecu
                    ? TextButton.icon(
                        icon: Icon(lecture ? Icons.stop : Icons.play_arrow),
                        label: Text(lecture ? l.followStop : l.followListen),
                        onPressed: _ecouter,
                      )
                    : null)
              : null,
        ),
        if (e.type == 'photo')
          e.fichierRecu
              ? FutureBuilder<dynamic>(
                  future: photo,
                  builder: (context, snap) => snap.data == null
                      ? const SizedBox(height: 8)
                      : Semantics(
                          button: true,
                          label: l.photoOpen,
                          child: GestureDetector(
                            key: Key('photo-${e.id}'),
                            onTap: () => PhotoPleinEcran.ouvrir(
                              context,
                              snap.data,
                              'nautilink-${e.id}.jpg',
                            ),
                            child: ClipRRect(
                              borderRadius: BorderRadius.circular(10),
                              child: Image.memory(snap.data, fit: BoxFit.cover),
                            ),
                          ),
                        ),
                )
              : Text(e.fichierEfface ? l.mediaErased : l.followFileMissing),
      ],
    );
  }
}

/// Carte pleine page de la position du téléphone : zoom par + et −, au doigt
/// ou à la molette ; trait rouge, qui sort de l écran, dans la direction du cap du bateau (route
/// fond du GPS, connue en mouvement seulement).
class MaPositionScreen extends StatefulWidget {
  const MaPositionScreen({super.key});

  @override
  State<MaPositionScreen> createState() => _MaPositionScreenState();
}

class _MaPositionScreenState extends State<MaPositionScreen> {
  final _carte = MapController();
  StreamSubscription<geo.Position>? _flux;
  LatLng? _moi;
  double? _cap;
  bool _centree = false;
  bool _refus = false;

  @override
  void initState() {
    super.initState();
    unawaited(_demarrer());
  }

  Future<void> _demarrer() async {
    try {
      var a = await geo.Geolocator.checkPermission();
      if (a == geo.LocationPermission.denied) {
        a = await geo.Geolocator.requestPermission();
      }
      if (a == geo.LocationPermission.denied ||
          a == geo.LocationPermission.deniedForever) {
        if (mounted) setState(() => _refus = true);
        return;
      }
      _flux = geo.Geolocator.getPositionStream().listen((p) {
        if (!mounted) return;
        final q = LatLng(p.latitude, p.longitude);
        setState(() {
          _moi = q;
          _cap = p.heading >= 0 && p.speed > 0.3 ? p.heading : null;
        });
        if (!_centree) {
          _centree = true;
          _carte.move(q, 13);
        }
      });
    } catch (_) {
      if (mounted) setState(() => _refus = true);
    }
  }

  @override
  void dispose() {
    _flux?.cancel();
    super.dispose();
  }

  void _zoom(double d) {
    final c = _carte.camera;
    _carte.move(c.center, (c.zoom + d).clamp(3, 18));
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final moi = _moi;
    final cap = _cap;
    final bout = moi == null || cap == null
        ? null
        : const Distance().offset(moi, 3000000, cap);
    return Scaffold(
      appBar: AppBar(
        leading: BackButton(key: const Key('my-position-back')),
        title: Text(l.mapMyPosition),
      ),
      body: Stack(
        children: [
          FlutterMap(
            mapController: _carte,
            options: const MapOptions(
              initialCenter: LatLng(47.0, -2.5),
              initialZoom: 6,
              minZoom: 3,
              maxZoom: 18,
              backgroundColor: Color(0xFFDCEFF8),
            ),
            children: [
              if (SeaMap.tilesEnabled) ...[
                TileLayer(
                  urlTemplate: modeleFondCarte,
                  tileProvider: fondsEnCache(),
                  userAgentPackageName: 'fr.nautilink.nautilink',
                ),
                TileLayer(
                  urlTemplate: modeleBaliseCarte,
                  tileProvider: fondsEnCache(),
                  userAgentPackageName: 'fr.nautilink.nautilink',
                ),
              ],
              if (moi != null && bout != null)
                PolylineLayer(
                  polylines: [
                    Polyline(
                      points: [moi, bout],
                      strokeWidth: 4,
                      color: Colors.red,
                    ),
                  ],
                ),
              if (moi != null)
                MarkerLayer(
                  markers: [
                    Marker(
                      point: moi,
                      width: 20,
                      height: 20,
                      child: DecoratedBox(
                        decoration: BoxDecoration(
                          color: const Color(0xFF1A73E8),
                          shape: BoxShape.circle,
                          border: Border.all(color: NlColors.white, width: 3),
                        ),
                      ),
                    ),
                  ],
                ),
              const MentionCarte(),
            ],
          ),
          Align(
            alignment: Alignment.centerRight,
            child: Padding(
              padding: const EdgeInsets.all(8),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  FloatingActionButton.small(
                    key: const Key('my-position-zoom-in'),
                    heroTag: 'zoom-in',
                    onPressed: () => _zoom(1),
                    child: const Icon(Icons.add),
                  ),
                  const SizedBox(height: 8),
                  FloatingActionButton.small(
                    key: const Key('my-position-zoom-out'),
                    heroTag: 'zoom-out',
                    onPressed: () => _zoom(-1),
                    child: const Icon(Icons.remove),
                  ),
                ],
              ),
            ),
          ),
          if (_refus || moi == null || cap == null)
            Align(
              alignment: Alignment.bottomCenter,
              child: Padding(
                padding: const EdgeInsets.all(12),
                child: Card(
                  child: Padding(
                    padding: const EdgeInsets.all(8),
                    child: Text(
                      _refus
                          ? l.mapPositionDenied
                          : moi == null
                          ? l.followNoPosition
                          : l.mapHeadingUnknown,
                    ),
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}
