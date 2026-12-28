import 'dart:async';

import 'package:flutter/material.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/cap_boussole.dart';
import '../reel/filtre_vitesse.dart';
import '../reel/frequence_gps.dart';
import '../reel/historique_vitesse.dart';
import '../reel/journal_gps.dart';
import '../reel/unite_vitesse.dart';
import '../theme.dart' show rougeNuit;
import 'mode_nuit.dart';
import 'vitesse_cap_dessins.dart';

/// Écran « Vitesse & cap » (RG-NAV-44, D-319) : la vitesse, dans l'unité
/// choisie dans « Paramètres » (RG-NAV-47), sur une
/// moitié de l'écran, la route au fond en degrés sur l'autre, rafraîchies en
/// direct par le GPS et lissées par [FiltreVitesseRoute] (D-320, D-326). Le
/// bouton du mode nuit, le même que sur l'écran de navigation (D-344),
/// passe en mode nuit (fond noir, gros chiffres rouges,
/// boutons noirs bordés de rouge, barres du système masquées, D-328) et
/// revient au mode jour ; le lissage est toujours « Réactif » (D-326) ;
/// « Retour » ramène à l'écran de navigation (D-415) ; ces deux boutons ont la même
/// largeur et leur texte tient sur une ligne (D-420). Derrière la vitesse, son graphe depuis
/// l'ouverture de l'écran (deux heures au plus) ; la route au centre d'une
/// boussole fixe dont une pointe rouge montre la route (D-333). Toucher la
/// vitesse ou la boussole l'affiche en pleine page ; toucher de nouveau
/// ramène aux deux (D-368). Derrière la boussole, la courbe de la route des
/// dix dernières minutes, avec les deux moitiés comme en pleine page, et
/// les barres « GPS » et « Route » comme celles de la vitesse ; sur la
/// boussole, une flèche montre la direction d'où vient le vent prévu,
/// « Vent prévu » dans la légende (D-420). L'écran
/// reste allumé tant qu'il est ouvert (`wakelock_plus`).
class VitesseCapScreen extends StatefulWidget {
  const VitesseCapScreen({
    super.key,
    required this.positions,
    this.unite = UniteVitesse.noeuds,
    this.ecranAllume = garderEcranAllume,
    this.ventRecu,
    this.journal,
    this.boutonsDuBas = true,
    this.boussole,
  });

  /// Cap à la boussole (RG-NAV-90) ; vide : réglage désactivé.
  final CapBoussole? boussole;

  /// Faux dans « Instruments » (RG-NAV-73) : ni « Retour » ni mode nuit en
  /// bas, ce sont ceux de la ligne du haut.
  final bool boutonsDuBas;

  /// Mesures du GPS de la navigation en cours (RG-NAV-67) : rejouées à
  /// l'ouverture, les historiques partent du début de la navigation ; vide
  /// sans navigation : ils partent de l'ouverture de l'écran.
  final List<MesureVitesse> Function()? journal;

  final SourcePosition positions;

  /// Dernier vent reçu du serveur pour la navigation (`dernierVent`,
  /// RG-NAV-56), relu à chaque rafraîchissement ; sa direction place la
  /// flèche du vent prévu sur la boussole (RG-NAV-44, D-420) ; null : pas
  /// de flèche.
  final Map<String, Object?>? Function()? ventRecu;

  /// Unité de la vitesse affichée (RG-NAV-47).
  final UniteVitesse unite;

  /// Garde l'écran allumé (vrai) ou le rend à la mise en veille habituelle
  /// (faux) ; remplacé dans les essais.
  final Future<void> Function(bool) ecranAllume;

  @override
  State<VitesseCapScreen> createState() => _VitesseCapScreenState();
}

/// Écran gardé allumé tant que « Vitesse & cap » est ouvert (RG-NAV-44) ;
/// un refus du système n'empêche pas l'affichage.
Future<void> garderEcranAllume(bool allume) async {
  try {
    await WakelockPlus.toggle(enable: allume);
  } catch (e) {
    debugPrint('Écran gardé allumé : $e');
  }
}

class _VitesseCapScreenState extends State<VitesseCapScreen> {
  StreamSubscription<MesureVitesse>? _abonnement;

  /// Lissage « Réactif » seul (D-326).
  final _reactif = FiltreVitesseRoute();

  /// Vitesses vues depuis l'ouverture, pour le graphe (D-333).
  late final _histReactif = HistoriqueVitesse(_ouverture);

  /// Routes des dix dernières minutes, pour la courbe de cap (D-368).
  late final _routesReactif = HistoriqueRoute(_ouverture);
  late final List<MesureVitesse> _journal = widget.journal?.call() ?? const [];

  /// Début des historiques : la première mesure de la navigation, sinon
  /// l'ouverture de l'écran (RG-NAV-67).
  late final DateTime _ouverture = _journal.isEmpty
      ? DateTime.now()
      : _journal.first.heure;

  /// Dernière mesure du GPS qui donne une vitesse, sans filtre : « GPS ».
  MesureVitesse? _gps;

  /// Dernière mesure du GPS, quelle qu'elle soit, pour « GPS brut » : ni
  /// filtre, ni rejet, ni hystérésis.
  MesureVitesse? _brut;

  void _retenirBrut(MesureVitesse m) {
    if (_brut == null || m.heure.isAfter(_brut!.heure)) _brut = m;
  }

  _Page _page = _Page.deux;
  Timer? _horloge;
  bool get _nuit => modeNuit.value;

  void _changerNuit() => setState(() {});

  @override
  void initState() {
    super.initState();
    ecransGpsRapides.value++; // RG-NAV-70, D-447
    modeNuit.addListener(_changerNuit);
    widget.boussole?.addListener(_changerNuit);
    unawaited(widget.ecranAllume(true));
    // Historiques refaits avec les mesures de la navigation (RG-NAV-67) :
    // la courbe de la vitesse garde deux heures au plus.
    final debut = DateTime.now().subtract(
      HistoriqueVitesse.dureeMax + const Duration(minutes: 1),
    );
    rejouerMesures(
      _journal,
      DateTime.now(),
      depuis: debut,
      ajouter: (m) {
        if (m.metresParSeconde >= 0) _gps = m;
        _retenirBrut(m);
        _reactif.ajouter(m);
      },
      chaqueSeconde: _ajouterAuxHistoriques,
    );
    _abonnement = widget.positions.mesuresVitesse().listen(
      (m) => setState(() {
        if (m.metresParSeconde >= 0 &&
            (_gps == null || m.heure.isAfter(_gps!.heure))) {
          _gps = m;
        }
        _retenirBrut(m);
        _reactif.ajouter(m);
      }),
    );
    // Chaque seconde : vitesses ajoutées au graphe ; sans mesure récente
    // (GPS perdu), « — » et rien d'ajouté.
    _horloge = Timer.periodic(const Duration(seconds: 1), (_) {
      setState(() => _ajouterAuxHistoriques(DateTime.now()));
    });
  }

  void _ajouterAuxHistoriques(DateTime maintenant) {
    for (final (f, h, r) in [(_reactif, _histReactif, _routesReactif)]) {
      final valeur = f.valeurA(maintenant);
      final v = valeur.vitesseNoeuds, route = valeur.routeDegres;
      if (v != null) h.ajouter(maintenant, v);
      if (route != null) r.ajouterRoute(maintenant, route);
    }
  }

  @override
  void dispose() {
    ecransGpsRapides.value--;
    unawaited(widget.ecranAllume(false));
    modeNuit.removeListener(_changerNuit);
    widget.boussole?.removeListener(_changerNuit);
    _horloge?.cancel();
    _abonnement?.cancel();
    super.dispose();
  }

  /// Vitesse mesurée par le GPS, en nœuds ; vide si elle a plus de 15 s.
  double? _vitesseGps(DateTime maintenant) {
    final m = _gps;
    if (m == null ||
        maintenant.difference(m.heure) > FiltreVitesseRoute.delaiPeremption) {
      return null;
    }
    return m.metresParSeconde * 3600 / 1852;
  }

  /// Route mesurée par le GPS, sans filtre ; vide si elle manque ou si elle
  /// a plus de 15 s.
  double? _routeGps(DateTime maintenant) {
    final m = _gps;
    if (m == null ||
        m.degres < 0 ||
        maintenant.difference(m.heure) > FiltreVitesseRoute.delaiPeremption) {
      return null;
    }
    return m.degres % 360;
  }

  /// Dernière mesure si elle a 15 s au plus.
  MesureVitesse? _brutFrais(DateTime maintenant) {
    final m = _brut;
    return m == null ||
            maintenant.difference(m.heure) > FiltreVitesseRoute.delaiPeremption
        ? null
        : m;
  }

  void _toucher(_Page page) =>
      setState(() => _page = _page == page ? _Page.deux : page);

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final theme = Theme.of(context);
    final fond = _nuit ? Colors.black : theme.colorScheme.surface;
    final texte = _nuit ? rougeNuit : theme.colorScheme.onSurface;
    final maintenant = DateTime.now();
    // Virgule décimale sauf en anglais (D-356).
    final francais = !l.localeName.startsWith('en');
    final unite = widget.unite;
    String vitesse(double? noeuds) {
      if (noeuds == null) return '—';
      final t = unite.depuisNoeuds(noeuds).toStringAsFixed(1);
      return francais ? t.replaceAll('.', ',') : t;
    }

    String vitesseDe(FiltreVitesseRoute f) =>
        vitesse(f.valeurA(maintenant).vitesseNoeuds);
    final gps = _vitesseGps(maintenant);

    String route(double? r) =>
        r == null ? '—' : (r.round() % 360).toString().padLeft(3, '0');
    String routeDe(FiltreVitesseRoute f) =>
        route(f.valeurA(maintenant).routeDegres);
    final routeGps = _routeGps(maintenant);

    // « GPS brut » : la dernière mesure telle quelle. Android rend 0 quand
    // le GPS n'a pas de cap : un cap 0 à vitesse nulle vaut « inconnu ».
    final brut = _brutFrais(maintenant);
    final vitesseBrute = brut == null || brut.metresParSeconde < 0
        ? null
        : brut.metresParSeconde * 3600 / 1852;
    final routeBrute =
        brut == null ||
            brut.degres < 0 ||
            (brut.degres == 0 && brut.metresParSeconde <= 0)
        ? null
        : brut.degres;

    // Étiquette, filtre, suffixe des clés, historiques de la vitesse et de
    // la route, tracé bordé ou non.
    final filtres = [('', _reactif, '', _histReactif, _routesReactif, false)];
    final couleurs = _nuit
        ? CouleursVitesseCap.nuit(rougeNuit)
        : CouleursVitesseCap.jour(texte);
    final paysage = MediaQuery.orientationOf(context) == Orientation.landscape;
    // Mode nuit : écritures fines, moins de lumière (D-368).
    final styleChiffre = _styleChiffre.copyWith(
      fontWeight: _nuit ? FontWeight.w300 : FontWeight.bold,
    );
    final moitieVitesse = _Mesure(
      key: const Key('moitie-vitesse'),
      titre: l.speedLabel,
      brut: _Brut(
        key: const Key('vitesse-brute'),
        texte: '${l.rawGpsLabel} ${vitesse(vitesseBrute)}',
        couleur: texte,
        nuit: _nuit,
      ),
      couleur: texte,
      nuit: _nuit,
      indication: _page == _Page.vitesse ? l.fullScreenClose : l.fullScreenOpen,
      onTap: () => _toucher(_Page.vitesse),
      pied: _Legende(
        cle: 'legende',
        gps: 'GPS',
        vitesse:
            '${l.speedLabel} '
            '${[for (final (_, f, _, _, _, _) in filtres) vitesseDe(f)].join(' / ')}',
        unite: unite.nom(l.knotsUnit),
        couleur: texte,
        couleurs: couleurs,
        nuit: _nuit,
      ),
      child: Stack(
        fit: StackFit.expand,
        children: [
          GrapheVitesse(
            historiques: [
              for (final (_, _, _, h, _, pointille) in filtres) (h, pointille),
            ],
            maintenant: maintenant,
            couleurs: couleurs,
            unite: unite,
            barres: [
              for (final (_, f, _, _, _, bordee) in filtres)
                if (f.valeurA(maintenant).vitesseNoeuds case final v?)
                  BarreVitesse(v, bordee: bordee),
              if (gps != null) BarreVitesse(gps, gps: true),
            ],
          ),
          // Chiffres au milieu du graphe, hors des graduations et des
          // petites barres.
          Padding(
            padding: const EdgeInsets.only(
              right: margeDroiteGraphe + BarreVitesse.longueurVitesse,
              bottom: margeBasGraphe,
            ),
            child: Center(
              child: FractionallySizedBox(
                widthFactor: 0.9,
                heightFactor: 0.8,
                child: _Valeurs(
                  valeurs: [
                    for (final (etiquette, f, suffixe, _, _, _) in filtres)
                      (etiquette, vitesseDe(f), Key('vitesse-valeur$suffixe')),
                  ],
                  couleur: texte,
                  style: styleChiffre,
                ),
              ),
            ),
          ),
        ],
      ),
    );
    final pleineRoute = _page == _Page.route;
    // Route de la boussole : celle du GPS, ou le cap « Compas » (RG-NAV-90).
    final valeurRoute = _reactif.valeurA(maintenant);
    final choisi = widget.boussole?.choisir(
      maintenant,
      valeurRoute.vitesseNoeuds,
      valeurRoute.routeDegres,
    );
    final capAffiche = choisi == null ? valeurRoute.routeDegres : choisi.degres;
    final mention = switch (choisi?.mention) {
      MentionCap.compas => l.compassMention,
      MentionCap.nonRecale => l.compassNotAligned,
      _ => null,
    };
    final ventDegres = (widget.ventRecu?.call()?['directionDegres'] as num?)
        ?.toDouble();
    final boussole = Center(
      child: Boussole(
        routes: [
          for (final (_, _, _, _, _, bordee) in filtres) (capAffiche, bordee),
        ],
        couleurs: couleurs,
        transparente: true,
        ventDegres: ventDegres,
        chiffre: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (final (etiquette, _, suffixe, _, _, _) in filtres) ...[
              if (etiquette.isNotEmpty)
                Text(
                  etiquette,
                  style: TextStyle(
                    color: couleurs.chiffre,
                    fontWeight: _nuit ? FontWeight.w400 : FontWeight.bold,
                    fontSize: 60,
                  ),
                ),
              Text(
                route(capAffiche),
                key: Key('route-valeur$suffixe'),
                style: styleChiffre.copyWith(color: couleurs.chiffre),
              ),
            ],
            if (mention != null)
              Text(
                mention,
                key: const Key('mention-compas'),
                style: TextStyle(
                  color: couleurs.chiffre,
                  fontWeight: _nuit ? FontWeight.w400 : FontWeight.bold,
                  fontSize: 40,
                ),
              ),
          ],
        ),
      ),
    );
    final moitieRoute = _Mesure(
      key: const Key('moitie-route'),
      titre: l.courseLabel,
      brut: _Brut(
        key: const Key('route-brute'),
        texte: '${l.rawGpsLabel} ${route(routeBrute)}',
        couleur: texte,
        nuit: _nuit,
      ),
      couleur: texte,
      nuit: _nuit,
      indication: pleineRoute ? l.fullScreenClose : l.fullScreenOpen,
      onTap: () => _toucher(_Page.route),
      pied: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (pleineRoute)
            Text(
              l.courseLastMinutes,
              textAlign: TextAlign.center,
              style: TextStyle(
                color: texte,
                fontSize: 14,
                fontWeight: _nuit ? FontWeight.w400 : FontWeight.w600,
              ),
            ),
          _Legende(
            cle: 'legende-route',
            gps: 'GPS',
            vitesse:
                '${l.courseLabel} '
                '${[for (final (_, f, _, _, _, _) in filtres) routeDe(f)].join(' / ')}',
            // Flèche de la boussole : « Vent prévu » (D-420).
            vent: ventDegres == null ? null : l.forecastWindLegend,
            couleur: texte,
            couleurs: couleurs,
            nuit: _nuit,
          ),
        ],
      ),
      // Courbe de cap derrière la boussole, avec les deux moitiés comme en
      // pleine page, et ses barres comme celles de la vitesse (D-368).
      child: Stack(
        fit: StackFit.expand,
        children: [
          GrapheRoute(
            historiques: [
              for (final (_, _, _, _, r, pointille) in filtres) (r, pointille),
            ],
            maintenant: maintenant,
            couleurs: couleurs,
            barres: [
              for (final (_, f, _, _, _, bordee) in filtres)
                if (f.valeurA(maintenant).routeDegres case final r?)
                  BarreRoute(r, bordee: bordee),
              if (routeGps != null) BarreRoute(routeGps, gps: true),
            ],
          ),
          Padding(
            padding: const EdgeInsets.only(
              right: margeDroiteGraphe + BarreVitesse.longueurVitesse,
              bottom: margeBasGraphe,
            ),
            child: boussole,
          ),
        ],
      ),
    );
    final moities = [
      if (_page != _Page.route) Expanded(child: moitieVitesse),
      if (_page == _Page.deux)
        if (paysage)
          VerticalDivider(color: texte.withValues(alpha: 0.4), width: 1)
        else
          Divider(color: texte.withValues(alpha: 0.4), height: 1),
      if (_page != _Page.vitesse) Expanded(child: moitieRoute),
    ];
    final texteBouton = _nuit
        ? const TextStyle(fontWeight: FontWeight.w400)
        : null;
    return Scaffold(
      backgroundColor: fond,
      body: SafeArea(
        child: Column(
          children: [
            Expanded(
              child: paysage
                  ? Row(children: moities)
                  : Column(children: moities),
            ),
            if (widget.boutonsDuBas)
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
                child: Row(
                  children: [
                    const BoutonModeNuit(taille: 56),
                    const SizedBox(width: 12),
                    Expanded(
                      child: _nuit
                          ? OutlinedButton.icon(
                              key: const Key('retour-messages'),
                              style: OutlinedButton.styleFrom(
                                foregroundColor: rougeNuit,
                                backgroundColor: Colors.black,
                                side: const BorderSide(color: rougeNuit),
                                minimumSize: const Size(0, 56),
                              ),
                              icon: const Icon(Icons.arrow_back),
                              label: _UneLigne(
                                l.backToMessages,
                                style: texteBouton,
                              ),
                              onPressed: () => Navigator.of(context).pop(),
                            )
                          : FilledButton.icon(
                              key: const Key('retour-messages'),
                              style: FilledButton.styleFrom(
                                minimumSize: const Size(0, 56),
                              ),
                              icon: const Icon(Icons.arrow_back),
                              label: _UneLigne(l.backToMessages),
                              onPressed: () => Navigator.of(context).pop(),
                            ),
                    ),
                  ],
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// Style des gros chiffres, réduits ensuite pour tenir dans leur place.
const _styleChiffre = TextStyle(
  fontWeight: FontWeight.bold,
  fontSize: 200,
  fontFeatures: [FontFeature.tabularFigures()],
);

/// Ce que l'écran montre : les deux moitiés, ou une seule en pleine page
/// (D-368).
enum _Page { deux, vitesse, route }

/// Une moitié de l'écran, ou toute la page : intitulé, contenu (graphe et
/// chiffres de la vitesse, ou boussole de la route), pied. Toute sa surface
/// se touche pour passer en pleine page et en revenir (D-368).
class _Mesure extends StatelessWidget {
  const _Mesure({
    super.key,
    required this.titre,
    required this.brut,
    required this.couleur,
    required this.nuit,
    required this.indication,
    required this.onTap,
    required this.child,
    this.pied,
  });

  final String titre;

  /// Valeur du GPS sans filtre, sous l'intitulé.
  final Widget brut;
  final Color couleur;
  final bool nuit;

  /// Ce que fait le toucher, pour les lecteurs d'écran.
  final String indication;
  final VoidCallback onTap;
  final Widget child;
  final Widget? pied;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      onTapHint: indication,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            children: [
              Text(
                titre,
                style: TextStyle(
                  color: couleur,
                  fontWeight: nuit ? FontWeight.w400 : FontWeight.bold,
                  fontSize: 22,
                ),
              ),
              brut,
              const SizedBox(height: 4),
              Expanded(child: child),
              ?pied,
            ],
          ),
        ),
      ),
    );
  }
}

/// « GPS brut » et la valeur, sur une ligne, réduite si elle ne tient pas.
class _Brut extends StatelessWidget {
  const _Brut({
    super.key,
    required this.texte,
    required this.couleur,
    required this.nuit,
  });

  final String texte;
  final Color couleur;
  final bool nuit;

  @override
  Widget build(BuildContext context) => FittedBox(
    fit: BoxFit.scaleDown,
    child: Text(
      texte,
      maxLines: 1,
      style: TextStyle(
        color: couleur,
        fontSize: 28,
        fontWeight: nuit ? FontWeight.w400 : FontWeight.w700,
        fontFeatures: const [FontFeature.tabularFigures()],
      ),
    ),
  );
}

/// Sous le graphe de la vitesse (D-368) : « GPS », nom de la barre de la
/// vitesse mesurée, l'unité au milieu, « Vitesse » et la vitesse pondérée,
/// chacune avec sa barre ; de même sous la boussole, « GPS » et « Route », sans unité, avec
/// au milieu la flèche « Vent prévu » quand le vent est connu (D-420).
class _Legende extends StatelessWidget {
  const _Legende({
    required this.cle,
    required this.gps,
    required this.vitesse,
    this.unite,
    this.vent,
    required this.couleur,
    required this.couleurs,
    required this.nuit,
  });

  /// Début des clés des deux textes : `<cle>-gps`, `<cle>-vitesse`.
  final String cle;
  final String gps;
  final String vitesse;

  /// Unité écrite au milieu ; aucune pour la route.
  final String? unite;

  /// Nom de la flèche du vent, écrit au milieu avec elle à la place de
  /// l'unité (clé `<cle>-vent`) ; vide : pas de flèche.
  final String? vent;
  final Color couleur;
  final CouleursVitesseCap couleurs;
  final bool nuit;

  @override
  Widget build(BuildContext context) {
    final style = TextStyle(
      color: couleur,
      fontSize: 14,
      fontWeight: nuit ? FontWeight.w400 : FontWeight.w600,
      fontFeatures: const [FontFeature.tabularFigures()],
    );
    Widget entree(String texte, bool estGps) => Expanded(
      child: FittedBox(
        fit: BoxFit.scaleDown,
        alignment: estGps ? Alignment.centerLeft : Alignment.centerRight,
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            BarreLegende(gps: estGps, couleurs: couleurs),
            const SizedBox(width: 6),
            Text(
              texte,
              key: Key(estGps ? '$cle-gps' : '$cle-vitesse'),
              style: style,
            ),
          ],
        ),
      ),
    );
    return Row(
      children: [
        entree(gps, true),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 8),
          child: switch (vent) {
            final v? => Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                FlecheVentLegende(couleurs: couleurs),
                const SizedBox(width: 6),
                Text(v, key: Key('$cle-vent'), style: style),
              ],
            ),
            null => Text(
              unite ?? '',
              style: TextStyle(
                color: couleur,
                fontWeight: nuit ? FontWeight.w400 : FontWeight.bold,
                fontSize: 20,
              ),
            ),
          },
        ),
        entree(vitesse, false),
      ],
    );
  }
}

/// Valeur en très gros, ou deux valeurs côte à côte, chacune sous son
/// étiquette, en « Mixte » (D-329).
class _Valeurs extends StatelessWidget {
  const _Valeurs({
    required this.valeurs,
    required this.couleur,
    required this.style,
  });

  /// Étiquette (vide pour une valeur seule), valeur affichée, clé.
  final List<(String, String, Key)> valeurs;
  final Color couleur;
  final TextStyle style;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        for (final (etiquette, valeur, cle) in valeurs)
          Expanded(
            child: Column(
              children: [
                if (etiquette.isNotEmpty)
                  Text(
                    etiquette,
                    style: TextStyle(
                      color: couleur,
                      fontWeight: modeNuit.value
                          ? FontWeight.w400
                          : FontWeight.bold,
                      fontSize: 18,
                    ),
                  ),
                Expanded(
                  child: FittedBox(
                    fit: BoxFit.contain,
                    child: Text(
                      valeur,
                      key: cle,
                      style: style.copyWith(color: couleur),
                    ),
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

/// Texte d'un bouton sur une seule ligne, réduit s'il ne tient pas dans la
/// largeur du bouton (D-420).
class _UneLigne extends StatelessWidget {
  const _UneLigne(this.texte, {this.style});

  final String texte;
  final TextStyle? style;

  @override
  Widget build(BuildContext context) => FittedBox(
    fit: BoxFit.scaleDown,
    child: Text(texte, maxLines: 1, softWrap: false, style: style),
  );
}
