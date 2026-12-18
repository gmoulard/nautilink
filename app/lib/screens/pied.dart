import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../data.dart';
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../theme.dart';
import 'memo.dart';
import 'warning.dart';

/// Pied de page de la vraie application (D-166) : intégré à la fin de la
/// page, après les boutons, et non plus fixé en bas de l'écran ; il porte le
/// lien vers le mémo sécurité en mer (RG-SOS-22) sur toutes les pages, dans
/// la ligne commune au Web (RG-WEB-24), puis le nom du navigateur.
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
            // RG-WEB-24, D-413 : la ligne du Web, « NautiLink · Version bêta ·
            // Mémo sécurité en mer · Confidentialité · Tous droits réservés ·
            // V<version>-<build>-<commit> », chaque élément sauf « Tous
            // droits réservés » étant un lien.
            LignePied(style: theme.textTheme.bodySmall?.copyWith(fontSize: 11)),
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

/// Ligne du pied de page (RG-WEB-24), la même que celle du Web.
class LignePied extends StatelessWidget {
  const LignePied({super.key, this.style});
  final TextStyle? style;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final lien = (style ?? const TextStyle()).copyWith(
      decoration: TextDecoration.underline,
    );
    void ouvrir(String u) =>
        launchUrl(Uri.parse(u), mode: LaunchMode.externalApplication);
    Widget a(String cle, String texte, VoidCallback f) => InkWell(
      key: Key(cle),
      onTap: f,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 4),
        child: Text(texte, style: lien),
      ),
    );
    Widget sep() => Text(' · ', style: style);
    final commit = buildCommit.length > 7
        ? buildCommit.substring(0, 7)
        : buildCommit;
    return Wrap(
      alignment: WrapAlignment.center,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        a('footer-site', l.appTitle, () => ouvrir(siteUrl)),
        sep(),
        a('footer-beta', l.betaBanner, () => ouvrirAvertissement(context)),
        sep(),
        // Mémo lisible hors connexion (RG-SOS-22).
        a('footer-memo', l.homeSecurityMemo, () => openSecurityMemo(context)),
        sep(),
        a('footer-privacy', l.footerPrivacy, () => ouvrir(privacyUrl)),
        sep(),
        Text(l.rightsReserved, style: style),
        sep(),
        if (buildVersion.isEmpty)
          Text(l.buildLocal, key: const Key('footer-version'), style: style)
        else ...[
          a(
            'footer-version',
            'V$buildVersion',
            () => ouvrir('$repositoryUrl/releases'),
          ),
          Text('-', style: style),
          a(
            'footer-build',
            buildNumber,
            () => ouvrir(
              buildExecution.isEmpty
                  ? '$repositoryUrl/actions'
                  : '$repositoryUrl/actions/runs/$buildExecution',
            ),
          ),
          Text('-', style: style),
          a(
            'footer-commit',
            commit,
            () => ouvrir('$repositoryUrl/commit/$buildCommit'),
          ),
        ],
      ],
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
