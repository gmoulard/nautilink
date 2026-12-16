import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../data.dart';
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../theme.dart';
import 'memo.dart';
import 'warning.dart';

/// Pied de page de la vraie application (Q-102) : intégré à la fin de la
/// page, après les boutons, et non plus fixé en bas de l'écran ; il porte le
/// lien vers le mémo sécurité en mer (RG-SOS-22) sur toutes les pages, puis
/// la ligne « Tous droits réservés · NautiLink · version » (D-128, D-149).
class PiedDePage extends StatelessWidget {
  const PiedDePage({super.key});

  @override
  Widget build(BuildContext context) {
    // La démonstration, figée (D-144), garde le pied de page fixé (AppFrame).
    if (!DepotScope.reel(context)) return const SizedBox.shrink();
    final l = AppLocalizations.of(context);
    final theme = Theme.of(context);
    final nom = DepotScope.of(context).profil?.nom.trim() ?? '';
    return SafeArea(
      top: false,
      child: Padding(
        padding: const EdgeInsets.only(top: 24, bottom: 4),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            // Vagues au-dessus du pied de page (D-157, §15).
            if (!estNuit(context)) const Vagues(),
            TextButton.icon(
              key: const Key('footer-memo'),
              icon: const Icon(Icons.health_and_safety_outlined),
              label: Text(l.homeSecurityMemo),
              onPressed: () => openSecurityMemo(context),
            ),
            // « Version bêta » vers l'avertissement, à la place du bandeau
            // (D-178, RG-CPT-07).
            BuildFooterLine(
              style: theme.textTheme.bodySmall?.copyWith(fontSize: 11),
              beta: () => ouvrirAvertissement(context),
            ),
            // Politique de confidentialité, section du site (D-195).
            InkWell(
              key: const Key('footer-privacy'),
              onTap: () => launchUrl(
                Uri.parse(privacyUrl),
                mode: LaunchMode.externalApplication,
              ),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 4),
                child: Text(
                  l.footerPrivacy,
                  style: theme.textTheme.bodySmall?.copyWith(
                    fontSize: 11,
                    decoration: TextDecoration.underline,
                  ),
                ),
              ),
            ),
            // Nom du navigateur, à la place de l'identifiant du compte
            // (D-287, qui remplace D-284) ; rien sans nom.
            if (nom.isNotEmpty)
              SelectableText(
                l.footerNavigator(nom),
                key: const Key('footer-navigator'),
                textAlign: TextAlign.center,
                style: theme.textTheme.bodySmall?.copyWith(fontSize: 11),
              ),
          ],
        ),
      ),
    );
  }
}

/// Avertissement bêta, consultable à tout moment (RG-CPT-07) : depuis le lien
/// « Version bêta » du pied de page et depuis l'assistance.
Future<void> ouvrirAvertissement(BuildContext context) {
  final l = AppLocalizations.of(context);
  return Navigator.of(context).push(
    MaterialPageRoute(
      builder: (_) => Scaffold(
        appBar: AppBar(title: Text(l.assistanceWarning)),
        body: const SingleChildScrollView(
          padding: EdgeInsets.all(20),
          child: Column(children: [WarningText(), PiedDePage()]),
        ),
      ),
    ),
  );
}

/// Page sans liste défilante (attente, message seul) : le contenu, centré,
/// puis le [PiedDePage] en fin de page.
class PageAvecPied extends StatelessWidget {
  const PageAvecPied({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, c) => SingleChildScrollView(
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: c.maxHeight),
          child: IntrinsicHeight(
            child: Column(
              children: [
                Expanded(child: Center(child: child)),
                const PiedDePage(),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
