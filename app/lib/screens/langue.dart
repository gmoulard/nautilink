import 'package:flutter/material.dart';

import '../l10n/app_localizations.dart';
import '../reel/depot_reel.dart';
import '../theme.dart';

/// Langue de l'application quand l'utilisateur n'en a pas choisi : celle du
/// téléphone si c'est le français, l'espagnol, l'italien ou l'allemand,
/// l'anglais pour toute autre langue (RG-PRM-03, D-255, D-356).
String langueParDefaut(String? langueDuTelephone) =>
    const ['fr', 'es', 'it', 'de'].contains(langueDuTelephone)
    ? langueDuTelephone!
    : 'en';

/// Choix « Langue » de la vraie application (RG-PRM-03, D-255) : deux petits
/// drapeaux, français et anglais, celui de la langue affichée entouré. Un
/// seul réglage, gardé sur le téléphone et envoyé au compte une fois
/// connecté, proposé en dernier dans « Paramètres » et, sur l'écran de
/// connexion, sur la photo de la mer, à droite au-dessus de « Connexion ».
/// [compact] : drapeaux seuls, sur un fond clair (écran de connexion).
class ChoixLangue extends StatelessWidget {
  const ChoixLangue({super.key, required this.depot, this.compact = false});

  final DepotReel depot;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final active = Localizations.localeOf(context).languageCode;
    final drapeaux = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (final (code, drapeau, nom) in [
          ('fr', '🇫🇷', l.languageFrench),
          ('en', '🇬🇧', l.languageEnglish),
          // Nom de chaque langue écrit dans cette langue (D-356).
          ('es', '🇪🇸', 'Español'),
          ('it', '🇮🇹', 'Italiano'),
          ('de', '🇩🇪', 'Deutsch'),
        ])
          _Drapeau(
            key: Key('language-$code'),
            drapeau: drapeau,
            nom: nom,
            choisi: code == active,
            onTap: () => depot.choisirLangue(code, effective: code),
          ),
      ],
    );
    if (compact) {
      return DecoratedBox(
        decoration: BoxDecoration(
          color: NlColors.white.withValues(alpha: .8),
          borderRadius: BorderRadius.circular(999),
        ),
        child: Padding(padding: const EdgeInsets.all(2), child: drapeaux),
      );
    }
    return Row(
      children: [
        const Icon(Icons.language),
        const SizedBox(width: 12),
        Expanded(
          child: Text(
            l.settingsLanguage,
            style: Theme.of(context).textTheme.titleMedium,
          ),
        ),
        drapeaux,
      ],
    );
  }
}

/// Un drapeau à toucher (44 px au moins, RG-PRM-05), entouré quand c'est la
/// langue affichée.
class _Drapeau extends StatelessWidget {
  const _Drapeau({
    super.key,
    required this.drapeau,
    required this.nom,
    required this.choisi,
    required this.onTap,
  });

  final String drapeau;
  final String nom;
  final bool choisi;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      selected: choisi,
      label: nom,
      excludeSemantics: true,
      child: Tooltip(
        message: nom,
        child: InkResponse(
          onTap: onTap,
          radius: 24,
          child: Container(
            width: 44,
            height: 44,
            alignment: Alignment.center,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              border: Border.all(
                color: choisi ? NlColors.teal : Colors.transparent,
                width: 2.5,
              ),
            ),
            child: Text(drapeau, style: const TextStyle(fontSize: 22)),
          ),
        ),
      ),
    );
  }
}
