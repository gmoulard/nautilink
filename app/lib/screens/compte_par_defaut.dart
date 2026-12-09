import 'package:flutter/material.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/api.dart';
import '../reel/depot_reel.dart';
import '../reel/identites.dart';
import '../theme.dart';
import 'connexion.dart';
import 'pied.dart';
import 'warning.dart';

/// Écrans et boîtes du compte par défaut, sans mot de passe (RG-CPT-18 à
/// RG-CPT-25, D-265, D-266).

DepotReel? _reel(BuildContext context) {
  final d = DepotScope.of(context);
  return d is DepotReel ? d : null;
}

/// Premier lancement (RG-CPT-18) : avertissement bêta à accepter, puis le
/// compte est créé d'office, sans écran de choix ; « Se connecter » mène à
/// la connexion pour qui a déjà un compte.
class PremierLancementScreen extends StatefulWidget {
  const PremierLancementScreen({super.key});

  @override
  State<PremierLancementScreen> createState() => _PremierLancementScreenState();
}

class _PremierLancementScreenState extends State<PremierLancementScreen> {
  bool _accepte = false;
  bool _occupe = false;
  String? _erreur;

  Future<void> _continuer() async {
    final l = AppLocalizations.of(context);
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      await _reel(context)!.creerCompteParDefaut();
      // Ouvert depuis l'écran de connexion : retour à l'accueil (D-279).
      if (mounted && Navigator.of(context).canPop()) {
        Navigator.of(context).popUntil((r) => r.isFirst);
      }
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return Scaffold(
      appBar: AppBar(
        title: Text(l.firstLaunchTitle),
        // « Se connecter » pour qui a déjà un compte (RG-CPT-18).
        actions: [
          TextButton(
            key: const Key('first-sign-in'),
            onPressed: _occupe
                ? null
                : () => Navigator.of(context).push(
                    MaterialPageRoute(builder: (_) => const ConnexionScreen()),
                  ),
            child: Text(l.signInLink),
          ),
        ],
      ),
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 680),
          child: ListView(
            padding: const EdgeInsets.all(20),
            children: [
              const WarningText(),
              CheckboxListTile(
                key: const Key('first-accept'),
                contentPadding: EdgeInsets.zero,
                value: _accepte,
                onChanged: (v) => setState(() => _accepte = v ?? false),
                title: Text(l.warningAccept),
                controlAffinity: ListTileControlAffinity.leading,
              ),
              if (_erreur != null) ...[
                Text(
                  _erreur!,
                  key: const Key('first-error'),
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
                const SizedBox(height: 8),
              ],
              FilledButton(
                key: const Key('first-continue'),
                // Le compte n'est pas créé sans l'acceptation (RG-CPT-06).
                onPressed: _accepte && !_occupe ? _continuer : null,
                child: Text(l.continueLabel),
              ),
              const PiedDePage(),
            ],
          ),
        ),
      ),
    );
  }
}

/// Bandeau « Compte sans mot de passe : perdu si vous changez de
/// téléphone. Protéger mon compte » de « Paramètres » (plus sur l'accueil,
/// D-283) (RG-CPT-22) ; rien pour un compte protégé.
class BandeauCompteParDefaut extends StatelessWidget {
  const BandeauCompteParDefaut({super.key});

  @override
  Widget build(BuildContext context) {
    final d = _reel(context);
    if (d == null || !d.compteParDefaut) return const SizedBox.shrink();
    final l = AppLocalizations.of(context);
    // RG-CPT-21 : limite des e-mails du jour atteinte, signalée à la place.
    final limite = d.profil?.emailsRestants == 0;
    // Texte sur toute la largeur, bouton dessous : le bandeau tient dans
    // un écran étroit sans couper les mots.
    return Material(
      key: Key(limite ? 'emails-limit-banner' : 'default-account-banner'),
      color: Theme.of(context).brightness == Brightness.dark
          ? NlColors.betaBgDark
          : NlColors.betaBg,
      borderRadius: BorderRadius.circular(16),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 8, 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Padding(
                  padding: EdgeInsets.only(top: 2),
                  child: Icon(Icons.lock_open, size: 20),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    limite
                        // Les SMS ne partent que du téléphone Android (RG-IOS-02).
                        ? d.canalSms.disponible
                              ? '${l.limitEmails(20)} ${l.limitEmailsSms}'
                              : l.limitEmails(20)
                        : l.defaultAccountBanner,
                  ),
                ),
              ],
            ),
            Align(
              alignment: Alignment.centerRight,
              child: TextButton(
                key: const Key('protect-account'),
                onPressed: d.compteEnAttente
                    ? null
                    : () => ouvrirProtection(context),
                child: Text(l.protectAccount),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

Future<void> ouvrirProtection(BuildContext context) =>
    Navigator.of(context)
        .push(MaterialPageRoute(builder: (_) => const ProtegerCompteScreen()));

/// Limite du compte par défaut atteinte (RG-CPT-21) : explication avec
/// « Protéger mon compte ».
Future<void> expliquerLimite(BuildContext context, String message) async {
  final l = AppLocalizations.of(context);
  final proteger = await showDialog<bool>(
    context: context,
    builder: (ctx) => AlertDialog(
      icon: const Icon(Icons.lock_open),
      content: Text(message, key: const Key('limit-message')),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(ctx, false),
          child: Text(l.cancel),
        ),
        FilledButton(
          onPressed: () => Navigator.pop(ctx, true),
          child: Text(l.protectAccount),
        ),
      ],
    ),
  );
  if (proteger == true && context.mounted) await ouvrirProtection(context);
}

/// Avant le premier envoi aux amis d'un compte par défaut sans nom
/// (RG-CPT-20) : nom obligatoire, téléphone facultatif. Rend vrai si l'envoi
/// peut continuer.
Future<bool> demanderNomSiBesoin(BuildContext context) async {
  final d = _reel(context);
  if (d == null || !d.nomADemander) return true;
  final ok = await showDialog<bool>(
    context: context,
    builder: (_) => const _DialogueNom(),
  );
  return ok == true;
}

class _DialogueNom extends StatefulWidget {
  const _DialogueNom();

  @override
  State<_DialogueNom> createState() => _DialogueNomState();
}

class _DialogueNomState extends State<_DialogueNom> {
  final _nom = TextEditingController();
  final _tel = TextEditingController();
  bool _occupe = false;
  String? _erreur;

  @override
  void dispose() {
    _nom.dispose();
    _tel.dispose();
    super.dispose();
  }

  Future<void> _valider() async {
    final l = AppLocalizations.of(context);
    if (_nom.text.trim().isEmpty) {
      setState(() => _erreur = l.fieldRequired);
      return;
    }
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      await _reel(context)!.nommerCompte(_nom.text, telephone: _tel.text);
      if (mounted) Navigator.pop(context, true);
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return AlertDialog(
      title: Text(l.nameRequiredTitle),
      scrollable: true,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(l.nameRequiredText),
          const SizedBox(height: 12),
          TextField(
            key: const Key('default-name'),
            controller: _nom,
            autofocus: true,
            autofillHints: const [AutofillHints.name],
            decoration: InputDecoration(labelText: l.name),
          ),
          const SizedBox(height: 8),
          TextField(
            key: const Key('default-phone'),
            controller: _tel,
            keyboardType: TextInputType.phone,
            autofillHints: const [AutofillHints.telephoneNumber],
            decoration: InputDecoration(labelText: l.phoneOptional),
          ),
          if (_erreur != null) ...[
            const SizedBox(height: 8),
            Text(
              _erreur!,
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
          ],
        ],
      ),
      actions: [
        TextButton(
          onPressed: _occupe ? null : () => Navigator.pop(context, false),
          child: Text(l.cancel),
        ),
        FilledButton(
          key: const Key('default-name-ok'),
          onPressed: _occupe ? null : _valider,
          child: Text(l.continueLabel),
        ),
      ],
    );
  }
}

/// « Protéger mon compte » (RG-CPT-22) : e-mail et mot de passe, ou Google
/// ou Apple ; le compte reste le même.
class ProtegerCompteScreen extends StatefulWidget {
  const ProtegerCompteScreen({super.key});

  @override
  State<ProtegerCompteScreen> createState() => _ProtegerCompteScreenState();
}

class _ProtegerCompteScreenState extends State<ProtegerCompteScreen> {
  static const identites = Identites();
  final _email = TextEditingController();
  final _mdp = TextEditingController();
  bool _occupe = false;
  String? _erreur;

  @override
  void dispose() {
    _email.dispose();
    _mdp.dispose();
    super.dispose();
  }

  Future<void> _proteger({String? fournisseur}) async {
    final l = AppLocalizations.of(context);
    final d = _reel(context)!;
    if (fournisseur == null) {
      if (_email.text.trim().isEmpty) {
        setState(() => _erreur = l.fieldRequired);
        return;
      }
      if (_mdp.text.length < 8) {
        setState(() => _erreur = l.passwordMin);
        return;
      }
    }
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      if (fournisseur == null) {
        await d.protegerCompte(email: _email.text, motDePasse: _mdp.text);
      } else {
        final jeton = fournisseur == 'google'
            ? await identites.jetonGoogle()
            : await identites.jetonApple();
        if (jeton == null) return; // abandon
        await d.protegerCompte(fournisseur: fournisseur, jetonIdentite: jeton);
      }
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            fournisseur == null ? l.protectDone : l.protectDoneProvider,
          ),
        ),
      );
      Navigator.of(context).pop();
    } on ErreurApi catch (e) {
      if (!mounted) return;
      setState(
        () => _erreur = e.code == 'email_deja_utilise_lien_envoye'
            ? l.protectEmailTaken
            : messageErreur(l, e),
      );
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.protectAccount)),
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 480),
          child: ListView(
            padding: const EdgeInsets.all(20),
            children: [
              Text(l.protectText),
              // Déjà un compte : connexion, puis fusion ou abandon du compte
              // sans mot de passe (RG-CPT-23, D-281).
              Align(
                alignment: Alignment.centerRight,
                child: TextButton(
                  key: const Key('protect-sign-in'),
                  onPressed: _occupe
                      ? null
                      : () => Navigator.of(context).push(
                          MaterialPageRoute(
                            builder: (_) => const ConnexionScreen(),
                          ),
                        ),
                  child: Text(l.signInLink),
                ),
              ),
              const SizedBox(height: 8),
              TextField(
                key: const Key('protect-email'),
                controller: _email,
                keyboardType: TextInputType.emailAddress,
                autocorrect: false,
                decoration: InputDecoration(
                  labelText: l.email,
                  border: const OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 12),
              TextField(
                key: const Key('protect-password'),
                controller: _mdp,
                obscureText: true,
                decoration: InputDecoration(
                  labelText: l.password,
                  helperText: l.passwordMin,
                  border: const OutlineInputBorder(),
                ),
              ),
              if (_erreur != null) ...[
                const SizedBox(height: 12),
                Text(
                  _erreur!,
                  key: const Key('protect-error'),
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ],
              const SizedBox(height: 16),
              FilledButton(
                key: const Key('protect-submit'),
                onPressed: _occupe ? null : () => _proteger(),
                child: Text(l.protectAccount),
              ),
              const Divider(height: 32),
              OutlinedButton.icon(
                onPressed: _occupe || !identites.google
                    ? null
                    : () => _proteger(fournisseur: 'google'),
                icon: const Icon(Icons.account_circle_outlined),
                label: Text(l.continueGoogle),
              ),
              if (identites.apple) ...[
                const SizedBox(height: 8),
                OutlinedButton.icon(
                  onPressed: _occupe
                      ? null
                      : () => _proteger(fournisseur: 'apple'),
                  icon: const Icon(Icons.apple),
                  label: Text(l.continueApple),
                ),
              ],
              const PiedDePage(),
            ],
          ),
        ),
      ),
    );
  }
}

/// Connexion à un autre compte sur un téléphone qui portait un compte par
/// défaut avec des données (RG-CPT-23) : fusionner ou abandonner, après un
/// avertissement.
Future<void> choisirAbsorptionSiBesoin(BuildContext context) async {
  final d = _reel(context);
  if (d == null || d.absorptionAChoisir == null) return;
  final l = AppLocalizations.of(context);
  while (d.absorptionAChoisir != null) {
    if (!context.mounted) return;
    final choix = await showDialog<String>(
      context: context,
      barrierDismissible: false,
      builder: (ctx) => AlertDialog(
        title: Text(l.absorbTitle),
        content: Text(l.absorbText),
        actions: [
          TextButton(
            key: const Key('absorb-abandon'),
            onPressed: () => Navigator.pop(ctx, 'abandonner'),
            child: Text(l.absorbAbandon),
          ),
          FilledButton(
            key: const Key('absorb-merge'),
            onPressed: () => Navigator.pop(ctx, 'fusionner'),
            child: Text(l.absorbMerge),
          ),
        ],
      ),
    );
    if (choix == null || !context.mounted) return;
    if (choix == 'abandonner') {
      final sur = await showDialog<bool>(
        context: context,
        builder: (ctx) => AlertDialog(
          content: Text(l.absorbAbandonWarning),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: Text(l.cancel),
            ),
            FilledButton(
              key: const Key('absorb-abandon-confirm'),
              style: FilledButton.styleFrom(backgroundColor: NlColors.alert),
              onPressed: () => Navigator.pop(ctx, true),
              child: Text(l.absorbAbandon),
            ),
          ],
        ),
      );
      if (sur != true) continue;
    }
    try {
      await d.choisirAbsorption(choix);
    } catch (e) {
      if (!context.mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(messageErreur(l, e))));
      return;
    }
  }
}
