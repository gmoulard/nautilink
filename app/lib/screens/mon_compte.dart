import 'package:flutter/material.dart';

import '../l10n/app_localizations.dart';
import '../reel/depot_reel.dart';
import '../theme.dart';
import 'connexion.dart' show messageErreur;

/// Rubrique « Mon compte » de « Paramètres » (vraie application, D-252, qui
/// fusionne l'ancien écran « Mon compte » de D-239 et D-241) : adresse e-mail
/// (affichée, non modifiable par l'API), nom et téléphone (« Enregistrer »),
/// « Recevoir les SMS des navigations que je suis » et « Lien public pour mes
/// nouvelles navigations » (RG-PAR-15). « Langue » est en tête de
/// « Paramètres » ; « E-mail au début d'une navigation » et les notifications
/// sont sous « Quand je suis une navigation » ([RubriqueSuivi]).
class RubriqueCompte extends StatefulWidget {
  const RubriqueCompte({super.key, required this.depot});
  final DepotReel depot;

  @override
  State<RubriqueCompte> createState() => _RubriqueCompteState();
}

class _RubriqueCompteState extends State<RubriqueCompte> {
  final _nom = TextEditingController();
  final _telephone = TextEditingController();
  bool _nomLu = false;
  bool _occupe = false;
  String? _erreur;

  @override
  void dispose() {
    _nom.dispose();
    _telephone.dispose();
    super.dispose();
  }

  Future<void> _enregistrer(Map<String, Object?> champs) async {
    final l = AppLocalizations.of(context);
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      await widget.depot.modifierCompte(champs);
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final depot = widget.depot;
    final profil = depot.profil;
    if (profil == null) return const SizedBox.shrink();
    if (!_nomLu) {
      _nom.text = profil.nom;
      _telephone.text = profil.telephone ?? '';
      _nomLu = true;
    }
    final nom = _nom.text.trim();
    final tel = _telephone.text.trim();
    // Champs changés, envoyés par « Enregistrer » ; téléphone vide : retiré.
    final champs = <String, Object?>{
      if (nom != profil.nom) 'nom': nom,
      if (tel != (profil.telephone ?? ''))
        'telephone': tel.isEmpty ? null : tel,
    };
    final change = champs.isNotEmpty && nom.isNotEmpty;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        // RG-CPT-19 : libellé du compte par défaut, à citer à l'assistance.
        if (profil.parDefaut && profil.libelle != null)
          Text.rich(
            key: const Key('account-label'),
            TextSpan(
              children: [
                TextSpan(text: '${l.defaultAccountLabel} '),
                TextSpan(
                  text: profil.libelle,
                  style: const TextStyle(fontWeight: FontWeight.w700),
                ),
              ],
            ),
          )
        else
          Text.rich(
            key: const Key('account-email'),
            TextSpan(
              children: [
                TextSpan(text: '${l.accountEmail} '),
                TextSpan(
                  text: profil.email,
                  style: const TextStyle(fontWeight: FontWeight.w700),
                ),
                if (!profil.emailVerifie)
                  TextSpan(text: ' ${l.accountEmailNotVerified}'),
              ],
            ),
          ),
        const SizedBox(height: 16),
        TextField(
          key: const Key('account-name'),
          controller: _nom,
          maxLength: 100,
          autofillHints: const [AutofillHints.name],
          textCapitalization: TextCapitalization.words,
          decoration: InputDecoration(
            labelText: l.name,
            border: const OutlineInputBorder(),
          ),
          onChanged: (_) => setState(() {}),
        ),
        TextField(
          key: const Key('account-phone'),
          controller: _telephone,
          keyboardType: TextInputType.phone,
          autofillHints: const [AutofillHints.telephoneNumber],
          decoration: InputDecoration(
            labelText: l.phone,
            helperText: l.accountPhoneHint,
            helperMaxLines: 3,
            border: const OutlineInputBorder(),
          ),
          onChanged: (_) => setState(() {}),
        ),
        Align(
          alignment: Alignment.centerRight,
          child: FilledButton(
            key: const Key('account-save'),
            onPressed: change && !_occupe ? () => _enregistrer(champs) : null,
            child: Text(l.save),
          ),
        ),
        if (_erreur != null) ...[
          const SizedBox(height: 8),
          MessageErreur(_erreur!),
        ],
        SwitchListTile(
          key: const Key('account-receive-sms'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.accountReceiveSms),
          value: profil.recevoirSms,
          onChanged: (v) => _enregistrer({'recevoirSms': v}),
        ),
        // RG-PAR-15 : lien public des nouvelles navigations (D-233).
        SwitchListTile(
          key: const Key('lien-public'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.publicLinkSetting),
          subtitle: Text(l.publicLinkSettingHelp),
          value: profil.lienPublic,
          onChanged: (v) => depot.modifierLienPublic(v),
        ),
        // RG-PRM-11, D-382 : carte des trous de réseau.
        SwitchListTile(
          key: const Key('contribute-gaps'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.contributeGaps),
          subtitle: Text(l.contributeGapsHelp),
          value: profil.contribuerTrousReseau,
          onChanged: (v) => depot.modifierContribuerTrousReseau(v),
        ),
        // RG-NOT-12, D-440 : réabonnement, comme sur le Web.
        if (profil.desabonne) ...[
          const SizedBox(height: 8),
          Text(l.accountUnsubscribed),
          const SizedBox(height: 8),
          FilledButton(
            key: const Key('account-resubscribe'),
            onPressed: () => depot.reabonner(),
            child: Text(l.accountResubscribe),
          ),
        ],
      ],
    );
  }
}

/// « Quand je suis une navigation » de « Paramètres » (D-241, D-252) :
/// « E-mail au début d'une navigation » et notifications push par type, sauf
/// le SOS, toujours envoyé (RG-IOS-06, RG-AND-08, RG-NOT-04).
class RubriqueSuivi extends StatelessWidget {
  const RubriqueSuivi({super.key, required this.depot});
  final DepotReel depot;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final profil = depot.profil;
    if (profil == null) return const SizedBox.shrink();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(l.accountFollowHelp, style: Theme.of(context).textTheme.bodySmall),
        SwitchListTile(
          key: const Key('account-emails-start'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.accountEmailsStart),
          value: profil.emailsDebut,
          onChanged: (v) async {
            try {
              await depot.modifierCompte({'emailsDebut': v});
            } catch (e) {
              if (context.mounted) {
                ScaffoldMessenger.of(context)
                    .showSnackBar(SnackBar(content: Text(messageErreur(l, e))));
              }
            }
          },
        ),
        Text(l.pushTitle, style: Theme.of(context).textTheme.titleSmall),
        for (final (cle, titre) in [
          ('debut', l.pushStart),
          ('fin', l.pushEnd),
          ('photo', l.pushPhoto),
          // Plus de réglage « Position en retard » : l'alerte de retard
          // du serveur la remplace (RG-NOT-09, D-217, D-219).
        ])
          SwitchListTile(
            key: Key('push-$cle'),
            contentPadding: EdgeInsets.zero,
            title: Text(titre),
            value: profil.push[cle] ?? true,
            onChanged: (v) => depot.modifierPush({cle: v}),
          ),
        Text(l.pushSosAlways),
      ],
    );
  }
}
