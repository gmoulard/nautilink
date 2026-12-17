import 'dart:async';

import 'package:flutter/material.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../data.dart' show fmtTime;
import '../reel/angle_vent.dart';
import '../reel/filtre_vitesse.dart';
import '../reel/historique_vitesse.dart';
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
/// revient au mode jour ; le bouton « Réactif » / « Stable » / « Mixte »
/// change le lissage (D-326, D-329 : « Mixte » montre les deux) ; « Retour aux messages »
/// ramène à l'écran de navigation. Derrière la vitesse, son graphe depuis
/// l'ouverture de l'écran (deux heures au plus) ; la route au centre d'une
/// boussole fixe dont une pointe rouge montre la route (D-333). Toucher la
/// vitesse ou la boussole l'affiche en pleine page ; toucher de nouveau
/// ramène aux deux (D-368). Derrière la boussole, la courbe de la route des
/// dix dernières minutes, avec les deux moitiés comme en pleine page, et
/// les barres « GPS » et « Route » comme celles de la vitesse. L'écran
/// reste allumé tant qu'il est ouvert (`wakelock_plus`).
class VitesseCapScreen extends StatefulWidget {
  const VitesseCapScreen({
    super.key,
    required this.positions,
    this.unite = UniteVitesse.noeuds,
    this.ecranAllume = garderEcranAllume,
    this.lissage = Lissage.reactif,
    this.surLissage,
    this.ventRecu,
  });

  final SourcePosition positions;

  /// Lissage à l'ouverture, et choix à garder : le même pour « Polaire en
  /// direct » (RG-NAV-44, RG-NAV-63).
  final Lissage lissage;
  final void Function(Lissage)? surLissage;

  /// Dernier vent reçu du serveur pour la navigation (`dernierVent`,
  /// RG-NAV-56), relu à chaque rafraîchissement ; null : pas d'angle du
  /// vent (RG-NAV-44, D-394).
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

  /// Les deux lissages tournent ensemble : le bouton choisit lequel
  /// s'affiche, ou les deux en « Mixte » (D-329).
  final _reactif = FiltreVitesseRoute(tau: FiltreVitesseRoute.tauReactif);
  final _stable = FiltreVitesseRoute(tau: FiltreVitesseRoute.tauStable);

  /// Vitesses vues depuis l'ouverture, pour le graphe (D-333).
  late final _histReactif = HistoriqueVitesse(_ouverture);
  late final _histStable = HistoriqueVitesse(_ouverture);

  /// Routes des dix dernières minutes, pour la courbe de cap (D-368).
  late final _routesReactif = HistoriqueRoute(_ouverture);
  late final _routesStable = HistoriqueRoute(_ouverture);
  final _ouverture = DateTime.now();

  /// Dernière mesure du GPS qui donne une vitesse, sans filtre : « GPS ».
  MesureVitesse? _gps;

  _Page _page = _Page.deux;
  Timer? _horloge;
  bool get _nuit => modeNuit.value;
  late Lissage _lissage = widget.lissage;

  void _changerNuit() => setState(() {});

  @override
  void initState() {
    super.initState();
    modeNuit.addListener(_changerNuit);
    unawaited(widget.ecranAllume(true));
    _abonnement = widget.positions.mesuresVitesse().listen(
      (m) => setState(() {
        if (m.metresParSeconde >= 0 &&
            (_gps == null || m.heure.isAfter(_gps!.heure))) {
          _gps = m;
        }
        _reactif.ajouter(m);
        _stable.ajouter(m);
      }),
    );
    // Chaque seconde : vitesses ajoutées au graphe ; sans mesure récente
    // (GPS perdu), « — » et rien d'ajouté.
    _horloge = Timer.periodic(const Duration(seconds: 1), (_) {
      final maintenant = DateTime.now();
      setState(() {
        for (final (f, h, r) in [
          (_reactif, _histReactif, _routesReactif),
          (_stable, _histStable, _routesStable),
        ]) {
          final valeur = f.valeurA(maintenant);
          final v = valeur.vitesseNoeuds, route = valeur.routeDegres;
          if (v != null) h.ajouter(maintenant, v);
          if (route != null) r.ajouterRoute(maintenant, route);
        }
      });
    });
  }

  @override
  void dispose() {
    unawaited(widget.ecranAllume(false));
    modeNuit.removeListener(_changerNuit);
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

    // Étiquette, filtre, suffixe des clés, historiques de la vitesse et de
    // la route, tracé du lissage « Stable » en « Mixte » (pointillé, pointe
    // et barre bordées).
    final filtres = switch (_lissage) {
      Lissage.reactif => [
        ('', _reactif, '', _histReactif, _routesReactif, false),
      ],
      Lissage.stable => [('', _stable, '', _histStable, _routesStable, false)],
      Lissage.mixte => [
        (
          l.smoothingReactive,
          _reactif,
          '-reactif',
          _histReactif,
          _routesReactif,
          false,
        ),
        (
          l.smoothingStable,
          _stable,
          '-stable',
          _histStable,
          _routesStable,
          true,
        ),
      ],
    };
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
      couleur: texte,
      nuit: _nuit,
      indication: _page == _Page.vitesse ? l.fullScreenClose : l.fullScreenOpen,
      onTap: () => _toucher(_Page.vitesse),
      pied: _Legende(
        cle: 'legende',
        gps: 'GPS ${vitesse(gps)}',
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
    final boussole = Center(
      child: Boussole(
        routes: [
          for (final (_, f, _, _, _, bordee) in filtres)
            (f.valeurA(maintenant).routeDegres, bordee),
        ],
        couleurs: couleurs,
        transparente: true,
        ventDegres: (widget.ventRecu?.call()?['directionDegres'] as num?)
            ?.toDouble(),
        chiffre: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (final (etiquette, f, suffixe, _, _, _) in filtres) ...[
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
                routeDe(f),
                key: Key('route-valeur$suffixe'),
                style: styleChiffre.copyWith(color: couleurs.chiffre),
              ),
            ],
          ],
        ),
      ),
    );
    final moitieRoute = _Mesure(
      key: const Key('moitie-route'),
      titre: l.courseLabel,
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
            gps: 'GPS ${route(routeGps)}',
            vitesse:
                '${l.courseLabel} '
                '${[for (final (_, f, _, _, _, _) in filtres) routeDe(f)].join(' / ')}',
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
    final bandeVent = widget.ventRecu == null
        ? null
        : _BandeVent(
            vent: widget.ventRecu!(),
            route: _reactif.valeurA(maintenant).routeDegres,
            couleur: texte,
            couleurs: couleurs,
            nuit: _nuit,
          );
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
            if (bandeVent != null && _page == _Page.deux) bandeVent,
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
              child: Row(
                children: [
                  const BoutonModeNuit(taille: 56),
                  const SizedBox(width: 12),
                  OutlinedButton(
                    key: const Key('lissage'),
                    style: OutlinedButton.styleFrom(
                      foregroundColor: _nuit ? rougeNuit : null,
                      backgroundColor: _nuit ? Colors.black : null,
                      side: _nuit ? const BorderSide(color: rougeNuit) : null,
                      minimumSize: const Size(0, 56),
                    ),
                    onPressed: () {
                      setState(
                        () => _lissage =
                            Lissage.values[(_lissage.index + 1) %
                                Lissage.values.length],
                      );
                      widget.surLissage?.call(_lissage);
                    },
                    child: Text(switch (_lissage) {
                      Lissage.reactif => l.smoothingReactive,
                      Lissage.stable => l.smoothingStable,
                      Lissage.mixte => l.smoothingMixed,
                    }, style: texteBouton),
                  ),
                  const SizedBox(width: 12),
                  const Spacer(),
                  Flexible(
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
                            label: Text(l.backToMessages, style: texteBouton),
                            onPressed: () => Navigator.of(context).pop(),
                          )
                        : FilledButton.icon(
                            key: const Key('retour-messages'),
                            style: FilledButton.styleFrom(
                              minimumSize: const Size(0, 56),
                            ),
                            icon: const Icon(Icons.arrow_back),
                            label: Text(l.backToMessages),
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

/// Lissage affiché par « Vitesse & cap » : l'un des deux, ou les deux côte
/// à côte (« Mixte », D-329).
enum Lissage {
  reactif,
  stable,
  mixte;

  /// Lissage gardé sur le téléphone ; inconnu : « Réactif ».
  static Lissage depuisCode(String? code) =>
      values.where((l) => l.name == code).firstOrNull ?? reactif;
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
    required this.couleur,
    required this.nuit,
    required this.indication,
    required this.onTap,
    required this.child,
    this.pied,
  });

  final String titre;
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

/// Sous le graphe de la vitesse (D-368) : « GPS » et la vitesse mesurée,
/// l'unité au milieu, « Vitesse » et la vitesse pondérée, chacune avec sa
/// barre ; de même sous la boussole, « GPS » et « Route », sans unité.
class _Legende extends StatelessWidget {
  const _Legende({
    required this.cle,
    required this.gps,
    required this.vitesse,
    this.unite,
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
  final Color couleur;
  final CouleursVitesseCap couleurs;
  final bool nuit;

  @override
  Widget build(BuildContext context) {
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
              style: TextStyle(
                color: couleur,
                fontSize: 14,
                fontWeight: nuit ? FontWeight.w400 : FontWeight.w600,
                fontFeatures: const [FontFeature.tabularFigures()],
              ),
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
          child: Text(
            unite ?? '',
            style: TextStyle(
              color: couleur,
              fontWeight: nuit ? FontWeight.w400 : FontWeight.bold,
              fontSize: 20,
            ),
          ),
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

/// Angle du vent réel (RG-NAV-44, D-394) : la rose, le bateau vers le haut,
/// « 50° tribord » et le vent reçu avec sa source et l'heure de la prévision.
/// Sans vent reçu, ou sans route, « — ».
class _BandeVent extends StatelessWidget {
  const _BandeVent({
    required this.vent,
    required this.route,
    required this.couleur,
    required this.couleurs,
    required this.nuit,
  });

  final Map<String, Object?>? vent;
  final double? route;
  final Color couleur;
  final CouleursVitesseCap couleurs;
  final bool nuit;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final direction = (vent?['directionDegres'] as num?)?.toDouble();
    final force = vent?['vitesseNoeuds'] as num?;
    final heure = DateTime.tryParse('${vent?['heurePrevision']}');
    final angle = direction == null || route == null
        ? null
        : angleVentReel(direction, route!);
    String? angleTexte;
    if (angle != null) {
      final n = angle.abs().round().toString();
      angleTexte = angle.round() == 0 || angle.abs().round() == 180
          ? '$n°'
          : angle > 0
          ? l.windAngleStarboard(n)
          : l.windAnglePort(n);
    }
    String? detail;
    if (force != null && direction != null && heure != null) {
      final rafales = vent?['rafalesNoeuds'] as num?;
      final v = rafales == null
          ? l.weatherLogWindNoGusts('${force.round()}', '${direction.round()}')
          : l.weatherLogWind(
              '${force.round()}',
              '${rafales.round()}',
              '${direction.round()}',
            );
      detail = l.windAngleSource(
        v,
        (vent?['source'] as String?) ?? 'Météo-France',
        fmtTime(heure.toLocal()),
      );
    }
    final fleche = nuit ? rougeNuit : const Color(0xFFCC0033);
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 4, 16, 0),
      child: Row(
        key: const Key('bande-vent'),
        children: [
          if (angle != null)
            RoseVent(
              key: const Key('rose-vent'),
              angle: angle,
              couleurs: couleurs,
              couleurFleche: fleche,
              taille: 64,
            ),
          if (angle != null) const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  '${l.windAngleLabel} ${angleTexte ?? '—'}',
                  key: const Key('angle-vent'),
                  style: TextStyle(
                    color: couleur,
                    fontSize: 22,
                    fontWeight: nuit ? FontWeight.w400 : FontWeight.bold,
                  ),
                ),
                if (detail != null)
                  Text(
                    detail,
                    key: const Key('detail-vent'),
                    style: TextStyle(
                      color: couleur,
                      fontSize: 13,
                      fontWeight: nuit ? FontWeight.w400 : FontWeight.normal,
                    ),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
