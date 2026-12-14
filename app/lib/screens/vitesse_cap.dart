import 'dart:async';

import 'package:flutter/material.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/filtre_vitesse.dart';

/// Écran « Vitesse & cap » (RG-NAV-44, D-319) : la vitesse en nœuds sur une
/// moitié de l'écran, la route au fond en degrés sur l'autre, rafraîchies en
/// direct par le GPS et lissées par [FiltreVitesseRoute] (D-320, D-326). Un
/// petit bouton rouge passe en mode nuit (fond noir, gros chiffres rouges) et
/// revient au mode jour ; le bouton « Réactif » / « Stable » change le
/// lissage (D-326) ; « Retour aux messages »
/// ramène à l'écran de navigation. L'écran reste allumé tant qu'il est
/// ouvert (`wakelock_plus`).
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

/// Rouge du mode nuit : lisible dans le noir sans éblouir.
const rougeNuit = Color(0xFFE00000);

class _VitesseCapScreenState extends State<VitesseCapScreen> {
  StreamSubscription<MesureVitesse>? _abonnement;
  final _filtre = FiltreVitesseRoute();
  Timer? _horloge;
  bool _nuit = false;

  /// Lissage « Stable » choisi (sinon « Réactif », par défaut).
  bool get _stable => _filtre.tau == FiltreVitesseRoute.tauStable;

  @override
  void initState() {
    super.initState();
    unawaited(widget.ecranAllume(true));
    _abonnement = widget.positions.mesuresVitesse().listen(
      (m) => setState(() => _filtre.ajouter(m)),
    );
    // Chaque seconde : sans mesure récente (GPS perdu), « — ».
    _horloge = Timer.periodic(
      const Duration(seconds: 1),
      (_) => setState(() {}),
    );
  }

  @override
  void dispose() {
    unawaited(widget.ecranAllume(false));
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
    final valeur = _filtre.valeurA(DateTime.now());
    final v = valeur.vitesseNoeuds;
    final r = valeur.routeDegres;
    var vitesse = v == null ? '—' : v.toStringAsFixed(1);
    if (l.localeName.startsWith('fr')) vitesse = vitesse.replaceAll('.', ',');
    final route = r == null
        ? '—'
        : '${(r.round() % 360).toString().padLeft(3, '0')}°';
    final paysage = MediaQuery.orientationOf(context) == Orientation.landscape;
    final moities = [
      Expanded(
        child: _Mesure(
          cle: const Key('vitesse-valeur'),
          titre: l.speedLabel,
          valeur: vitesse,
          unite: l.knotsUnit,
          couleur: texte,
        ),
      ),
      if (paysage)
        VerticalDivider(color: texte.withValues(alpha: 0.4), width: 1)
      else
        Divider(color: texte.withValues(alpha: 0.4), height: 1),
      Expanded(
        child: _Mesure(
          cle: const Key('route-valeur'),
          titre: l.courseLabel,
          valeur: route,
          unite: '',
          couleur: texte,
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
                      onPressed: () => setState(() => _nuit = !_nuit),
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
                      side: _nuit ? const BorderSide(color: rougeNuit) : null,
                      minimumSize: const Size(0, 56),
                    ),
                    onPressed: () => setState(
                      () => _filtre.tau = _stable
                          ? FiltreVitesseRoute.tauReactif
                          : FiltreVitesseRoute.tauStable,
                    ),
                    child: Text(
                      _stable ? l.smoothingStable : l.smoothingReactive,
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: _nuit
                        ? OutlinedButton.icon(
                            key: const Key('retour-messages'),
                            style: OutlinedButton.styleFrom(
                              foregroundColor: rougeNuit,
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

/// Une moitié de l'écran : intitulé, valeur en très gros, unité.
class _Mesure extends StatelessWidget {
  const _Mesure({
    required this.cle,
    required this.titre,
    required this.valeur,
    required this.unite,
    required this.couleur,
  });

  final Key cle;
  final String titre;
  final String valeur;
  final String unite;
  final Color couleur;

  @override
  Widget build(BuildContext context) {
    final style = TextStyle(color: couleur, fontWeight: FontWeight.bold);
    return Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        children: [
          Text(titre, style: style.copyWith(fontSize: 22)),
          Expanded(
            child: FittedBox(
              fit: BoxFit.contain,
              child: Text(
                valeur,
                key: cle,
                style: style.copyWith(
                  fontSize: 200,
                  fontFeatures: const [FontFeature.tabularFigures()],
                ),
              ),
            ),
          ),
          if (unite.isNotEmpty)
            Text(unite, style: style.copyWith(fontSize: 22)),
        ],
      ),
    );
  }
}
