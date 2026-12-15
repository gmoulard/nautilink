import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/filtre_vitesse.dart';
import '../reel/historique_vitesse.dart';
import 'vitesse_cap_dessins.dart';

/// Écran « Vitesse & cap » (RG-NAV-44, D-319) : la vitesse en nœuds sur une
/// moitié de l'écran, la route au fond en degrés sur l'autre, rafraîchies en
/// direct par le GPS et lissées par [FiltreVitesseRoute] (D-320, D-326). Un
/// petit bouton rouge passe en mode nuit (fond noir, gros chiffres rouges,
/// boutons noirs bordés de rouge, barres du système masquées, D-328) et
/// revient au mode jour ; le bouton « Réactif » / « Stable » / « Mixte »
/// change le lissage (D-326, D-329 : « Mixte » montre les deux) ; « Retour aux messages »
/// ramène à l'écran de navigation. Derrière la vitesse, son graphe depuis
/// l'ouverture de l'écran (deux heures au plus) ; la route au centre d'une
/// boussole fixe dont une pointe rouge montre la route (D-333). L'écran
/// reste allumé tant qu'il est ouvert (`wakelock_plus`).
class VitesseCapScreen extends StatefulWidget {
  const VitesseCapScreen({
    super.key,
    required this.positions,
    this.ecranAllume = garderEcranAllume,
  });

  final SourcePosition positions;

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

/// Barres du système (heure, batterie, boutons de navigation d'Android)
/// masquées en mode nuit, où rien ne doit être blanc ni clair (D-328) ; un
/// glissement depuis le bord les fait réapparaître un instant.
Future<void> barresSysteme(bool masquees) async {
  try {
    await SystemChrome.setEnabledSystemUIMode(
      masquees ? SystemUiMode.immersiveSticky : SystemUiMode.edgeToEdge,
    );
  } catch (e) {
    debugPrint('Barres du système : $e');
  }
}

/// Rouge du mode nuit : lisible dans le noir sans éblouir.
const rougeNuit = Color(0xFFE00000);

class _VitesseCapScreenState extends State<VitesseCapScreen> {
  StreamSubscription<MesureVitesse>? _abonnement;

  /// Les deux lissages tournent ensemble : le bouton choisit lequel
  /// s'affiche, ou les deux en « Mixte » (D-329).
  final _reactif = FiltreVitesseRoute(tau: FiltreVitesseRoute.tauReactif);
  final _stable = FiltreVitesseRoute(tau: FiltreVitesseRoute.tauStable);

  /// Vitesses vues depuis l'ouverture, pour le graphe (D-333).
  late final _histReactif = HistoriqueVitesse(_ouverture);
  late final _histStable = HistoriqueVitesse(_ouverture);
  final _ouverture = DateTime.now();
  Timer? _horloge;
  bool _nuit = false;
  Lissage _lissage = Lissage.reactif;

  @override
  void initState() {
    super.initState();
    unawaited(widget.ecranAllume(true));
    _abonnement = widget.positions.mesuresVitesse().listen(
      (m) => setState(() {
        _reactif.ajouter(m);
        _stable.ajouter(m);
      }),
    );
    // Chaque seconde : vitesses ajoutées au graphe ; sans mesure récente
    // (GPS perdu), « — » et rien d'ajouté.
    _horloge = Timer.periodic(const Duration(seconds: 1), (_) {
      final maintenant = DateTime.now();
      setState(() {
        for (final (f, h) in [
          (_reactif, _histReactif),
          (_stable, _histStable),
        ]) {
          final v = f.valeurA(maintenant).vitesseNoeuds;
          if (v != null) h.ajouter(maintenant, v);
        }
      });
    });
  }

  @override
  void dispose() {
    unawaited(widget.ecranAllume(false));
    if (_nuit) unawaited(barresSysteme(false));
    _horloge?.cancel();
    _abonnement?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final theme = Theme.of(context);
    final fond = _nuit ? Colors.black : theme.colorScheme.surface;
    final texte = _nuit ? rougeNuit : theme.colorScheme.onSurface;
    final maintenant = DateTime.now();
    final francais = l.localeName.startsWith('fr');
    String vitesseDe(FiltreVitesseRoute f) {
      final v = f.valeurA(maintenant).vitesseNoeuds;
      final t = v == null ? '—' : v.toStringAsFixed(1);
      return francais ? t.replaceAll('.', ',') : t;
    }

    String routeDe(FiltreVitesseRoute f) {
      final r = f.valeurA(maintenant).routeDegres;
      return r == null
          ? '—'
          : '${(r.round() % 360).toString().padLeft(3, '0')}°';
    }

    // Étiquette, filtre, suffixe des clés, historique, tracé du lissage
    // « Stable » en « Mixte » (pointillé, pointe bordée).
    final filtres = switch (_lissage) {
      Lissage.reactif => [('', _reactif, '', _histReactif, false)],
      Lissage.stable => [('', _stable, '', _histStable, false)],
      Lissage.mixte => [
        (l.smoothingReactive, _reactif, '-reactif', _histReactif, false),
        (l.smoothingStable, _stable, '-stable', _histStable, true),
      ],
    };
    final couleurs = _nuit
        ? CouleursVitesseCap.nuit(rougeNuit)
        : CouleursVitesseCap.jour;
    final paysage = MediaQuery.orientationOf(context) == Orientation.landscape;
    final moities = [
      Expanded(
        child: _Mesure(
          titre: l.speedLabel,
          unite: l.knotsUnit,
          couleur: texte,
          child: Stack(
            fit: StackFit.expand,
            children: [
              GrapheVitesse(
                historiques: [
                  for (final (_, _, _, h, pointille) in filtres) (h, pointille),
                ],
                maintenant: maintenant,
                couleurs: couleurs,
              ),
              // Chiffres au milieu du graphe, hors des graduations.
              Padding(
                padding: const EdgeInsets.only(right: 30, bottom: 20),
                child: Center(
                  child: FractionallySizedBox(
                    widthFactor: 0.9,
                    heightFactor: 0.8,
                    child: _Valeurs(
                      valeurs: [
                        for (final (etiquette, f, suffixe, _, _) in filtres)
                          (
                            etiquette,
                            vitesseDe(f),
                            Key('vitesse-valeur$suffixe'),
                          ),
                      ],
                      couleur: texte,
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
      if (paysage)
        VerticalDivider(color: texte.withValues(alpha: 0.4), width: 1)
      else
        Divider(color: texte.withValues(alpha: 0.4), height: 1),
      Expanded(
        child: _Mesure(
          titre: l.courseLabel,
          unite: '',
          couleur: texte,
          child: Center(
            child: Boussole(
              routes: [
                for (final (_, f, _, _, bordee) in filtres)
                  (f.valeurA(maintenant).routeDegres, bordee),
              ],
              couleurs: couleurs,
              nuit: _nuit,
              chiffre: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  for (final (etiquette, f, suffixe, _, _) in filtres) ...[
                    if (etiquette.isNotEmpty)
                      Text(
                        etiquette,
                        style: TextStyle(
                          color: couleurs.chiffre,
                          fontWeight: FontWeight.bold,
                          fontSize: 60,
                        ),
                      ),
                    Text(
                      routeDe(f),
                      key: Key('route-valeur$suffixe'),
                      style: _styleChiffre.copyWith(color: couleurs.chiffre),
                    ),
                  ],
                ],
              ),
            ),
          ),
        ),
      ),
    ];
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
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
              child: Row(
                children: [
                  Tooltip(
                    message: _nuit ? l.dayMode : l.nightMode,
                    child: FilledButton(
                      key: const Key('mode-nuit'),
                      style: FilledButton.styleFrom(
                        backgroundColor: rougeNuit,
                        foregroundColor: Colors.black,
                        shape: const CircleBorder(),
                        minimumSize: const Size(56, 56),
                        padding: EdgeInsets.zero,
                      ),
                      onPressed: () {
                        setState(() => _nuit = !_nuit);
                        unawaited(barresSysteme(_nuit));
                      },
                      child: Icon(
                        _nuit ? Icons.light_mode : Icons.dark_mode,
                        semanticLabel: _nuit ? l.dayMode : l.nightMode,
                      ),
                    ),
                  ),
                  const SizedBox(width: 12),
                  OutlinedButton(
                    key: const Key('lissage'),
                    style: OutlinedButton.styleFrom(
                      foregroundColor: _nuit ? rougeNuit : null,
                      backgroundColor: _nuit ? Colors.black : null,
                      side: _nuit ? const BorderSide(color: rougeNuit) : null,
                      minimumSize: const Size(0, 56),
                    ),
                    onPressed: () => setState(
                      () => _lissage = Lissage
                          .values[(_lissage.index + 1) % Lissage.values.length],
                    ),
                    child: Text(switch (_lissage) {
                      Lissage.reactif => l.smoothingReactive,
                      Lissage.stable => l.smoothingStable,
                      Lissage.mixte => l.smoothingMixed,
                    }),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: _nuit
                        ? OutlinedButton.icon(
                            key: const Key('retour-messages'),
                            style: OutlinedButton.styleFrom(
                              foregroundColor: rougeNuit,
                              backgroundColor: Colors.black,
                              side: const BorderSide(color: rougeNuit),
                              minimumSize: const Size.fromHeight(56),
                            ),
                            icon: const Icon(Icons.arrow_back),
                            label: Text(l.backToMessages),
                            onPressed: () => Navigator.of(context).pop(),
                          )
                        : FilledButton.icon(
                            key: const Key('retour-messages'),
                            style: FilledButton.styleFrom(
                              minimumSize: const Size.fromHeight(56),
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
enum Lissage { reactif, stable, mixte }

/// Style des gros chiffres, réduits ensuite pour tenir dans leur place.
const _styleChiffre = TextStyle(
  fontWeight: FontWeight.bold,
  fontSize: 200,
  fontFeatures: [FontFeature.tabularFigures()],
);

/// Une moitié de l'écran : intitulé, contenu (graphe et chiffres de la
/// vitesse, ou boussole de la route), unité.
class _Mesure extends StatelessWidget {
  const _Mesure({
    required this.titre,
    required this.unite,
    required this.couleur,
    required this.child,
  });

  final String titre;
  final String unite;
  final Color couleur;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final style = TextStyle(
      color: couleur,
      fontWeight: FontWeight.bold,
      fontSize: 22,
    );
    return Padding(
      padding: const EdgeInsets.all(12),
      child: Column(
        children: [
          Text(titre, style: style),
          const SizedBox(height: 4),
          Expanded(child: child),
          if (unite.isNotEmpty) Text(unite, style: style),
        ],
      ),
    );
  }
}

/// Valeur en très gros, ou deux valeurs côte à côte, chacune sous son
/// étiquette, en « Mixte » (D-329).
class _Valeurs extends StatelessWidget {
  const _Valeurs({required this.valeurs, required this.couleur});

  /// Étiquette (vide pour une valeur seule), valeur affichée, clé.
  final List<(String, String, Key)> valeurs;
  final Color couleur;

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
                      fontWeight: FontWeight.bold,
                      fontSize: 18,
                    ),
                  ),
                Expanded(
                  child: FittedBox(
                    fit: BoxFit.contain,
                    child: Text(
                      valeur,
                      key: cle,
                      style: _styleChiffre.copyWith(color: couleur),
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
