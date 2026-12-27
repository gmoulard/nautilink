import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_map/flutter_map.dart';

import '../l10n/app_localizations.dart';
import '../theme.dart';

/// Mode nuit commun à l'écran de navigation et à « Vitesse & cap »
/// (RG-NAV-46, D-344) : le même bouton sur les deux, le même choix, gardé
/// tant que l'application reste ouverte.
final modeNuit = ValueNotifier<bool>(false);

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

/// Affiche [child] avec le thème de nuit quand [modeNuit] est vrai. Le
/// [Theme] est toujours là : le changer ne perd pas l'état de l'écran.
class ThemeNuit extends StatelessWidget {
  const ThemeNuit({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) => ValueListenableBuilder<bool>(
    valueListenable: modeNuit,
    child: child,
    builder: (context, nuit, child) =>
        Theme(data: nuit ? themeNuit : Theme.of(context), child: child!),
  );
}

/// Bouton du mode nuit : rien que la lune (ou le soleil), sur fond blanc le
/// jour, noir la nuit.
class BoutonModeNuit extends StatelessWidget {
  const BoutonModeNuit({super.key, this.taille = 48});
  final double taille;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return ValueListenableBuilder<bool>(
      valueListenable: modeNuit,
      builder: (context, nuit, _) {
        final libelle = nuit ? l.dayMode : l.nightMode;
        return Tooltip(
          message: libelle,
          child: OutlinedButton(
            key: const Key('mode-nuit'),
            style: OutlinedButton.styleFrom(
              backgroundColor: nuit ? Colors.black : Colors.white,
              foregroundColor: nuit ? rougeNuit : NlColors.ink,
              side: BorderSide(color: nuit ? rougeNuit : NlColors.line),
              shape: const CircleBorder(),
              fixedSize: Size.square(taille),
              minimumSize: Size.square(taille),
              padding: EdgeInsets.zero,
            ),
            onPressed: () {
              modeNuit.value = !nuit;
              unawaited(barresSysteme(!nuit));
            },
            child: Icon(
              nuit ? Icons.light_mode : Icons.dark_mode,
              size: 24,
              semanticLabel: libelle,
            ),
          ),
        );
      },
    );
  }
}

/// Tuiles de nuit des cartes (RG-NAV-46) : les tuiles du fond et du balisage,
/// les mêmes que le jour (donc disponibles hors ligne), inversées et rougies ;
/// la transparence est gardée.
const filtreTuileNuit = ColorFilter.matrix(<double>[
  -0.191, -0.644, -0.065, 0, 229.5, //
  0, 0, 0, 0, 0, //
  0, 0, 0, 0, 0, //
  0, 0, 0, 1, 0, //
]);

/// `tileBuilder` des cartes : suit le bouton du mode nuit.
Widget tuileNuit(BuildContext context, Widget tuile, TileImage image) =>
    ValueListenableBuilder<bool>(
      valueListenable: modeNuit,
      child: tuile,
      builder: (context, nuit, child) => nuit
          ? ColorFiltered(colorFilter: filtreTuileNuit, child: child)
          : child!,
    );

/// Fond d'une carte là où aucune tuile n'est encore arrivée.
Color fondDeCarte() => modeNuit.value ? Colors.black : const Color(0xFFDCEFF8);
