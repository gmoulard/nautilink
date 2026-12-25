import 'dart:async';

import 'package:flutter/material.dart';

import '../l10n/app_localizations.dart';
import '../reel/frequence_gps.dart';
import '../theme.dart' show rougeNuit;
import 'mode_nuit.dart';
import 'vitesse_cap.dart' show garderEcranAllume;

/// Un instrument de « Instruments » (RG-NAV-73) : son nom, de quoi le
/// construire (avec de quoi passer au suivant), et ses gestes.
class Instrument {
  const Instrument({
    required this.cle,
    required this.nom,
    required this.construire,
    this.bordSeulement = false,
    this.toucherSuivant = true,
  });

  /// Clé du contenu, pour les essais (`instrument-<cle>`).
  final String cle;
  final String Function(AppLocalizations) nom;

  /// Construit l'instrument ; [aller] passe à l'instrument suivant (1) ou
  /// précédent (−1).
  final Widget Function(BuildContext context, void Function(int pas) aller)
  construire;

  /// Seul un glissement parti du bord de l'écran change d'instrument : le
  /// doigt sert déjà à l'instrument (« Rose & courbes », qui gère lui-même
  /// sa rose, et « Carte »).
  final bool bordSeulement;

  /// Un toucher hors des boutons passe au suivant (carrousel).
  final bool toucherSuivant;
}

/// Dernier instrument regardé, gardé tant que l'application reste ouverte.
int dernierInstrument = 0;

/// Écran « Instruments » (RG-NAV-73, D-20dec26-17:58-54) : un instrument à
/// la fois, en boucle ; ligne du haut : retour, précédent, nom, suivant,
/// mode nuit ; glisser ou toucher passe d'un instrument à l'autre. L'écran
/// reste allumé tant qu'il est ouvert.
class InstrumentsScreen extends StatefulWidget {
  const InstrumentsScreen({
    super.key,
    required this.instruments,
    this.ecranAllume = garderEcranAllume,
  });

  final List<Instrument> instruments;
  final Future<void> Function(bool) ecranAllume;

  @override
  State<InstrumentsScreen> createState() => _InstrumentsScreenState();
}

class _InstrumentsScreenState extends State<InstrumentsScreen> {
  late int _index = dernierInstrument % widget.instruments.length;

  void _changerNuit() => setState(() {});

  @override
  void initState() {
    super.initState();
    ecransGpsRapides.value++; // RG-NAV-70
    modeNuit.addListener(_changerNuit);
    unawaited(widget.ecranAllume(true));
  }

  @override
  void dispose() {
    ecransGpsRapides.value--;
    modeNuit.removeListener(_changerNuit);
    unawaited(widget.ecranAllume(false));
    super.dispose();
  }

  void _aller(int pas) {
    final n = widget.instruments.length;
    setState(() => _index = ((_index + pas) % n + n) % n);
    dernierInstrument = _index;
  }

  /// Glissement vers la gauche : suivant ; vers la droite : précédent.
  void _glisser(DragEndDetails d) {
    final v = d.primaryVelocity ?? 0;
    if (v < -250) {
      _aller(1);
    } else if (v > 250) {
      _aller(-1);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final nuit = modeNuit.value;
    final instrument = widget.instruments[_index];
    final couleur = nuit ? rougeNuit : Theme.of(context).colorScheme.onSurface;
    Widget fleche(
      String cle,
      IconData icone,
      String aide,
      VoidCallback faire,
    ) => IconButton(
      key: Key(cle),
      tooltip: aide,
      iconSize: 32,
      color: couleur,
      icon: Icon(icone),
      onPressed: faire,
    );
    Widget bord() => GestureDetector(
      behavior: HitTestBehavior.translucent,
      onHorizontalDragEnd: _glisser,
      child: const SizedBox(width: 24),
    );
    return ThemeNuit(
      child: Scaffold(
        backgroundColor: nuit ? Colors.black : null,
        body: SafeArea(
          child: Column(
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(4, 4, 8, 4),
                child: Row(
                  children: [
                    fleche(
                      'instruments-retour',
                      Icons.arrow_back,
                      l.back,
                      () => Navigator.of(context).pop(),
                    ),
                    fleche(
                      'instrument-precedent',
                      Icons.chevron_left,
                      l.instrumentPrevious,
                      () => _aller(-1),
                    ),
                    // Nom entier, réduit quand la place manque (RG-NAV-73).
                    Expanded(
                      child: FittedBox(
                        fit: BoxFit.scaleDown,
                        child: Text(
                          instrument.nom(l),
                          key: const Key('instrument-nom'),
                          maxLines: 1,
                          style: TextStyle(
                            color: couleur,
                            fontSize: 20,
                            fontWeight: nuit
                                ? FontWeight.w400
                                : FontWeight.bold,
                          ),
                        ),
                      ),
                    ),
                    fleche(
                      'instrument-suivant',
                      Icons.chevron_right,
                      l.instrumentNext,
                      () => _aller(1),
                    ),
                    const SizedBox(width: 4),
                    const BoutonModeNuit(taille: 44),
                  ],
                ),
              ),
              Expanded(
                child: Stack(
                  children: [
                    Positioned.fill(
                      child: GestureDetector(
                        behavior: HitTestBehavior.opaque,
                        onTap:
                            instrument.toucherSuivant &&
                                !instrument.bordSeulement
                            ? () => _aller(1)
                            : null,
                        onHorizontalDragEnd: instrument.bordSeulement
                            ? null
                            : _glisser,
                        child: KeyedSubtree(
                          key: Key('instrument-${instrument.cle}'),
                          child: instrument.construire(context, _aller),
                        ),
                      ),
                    ),
                    if (instrument.bordSeulement) ...[
                      Positioned(left: 0, top: 0, bottom: 0, child: bord()),
                      Positioned(right: 0, top: 0, bottom: 0, child: bord()),
                    ],
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
