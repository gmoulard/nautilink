import 'package:flutter/foundation.dart' show kIsWeb;

import '../reel/tuiles_prechargement.dart' show taillesCacheCarteMo;

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:url_launcher/url_launcher.dart';

import '../data.dart';
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/api.dart' show ErreurApi, HorsConnexion;
import '../reel/depot_reel.dart';
import '../reel/exports.dart'
    show exporter, cheminExportDonnees, cheminExportTraces;
import '../reel/sms_navigation.dart';
import '../reel/unite_vitesse.dart';
import '../theme.dart';
import 'bateaux.dart';
import 'corbeille.dart';
import 'delai_gps_reglage.dart';
import 'home.dart' show forumUrl;
import 'compte_par_defaut.dart';
import 'meteo.dart';
import 'mon_compte.dart';
import 'pied.dart';
import 'reseau_reglages.dart';
import 'connexion.dart';
import 'langue.dart';
import 'memo.dart';

/// Écrans « Autres écrans » de l'application mobile (cahier des charges §5.5) :
/// contacts, paramètres généraux, historique des alertes SOS, assistance.
/// Les mêmes écrans servent à la démonstration (données d'exemple, rien
/// n'est envoyé) et à la vraie application (serveur, copie locale), par le
/// [Depot] ; ce qui n'existe que dans la vraie application (ajout, fiche du
/// contact, invitations, accès) n'est pas montré dans la démonstration.

/// Plateforme de la vraie application (`android`, `ios`, vide sur le Web).
String? _plateforme(Depot depot) =>
    depot is DepotReel ? depot.plateforme : null;

void _message(BuildContext context, String texte) =>
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(texte)));

Future<bool> _confirmer(BuildContext context, String texte) async {
  final l = AppLocalizations.of(context);
  final ok = await showDialog<bool>(
    context: context,
    builder: (ctx) => AlertDialog(
      content: Text(texte),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(ctx, false),
          child: Text(l.cancel),
        ),
        FilledButton(
          onPressed: () => Navigator.pop(ctx, true),
          child: Text(l.ok),
        ),
      ],
    ),
  );
  return ok == true;
}

/// État de l'invitation de l'ami [c] ; « Invitation non envoyée » tant que
/// son e-mail n'est pas parti (RG-NOT-08, D-209).
String etatInvitationLabel(AppLocalizations l, ContactNl c) =>
    switch (c.etatInvitation) {
      'envoyee' when c.invitationNonEnvoyee => l.invitationNotSent,
      final etat => _etatInvitation(l, etat),
    };

String _etatInvitation(AppLocalizations l, String etat) => switch (etat) {
  'envoyee' => l.invitationSent,
  'acceptee' => l.invitationAccepted,
  'annulee' => l.invitationCancelled,
  'expiree' => l.invitationExpired,
  _ => l.invitationNone,
};

/// « Renvoyer l'invitation » : tant que l'ami n'a pas de compte, pour une
/// invitation en attente ou expirée (RG-PAR-05, D-197).
bool peutRenvoyerInvitation(ContactNl c) =>
    c.utilisateurId == null &&
    (c.etatInvitation == 'envoyee' || c.etatInvitation == 'expiree');

/// Texte du SMS d'invitation (RG-PAR-11).
String texteSmsInvitation(String nom, String lien) =>
    '$nom vous invite à suivre ses navigations sur NautiLink : $lien';

/// Renvoie l'invitation de l'ami : par e-mail, le serveur l'envoie ; par
/// téléphone, SMS (automatique sur Android avec la permission, sinon
/// prérempli, copie au navigateur : RG-PAR-11, RG-SMS-08, RG-IOS-02) ; lien à
/// copier sans SMS possible (RG-PAR-04).
Future<void> renvoyerInvitation(
  BuildContext context,
  DepotReel depot,
  ContactNl c,
) async {
  final l = AppLocalizations.of(context);
  if (depot.horsConnexion) {
    _message(context, l.invitationResendOffline);
    return;
  }
  final InvitationNl i;
  try {
    i = await depot.compte.renvoyerInvitation(c.id);
  } catch (e) {
    if (context.mounted) _message(context, messageErreur(l, e));
    return;
  }
  await depot.actualiser();
  if (!context.mounted) return;
  if (i.canal == 'email') {
    _message(context, l.invitationEmailSent(i.email ?? c.email ?? ''));
    return;
  }
  final numero = i.telephone ?? c.telephone;
  if (depot.canalSms.disponible && numero != null) {
    final (issue, _) = await depot.sms.invitation(
      i.id,
      numero,
      texteSmsInvitation(depot.profil?.nom ?? '', i.lien),
      contactId: c.id,
    );
    if (issue == IssueSms.automatique && context.mounted) {
      _message(context, l.inviteSmsSent);
    }
    return;
  }
  await showDialog<void>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(l.invitationLink),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SelectableText(i.lien, key: const Key('invitation-link')),
          const SizedBox(height: 8),
          Text(l.invitationLinkHint),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () async {
            await Clipboard.setData(ClipboardData(text: i.lien));
            if (ctx.mounted) Navigator.pop(ctx);
          },
          child: Text(l.invitationCopyLink),
        ),
        TextButton(onPressed: () => Navigator.pop(ctx), child: Text(l.ok)),
      ],
    ),
  );
}

// ======================================================================
// Contacts
// ======================================================================

/// Contacts : une seule liste d'amis, sans case de rôle
/// (RG-CTC-01, RG-CTC-05) ; dans la vraie application, ajout, fiche du
/// contact, invitations et accès (RG-CTC-02, RG-CTC-04, RG-PAR-02 à RG-PAR-06),
/// copie locale utilisable hors connexion (RG-CTC-03, RG-COM-06).
class ContactsScreen extends StatelessWidget {
  const ContactsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final depot = DepotScope.of(context);
    final l = AppLocalizations.of(context);
    final demo = depot.demonstration;
    final refus = depot is DepotReel ? depot.compte.dernierRefus : null;
    final liste = ListView(
      padding: const EdgeInsets.all(16),
      physics: const AlwaysScrollableScrollPhysics(),
      children: [
        if (!demo && depot.horsConnexion)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: Text(
              l.contactsOffline,
              key: const Key('contacts-offline'),
              style: const TextStyle(fontWeight: FontWeight.w600),
            ),
          ),
        if (refus != null)
          Card(
            child: ListTile(
              leading: const Icon(Icons.error_outline),
              title: Text(l.contactRefused(refus)),
              trailing: IconButton(
                icon: const Icon(Icons.close),
                tooltip: l.ok,
                onPressed: () {
                  (depot as DepotReel).compte.dernierRefus = null;
                  depot.actualiser();
                },
              ),
            ),
          ),
        // D-176, D-187 : un seul type de contact, l'ami.
        Text(l.contactsFriends),
        const SizedBox(height: 12),
        for (final c in depot.contacts) _CarteContact(contact: c),
        if (!demo) ...[
          const SizedBox(height: 8),
          // D-266 : compte par défaut pas encore créé, ajout au retour du réseau.
          if (depot is DepotReel && depot.compteEnAttente)
            Text(l.addFriendOffline, key: const Key('contact-add-offline')),
          OutlinedButton.icon(
            key: const Key('contact-add'),
            icon: const Icon(Icons.person_add_alt),
            label: Text(l.contactAdd),
            onPressed: depot is DepotReel && depot.compteEnAttente
                ? null
                : () async {
                    // RG-CPT-21 : 2 amis au plus pour un compte par défaut.
                    if (depot is DepotReel &&
                        depot.compteParDefaut &&
                        depot.contacts.length >= 2) {
                      return expliquerLimite(context, l.limitFriends);
                    }
                    // RG-CPT-20 : nom demandé avant le premier envoi.
                    if (!await demanderNomSiBesoin(context)) return;
                    if (!context.mounted) return;
                    await Navigator.of(context).push(
                      MaterialPageRoute(builder: (_) => const ContactScreen()),
                    );
                  },
          ),
        ],
        const PiedDePage(),
      ],
    );
    return Scaffold(
      appBar: AppBar(title: Text(l.menuContacts)),
      body: demo
          ? liste
          : RefreshIndicator(onRefresh: depot.actualiser, child: liste),
    );
  }
}

class _CarteContact extends StatelessWidget {
  const _CarteContact({required this.contact});
  final ContactNl contact;

  @override
  Widget build(BuildContext context) {
    final depot = DepotScope.of(context);
    final l = AppLocalizations.of(context);
    final c = contact;
    final demo = depot.demonstration;
    final entete = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(c.nom, style: const TextStyle(fontWeight: FontWeight.w700)),
        Text([c.telephone, c.email].whereType<String>().join(' · ')),
        if (!demo)
          Text(
            etatInvitationLabel(l, c),
            key: Key('invitation-state-${c.id}'),
            style: Theme.of(context).textTheme.bodySmall,
          ),
        if (c.enAttente)
          Text(
            l.contactPending,
            style: Theme.of(context).textTheme.bodySmall
                ?.copyWith(fontStyle: FontStyle.italic),
          ),
      ],
    );
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (demo)
              entete
            else
              InkWell(
                key: Key('contact-${c.id}'),
                onTap: () => Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => ContactScreen(contactId: c.id),
                  ),
                ),
                child: Row(
                  children: [
                    Expanded(child: entete),
                    const Icon(Icons.chevron_right),
                  ],
                ),
              ),
            if (!demo && depot is DepotReel && peutRenvoyerInvitation(c))
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton.icon(
                  key: Key('invitation-resend-${c.id}'),
                  icon: const Icon(Icons.send_outlined),
                  label: Text(l.invitationResend),
                  onPressed: () => renvoyerInvitation(context, depot, c),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

typedef Perimetre = ({String perimetre, String? navigationId});

/// Choix du périmètre de l'accès : *navigateur* (toutes les navigations,
/// historique compris) ou *navigation* (une seule) (RG-PAR-02, RG-PAR-09).
Future<Perimetre?> choisirPerimetre(BuildContext context, {Perimetre? actuel}) {
  return showDialog<Perimetre>(
    context: context,
    builder: (ctx) => _DialoguePerimetre(actuel: actuel),
  );
}

class _DialoguePerimetre extends StatefulWidget {
  const _DialoguePerimetre({this.actuel});
  final Perimetre? actuel;

  @override
  State<_DialoguePerimetre> createState() => _DialoguePerimetreState();
}

class _DialoguePerimetreState extends State<_DialoguePerimetre> {
  late String? navigationId = widget.actuel?.navigationId;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final navigations = DepotScope.of(context).navigations
        .where((n) => !n.commeAmi)
        .toList();
    if (navigationId == null && navigations.isNotEmpty) {
      navigationId = navigations.first.id;
    }
    // D-215, D-221 : les deux portées en deux boutons, aux couleurs du thème
    // (D-207) ; pour une seule navigation, son choix au-dessus du bouton.
    void choisir(String p) => Navigator.pop(context, (
      perimetre: p,
      navigationId: p == 'navigation' ? navigationId : null,
    ));
    return AlertDialog(
      title: Text(l.scopeTitle),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          FilledButton(
            key: const Key('scope-navigateur'),
            onPressed: () => choisir('navigateur'),
            child: Text(l.scopeNavigator, textAlign: TextAlign.center),
          ),
          const SizedBox(height: 16),
          if (navigations.isEmpty)
            Text(l.scopeNoVoyage)
          else
            DropdownButtonFormField<String>(
              isExpanded: true,
              initialValue: navigationId,
              decoration: InputDecoration(labelText: l.scopeChooseVoyage),
              items: [
                for (final n in navigations)
                  DropdownMenuItem(
                    value: n.id,
                    child: Text(n.nom, overflow: TextOverflow.ellipsis),
                  ),
              ],
              onChanged: (v) => setState(() => navigationId = v),
            ),
          const SizedBox(height: 8),
          FilledButton(
            key: const Key('scope-navigation'),
            onPressed: navigations.isEmpty ? null : () => choisir('navigation'),
            child: Text(l.scopeVoyage, textAlign: TextAlign.center),
          ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(l.cancel),
        ),
      ],
    );
  }
}

/// Fiche d'un contact de la vraie application : ajout ([contactId] vide) ou
/// modification, cases, invitation, périmètre, retrait et suppression
/// (RG-CTC-01 à RG-CTC-05, RG-PAR-02 à RG-PAR-06).
class ContactScreen extends StatefulWidget {
  const ContactScreen({super.key, this.contactId});
  final String? contactId;

  @override
  State<ContactScreen> createState() => _ContactScreenState();
}

class _ContactScreenState extends State<ContactScreen> {
  final _nom = TextEditingController();
  final _tel = TextEditingController();
  final _email = TextEditingController();
  bool _rempli = false;
  String? _erreur;
  bool _occupe = false;

  /// Invitations et accès du contact, lus sur le serveur (Internet requis).
  List<InvitationNl>? _invitations;
  List<AccesNl>? _acces;
  String? _erreurEnLigne;

  /// Dernière invitation par téléphone : son lien est affiché (RG-PAR-04).
  InvitationNl? _lien;

  DepotReel get _depot => DepotScope.of(context) as DepotReel;

  ContactNl? get _contact {
    for (final c in _depot.contacts) {
      if (c.id == widget.contactId) return c;
    }
    return null;
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_rempli) return;
    _rempli = true;
    final c = _contact;
    if (c != null) {
      _nom.text = c.nom;
      _tel.text = c.telephone ?? '';
      _email.text = c.email ?? '';
      _lireEnLigne();
    }
  }

  @override
  void dispose() {
    _nom.dispose();
    _tel.dispose();
    _email.dispose();
    super.dispose();
  }

  Future<void> _lireEnLigne() async {
    final l = AppLocalizations.of(context);
    try {
      final i = await _depot.compte.invitations();
      final a = await _depot.compte.accesDonnes();
      if (!mounted) return;
      setState(() {
        _invitations = i;
        _acces = a;
        _erreurEnLigne = null;
      });
    } catch (e) {
      if (mounted) setState(() => _erreurEnLigne = messageErreur(l, e));
    }
  }

  String? _texte(TextEditingController c) =>
      c.text.trim().isEmpty ? null : c.text.trim();

  Future<void> _enregistrer() async {
    final l = AppLocalizations.of(context);
    final tel = _texte(_tel), email = _texte(_email);
    if (tel == null && email == null) {
      setState(() => _erreur = l.contactPhoneOrEmail);
      return;
    }
    final c = _contact;
    if (c == null) {
      // D-176 : l'ami est invité à suivre les navigations, avec le
      // périmètre choisi ; adresse non confirmée : pas d'invitation (RG-CPT-09).
      Perimetre? p;
      if (_depot.profil?.emailVerifie != false) {
        p = await choisirPerimetre(context);
        if (p == null) return;
      }
      await _depot.compte.ajouterContact(
        nom: _nom.text,
        telephone: tel,
        email: email,
        perimetre: p?.perimetre,
        navigationId: p?.navigationId,
      );
    } else {
      // Seuls les champs changés partent (RG-COM-04).
      final champs = <String, Object?>{
        if (_nom.text.trim() != c.nom) 'nom': _nom.text.trim(),
        if (tel != c.telephone) 'telephone': tel,
        if (email != c.email) 'email': email,
      };
      if (champs.isNotEmpty) await _depot.modifierContact(c.id, champs);
    }
    if (mounted) Navigator.of(context).pop();
  }

  Future<void> _enLigne(Future<void> Function() action) async {
    final l = AppLocalizations.of(context);
    setState(() => _occupe = true);
    try {
      await action();
      await _lireEnLigne();
    } catch (e) {
      if (mounted) _message(context, messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  Future<void> _inviter(ContactNl c, String canal, {Perimetre? p}) async {
    final l = AppLocalizations.of(context);
    if (_depot.horsConnexion && canal == 'telephone') {
      _message(context, l.smsInviteOffline);
      return;
    }
    final perimetre =
        p ??
        (c.perimetre == null
            ? await choisirPerimetre(context)
            : (perimetre: c.perimetre!, navigationId: c.navigationId));
    if (perimetre == null) return;
    await _enLigne(() async {
      final i = await _depot.compte.inviter(
        contactId: c.id,
        canal: canal,
        perimetre: perimetre.perimetre,
        navigationId: perimetre.navigationId,
      );
      if (!mounted) return;
      if (canal == 'email') {
        _message(context, l.invitationEmailSent(i.email ?? c.email ?? ''));
      } else {
        setState(() => _lien = i);
      }
    });
  }

  Future<void> _changerPerimetre(ContactNl c, InvitationNl? attente) async {
    final p = await choisirPerimetre(
      context,
      actuel: c.perimetre == null
          ? null
          : (perimetre: c.perimetre!, navigationId: c.navigationId),
    );
    if (p == null || !mounted) return;
    final acces = _accesDe(c);
    if (acces != null) {
      await _enLigne(
        () => _depot.compte.changerPerimetre(
          acces.id,
          p.perimetre,
          navigationId: p.navigationId,
        ),
      );
    } else {
      // Invitation pas encore acceptée : une nouvelle invitation, même canal,
      // remplace celle en attente.
      await _inviter(
        c,
        attente?.canal ?? (c.email != null ? 'email' : 'telephone'),
        p: p,
      );
    }
  }

  AccesNl? _accesDe(ContactNl c) {
    for (final a in _acces ?? const <AccesNl>[]) {
      if (c.utilisateurId != null && a.amiId == c.utilisateurId) return a;
    }
    return null;
  }

  /// Invitation par téléphone : SMS envoyé automatiquement sur Android avec
  /// la permission d'envoi de SMS, sinon prérempli (D-158), et prérempli sur
  /// iPhone (D-303), avec la copie au navigateur (RG-SMS-08).
  Future<void> _envoyerSms(ContactNl c, InvitationNl i) async {
    final l = AppLocalizations.of(context);
    final texte = texteSmsInvitation(_depot.profil?.nom ?? '', i.lien);
    final numero = i.telephone ?? c.telephone;
    if (numero == null) return;
    final (issue, _) = await _depot.sms.invitation(
      i.id,
      numero,
      texte,
      contactId: c.id,
    );
    if (issue == IssueSms.automatique && mounted) {
      _message(context, l.inviteSmsSent);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final c = _contact;
    final nouveau = widget.contactId == null;
    final verifie = _depot.profil?.emailVerifie != false;
    return Scaffold(
      appBar: AppBar(title: Text(nouveau ? l.contactAdd : (c?.nom ?? ''))),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          TextField(
            key: const Key('contact-name'),
            controller: _nom,
            decoration: InputDecoration(
              labelText: l.contactName,
              border: const OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            key: const Key('contact-phone'),
            controller: _tel,
            keyboardType: TextInputType.phone,
            onChanged: (_) => setState(() {}),
            decoration: InputDecoration(
              labelText: l.contactPhone,
              border: const OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            key: const Key('contact-email'),
            controller: _email,
            keyboardType: TextInputType.emailAddress,
            decoration: InputDecoration(
              labelText: l.contactEmail,
              border: const OutlineInputBorder(),
            ),
          ),
          // D-176 : pas de case de rôle : nom, téléphone,
          // e-mail, puis le périmètre à l'enregistrement.
          if (nouveau && !verifie)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                l.followerNeedsVerifiedEmail,
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ),
          if (_erreur != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: MessageErreur(_erreur!),
            ),
          const SizedBox(height: 12),
          FilledButton(
            key: const Key('contact-save'),
            onPressed: _enregistrer,
            child: Text(l.contactSave),
          ),
          if (c != null) ...[
            const SizedBox(height: 16),
            _CarteContact(contact: c),
            _invitationEtAcces(l, c),
            const SizedBox(height: 16),
            TextButton.icon(
              key: const Key('contact-delete'),
              icon: const Icon(Icons.delete_outline),
              label: Text(l.contactDelete),
              onPressed: () async {
                if (!await _confirmer(context, l.contactDeleteConfirm(c.nom))) {
                  return;
                }
                await _depot.compte.supprimerContact(c.id);
                if (context.mounted) Navigator.of(context).pop();
              },
            ),
          ],
          const PiedDePage(),
        ],
      ),
    );
  }

  Widget _invitationEtAcces(AppLocalizations l, ContactNl c) {
    InvitationNl? attente;
    for (final i in _invitations ?? const <InvitationNl>[]) {
      if (i.contactId == c.id && i.etat == 'envoyee') {
        attente = i;
        break;
      }
    }
    final acces = _accesDe(c);
    final avecSms = _plateforme(_depot) != null;
    final navigation = c.navigationId == null
        ? null
        : _depot.navigations.where((n) => n.id == c.navigationId).firstOrNull;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              etatInvitationLabel(l, c),
              key: const Key('invitation-state'),
              style: const TextStyle(fontWeight: FontWeight.w700),
            ),
            if (c.perimetre != null)
              Text(
                '${l.scopeTitle} : ${c.perimetre == 'navigation' ? '${l.scopeVoyage}${navigation == null ? '' : ' (${navigation.nom})'}' : l.scopeNavigator}',
              ),
            if (_erreurEnLigne != null) MessageErreur(_erreurEnLigne!),
            if (_occupe) const LinearProgressIndicator(),
            const SizedBox(height: 8),
            if (c.etatInvitation != 'acceptee') ...[
              if (c.email != null)
                OutlinedButton(
                  key: const Key('invite-email'),
                  onPressed: _occupe ? null : () => _inviter(c, 'email'),
                  child: Text(l.inviteByEmail),
                ),
              if (c.telephone != null)
                OutlinedButton(
                  key: const Key('invite-phone'),
                  onPressed: _occupe ? null : () => _inviter(c, 'telephone'),
                  child: Text(l.inviteByPhone),
                ),
            ],
            if (_lien != null) ...[
              const SizedBox(height: 8),
              Text(
                l.invitationLink,
                style: const TextStyle(fontWeight: FontWeight.w700),
              ),
              SelectableText(_lien!.lien, key: const Key('invitation-link')),
              Text(
                l.invitationLinkHint,
                style: Theme.of(context).textTheme.bodySmall,
              ),
              Wrap(
                spacing: 8,
                children: [
                  if (avecSms)
                    FilledButton.icon(
                      key: const Key('invitation-sms'),
                      icon: const Icon(Icons.sms_outlined),
                      label: Text(l.invitationSendSms),
                      onPressed: () => _envoyerSms(c, _lien!),
                    ),
                  OutlinedButton.icon(
                    icon: const Icon(Icons.copy),
                    label: Text(l.invitationCopyLink),
                    onPressed: () async {
                      await Clipboard.setData(ClipboardData(text: _lien!.lien));
                      if (mounted) _message(context, l.linkCopied);
                    },
                  ),
                ],
              ),
            ],
            if (attente != null)
              TextButton(
                key: const Key('invitation-cancel'),
                onPressed: _occupe
                    ? null
                    : () => _enLigne(
                        () => _depot.compte.annulerInvitation(attente!.id),
                      ),
                child: Text(l.invitationCancel),
              ),
            if (c.etatInvitation == 'acceptee' || attente != null)
              TextButton(
                key: const Key('scope-change'),
                onPressed: _occupe ? null : () => _changerPerimetre(c, attente),
                child: Text(l.scopeChange),
              ),
            if (acces != null)
              TextButton(
                key: const Key('follower-remove'),
                onPressed: _occupe
                    ? null
                    : () async {
                        if (!await _confirmer(
                          context,
                          l.followerRemoveConfirm(c.nom),
                        )) {
                          return;
                        }
                        await _enLigne(
                          () => _depot.compte.retirerAcces(acces.id),
                        );
                      },
                child: Text(l.followerRemove),
              ),
          ],
        ),
      ),
    );
  }
}

// ======================================================================
// Paramètres généraux
// ======================================================================

/// Types de SMS ordinaires, dans l'ordre de RG-SMS-02, avec leur clé de
/// `smsParType` (schéma `Parametres`).
const typesSms = [
  (SmsType.start, 'debut'),
  (SmsType.autoPosition, 'positionsAutomatiques'),
  (SmsType.manualPosition, 'positionsManuelles'),
  (SmsType.note, 'notes'),
  (SmsType.photo, 'photos'),
  (SmsType.voice, 'notesVocales'),
  (SmsType.incident, 'incidents'),
  (SmsType.end, 'fin'),
];

/// Paramètres généraux (RG-PRM-01, RG-PRM-02, RG-SMS-02), modifiés champ par
/// champ (RG-COM-04) ; synchronisés avec le Web dans la vraie application.
/// Vraie application (D-252) : une page à rubriques, « Mon compte » (l'ancien écran « Mon compte », D-239,
/// D-241), « Bateaux » (RG-BAT-01), « Navigation et SMS », « Météo »
/// (RG-NAV-45, D-346), « Unité de vitesse » (RG-NAV-47), « Quand je suis une navigation », « Fond d'écran » (RG-PRM-08), « Supprimer mon
/// compte » (RG-CPT-14), puis « Langue » en dernier (D-255).
class SettingsScreen extends StatelessWidget {
  const SettingsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final depot = DepotScope.of(context);
    final l = AppLocalizations.of(context);
    final demo = depot.demonstration;
    final theme = Theme.of(context);
    // Valeurs d'un nouveau compte tant que rien n'est reçu (RG-PRM-06).
    final p = depot.parametres ?? ParametresGeneraux.depuisJson(const {})!;
    // Démonstration seulement (D-342).
    final frequence = frequencies.contains(p.frequenceParDefaut)
        ? p.frequenceParDefaut
        : 30;
    final reel = depot is DepotReel ? depot : null;
    Widget titre(String texte, String cle) => Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Text(texte, key: Key(cle), style: theme.textTheme.titleMedium),
    );
    // Chaque rubrique dans son bloc, bien séparé des autres.
    Widget bloc(List<Widget> enfants) => Card(
      margin: const EdgeInsets.only(bottom: 16),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: enfants,
        ),
      ),
    );
    final rouge = theme.colorScheme.error;
    final navigationSms = <Widget>[
      if (reel != null) titre(l.settingsVoyageSms, 'settings-voyage-sms'),
      if (demo) ...[
        DropdownButtonFormField<int>(
          key: ValueKey('frequence-$frequence'),
          isExpanded: true,
          initialValue: frequence,
          decoration: InputDecoration(
            labelText: l.defaultFrequency,
            border: const OutlineInputBorder(),
          ),
          items: [
            for (final f in frequencies)
              DropdownMenuItem(value: f, child: Text(frequencyLabel(l, f))),
          ],
          onChanged: (v) {
            if (v == null) return;
            depot.modifierParametres({'frequenceParDefaut': v});
          },
        ),
        const SizedBox(height: 16),
      ],
      // Plus de fréquence par défaut dans la vraie application : 5 minutes
      // pour tous (RG-PRM-12, D-409).
      // iPhone : SMS préremplis, sans positions automatiques (RG-IOS-10,
      // D-303) ; aucun MMS nulle part (D-388).
      if (!demo && _plateforme(depot) == 'ios')
        Padding(
          padding: const EdgeInsets.only(bottom: 8),
          child: Text(l.settingsIphone, key: const Key('settings-iphone')),
        ),
      SwitchListTile(
        contentPadding: EdgeInsets.zero,
        title: Text(
          l.smsEnabled,
          style: const TextStyle(fontWeight: FontWeight.w700),
        ),
        value: p.smsActifs,
        onChanged: (v) => depot.modifierParametres({'smsActifs': v}),
      ),
      for (final (type, cle) in typesSms)
        // Positions automatiques : plus aucun SMS (RG-SMS-02, D-342).
        if (demo || type != SmsType.autoPosition)
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(smsTypeLabel(l, type)),
            value: p.smsParType[cle] ?? smsParDefaut(cle),
            onChanged: p.smsActifs
                ? (v) => depot.modifierParametres({
                    'smsParType': {cle: v},
                  })
                : null,
          ),
      const SizedBox(height: 8),
      Text(l.sosAlwaysSent),
    ];
    return Scaffold(
      appBar: AppBar(title: Text(l.menuSettings)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          // RG-CPT-22 : compte sans mot de passe, bloc à part en tête.
          if (reel != null && reel.compteParDefaut)
            const Padding(
              padding: EdgeInsets.only(bottom: 16),
              child: BandeauCompteParDefaut(),
            ),
          if (!demo)
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 0, 4, 16),
              child: Text(l.settingsSynced, style: theme.textTheme.bodySmall),
            ),
          if (reel != null && reel.profil != null)
            bloc([
              titre(l.menuAccount, 'settings-account'),
              RubriqueCompte(depot: reel),
              // RG-DON-02 : « Mes données », proposées au partage du
              // téléphone, comme sur l'Application web.
              const SizedBox(height: 12),
              titre(l.myDataTitle, 'settings-my-data'),
              Builder(
                builder: (ctx) => TextButton.icon(
                  key: const Key('export-my-data'),
                  icon: const Icon(Icons.download_outlined),
                  label: Text(l.myDataExportJson),
                  onPressed: () =>
                      exporter(ctx, reel, cheminExportDonnees, 'json'),
                ),
              ),
              Builder(
                builder: (ctx) => TextButton.icon(
                  key: const Key('export-my-tracks'),
                  icon: const Icon(Icons.route_outlined),
                  label: Text(l.myDataExportGpx),
                  onPressed: () =>
                      exporter(ctx, reel, cheminExportTraces, 'gpx'),
                ),
              ),
            ]),
          if (reel != null)
            bloc([
              titre(l.settingsBoats, 'settings-boats'),
              RubriqueBateaux(depot: reel),
            ]),
          // Ordre du 2026-12-18 (D-416) : Mon compte, Bateaux, Corbeille,
          // Forum, Notez NautiLink, puis le reste.
          if (reel != null)
            Card(
              margin: const EdgeInsets.only(bottom: 16),
              child: ListTile(
                key: const Key('settings-trash'),
                leading: const Icon(Icons.delete_outline),
                title: Text(l.trashTitle),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => CorbeilleScreen(depot: reel),
                  ),
                ),
              ),
            ),
          // RG-WEB-17, D-413 : « Forum » et « Notez NautiLink » ouvrent le
          // forum de l'Application web dans le navigateur Internet.
          Card(
            margin: const EdgeInsets.only(bottom: 16),
            child: Column(
              children: [
                ListTile(
                  key: const Key('settings-forum'),
                  leading: const Icon(Icons.forum_outlined),
                  title: Text(l.forumMenu),
                  trailing: const Icon(Icons.open_in_new),
                  onTap: () => launchUrl(
                    Uri.parse(forumUrl),
                    mode: LaunchMode.externalApplication,
                  ),
                ),
                ListTile(
                  key: const Key('settings-rate'),
                  leading: const Icon(Icons.star_outline),
                  title: Text(l.rateMenu),
                  trailing: const Icon(Icons.open_in_new),
                  onTap: () => launchUrl(
                    Uri.parse('$forumUrl#note'),
                    mode: LaunchMode.externalApplication,
                  ),
                ),
              ],
            ),
          ),
          bloc(navigationSms),
          if (reel != null) ...[
            // RG-NAV-45, D-346 : site ouvert par « Météo ».
            Card(
              margin: const EdgeInsets.only(bottom: 16),
              child: ListTile(
                key: const Key('settings-weather'),
                leading: const Icon(Icons.cloud_outlined),
                title: Text(l.weatherButton),
                subtitle: Text(l.weatherSettingHint),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => Navigator.of(
                  context,
                ).push(MaterialPageRoute(builder: (_) => const MeteoScreen())),
              ),
            ),
            // RG-NAV-47, D-368 : unité de « Vitesse & cap ».
            bloc([
              titre(l.speedUnitSetting, 'settings-speed-unit'),
              Text(l.speedUnitHint, style: theme.textTheme.bodySmall),
              const SizedBox(height: 12),
              DropdownButtonFormField<UniteVitesse>(
                key: const Key('speed-unit'),
                isExpanded: true,
                initialValue: reel.uniteVitesse,
                items: [
                  for (final u in UniteVitesse.values)
                    DropdownMenuItem(value: u, child: Text(u.nom(l.knotsUnit))),
                ],
                onChanged: (u) {
                  if (u != null) reel.choisirUniteVitesse(u);
                },
              ),
            ]),
            // RG-PRM-13, D-445 : taille du cache des fonds de carte.
            if (!kIsWeb)
              bloc([
                titre(l.mapCacheSetting, 'settings-map-cache'),
                Text(l.mapCacheHint, style: theme.textTheme.bodySmall),
                const SizedBox(height: 12),
                DropdownButtonFormField<int>(
                  key: const Key('map-cache'),
                  isExpanded: true,
                  initialValue: reel.cacheCarteMo,
                  items: [
                    for (final mo in {
                      ...taillesCacheCarteMo,
                      reel.cacheCarteMo,
                    }.toList()..sort())
                      DropdownMenuItem(
                        value: mo,
                        child: Text(l.mapCacheSize(mo)),
                      ),
                  ],
                  onChanged: (mo) {
                    if (mo != null) reel.choisirCacheCarteMo(mo);
                  },
                ),
              ]),
            // RG-PRM-14 : délai entre deux positions.
            bloc([
              ReglageDelaiGps(
                secondes: p.frequenceSecondes,
                choisir: (s) =>
                    depot.modifierParametres({'frequenceSecondes': s}),
              ),
            ]),
            // RG-PRM-10, D-379 : opérateur du téléphone, pour la couverture
            // du réseau mobile.
            if (reel.plateforme != null)
              bloc([ReglageReseauTelephone(depot: reel)]),
            // RG-NAV-77 : le petit personnage qui se balade sur les écrans.
            bloc([
              SwitchListTile(
                key: const Key('settings-mignon'),
                contentPadding: EdgeInsets.zero,
                title: Text(l.mignonSetting),
                subtitle: Text(l.mignonHint),
                value: p.mignon,
                onChanged: (v) => depot.modifierParametres({'mignon': v}),
              ),
            ]),
            // RG-NAV-90 : réglage gardé sur l'appareil.
            bloc([
              SwitchListTile(
                key: const Key('settings-compass'),
                contentPadding: EdgeInsets.zero,
                title: Text(l.compassSetting),
                subtitle: Text(l.compassHint),
                value: reel.capBoussole,
                onChanged: reel.choisirCapBoussole,
              ),
            ]),
            // RG-IOS-08, D-21dec26-12:33-725 : « Toujours » refusée ou
            // retirée, une ligne qui ouvre les réglages de l'iPhone.
            if (reel.reprise != null) ReglageToujours(depot: reel),
            // « Quand je suis une navigation » : e-mail du début et
            // notifications push (D-241, RG-IOS-06, RG-AND-08).
            if (reel.profil != null)
              bloc([
                titre(l.accountFollowTitle, 'settings-follow'),
                RubriqueSuivi(depot: reel),
              ]),
            bloc([FondEcranReglage(depot: reel)]),
            Card(
              margin: const EdgeInsets.only(bottom: 16),
              child: ListTile(
                key: const Key('account-delete'),
                leading: Icon(Icons.delete_forever_outlined, color: rouge),
                title: Text(l.deleteAccount),
                subtitle: Text(l.deleteAccountHint),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => const SupprimerCompteScreen(),
                  ),
                ),
              ),
            ),
            // RG-PRM-03 : « Langue » en dernier, deux drapeaux (D-255).
            bloc([
              ChoixLangue(key: const Key('settings-language'), depot: reel),
            ]),
          ],
          const PiedDePage(),
        ],
      ),
    );
  }
}

/// « Fond d'écran » des paramètres (RG-PRM-08) : explication du format,
/// « Choisir une image » dans la galerie, « Revenir à l'image par défaut ».
class FondEcranReglage extends StatefulWidget {
  const FondEcranReglage({super.key, required this.depot});
  final DepotReel depot;

  @override
  State<FondEcranReglage> createState() => _FondEcranReglageState();
}

class _FondEcranReglageState extends State<FondEcranReglage> {
  bool _occupe = false;
  String? _erreur;

  Future<void> _faire(Future<void> Function() action) async {
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    final l = AppLocalizations.of(context);
    try {
      await action();
    } on ErreurApi catch (e) {
      _erreur = e.message;
    } on HorsConnexion {
      _erreur = l.backgroundOffline;
    }
    if (mounted) setState(() => _occupe = false);
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return ValueListenableBuilder(
      valueListenable: widget.depot.fondEcran,
      builder: (context, perso, _) => Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            l.backgroundTitle,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: 4),
          Text(perso == null ? l.backgroundDefault : l.backgroundCustom),
          const SizedBox(height: 8),
          Text(
            l.backgroundFormat,
            key: const Key('fond-format'),
            style: Theme.of(context).textTheme.bodySmall,
          ),
          if (_erreur != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: MessageErreur(_erreur!, key: const Key('fond-erreur')),
            ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              FilledButton(
                key: const Key('fond-choisir'),
                onPressed: _occupe
                    ? null
                    : () => _faire(() async {
                        await widget.depot.poserFondEcran();
                      }),
                child: Text(
                  perso == null ? l.backgroundChoose : l.backgroundReplace,
                ),
              ),
              if (perso != null)
                OutlinedButton(
                  key: const Key('fond-retirer'),
                  onPressed: _occupe
                      ? null
                      : () => _faire(widget.depot.retirerFondEcran),
                  child: Text(l.backgroundReset),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

// ======================================================================
// Historique des alertes SOS
// ======================================================================

/// Historique des alertes SOS des bateaux du compte (RG-SOS-13) : date,
/// position transmise, statut des SMS par contact, e-mails (RG-SOS-12) ;
/// hors connexion, alertes du téléphone et dernier historique reçu (RG-COM-06).
class SosHistoryScreen extends StatefulWidget {
  const SosHistoryScreen({super.key});

  @override
  State<SosHistoryScreen> createState() => _SosHistoryScreenState();
}

class _SosHistoryScreenState extends State<SosHistoryScreen> {
  List<AlerteSosResume> _enAttente = const [];

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _lireEnAttente();
  }

  Future<void> _lireEnAttente() async {
    final depot = DepotScope.of(context);
    if (depot is! DepotReel) return;
    final l = await depot.compte.alertesEnAttente();
    if (mounted) setState(() => _enAttente = l);
  }

  @override
  Widget build(BuildContext context) {
    final depot = DepotScope.of(context);
    final l = AppLocalizations.of(context);
    final recues = {for (final a in depot.alertes) a.id};
    final alertes = [
      ..._enAttente.where((a) => !recues.contains(a.id)),
      ...depot.alertes,
    ]..sort((a, b) => b.heureDeclenchement.compareTo(a.heureDeclenchement));
    final bateaux = {for (final b in depot.bateaux) b.id: b.nom};
    final contacts = {for (final c in depot.contacts) c.id: c.nom};
    final actualise = depot.actualiseLe;
    return Scaffold(
      appBar: AppBar(title: Text(l.menuSosHistory)),
      body: RefreshIndicator(
        onRefresh: () async {
          await depot.actualiser();
          await _lireEnAttente();
        },
        child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(16),
          children: [
            if (depot.horsConnexion)
              Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: Text(
                  l.sosHistoryOffline(
                    actualise == null ? '—' : fmtDate(l, actualise),
                  ),
                  style: const TextStyle(fontWeight: FontWeight.w600),
                ),
              ),
            if (alertes.isEmpty) Text(l.sosHistoryEmpty),
            for (final a in alertes)
              Card(
                child: Padding(
                  padding: const EdgeInsets.all(12),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        l.sosAlertTitle(fmtDate(l, a.heureDeclenchement)),
                        style: TextStyle(
                          fontWeight: FontWeight.w700,
                          color: Theme.of(context).colorScheme.error,
                        ),
                      ),
                      Text(
                        [
                          bateaux[a.bateauId],
                          _position(l, a),
                        ].whereType<String>().join(' · '),
                      ),
                      if (a.problemeRencontre != null)
                        Text(l.sosHistoryProblem(a.problemeRencontre!)),
                      for (final s in a.sms)
                        Text(
                          '${s.statut == 'echec' ? '✗' : '✓'} '
                          '${contacts[s.contactId] ?? s.telephone} · '
                          '${_statutSms(l, s.statut)}',
                        ),
                      if (a.emailsEnvoyesA.isNotEmpty)
                        Text(
                          '✓ ${l.sosEmailsSent('${a.emailsEnvoyesA.length}')}',
                        ),
                      if (a.enAttente)
                        Text(
                          l.sosAlertPending,
                          style: const TextStyle(fontStyle: FontStyle.italic),
                        ),
                    ],
                  ),
                ),
              ),
            const PiedDePage(),
          ],
        ),
      ),
    );
  }

  String _position(AppLocalizations l, AlerteSosResume a) {
    final p = a.position;
    return switch (a.naturePosition) {
      'aucune' => l.sosPositionNone,
      _ when p == null => l.sosPositionNone,
      'derniere_connue' =>
        '${l.sosPositionLast} : ${Position(p.latitude, p.longitude, p.heureAcquisition).text}',
      _ => Position(p.latitude, p.longitude, p.heureAcquisition).text,
    };
  }

  String _statutSms(AppLocalizations l, String s) => switch (s) {
    'accepte_pour_envoi' => l.sosHistorySmsAccepted,
    'livraison_confirmee' => l.sosSmsDelivered,
    'echec' => l.sosSmsFailed,
    _ => l.sosSmsPending,
  };
}

// ======================================================================
// Assistance
// ======================================================================

/// Message à l'adresse publique de l'équipe (RG-COM-09, D-230).
const assistanceUrl = 'mailto:contact@nautilink.org';

/// Ouverture de l'application e-mail du téléphone ; remplacée dans les essais.
Future<bool> Function(Uri adresse) ouvrirAssistance = (adresse) =>
    launchUrl(adresse, mode: LaunchMode.externalApplication);

/// Assistance : contact de l'équipe NautiLink (D-230), avertissement bêta
/// consultable à tout moment, texte inclus dans l'application (RG-CPT-07),
/// mémo sécurité en mer (RG-SOS-22) ; hors connexion, contact impossible
/// (RG-COM-06).
class AssistanceScreen extends StatelessWidget {
  const AssistanceScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final depot = DepotScope.of(context);
    final l = AppLocalizations.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.menuAssistance)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(l.betaBanner, style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 12),
          Card(
            child: ListTile(
              key: const Key('assistance-write'),
              leading: const Icon(Icons.mail_outline),
              title: Text(l.assistanceWrite),
              subtitle: Text(l.assistanceWriteHint),
              trailing: const Icon(Icons.open_in_new),
              onTap: () {
                if (depot.horsConnexion) {
                  _message(context, l.assistanceOffline);
                  return;
                }
                ouvrirAssistance(Uri.parse(assistanceUrl));
              },
            ),
          ),
          Card(
            child: ListTile(
              key: const Key('assistance-warning'),
              leading: const Icon(Icons.info_outline),
              title: Text(l.assistanceWarning),
              trailing: const Icon(Icons.chevron_right),
              onTap: () => ouvrirAvertissement(context),
            ),
          ),
          Card(
            child: ListTile(
              leading: const Icon(Icons.health_and_safety_outlined),
              title: Text(l.homeSecurityMemo),
              subtitle: Text(l.assistanceMemoHint),
              trailing: const Icon(Icons.chevron_right),
              onTap: () => openSecurityMemo(context),
            ),
          ),
          // « Supprimer mon compte » (RG-CPT-14), vraie application seulement.
          if (depot is DepotReel)
            Card(
              child: ListTile(
                key: const Key('assistance-delete-account'),
                leading: Icon(
                  Icons.delete_forever_outlined,
                  color: Theme.of(context).colorScheme.error,
                ),
                title: Text(l.deleteAccount),
                subtitle: Text(l.deleteAccountHint),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => const SupprimerCompteScreen(),
                  ),
                ),
              ),
            ),
          const PiedDePage(),
        ],
      ),
    );
  }
}

/// « Supprimer mon compte » (RG-CPT-14, D-195) : ce qui est supprimé,
/// abonnement perdu, case à cocher, puis mot de passe ou, pour un compte sans
/// mot de passe, nouvelle connexion par Google ou par Apple. Supprimé : retour
/// à l'écran de connexion, données du téléphone effacées.
class SupprimerCompteScreen extends StatefulWidget {
  const SupprimerCompteScreen({super.key});

  @override
  State<SupprimerCompteScreen> createState() => _SupprimerCompteScreenState();
}

class _SupprimerCompteScreenState extends State<SupprimerCompteScreen> {
  final _mdp = TextEditingController();
  bool _coche = false;
  bool _occupe = false;
  String? _erreur;

  @override
  void dispose() {
    _mdp.dispose();
    super.dispose();
  }

  Future<void> _supprimer(DepotReel depot, {bool avecMdp = false}) async {
    final l = AppLocalizations.of(context);
    final messager = ScaffoldMessenger.of(context);
    final navigateur = Navigator.of(context);
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      // Mot de passe seulement pour un compte qui en a un ; Google, Apple
      // et compte par défaut : simple confirmation (RG-CPT-14, D-412).
      await depot.supprimerCompte(motDePasse: avecMdp ? _mdp.text : null);
      navigateur.popUntil((r) => r.isFirst);
      messager.showSnackBar(SnackBar(content: Text(l.deleteAccountDone)));
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final depot = DepotScope.of(context) as DepotReel;
    final avecMdp = depot.profil?.avecMotDePasse ?? true;
    final pret = _coche && !_occupe;
    final rouge = Theme.of(context).colorScheme.error;
    final style = FilledButton.styleFrom(backgroundColor: rouge);
    return Scaffold(
      appBar: AppBar(title: Text(l.deleteAccount)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(l.deleteAccountText),
          const SizedBox(height: 12),
          Text(
            l.deleteAccountSubscription,
            style: const TextStyle(fontWeight: FontWeight.w600),
          ),
          const SizedBox(height: 12),
          CheckboxListTile(
            key: const Key('delete-account-confirm'),
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            value: _coche,
            onChanged: _occupe
                ? null
                : (v) => setState(() => _coche = v ?? false),
            title: Text(l.deleteAccountConfirm),
          ),
          const SizedBox(height: 8),
          if (depot.profil?.parDefaut ?? false) ...[
            Text(l.deleteAccountDefault),
            const SizedBox(height: 16),
            FilledButton(
              key: const Key('delete-account-button'),
              style: style,
              onPressed: pret ? () => _supprimer(depot) : null,
              child: Text(l.deleteAccount),
            ),
          ] else if (avecMdp) ...[
            TextField(
              key: const Key('delete-account-password'),
              controller: _mdp,
              obscureText: true,
              autofillHints: const [AutofillHints.password],
              decoration: InputDecoration(labelText: l.deleteAccountPassword),
              onChanged: (_) => setState(() {}),
            ),
            const SizedBox(height: 16),
            FilledButton(
              key: const Key('delete-account-button'),
              style: style,
              onPressed: pret && _mdp.text.isNotEmpty
                  ? () => _supprimer(depot, avecMdp: true)
                  : null,
              child: Text(l.deleteAccount),
            ),
          ] else ...[
            Text(l.deleteAccountNoPassword),
            const SizedBox(height: 16),
            FilledButton(
              key: const Key('delete-account-button'),
              style: style,
              onPressed: pret ? () => _supprimer(depot) : null,
              child: Text(l.deleteAccount),
            ),
          ],
          if (_erreur != null) ...[
            const SizedBox(height: 12),
            MessageErreur(_erreur!),
          ],
          const PiedDePage(),
        ],
      ),
    );
  }
}

/// iPhone (RG-IOS-08, D-21dec26-12:33-725) : sans l'autorisation de
/// localisation « Toujours », une ligne le dit et ouvre les réglages du
/// téléphone ; rien ne s'affiche quand « Toujours » est donnée ou pas encore
/// demandée. Relue au retour dans l'application.
class ReglageToujours extends StatefulWidget {
  const ReglageToujours({super.key, required this.depot});

  final DepotReel depot;

  @override
  State<ReglageToujours> createState() => _ReglageToujoursState();
}

class _ReglageToujoursState extends State<ReglageToujours>
    with WidgetsBindingObserver {
  String? autorisation;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _lire();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState etat) {
    if (etat == AppLifecycleState.resumed) _lire();
  }

  Future<void> _lire() async {
    try {
      final a = await widget.depot.reprise!.autorisation();
      if (mounted) setState(() => autorisation = a);
    } catch (e) {
      debugPrint('Toujours : $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    final a = autorisation;
    // Demandée au premier démarrage : rien avant, rien si elle est donnée.
    if (a == null ||
        a == 'toujours' ||
        (a == 'inconnue' && !widget.depot.session.toujoursPropose)) {
      return const SizedBox.shrink();
    }
    final l = AppLocalizations.of(context);
    return Card(
      margin: const EdgeInsets.only(bottom: 16),
      child: ListTile(
        key: const Key('settings-always'),
        leading: const Icon(Icons.location_off_outlined),
        title: Text(l.alwaysRefused),
        trailing: const Icon(Icons.open_in_new),
        subtitle: Text(l.openPhoneSettings),
        onTap: () => widget.depot.reprise!.ouvrirReglages(),
      ),
    );
  }
}
