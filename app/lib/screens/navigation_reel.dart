import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart' show LatLng;
import 'package:url_launcher/url_launcher.dart';

import '../data.dart';
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/api.dart';
import '../reel/conduite.dart';
import '../reel/depot_reel.dart';
import '../reel/file_attente.dart';
import '../reel/gps.dart';
import '../reel/medias.dart';
import '../reel/sms.dart';
import '../reel/sms_navigation.dart';
import '../reel/telephone.dart';
import '../theme.dart';
import 'bateaux.dart' show FicheBateauScreen;
import 'pied.dart';
import 'recapitulatif_reel.dart';
import 'compte_par_defaut.dart';
import 'connexion.dart';
import 'dashboard.dart' show SeaMap;
import 'home.dart';
import 'navigation.dart';
import 'suivi_reel.dart';

/// Écrans de la navigation de la vraie application (D-127) : mêmes écrans que
/// la démonstration (`navigation.dart`), branchés sur le serveur par
/// [ConduiteNavigation] et la file d'attente.

DepotReel _depot(BuildContext context) => DepotScope.of(context) as DepotReel;

/// Résultat de chaque circuit d'un envoi, affiché dans la fenêtre « OK »
/// (RG-COM-03) : serveur, puis SMS (Android seulement, RG-IOS-02).
List<String> lignesResultat(
  AppLocalizations l,
  EtatEnvoi etat, {
  (IssueSms, int)? sms,
}) => [
  if (etat.refuse)
    l.voyageRefused(
      etat.refus!.message.isEmpty ? l.errorGeneric : etat.refus!.message,
    )
  else
    etat.recu ? l.serverSent : l.serverQueued,
  if (sms != null) ?ligneSms(l, sms.$1, nombre: sms.$2),
];

/// Explication puis demande de l'autorisation d'envoi de SMS, au démarrage
/// d'une navigation et non au premier SOS (RG-AND-02, étude des
/// autorisations § 4), quand un ami a un numéro ou que des SMS de
/// positions automatiques sont prévus.
Future<void> demanderSms(
  BuildContext context,
  DepotReel depot, {
  required bool positionsAutomatiques,
}) async {
  final canal = depot.canalSms;
  if (!canal.disponible || await canal.autorise()) return;
  final utile =
      positionsAutomatiques ||
      depot.contacts.any((c) => c.telephone?.isNotEmpty ?? false);
  if (!utile || !context.mounted) return;
  final l = AppLocalizations.of(context);
  await showDialog<void>(
    context: context,
    builder: (ctx) => AlertDialog(
      icon: const Icon(Icons.sms_outlined, color: NlColors.teal, size: 36),
      title: Text(l.smsPermissionTitle),
      content: Text(l.smsPermissionExplain),
      actions: [
        TextButton(onPressed: () => Navigator.pop(ctx), child: Text(l.ok)),
      ],
    ),
  );
  await canal.demander();
}

/// Au premier démarrage d'une navigation sur Android : explication, réglages
/// de la marque du téléphone, puis demande d'exclusion de l'optimisation de
/// la batterie (RG-GPS-05) ; autorisation des notifications (Android 13 et
/// plus), sans laquelle la notification de la navigation n'apparaît pas.
Future<void> proposerBatterie(BuildContext context, DepotReel depot) async {
  final tel = depot.telephone;
  if (tel == null) return;
  try {
    if (!await tel.notificationsAutorisees()) await tel.demanderNotifications();
    if (depot.session.batterieProposee || await tel.batterieExclue()) return;
    final marque = marqueBatterie(await tel.fabricant());
    if (!context.mounted) return;
    final l = AppLocalizations.of(context);
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        icon: const Icon(Icons.battery_alert, color: NlColors.teal, size: 36),
        title: Text(l.batteryTitle),
        content: Text(
          '${l.batteryExplain}\n\n${switch (marque) {
            'samsung' => l.batterySamsung,
            'xiaomi' => l.batteryXiaomi,
            _ => l.batteryOther,
          }}',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(l.later),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(l.batteryOpen),
          ),
        ],
      ),
    );
    await depot.session.proposerBatterie();
    if (ok == true) await tel.demanderExclusionBatterie();
  } catch (e) {
    debugPrint('Batterie : $e');
  }
}

// ---------------------------------------------------------------- démarrage

/// « Démarrer navigation » de la vraie application : rappel avant la première
/// navigation sur ce téléphone (RG-NAV-23), puis écran de démarrage.
Future<void> openStartReel(BuildContext context) async {
  final depot = _depot(context);
  final l = AppLocalizations.of(context);
  if (!depot.session.rappelPremiereNavigationVu) {
    final ok = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (ctx) => AlertDialog(
        title: Text(l.firstVoyageTitle),
        content: Text(l.firstVoyageText),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(l.cancel),
          ),
          FilledButton(
            style: FilledButton.styleFrom(minimumSize: const Size(120, 44)),
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(l.understood),
          ),
        ],
      ),
    );
    if (ok != true) return;
    await depot.session.voirRappelPremiereNavigation();
  }
  var bateaux = await depot.bateauxPourDemarrer();
  if (!context.mounted) return;
  if (bateaux.isEmpty) {
    // Compte sans bateau : directement la création de la fiche du bateau,
    // puis l'écran de démarrage une fois le bateau créé (RG-NAV-34, D-262).
    await Navigator.of(context).push(
      MaterialPageRoute(
        builder: (_) =>
            FicheBateauScreen(depot: depot, fermerApresCreation: true),
      ),
    );
    if (!context.mounted) return;
    bateaux = await depot.bateauxPourDemarrer();
    if (!context.mounted || bateaux.isEmpty) return;
  }
  await Navigator.of(
    context,
  ).push(MaterialPageRoute(builder: (_) => StartReelScreen(bateaux: bateaux)));
}

/// Écran de démarrage (cahier des charges §5.3) de la vraie application.
/// Fond des cartes d'alerte, lisible en thème clair comme en sombre.
Color _fondAlerte(BuildContext context) =>
    Theme.of(context).brightness == Brightness.dark
    ? NlColors.betaBgDark
    : const Color(0xFFFBE9E9);

/// Plafond du nombre de personnes à bord (RG-NAV-27, D-217).
const maxPersonnesABord = 100;

class StartReelScreen extends StatefulWidget {
  const StartReelScreen({super.key, required this.bateaux});
  final List<BateauNl> bateaux;

  @override
  State<StartReelScreen> createState() => _StartReelScreenState();
}

class _StartReelScreenState extends State<StartReelScreen> {
  int bateau = 0;
  int? frequence;
  int? personnes;

  /// Personnes cochées « E-mail » (alertes du serveur : e-mails et
  /// notifications) et « SMS » (SMS du téléphone), toutes cochées au départ
  /// (RG-NAV-25, Q-102).
  Set<String>? alertees;
  Set<String>? alerteesSms;

  /// Personnes cochées « Alerte seulement », toutes au départ : pas de
  /// positions automatiques (RG-NAV-25, D-210).
  Set<String>? seulement;
  Map<String, bool>? smsParType;
  bool? smsActifs;
  bool envoi = false;
  final destination = TextEditingController();

  /// Personnes ajoutées par « Ajouter une personne » (RG-NAV-26) : nouveaux
  /// contacts, cochés, enregistrés au démarrage avec le périmètre choisi
  /// (RG-PAR-02) ; « Cette navigation seulement » vise la navigation qui
  /// démarre.
  final nouvelles = <({String id, Contact c, String perimetre})>[];

  /// Destination choisie sur une carte (RG-NAV-04).
  PositionGps? destinationPoint;

  /// Permission d'envoi de SMS (D-91 : sans elle, l'écran de démarrage dit
  /// que les positions automatiques partent au serveur seulement).
  bool? smsAutorise;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      final canal = _depot(context).canalSms;
      if (!canal.disponible) return;
      final ok = await canal.autorise();
      if (mounted) setState(() => smsAutorise = ok);
    });
  }

  @override
  void dispose() {
    destination.dispose();
    super.dispose();
  }

  /// Personnes alertées : tous les amis (RG-NAV-25, D-176).
  List<ContactNl> _alertables(Depot d) => d.contacts.toList();

  /// « E-mail » possible : adresse connue ou compte de l'ami (notifications).
  static bool _emailPossible(ContactNl c) =>
      (c.email?.trim().isNotEmpty ?? false) || c.utilisateurId != null;

  /// « SMS » possible : numéro connu (RG-SMS-01, RG-SOS-05).
  static bool _smsPossible(ContactNl c) =>
      c.telephone?.trim().isNotEmpty ?? false;

  /// Paramètres de cette navigation seulement (RG-NAV-06) : copie des
  /// paramètres généraux, modifiée par « Paramètres de cette navigation ».
  ParametresGeneraux? _parametres(Depot d) {
    final p = d.parametres;
    if (p == null && smsActifs == null) return null;
    return ParametresGeneraux(
      smsActifs: smsActifs ?? p?.smsActifs ?? true,
      smsParType: {...?p?.smsParType, ...?smsParType},
      photoEnMms: p?.photoEnMms ?? false,
      frequenceParDefaut: p?.frequenceParDefaut ?? 30,
    );
  }

  static const _typesSms = {
    'debut': SmsType.start,
    'positionsAutomatiques': SmsType.autoPosition,
    'positionsManuelles': SmsType.manualPosition,
    'notes': SmsType.note,
    'photos': SmsType.photo,
    'notesVocales': SmsType.voice,
    'incidents': SmsType.incident,
    'fin': SmsType.end,
  };

  Future<void> _reglages(Depot d) async {
    final l = AppLocalizations.of(context);
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setSheet) {
          final p = _parametres(d);
          final actifs = p?.smsActifs ?? true;
          void changer(void Function() f) {
            setState(f);
            setSheet(() {});
          }

          return SafeArea(
            child: SingleChildScrollView(
              child: Column(
                children: [
                  SwitchListTile(
                    title: Text(
                      l.smsEnabled,
                      style: const TextStyle(fontWeight: FontWeight.w700),
                    ),
                    value: actifs,
                    onChanged: (v) => changer(() => smsActifs = v),
                  ),
                  for (final e in _typesSms.entries)
                    SwitchListTile(
                      title: Text(smsTypeLabel(l, e.value)),
                      value: p?.smsParType[e.key] ?? true,
                      onChanged: actifs
                          ? (v) => changer(() => (smsParType ??= {})[e.key] = v)
                          : null,
                    ),
                  Padding(
                    padding: const EdgeInsets.all(16),
                    child: Text(l.sosAlwaysSent),
                  ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }

  /// Explication avant la demande d'autorisation de localisation (RG-AND-02).
  Future<void> _expliquerPosition() async {
    final l = AppLocalizations.of(context);
    final gps = _depot(context).positions;
    if (gps is! GpsTelephone || await gps.autorisee() || !mounted) return;
    await showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        icon: const Icon(Icons.my_location, color: NlColors.teal, size: 36),
        title: Text(l.locationTitle),
        content: Text(l.locationExplain),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: Text(l.ok)),
        ],
      ),
    );
  }

  /// « Ajouter une personne » (RG-NAV-26) : nom, téléphone ou e-mail, puis
  /// ce que l'ami verra (RG-PAR-02).
  Future<void> _ajouterPersonne() async {
    final l = AppLocalizations.of(context);
    final c = await Navigator.of(
      context,
    ).push<Contact>(MaterialPageRoute(builder: (_) => const AddPersonScreen()));
    if (c == null || !mounted) return;
    // D-215 : les deux portées en deux boutons, aux couleurs du thème (D-207).
    final perimetre = await showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(l.scopeTitle),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            FilledButton(
              key: const Key('add-scope-voyage'),
              onPressed: () => Navigator.pop(ctx, 'navigation'),
              child: Text(l.scopeThisVoyage, textAlign: TextAlign.center),
            ),
            const SizedBox(height: 12),
            FilledButton(
              key: const Key('add-scope-navigator'),
              onPressed: () => Navigator.pop(ctx, 'navigateur'),
              child: Text(l.scopeNavigator, textAlign: TextAlign.center),
            ),
          ],
        ),
      ),
    );
    if (perimetre == null || !mounted) return;
    final id = _depot(context).file.nouvelId();
    setState(() {
      nouvelles.add((id: id, c: c, perimetre: perimetre));
      seulement!.add(id);
      if (c.email?.trim().isNotEmpty ?? false) alertees!.add(id);
      if (c.phone?.trim().isNotEmpty ?? false) alerteesSms!.add(id);
    });
  }

  /// Nouveaux amis enregistrés une fois la navigation démarrée, invités avec
  /// le périmètre choisi (RG-CTC-01, RG-CTC-04, D-176).
  Future<void> _enregistrerNouvelles(
    DepotReel depot,
    String navigationId,
  ) async {
    for (final x in nouvelles) {
      await depot.compte.ajouterContact(
        id: x.id,
        nom: x.c.name,
        telephone: x.c.phone,
        email: x.c.email,
        perimetre: x.perimetre,
        navigationId: navigationId,
      );
    }
  }

  Future<void> _demarrer() async {
    final depot = _depot(context);
    final l = AppLocalizations.of(context);
    // RG-CPT-20 : compte par défaut sans nom, nom demandé avant le premier
    // envoi aux amis.
    if (!await demanderNomSiBesoin(context)) return;
    if (!mounted) return;
    setState(() => envoi = true);
    try {
      await _expliquerPosition();
      if (!mounted) return;
      final p = _parametres(depot);
      await demanderSms(
        context,
        depot,
        positionsAutomatiques:
            (p?.smsActifs ?? true) &&
            p?.smsParType['positionsAutomatiques'] != false,
      );
      if (!mounted) return;
      await proposerBatterie(context, depot);
      final n = await depot.demarrer(
        bateau: widget.bateaux[bateau],
        frequenceMinutes: frequence!,
        personnesABord: personnes!,
        personnesAlertees: alertees!.toList(),
        personnesSms: depot.canalSms.disponible ? alerteesSms!.toList() : null,
        alerteSeulement: seulement!.toList(),
        casesAmis: NavigationLocale.cases(
          [
            for (final c in _alertables(depot)) c.id,
            for (final x in nouvelles) x.id,
          ],
          email: alertees!,
          sms: depot.canalSms.disponible ? alerteesSms! : null,
          seulement: seulement!,
        ),
        destination: destination.text,
        destinationPosition: destinationPoint,
        parametres: _parametres(depot),
      );
      if (!mounted) return;
      await _enregistrerNouvelles(depot, n.id);
      final etat = await depot.file.etat('demarrage:${n.id}');
      // Lien public donné par le serveur, pour le SMS de début (D-247).
      if (etat.recu) await depot.relireLienPublic();
      // SMS de début, prérempli (RG-NAV-08, RG-SMS-03).
      final sms = depot.canalSms.disponible
          ? await depot.sms.ordinaire(
              n,
              'debut',
              defaut: depot.parametres,
              position: n.journal.firstOrNull?.position,
            )
          : null;
      // SMS météo du début, aux mêmes destinataires, dès que la météo du
      // départ est relevée (RG-SMS-10).
      if (depot.canalSms.disponible) {
        await depot.smsMeteo.attendre(
          n,
          depot.sms.destinataires(n, 'debut', depot.parametres),
        );
        unawaited(depot.smsMeteo.verifier());
      }
      if (!mounted) return;
      await Navigator.of(context).pushReplacement(
        MaterialPageRoute(
          builder: (_) => NavigationReelScreen(
            resultat: (l.voyageStarted, lignesResultat(l, etat, sms: sms)),
          ),
        ),
      );
    } on RefusDemarrage catch (r) {
      if (mounted) await _refus(r);
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(messageErreur(l, e))));
    } finally {
      if (mounted) setState(() => envoi = false);
    }
  }

  /// Démarrage refusé : quota épuisé (RG-ECO-04, avec l'heure du retour des
  /// minutes et l'abonnement) ou message du serveur.
  Future<void> _refus(RefusDemarrage r) {
    final l = AppLocalizations.of(context);
    final quand = r.disponibleLe;
    final texte = r.quotaEpuise
        ? (quand == null
              ? l.startQuotaExhaustedNoDate
              : l.startQuotaExhausted(fmtDate(l, quand.toLocal())))
        : (r.erreur?.message.isNotEmpty == true
              ? r.erreur!.message
              : l.errorGeneric);
    return showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(l.startRefused),
        content: Text(texte, key: const Key('start-refused')),
        actions: [
          if (r.quotaEpuise)
            TextButton(
              onPressed: () {
                Navigator.pop(ctx);
                Navigator.of(
                  context,
                ).push(MaterialPageRoute(builder: (_) => const QuotaScreen()));
              },
              child: Text(l.menuQuota),
            ),
          TextButton(onPressed: () => Navigator.pop(ctx), child: Text(l.ok)),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final depot = _depot(context);
    final l = AppLocalizations.of(context);
    final alertables = _alertables(depot);
    frequence ??= depot.parametres?.frequenceParDefaut ?? 30;
    if (!frequencies.contains(frequence)) frequence = 30;
    personnes ??= depot.session.dernierNombrePersonnes
        .clamp(1, maxPersonnesABord)
        .toInt();
    final smsCircuit = depot.canalSms.disponible;
    alertees ??= {
      for (final c in alertables)
        if (_emailPossible(c)) c.id,
    };
    alerteesSms ??= {
      for (final c in alertables)
        if (_smsPossible(c)) c.id,
    };
    seulement ??= {for (final c in alertables) c.id};
    // RG-SOS-14, D-176 : aucun ami, ou aucun ami coché.
    final aucunSos = alertables.isEmpty && nouvelles.isEmpty;
    final sosCoche =
        [...alertables.map((c) => c.id), ...nouvelles.map((x) => x.id)].any(
          (id) =>
              alertees!.contains(id) ||
              (smsCircuit && alerteesSms!.contains(id)),
        );
    // TODO-5.14, TODO-5.22 : personnes dans un tableau sans bordure, colonnes
    // nom, « Alerte seulement », « E-mail » et « SMS » (SMS sur Android
    // seulement, RG-IOS-02).
    final petit = Theme.of(context).textTheme.bodySmall;
    TableRow choix(
      String id,
      String nom, {
      required bool email,
      required bool sms,
      String? note,
    }) => TableRow(
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 4),
          child: note == null
              ? Text(nom)
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(nom),
                    Text(note, style: petit),
                  ],
                ),
        ),
        Center(
          child: Checkbox(
            key: Key('alert-only-$id'),
            value: seulement!.contains(id),
            onChanged: (v) => setState(
              () => v == true ? seulement!.add(id) : seulement!.remove(id),
            ),
          ),
        ),
        Center(
          child: Checkbox(
            key: Key('alert-email-$id'),
            value: alertees!.contains(id),
            onChanged: email
                ? (v) => setState(
                    () => v == true ? alertees!.add(id) : alertees!.remove(id),
                  )
                : null,
          ),
        ),
        if (smsCircuit)
          Center(
            child: Checkbox(
              key: Key('alert-sms-$id'),
              value: alerteesSms!.contains(id),
              onChanged: sms
                  ? (v) => setState(
                      () => v == true
                          ? alerteesSms!.add(id)
                          : alerteesSms!.remove(id),
                    )
                  : null,
            ),
          ),
      ],
    );
    return Scaffold(
      appBar: AppBar(title: Text(l.startVoyage)),
      body: Column(
        children: [
          Expanded(
            child: ListView(
              padding: const EdgeInsets.all(20),
              children: [
                // RG-NAV-02 : menu déroulant dès que le compte a plusieurs
                // bateaux (D-254) ; pas de choix avec un seul bateau.
                if (widget.bateaux.length > 1) ...[
                  DropdownButtonFormField<int>(
                    key: const Key('start-boat'),
                    isExpanded: true,
                    initialValue: bateau,
                    decoration: InputDecoration(
                      labelText: l.boat,
                      border: const OutlineInputBorder(),
                    ),
                    items: [
                      for (var i = 0; i < widget.bateaux.length; i++)
                        DropdownMenuItem(
                          value: i,
                          child: Text(widget.bateaux[i].nom),
                        ),
                    ],
                    onChanged: (v) => setState(() => bateau = v ?? 0),
                  ),
                  const SizedBox(height: 16),
                ] else ...[
                  Text(
                    '${l.boat} : ${widget.bateaux.first.nom}',
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                  const SizedBox(height: 16),
                ],
                // RG-NAV-04 : destination facultative, en texte (carte : TODO).
                TextField(
                  key: const Key('start-destination'),
                  controller: destination,
                  decoration: InputDecoration(
                    labelText: l.destinationOptional,
                    hintText: l.destinationHint,
                    border: const OutlineInputBorder(),
                  ),
                ),
                // RG-NAV-04 : ou un point choisi sur une carte.
                Align(
                  alignment: Alignment.centerLeft,
                  child: TextButton.icon(
                    key: const Key('start-destination-map'),
                    icon: const Icon(Icons.map_outlined),
                    label: Text(l.destinationOnMap),
                    onPressed: () async {
                      final p = await Navigator.of(context).push<PositionGps>(
                        MaterialPageRoute(
                          builder: (_) => DestinationCarteScreen(
                            initiale:
                                destinationPoint ??
                                depot.positions.derniereConnue,
                          ),
                        ),
                      );
                      if (p != null && mounted) {
                        setState(() => destinationPoint = p);
                      }
                    },
                  ),
                ),
                if (destinationPoint != null)
                  ListTile(
                    contentPadding: EdgeInsets.zero,
                    leading: const Icon(Icons.place, color: NlColors.teal),
                    title: Text(
                      l.destinationPoint(coordonnees(destinationPoint!)),
                      key: const Key('destination-point'),
                    ),
                    trailing: IconButton(
                      tooltip: l.destinationRemovePoint,
                      icon: const Icon(Icons.close),
                      onPressed: () => setState(() => destinationPoint = null),
                    ),
                  ),
                const SizedBox(height: 16),
                // RG-NAV-27 : nombre de personnes à bord, repris dans le SOS,
                // dans un menu déroulant de 1 à 100 (D-215, D-217).
                DropdownButtonFormField<int>(
                  key: const Key('persons'),
                  isExpanded: true,
                  initialValue: personnes,
                  menuMaxHeight: 320,
                  decoration: InputDecoration(
                    labelText: l.personsOnBoard,
                    border: const OutlineInputBorder(),
                  ),
                  items: [
                    for (var i = 1; i <= maxPersonnesABord; i++)
                      DropdownMenuItem(value: i, child: Text('$i')),
                  ],
                  onChanged: (v) => setState(() => personnes = v ?? personnes),
                ),
                const SizedBox(height: 16),
                // RG-NAV-05 : fréquence préremplie par les paramètres généraux,
                // dans un menu déroulant de ses 11 valeurs (D-215).
                DropdownButtonFormField<int>(
                  isExpanded: true,
                  initialValue: frequence,
                  decoration: InputDecoration(
                    labelText: l.autoFrequency,
                    border: const OutlineInputBorder(),
                  ),
                  items: [
                    for (final f in frequencies)
                      DropdownMenuItem(
                        value: f,
                        child: Text(frequencyLabel(l, f)),
                      ),
                  ],
                  onChanged: (v) => setState(() => frequence = v),
                ),
                const SizedBox(height: 20),
                // TODO-5.13, TODO-5.14 : « Début de navigation » au-dessus des
                // personnes alertées, puis « Paramètres de cette navigation ».
                FilledButton(
                  key: const Key('start-send'),
                  onPressed: envoi ? null : _demarrer,
                  child: envoi
                      ? const SizedBox(
                          height: 20,
                          width: 20,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : Text(l.sendStart),
                ),
                Align(
                  alignment: Alignment.centerLeft,
                  child: TextButton.icon(
                    key: const Key('start-settings'),
                    icon: const Icon(Icons.tune),
                    label: Text(l.voyageSettings),
                    onPressed: () => _reglages(depot),
                  ),
                ),
                const SizedBox(height: 8),
                // RG-NAV-25 : personnes alertées, toutes cochées.
                Text(
                  l.alertedPersons,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                const SizedBox(height: 4),
                if (alertables.isEmpty && nouvelles.isEmpty)
                  Text(l.noAlertablePerson)
                else
                  // RG-NAV-25 : cases « Alerte seulement », « E-mail » et
                  // « SMS » par personne.
                  Table(
                    key: const Key('alerted-table'),
                    columnWidths: const {
                      0: FlexColumnWidth(),
                      1: FixedColumnWidth(76),
                      2: FixedColumnWidth(60),
                      3: FixedColumnWidth(60),
                    },
                    defaultVerticalAlignment: TableCellVerticalAlignment.middle,
                    children: [
                      TableRow(
                        children: [
                          const SizedBox.shrink(),
                          Center(
                            child: Text(
                              l.alertOnly,
                              style: petit,
                              textAlign: TextAlign.center,
                            ),
                          ),
                          Center(child: Text(l.alertByEmail, style: petit)),
                          if (smsCircuit)
                            Center(child: Text(l.alertBySms, style: petit)),
                        ],
                      ),
                      for (final c in alertables)
                        choix(
                          c.id,
                          c.nom,
                          email: _emailPossible(c),
                          sms: _smsPossible(c),
                        ),
                      for (final x in nouvelles)
                        choix(
                          x.id,
                          x.c.name,
                          email: x.c.email?.trim().isNotEmpty ?? false,
                          sms: x.c.phone?.trim().isNotEmpty ?? false,
                          note: l.addPersonPending,
                        ),
                    ],
                  ),
                Align(
                  alignment: Alignment.centerLeft,
                  child: TextButton.icon(
                    key: const Key('start-add-person'),
                    icon: const Icon(Icons.person_add_alt),
                    label: Text(l.addPerson),
                    onPressed: _ajouterPersonne,
                  ),
                ),
                // RG-IOS-02, RG-IOS-04 : sur iPhone, SOS par Internet seulement ;
                // amis sans e-mail, qui ne seront pas prévenus.
                if (depot.plateforme == 'ios') ...[
                  Card(
                    color: _fondAlerte(context),
                    child: ListTile(
                      leading: const Icon(
                        Icons.phone_iphone,
                        color: NlColors.alert,
                      ),
                      title: Text(
                        l.iosStartWarning,
                        key: const Key('ios-start-warning'),
                      ),
                      subtitle: () {
                        final sansEmail = [
                          for (final c in depot.contacts)
                            if (!_emailPossible(c)) c.nom,
                        ];
                        return sansEmail.isEmpty
                            ? null
                            : Text(
                                l.iosStartNoEmail(sansEmail.join(', ')),
                                key: const Key('ios-no-email'),
                              );
                      }(),
                    ),
                  ),
                ],
                // D-91 : sans permission d'envoi de SMS, positions au serveur seulement.
                if (smsAutorise == false &&
                    (_parametres(depot)?.smsActifs ?? true) &&
                    _parametres(depot)?.smsParType['positionsAutomatiques'] !=
                        false)
                  Card(
                    child: ListTile(
                      leading: const Icon(Icons.sms_failed_outlined),
                      title: Text(
                        l.smsAutoOffNotice,
                        key: const Key('sms-auto-off'),
                      ),
                    ),
                  ),
                // RG-SOS-14, RG-NAV-25 : avertissement sans ami coché.
                if (aucunSos || !sosCoche)
                  Card(
                    color: _fondAlerte(context),
                    child: ListTile(
                      leading: const Icon(
                        Icons.warning_amber,
                        color: NlColors.alert,
                      ),
                      title: Text(
                        aucunSos ? l.noSosContact : l.noFriendChecked,
                      ),
                    ),
                  ),
                const SizedBox(height: 16),
                const PiedDePage(),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

// ---------------------------------------------------------------- navigation

/// Écran de navigation en cours (cahier des charges §5.4) de la vraie
/// application. Aucune carte (RG-NAV-09).
class NavigationReelScreen extends StatefulWidget {
  const NavigationReelScreen({super.key, this.resultat});

  /// Résultat du démarrage à afficher à l'ouverture (RG-COM-03).
  final (String, List<String>)? resultat;

  @override
  State<NavigationReelScreen> createState() => _NavigationReelScreenState();
}

class _NavigationReelScreenState extends State<NavigationReelScreen> {
  Timer? ticker;
  bool envoi = false;
  bool propositionOuverte = false;

  /// Fin confirmée, envoi en cours : l'écran dit « Navigation terminée, en
  /// cours d'envoi » au lieu de « Aucune navigation en cours » (Q-102).
  bool finEnCours = false;

  /// RG-NAV-24 : « Terminer la navigation » ou « Continuer » après 2 heures
  /// sans éloignement de plus de 20 mètres.
  void _proposerFin(DepotReel depot) {
    if (propositionOuverte || envoi || !depot.conduite.propositionFin) return;
    propositionOuverte = true;
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      final l = AppLocalizations.of(context);
      final fin = await showDialog<bool>(
        context: context,
        barrierDismissible: false,
        builder: (ctx) => AlertDialog(
          title: Text(l.endVoyageQuestion),
          content: Text(l.stationaryText, key: const Key('stationary')),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: Text(l.continueLabel),
            ),
            FilledButton(
              onPressed: () => Navigator.pop(ctx, true),
              child: Text(l.endVoyage),
            ),
          ],
        ),
      );
      if (!mounted) return;
      if (fin == true) {
        propositionOuverte = false;
        await _terminer(depot, confirme: true);
      } else {
        await depot.conduite.continuer();
        propositionOuverte = false;
      }
    });
  }

  /// Envoi par le navigateur, puis SMS prérempli de ce [type] (RG-SMS-03),
  /// puis résultat de chaque circuit (RG-COM-03).
  Future<void> _envoyer(
    String titre,
    String type,
    Future<EtatEnvoi?> Function() f, {
    String? Function()? photo,
  }) async {
    if (envoi) return;
    final l = AppLocalizations.of(context);
    final depot = _depot(context);
    setState(() => envoi = true);
    EtatEnvoi? etat;
    (IssueSms, int)? sms;
    try {
      etat = await f();
      final n = depot.conduite.enCours;
      if (etat != null &&
          !etat.refuse &&
          n != null &&
          n.journal.isNotEmpty &&
          depot.canalSms.disponible) {
        final e = n.journal.last;
        // Type de l'événement créé : note (« NOTE ») ou incident
        // (« PAN - Incident », D-225), chacun avec sa préférence de SMS (RG-SMS-02).
        sms = await depot.sms.ordinaire(
          n,
          e.type,
          defaut: depot.parametres,
          position: e.position,
          note: e.texte,
          evenementId: e.id,
          photo: photo?.call(),
        );
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(messageErreur(l, e))));
      }
    } finally {
      if (mounted) setState(() => envoi = false);
    }
    if (etat == null || !mounted) return;
    await showSendResult(
      context,
      etat.refuse ? l.sendRefused : titre,
      lignesResultat(l, etat, sms: sms),
    );
  }

  /// « Terminer la navigation » : confirmation, fin envoyée (ou gardée sans
  /// Internet, RG-NAV-14), résultat, puis récapitulatif de la navigation
  /// dans l'application, sans ouvrir l'Application web (RG-NAV-13, D-190) ;
  /// hors connexion, fait avec les données du téléphone.
  Future<void> _terminer(DepotReel depot, {bool confirme = false}) async {
    final l = AppLocalizations.of(context);
    final ok = confirme
        ? true
        : await showDialog<bool>(
            context: context,
            builder: (ctx) => AlertDialog(
              title: Text(l.endVoyageQuestion),
              actions: [
                TextButton(
                  onPressed: () => Navigator.pop(ctx, false),
                  child: Text(l.cancel),
                ),
                TextButton(
                  onPressed: () => Navigator.pop(ctx, true),
                  child: Text(l.end),
                ),
              ],
            ),
          );
    if (ok != true || !mounted) return;
    setState(() {
      envoi = true;
      finEnCours = true;
    });
    final avant = depot.conduite.enCours;
    final r = await depot.terminer();
    if (!mounted) return;
    if (r == null) {
      setState(() {
        envoi = false;
        finEnCours = false;
      });
      return;
    }
    final (_, etat) = r;
    final fin = depot.conduite.maintenant;
    // SMS de fin, prérempli (RG-NAV-13, RG-SMS-03), avec la position de fin.
    final sms = avant != null && depot.canalSms.disponible && !etat.refuse
        ? await depot.sms.ordinaire(
            avant,
            'fin',
            defaut: depot.parametres,
            position: depot.conduite.derniereFin,
          )
        : null;
    if (!mounted) return;
    final nav = Navigator.of(context);
    await showSendResult(context, l.voyageFinished, [
      ...lignesResultat(l, etat, sms: sms),
      if (!etat.recu && !etat.refuse) l.pageOffline,
    ]);
    if (!nav.mounted) return;
    if (avant == null) {
      nav.pop();
      return;
    }
    await nav.pushReplacement(
      MaterialPageRoute<void>(
        builder: (_) => RecapitulatifScreen(
          navigation: avant,
          fin: fin,
          positionFin: depot.conduite.derniereFin,
          finRecue: etat.recu,
        ),
      ),
    );
  }

  /// Note, photo ou note vocale du journal (RG-JRN-06) : modifier le texte,
  /// supprimer, ou voir la photo et écouter la note vocale dans le journal
  /// complet de la navigation.
  Future<void> _actionsEvenement(
    DepotReel depot,
    NavigationLocale n,
    EvenementLocal e,
  ) async {
    final l = AppLocalizations.of(context);
    final choix = await showModalBottomSheet<String>(
      context: context,
      builder: (ctx) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.edit),
              title: Text(l.eventEdit),
              onTap: () => Navigator.pop(ctx, 'modifier'),
            ),
            ListTile(
              leading: const Icon(Icons.delete_outline, color: NlColors.alert),
              title: Text(l.eventDelete),
              onTap: () => Navigator.pop(ctx, 'supprimer'),
            ),
            if (e.type != 'note')
              ListTile(
                leading: const Icon(Icons.menu_book),
                title: Text(l.eventFullLog),
                onTap: () => Navigator.pop(ctx, 'journal'),
              ),
          ],
        ),
      ),
    );
    if (choix == null || !mounted) return;
    if (choix == 'journal') {
      await Navigator.of(context).push(
        MaterialPageRoute(
          builder: (_) => NavigationSuivieScreen(navigationId: n.id),
        ),
      );
      return;
    }
    String? texte;
    if (choix == 'modifier') {
      texte = await _texte(l.eventEdit, l.noteHint, initial: e.texte);
      if (texte == null) return;
    } else {
      final ok = await showDialog<bool>(
        context: context,
        builder: (ctx) => AlertDialog(
          title: Text(l.eventDeleteConfirm),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: Text(l.cancel),
            ),
            TextButton(
              onPressed: () => Navigator.pop(ctx, true),
              child: Text(l.eventDelete),
            ),
          ],
        ),
      );
      if (ok != true) return;
    }
    try {
      await depot.changerEvenement(
        e.id,
        texte: texte,
        supprimer: choix == 'supprimer',
      );
    } catch (err) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            err is HorsConnexion ? l.eventChangeOffline : messageErreur(l, err),
          ),
        ),
      );
    }
  }

  Future<String?> _texte(String titre, String aide, {String? initial}) {
    final c = TextEditingController(text: initial);
    final l = AppLocalizations.of(context);
    return showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(titre),
        content: TextField(
          key: const Key('note-text'),
          controller: c,
          autofocus: true,
          maxLines: 3,
          decoration: InputDecoration(hintText: aide),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(l.cancel),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, c.text.trim()),
            child: Text(l.validateSend),
          ),
        ],
      ),
    );
  }

  /// Fenêtre de « NOTE » (note) ou de « PAN - Incident » (incident ou avarie,
  /// D-225) ; pour un incident, texte obligatoire et une pièce jointe
  /// facultative, photo ou note vocale (RG-JRN-11, D-165).
  Future<({bool incident, String texte, String piece})?> _saisieNote(
    bool avecMedias, {
    bool incident = false,
  }) {
    final l = AppLocalizations.of(context);
    // RG-JRN-11, D-211 : texte d'un incident prérempli avec « Avarie sur
    // <bateau> : », curseur à la fin ; le modèle seul compte comme vide.
    final bateau = _depot(context).conduite.enCours?.bateauNom.trim() ?? '';
    final modele = !incident || bateau.isEmpty
        ? null
        : l.incidentTemplate(bateau);
    final c = modele == null ? TextEditingController() : prerempli(modele);
    var piece = 'aucune';
    return showDialog<({bool incident, String texte, String piece})>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, majDialogue) => AlertDialog(
          title: Text(incident ? l.panButton : l.noteTitle),
          content: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                TextField(
                  key: const Key('note-text'),
                  controller: c,
                  autofocus: true,
                  maxLines: 3,
                  decoration: InputDecoration(
                    hintText: incident ? l.incidentHint : l.noteHint,
                  ),
                ),
                if (incident && avecMedias) ...[
                  const SizedBox(height: 12),
                  Text(l.incidentAttachment),
                  RadioGroup<String>(
                    groupValue: piece,
                    onChanged: (v) => majDialogue(() => piece = v ?? piece),
                    child: Column(
                      children: [
                        for (final (v, t) in [
                          ('aucune', l.attachmentNone),
                          ('photo', l.attachmentPhoto),
                          ('vocal', l.attachmentVoice),
                        ])
                          RadioListTile<String>(
                            key: Key('incident-piece-$v'),
                            value: v,
                            dense: true,
                            contentPadding: EdgeInsets.zero,
                            title: Text(t),
                          ),
                      ],
                    ),
                  ),
                ],
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx),
              child: Text(l.cancel),
            ),
            TextButton(
              // RG-JRN-11 : texte obligatoire, pour une note comme pour un
              // incident : sans texte, la fenêtre reste ouverte.
              onPressed: () {
                final texte = sansModele(c.text, modele);
                if (texte.isEmpty) return;
                Navigator.pop(ctx, (
                  incident: incident,
                  texte: texte,
                  piece: incident ? piece : 'aucune',
                ));
              },
              child: Text(l.validateSend),
            ),
          ],
        ),
      ),
    );
  }

  /// Incident ou avarie (RG-JRN-11, D-165), avec sa pièce jointe éventuelle :
  /// photo prise ou note vocale enregistrée comme par « Photo » et « Vocal ».
  Future<EtatEnvoi?> _incident(
    DepotReel depot,
    ({bool incident, String texte, String piece}) s,
  ) async {
    final c = depot.conduite;
    final medias = depot.medias;
    final l = AppLocalizations.of(context);
    if (s.piece == 'aucune' || medias == null) return c.incident(s.texte);
    final id = depot.file.nouvelId();
    if (s.piece == 'photo') {
      final f = await medias.photo(id);
      if (f == null) return null;
      return c.incident(
        s.texte,
        id: id,
        chemin: f.chemin,
        typeMedia: 'image/jpeg',
        taille: f.tailleOctets,
      );
    }
    if (!await medias.commencerVocal(id)) {
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(l.micRefused)));
      }
      return null;
    }
    if (!mounted) return null;
    final r = await showDialog<(FichierMedia, int)>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _EnregistrementVocal(medias: medias),
    );
    if (r == null) return null;
    return c.incident(
      s.texte,
      id: id,
      chemin: r.$1.chemin,
      typeMedia: 'audio/mp4',
      taille: r.$1.tailleOctets,
      dureeSecondes: r.$2,
    );
  }

  /// « PAN - Incident » : saisie de l'incident ou de l'avarie, envoi et
  /// résultat (RG-JRN-11, RG-COM-03, D-225).
  void _pan(DepotReel depot) {
    final l = AppLocalizations.of(context);
    _envoyer(l.incidentSent, 'incident', () async {
      final s = await _saisieNote(depot.medias != null, incident: true);
      if (s == null) return null;
      return _incident(depot, s);
    });
  }

  List<Widget> _boutons(DepotReel depot, AppLocalizations l) {
    final c = depot.conduite;
    final medias = depot.medias;
    return [
      FilledButton.icon(
        icon: const Icon(Icons.my_location),
        label: Text(l.sendPosition),
        onPressed: envoi
            ? null
            : () => _envoyer(
                l.positionSent,
                'position_manuelle',
                c.positionManuelle,
              ),
      ),
      const SizedBox(height: 12),
      Row(
        children: [
          Expanded(
            child: BoutonCompact(
              icon: Icons.edit_note,
              label: l.noteButton,
              onPressed: envoi
                  ? null
                  : () {
                      _envoyer(l.noteSent, 'note', () async {
                        final s = await _saisieNote(medias != null);
                        if (s == null) return null;
                        return c.note(s.texte);
                      });
                    },
            ),
          ),
          const SizedBox(width: 8),
          Expanded(
            child: BoutonCompact(
              icon: Icons.photo_camera_outlined,
              label: l.photoButton,
              onPressed: envoi || medias == null
                  ? null
                  : () {
                      String? chemin;
                      _envoyer(l.photoSent, 'photo', () async {
                        final id = depot.file.nouvelId();
                        final f = await medias.photo(id);
                        if (f == null) return null;
                        // Copie pour le MMS : la photo du téléphone est
                        // effacée après son dépôt sur le serveur.
                        final p = c.enCours?.parametres ?? depot.parametres;
                        if (depot.canalSms.disponible &&
                            p?.photoEnMms == true) {
                          chemin = await depot.sms.copierPhoto(f.chemin);
                        }
                        return c.photo(id, f.chemin, f.tailleOctets);
                      }, photo: () => chemin);
                    },
            ),
          ),
          const SizedBox(width: 8),
          Expanded(
            child: BoutonCompact(
              icon: Icons.mic_none,
              label: l.voiceButton,
              onPressed: envoi || medias == null
                  ? null
                  : () => _envoyer(l.voiceSent, 'note_vocale', () async {
                      final id = depot.file.nouvelId();
                      if (!await medias.commencerVocal(id)) {
                        if (mounted) {
                          ScaffoldMessenger.of(
                            context,
                          ).showSnackBar(SnackBar(content: Text(l.micRefused)));
                        }
                        return null;
                      }
                      if (!mounted) return null;
                      final r = await showDialog<(FichierMedia, int)>(
                        context: context,
                        barrierDismissible: false,
                        builder: (_) => _EnregistrementVocal(medias: medias),
                      );
                      if (r == null) return null;
                      return c.noteVocale(
                        id,
                        r.$1.chemin,
                        r.$1.tailleOctets,
                        r.$2,
                      );
                    }),
            ),
          ),
        ],
      ),
    ];
  }

  @override
  void initState() {
    super.initState();
    ticker = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) setState(() {});
    });
    final r = widget.resultat;
    if (r != null) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) showSendResult(context, r.$1, r.$2);
      });
    }
  }

  @override
  void dispose() {
    ticker?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final depot = _depot(context);
    final l = AppLocalizations.of(context);
    return ListenableBuilder(
      listenable: depot.conduite,
      builder: (context, _) {
        final n = depot.conduite.enCours;
        if (n == null) {
          return Scaffold(
            appBar: AppBar(),
            body: PageAvecPied(
              child: finEnCours
                  ? Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        const CircularProgressIndicator(),
                        const SizedBox(height: 16),
                        Text(
                          l.voyageEndingSending,
                          key: const Key('voyage-ending'),
                          textAlign: TextAlign.center,
                        ),
                      ],
                    )
                  : Text(l.noVoyageInProgress),
            ),
          );
        }
        final maintenant = depot.conduite.maintenant;
        final refus = n.refus;
        _proposerFin(depot);
        return Scaffold(
          appBar: AppBar(title: Text(n.bateauNom)),
          body: Column(
            children: [
              const BandeauHorsConnexion(),
              Expanded(
                child: RadarBackground(
                  child: ListView(
                    padding: const EdgeInsets.all(16),
                    children: [
                      Text(
                        n.nom,
                        key: const Key('voyage-name'),
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      const SizedBox(height: 8),
                      if (refus != null)
                        CarteErreur(
                          child: ListTile(
                            leading: const Icon(
                              Icons.error_outline,
                              color: NlColors.alert,
                            ),
                            title: Text(l.voyageRefused(refus)),
                          ),
                        ),
                      // RG-NAV-10, D-229 : un seul chronomètre.
                      Chronos(depuisDebut: maintenant.difference(n.debut)),
                      if (refus == null &&
                          depot.conduite.prochaineAutomatique != null) ...[
                        const SizedBox(height: 8),
                        // RG-NAV-10, D-229 : dernière position reçue par le
                        // serveur (sinon le début) et prochaine position
                        // automatique (RG-GPS-03), en heure locale.
                        Text(
                          l.lastAndNextPosition(
                            fmtTime(n.dernierEnvoi),
                            fmtTime(depot.conduite.prochaineAutomatique!),
                          ),
                          key: const Key('next-auto-position'),
                        ),
                      ],
                      // RG-NAV-10, D-232 : distance parcourue, avec le
                      // dernier envoi.
                      const SizedBox(height: 4),
                      Text(
                        l.distanceTravelled(fmtMilles(l, n.distanceParcourue)),
                        key: const Key('distance-travelled'),
                      ),
                      // RG-SMS-07 : SMS de position automatique en échec après 3 essais.
                      ListenableBuilder(
                        listenable: depot.envoisSms,
                        builder: (context, _) => Column(
                          children: [
                            for (final s in depot.envoisSms.echecsPosition)
                              CarteErreur(
                                child: ListTile(
                                  leading: const Icon(
                                    Icons.sms_failed_outlined,
                                    color: NlColors.alert,
                                  ),
                                  title: Text(
                                    l.smsAutoFailed(s.destinataire.numero),
                                  ),
                                  trailing: TextButton(
                                    onPressed: () =>
                                        depot.envoisSms.reessayer(s),
                                    child: Text(l.retry),
                                  ),
                                ),
                              ),
                          ],
                        ),
                      ),
                      // RG-NAV-37, D-248 : « Météo-France » (météo marine)
                      // et « Windy » (prévision AROME centrée sur la
                      // dernière position connue), côte à côte, comme « Note ».
                      Row(
                        children: [
                          Expanded(
                            child: BoutonCompact(
                              key: const Key('weather-link'),
                              icon: Icons.cloud_outlined,
                              label: l.weatherMeteoFrance,
                              onPressed: () =>
                                  ouvrirLien(Uri.parse(meteoMarineUrl)),
                            ),
                          ),
                          const SizedBox(width: 8),
                          Expanded(
                            child: BoutonCompact(
                              key: const Key('arome-link'),
                              icon: Icons.air,
                              label: l.weatherWindy,
                              onPressed: () {
                                final p = n.dernierePositionConnue;
                                ouvrirLien(
                                  Uri.parse(
                                    aromeUrl(p?.latitude, p?.longitude),
                                  ),
                                );
                              },
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 4),
                      const SizedBox(height: 8),
                      ..._boutons(depot, l),
                      const SizedBox(height: 24),
                      // RG-SOS-01, RG-JRN-11, D-225 : « PAN - Incident » à
                      // côté de « SOS - Mayday », seulement en navigation.
                      Row(
                        children: [
                          Expanded(
                            child: PanButton(
                              key: const Key('pan-incident'),
                              onPressed: envoi ? null : () => _pan(depot),
                            ),
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: SosButton(
                              onPressed: () => confirmSosReel(context),
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 12),
                      // RG-NAV-39 : la fin reste au téléphone qui a démarré.
                      if (n.rejointe)
                        Text(
                          l.joinedInfo,
                          key: const Key('joined-info'),
                          style: Theme.of(context).textTheme.bodySmall,
                        )
                      else
                        // Turquoise des boutons, comme sur l'Application web (D-178, D-185).
                        FilledButton.icon(
                          icon: const Icon(Icons.sports_score), // D-248
                          onPressed: envoi ? null : () => _terminer(depot),
                          label: Text(l.endVoyage),
                        ),
                      const SizedBox(height: 20),
                      Text(
                        l.logbook,
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      for (final e in n.journal.reversed)
                        EvenementTile(
                          evenement: e,
                          onTap:
                              const {
                                'note',
                                'photo',
                                'note_vocale',
                                'incident',
                              }.contains(e.type)
                              ? () => _actionsEvenement(depot, n, e)
                              : null,
                        ),
                      // RG-NAV-42 : « Paramètres navigation » sous le journal.
                      Align(
                        alignment: Alignment.centerLeft,
                        child: TextButton.icon(
                          key: const Key('voyage-params'),
                          icon: const Icon(Icons.tune),
                          label: Text(l.voyageParams),
                          onPressed: () => Navigator.of(context).push(
                            MaterialPageRoute(
                              builder: (_) =>
                                  const ParametresNavigationScreen(),
                            ),
                          ),
                        ),
                      ),
                      const PiedDePage(),
                    ],
                  ),
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}

/// Bouton « NOTE », « Photo » ou « Vocal » de l'écran de navigation : icône
/// au-dessus du libellé, qui tient sur une ligne et se réduit au besoin, sans
/// jamais être coupé (TODO-5.14 : « Phot / o » constaté à 390 px).
class BoutonCompact extends StatelessWidget {
  const BoutonCompact({
    super.key,
    required this.icon,
    required this.label,
    required this.onPressed,
  });
  final IconData icon;
  final String label;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) => FilledButton(
    style: FilledButton.styleFrom(
      minimumSize: const Size.fromHeight(64),
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 8),
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(22)),
    ),
    onPressed: onPressed,
    child: Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 24),
        const SizedBox(height: 2),
        FittedBox(
          fit: BoxFit.scaleDown,
          child: Text(label, maxLines: 1, softWrap: false),
        ),
      ],
    ),
  );
}

/// Le chronomètre de l'écran de navigation (RG-NAV-10, D-229) :
/// « Depuis le début ».
class Chronos extends StatelessWidget {
  const Chronos({super.key, required this.depuisDebut});

  final Duration depuisDebut;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final petit = Theme.of(context).textTheme.bodySmall;
    const chiffres = [FontFeature.tabularFigures()];
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          children: [
            Text(l.sinceStart, style: petit),
            Text(
              fmtClock(depuisDebut),
              key: const Key('since-start'),
              style: const TextStyle(
                fontFamily: kMonoFont,
                fontSize: 34,
                fontWeight: FontWeight.w600,
                fontFeatures: chiffres,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

// ---------------------------------------------------------------- reprise

/// « Reprendre la dernière navigation » de la vraie application (RG-NAV-12).
Future<void> openNavigationReel(BuildContext context) async {
  final depot = _depot(context);
  final inconnue = depot.navigationInconnue;
  var automatiques = true;
  if (inconnue != null) {
    // D-184 : navigation en cours sur un bateau du compte, inconnue du
    // téléphone : il la reprend (RG-NAV-33) ou la rejoint (RG-NAV-39).
    final l = AppLocalizations.of(context);
    final connu = await depot.envoieLesPositionsAutomatiques();
    if (!context.mounted) return;
    final choix =
        connu ??
        await showDialog<bool>(
          context: context,
          builder: (ctx) => AlertDialog(
            content: Text(
              l.joinQuestion(inconnue.bateauNom ?? inconnue.nom),
              key: const Key('join-question'),
            ),
            actions: [
              TextButton(
                key: const Key('join-no'),
                onPressed: () => Navigator.pop(ctx, false),
                child: Text(l.joinNo),
              ),
              FilledButton(
                key: const Key('join-yes'),
                style: FilledButton.styleFrom(minimumSize: const Size(88, 44)),
                onPressed: () => Navigator.pop(ctx, true),
                child: Text(l.joinYes),
              ),
            ],
          ),
        );
    if (choix == null) return;
    automatiques = choix;
  }
  await depot.reprendre(automatiques: automatiques);
  if (!context.mounted) return;
  await Navigator.of(context)
      .push(MaterialPageRoute(builder: (_) => const NavigationReelScreen()));
}

// ---------------------------------------------------------------- SOS

/// Ouverture d'un lien (application SMS) ; remplacée dans les essais.
Future<bool> Function(Uri) ouvrirLien = (u) =>
    launchUrl(u, mode: LaunchMode.externalApplication);

/// « SOS - Mayday » de la vraie application, depuis l'accueil ou l'écran
/// de navigation (RG-SOS-01, RG-SOS-15). Pendant la navigation du téléphone,
/// l'alerte lui est rattachée ; sinon au bateau du téléphone, choisi s'il y
/// en a plusieurs, avant la confirmation (D-142).
Future<void> confirmSosReel(BuildContext context) async {
  final depot = _depot(context);
  final l = AppLocalizations.of(context);
  BateauNl? bateau;
  if (depot.conduite.enCours == null) {
    final bateaux = await depot.bateauxDuTelephone();
    if (!context.mounted) return;
    if (bateaux.isEmpty) {
      await showDialog<void>(
        context: context,
        builder: (ctx) => AlertDialog(
          icon: const Icon(Icons.sos, color: NlColors.alert, size: 40),
          content: Text(l.sosReelNoBoat),
          actions: [
            TextButton(onPressed: () => Navigator.pop(ctx), child: Text(l.ok)),
          ],
        ),
      );
      return;
    }
    bateau = bateaux.length == 1
        ? bateaux.single
        : await showDialog<BateauNl>(
            context: context,
            builder: (ctx) => SimpleDialog(
              title: Text(l.sosReelChooseBoat),
              children: [
                for (final b in bateaux)
                  SimpleDialogOption(
                    onPressed: () => Navigator.pop(ctx, b),
                    child: Text(b.nom),
                  ),
              ],
            ),
          );
    if (bateau == null || !context.mounted) return;
  }
  // RG-SOS-02 : confirmation, « Problème rencontré » facultatif, prérempli
  // avec le texte modèle « Détresse sur <bateau> : » (D-211).
  final nomBateau = bateau?.nom ?? depot.conduite.enCours?.bateauNom;
  // RG-CPT-20, D-266 : compte par défaut sans nom, « Votre nom » facultatif.
  String? nom;
  final probleme = await showDialog<String>(
    context: context,
    builder: (_) => SosDialog(
      bateau: nomBateau,
      surNom: depot.sansNom ? (v) => nom = v : null,
    ),
  );
  if (probleme == null || !context.mounted) return;
  ScaffoldMessenger.of(context).clearSnackBars();
  await Navigator.of(context).push(
    MaterialPageRoute(
      builder: (_) => SosReelScreen(
        bateau: bateau,
        probleme: probleme,
        nomNavigateur: nom == null || nom!.isEmpty ? null : nom,
      ),
    ),
  );
}

/// Envoi et résultat du SOS (RG-SOS-04, RG-COM-03) : position, SMS SOS
/// prérempli (RG-AND-04 : pas d'envoi automatique dans cette version),
/// alerte au serveur, journal, résultat de chaque étape.
class SosReelScreen extends StatefulWidget {
  const SosReelScreen({
    super.key,
    this.bateau,
    this.probleme = '',
    this.nomNavigateur,
  });

  /// Nom saisi dans la boîte du SOS d'un compte sans nom (RG-CPT-20).
  final String? nomNavigateur;

  /// Bateau d'un SOS depuis l'accueil ; vide pendant la navigation.
  final BateauNl? bateau;
  final String probleme;

  @override
  State<SosReelScreen> createState() => _SosReelScreenState();
}

class _SosReelScreenState extends State<SosReelScreen> {
  (PositionGps?, NaturePosition)? position;
  (IssueSms, int)? sms;
  String? alerteId;
  AlerteEnvoyee? alerte;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _lancer());
  }

  /// Premier SMS SOS (RG-SOS-07, RG-SOS-09 à RG-SOS-11), dans la langue de
  /// l'interface (RG-PRM-04).
  String _texteSms(AppLocalizations l, DepotReel d) {
    final n = d.conduite.enCours;
    final b =
        widget.bateau ??
        d.bateaux.where((x) => x.id == n?.bateauId).firstOrNull;
    final nom = b?.nom ?? n?.bateauNom ?? '';
    final type = b?.type == 'moteur' ? l.sosReelMotorboat : l.sosReelSailboat;
    // D-245 : longueur en pieds, largeur en mètres.
    String mesure(double? x, String u) => x == null
        ? '—'
        : '${x.toStringAsFixed(x == x.roundToDouble() ? 0 : 1)} $u';
    final longueur = mesure(b?.longueurPieds, l.unitFeet);
    final largeur = mesure(b?.largeurMetres, 'm');
    final personnes = n?.personnesABord ?? d.session.dernierNombrePersonnes;
    final p = position?.$1;
    final coord = p == null
        ? ''
        : '${p.latitude.toStringAsFixed(5)}, ${p.longitude.toStringAsFixed(5)}';
    return [
      l.sosSmsBoatSize(nom, type, longueur, largeur, b?.immatriculation ?? '—'),
      l.sosSmsPersons(personnes),
      // RG-SOS-07, D-221 : chef de bord s'il est connu du téléphone.
      if (n?.chefDeBord?.isNotEmpty ?? false) l.sosSmsChief(n!.chefDeBord!),
      if (widget.probleme.isNotEmpty) l.sosSmsProblem(widget.probleme),
      switch (position?.$2) {
        NaturePosition.actuelle => l.sosSmsPosition(
          coord,
          heureEnvoyee(l, p!.heureAcquisition),
        ),
        NaturePosition.derniereConnue => l.sosReelSmsLastKnown(
          coord,
          heureEnvoyee(l, p!.heureAcquisition, avecDate: true),
        ),
        _ => l.sosReelSmsNoPosition,
      },
      if (p != null) lienCarte(p),
      // RG-SOS-07, D-217 : procédure à suivre, avec le nom et le numéro du
      // profil du navigateur (sans numéro connu, la phrase sans numéro).
      ?_procedure(l, d.profil),
    ].join('\n');
  }

  static String? _procedure(AppLocalizations l, ProfilNl? p) {
    if (p == null) return null;
    final nom = p.nom.trim().isEmpty ? p.email : p.nom.trim();
    final tel = p.telephone?.trim() ?? '';
    return tel.isEmpty
        ? l.sosSmsProcedureNoPhone(nom)
        : l.sosSmsProcedure(nom, tel);
  }

  /// Second SMS SOS (RG-SOS-08).
  String _secondSms(DepotReel d) {
    final n = d.conduite.enCours;
    final b =
        widget.bateau ??
        d.bateaux.where((x) => x.id == n?.bateauId).firstOrNull;
    return d.sms.secondSos(b, b?.nom ?? n?.bateauNom ?? '');
  }

  /// Après le résultat : écran « Que faire maintenant » à la place de
  /// celui-ci, avec le nom du bateau de l'alerte (RG-SOS-24, D-226).
  void _suite() {
    final d = _depot(context);
    final nom = widget.bateau?.nom ?? d.conduite.enCours?.bateauNom;
    Navigator.of(context).pushReplacement(
      MaterialPageRoute(builder: (_) => ConduiteApresSosScreen(bateau: nom)),
    );
  }

  Future<void> _lancer() async {
    final d = _depot(context);
    final l = AppLocalizations.of(context);
    // 1. Position (RG-SOS-09 à RG-SOS-11, RG-SOS-23).
    final pos = await d.conduite.positionSos();
    if (!mounted) return;
    final id = d.file.nouvelId();
    setState(() {
      position = pos;
      alerteId = id;
    });
    // 2. SMS aux amis (Android, RG-SOS-05 à RG-SOS-08, RG-SOS-16),
    // 3. alerte au serveur, sans qu'une étape attende l'autre (RG-SOS-04).
    final envoi = d.conduite.envoyerSos(
      id: id,
      position: pos.$1,
      nature: pos.$2,
      bateauId: widget.bateau?.id,
      probleme: widget.probleme,
      personnesABord: d.session.dernierNombrePersonnes,
      nomNavigateur: widget.nomNavigateur,
    );
    if (d.canalSms.disponible) {
      final r = await d.sms.sos(
        alerteId: id,
        navigation: d.conduite.enCours,
        premier: _texteSms(l, d),
        second: _secondSms(d),
      );
      if (mounted) setState(() => sms = r);
    }
    final a = await envoi;
    if (mounted) setState(() => alerte = a);
  }

  /// Ligne d'un SMS SOS envoyé automatiquement, avec son état (RG-SOS-12).
  Widget _ligneSms(AppLocalizations l, SmsSuivi s) {
    final (icone, etat, couleur) = switch (s.etat) {
      EtatSms.enAttente => (Icons.schedule, l.sosSmsPending, null),
      EtatSms.acceptePourEnvoi => (
        Icons.sms_outlined,
        l.sosSmsAccepted(s.destinataire.numero),
        null,
      ),
      EtatSms.livraisonConfirmee => (
        Icons.mark_chat_read_outlined,
        l.sosSmsDelivered,
        null,
      ),
      EtatSms.echec => (
        Icons.sms_failed_outlined,
        l.sosSmsFailed,
        NlColors.alert,
      ),
    };
    return ListTile(
      dense: true,
      leading: Icon(icone, color: couleur ?? NlColors.teal),
      title: Text(s.destinataire.numero),
      subtitle: Text('${s.rang == 2 ? '2/2' : '1/2'} · $etat'),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final p = position;
    final a = alerte;
    String? textePosition;
    if (p != null) {
      final q = p.$1;
      final coord = q == null
          ? ''
          : '${q.latitude.toStringAsFixed(5)}, ${q.longitude.toStringAsFixed(5)}';
      textePosition = switch (p.$2) {
        NaturePosition.actuelle => l.sosSmsPosition(
          coord,
          heureEnvoyee(l, q!.heureAcquisition),
        ),
        NaturePosition.derniereConnue => l.sosReelSmsLastKnown(
          coord,
          heureEnvoyee(l, q!.heureAcquisition, avecDate: true),
        ),
        NaturePosition.aucune => l.sosReelSmsNoPosition,
      };
    }
    Widget ligne(IconData i, String titre, String? detail, {Color? couleur}) =>
        ListTile(
          leading: Icon(i, color: couleur ?? NlColors.teal),
          title: Text(titre),
          subtitle: detail == null ? null : Text(detail),
        );
    // RG-SOS-24, D-226 : quitter le résultat (bouton, retour du téléphone)
    // mène toujours à « Que faire maintenant ».
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) _suite();
      },
      child: Scaffold(
        appBar: AppBar(
          title: Text(l.sosAlert),
          backgroundColor: NlColors.alert,
          foregroundColor: NlColors.white,
        ),
        body: ListView(
          padding: const EdgeInsets.all(20),
          children: [
            // Les secours d'abord : NautiLink n'est pas un équipement de sécurité.
            Text(
              l.homeDistressHint,
              key: const Key('sos-distress'),
              style: Theme.of(context).textTheme.titleMedium
                  ?.copyWith(color: NlColors.alert),
            ),
            const SizedBox(height: 12),
            if (p == null)
              ligne(Icons.gps_not_fixed, l.sosReelSearching, null)
            else
              ligne(
                p.$2 == NaturePosition.aucune ? Icons.gps_off : Icons.gps_fixed,
                textePosition!,
                null,
                couleur: p.$2 == NaturePosition.actuelle
                    ? null
                    : NlColors.alert,
              ),
            ...switch (sms?.$1) {
              IssueSms.sansDestinataire => [
                ligne(
                  Icons.sms_failed_outlined,
                  l.sosReelSmsNoContact,
                  null,
                  couleur: NlColors.alert,
                ),
              ],
              IssueSms.prerempli => [
                ligne(Icons.sms_outlined, l.sosReelSmsOpened, null),
              ],
              IssueSms.echec => [
                ligne(
                  Icons.sms_failed_outlined,
                  l.sosReelSmsFailed,
                  null,
                  couleur: NlColors.alert,
                ),
              ],
              IssueSms.automatique => [
                ListenableBuilder(
                  listenable: _depot(context).envoisSms,
                  builder: (context, _) {
                    final envois = _depot(context).envoisSms;
                    final g = 'sos:$alerteId';
                    final liste = envois.groupe(g);
                    return Column(
                      children: [
                        ligne(
                          Icons.sms_outlined,
                          l.sosSmsAutoSent(sms!.$2),
                          null,
                        ),
                        for (final s in liste) _ligneSms(l, s),
                        if (envois.sosRetentes(g)) ...[
                          ligne(
                            Icons.autorenew,
                            l.sosSmsRetrying,
                            null,
                            couleur: NlColors.alert,
                          ),
                          OutlinedButton(
                            key: const Key('sos-stop-retry'),
                            onPressed: () => envois.arreterSos(g),
                            child: Text(l.sosSmsStopRetry),
                          ),
                        ],
                      ],
                    );
                  },
                ),
              ],
              _ => const <Widget>[],
            },
            if (a == null)
              ligne(Icons.cloud_upload_outlined, l.sosReelSending, null)
            else if (a.etat.refuse)
              ligne(
                Icons.cloud_off,
                l.voyageRefused(a.etat.refus!.message),
                null,
                couleur: NlColors.alert,
              )
            else if (!a.etat.recu && _depot(context).plateforme == 'ios')
              // RG-IOS-03 : sans Internet, l'alerte ne part pas de l'iPhone ;
              // elle part dès le retour de la connexion.
              ligne(
                Icons.cloud_off,
                l.iosSosOffline,
                null,
                couleur: NlColors.alert,
              )
            else
              ligne(
                a.etat.recu ? Icons.cloud_done_outlined : Icons.cloud_queue,
                a.etat.recu ? l.sosReelServerReceived : l.sosReelServerQueued,
                null,
                couleur: a.etat.recu ? null : NlColors.alert,
              ),
            const SizedBox(height: 12),
            FilledButton(
              key: const Key('sos-after'),
              onPressed: _suite,
              child: Text(l.sosAfterTitle),
            ),
            const PiedDePage(),
          ],
        ),
      ),
    );
  }
}

/// Écran « Que faire maintenant », après le résultat d'un SOS : texte de
/// docs/textes/conduite-apres-sos.md, inclus dans l'application et lisible
/// hors connexion ; il ne se ferme pas seul, « J'ai compris » ramène à
/// l'écran d'où le SOS est parti (RG-SOS-24, RG-COM-03, D-226).
class ConduiteApresSosScreen extends StatelessWidget {
  const ConduiteApresSosScreen({super.key, this.bateau});

  /// Nom du bateau de l'alerte ; inconnu : « le nom de votre bateau ».
  final String? bateau;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final theme = Theme.of(context);
    final nom = bateau?.trim() ?? '';
    final etapes = [
      l.sosAfterStep1,
      l.sosAfterStep2(nom.isEmpty ? l.sosAfterUnknownBoat : nom),
      l.sosAfterStep3,
      l.sosAfterStep4,
      l.sosAfterStep5,
    ];
    return Scaffold(
      appBar: AppBar(
        title: Text(l.sosAfterTitle),
        automaticallyImplyLeading: false,
        backgroundColor: NlColors.alert,
        foregroundColor: NlColors.white,
      ),
      body: ListView(
        key: const Key('sos-after-screen'),
        padding: const EdgeInsets.all(20),
        children: [
          Text(
            l.sosAfterIntro,
            style: theme.textTheme.titleMedium?.copyWith(
              color: NlColors.alert,
              fontWeight: FontWeight.w700,
            ),
          ),
          const SizedBox(height: 16),
          for (final (i, t) in etapes.indexed)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: Text('${i + 1}. $t', style: theme.textTheme.bodyLarge),
            ),
          const SizedBox(height: 8),
          FilledButton(
            key: const Key('sos-after-ok'),
            onPressed: () => Navigator.of(context).pop(),
            child: Text(l.understood),
          ),
        ],
      ),
    );
  }
}

/// Note vocale en cours d'enregistrement : 1 minute au plus, arrêt
/// automatique (RG-JRN-04), sans mention de la limite à l'écran (Q-102,
/// proposition appliquée en attendant). Rend le fichier et la durée en
/// secondes.
class _EnregistrementVocal extends StatefulWidget {
  const _EnregistrementVocal({required this.medias});
  final Medias medias;

  @override
  State<_EnregistrementVocal> createState() => _EnregistrementVocalState();
}

class _EnregistrementVocalState extends State<_EnregistrementVocal> {
  int secondes = 0;
  Timer? minuterie;
  bool fini = false;

  @override
  void initState() {
    super.initState();
    minuterie = Timer.periodic(const Duration(seconds: 1), (_) {
      setState(() => secondes++);
      if (secondes >= 60) _arreter(); // 1 minute au plus
    });
  }

  Future<void> _arreter() async {
    if (fini) return;
    fini = true;
    minuterie?.cancel();
    final f = await widget.medias.arreterVocal();
    if (mounted) {
      Navigator.of(context)
          .pop(f == null ? null : (f, secondes == 0 ? 1 : secondes));
    }
  }

  @override
  void dispose() {
    minuterie?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return AlertDialog(
      icon: const Icon(Icons.mic, color: NlColors.alert, size: 40),
      title: Text(l.recording),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            fmtSeconds(secondes),
            style: const TextStyle(
              fontFamily: kMonoFont,
              fontSize: 32,
              fontWeight: FontWeight.w600,
            ),
          ),
          const SizedBox(height: 6),
          Text(l.recordingHintReal),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () async {
            fini = true;
            minuterie?.cancel();
            await widget.medias.annulerVocal();
            if (context.mounted) Navigator.of(context).pop();
          },
          child: Text(l.cancel),
        ),
        TextButton(onPressed: _arreter, child: Text(l.stopAndSend)),
      ],
    );
  }
}

/// Ligne du journal tenu sur le téléphone ; les noms de lieux viennent du
/// serveur (RG-JRN-10) et se lisent sur la page Web de la navigation.
class EvenementTile extends StatelessWidget {
  const EvenementTile({super.key, required this.evenement, this.onTap});
  final EvenementLocal evenement;

  /// Note, photo, note vocale, incident ou avarie : actions du journal
  /// (RG-JRN-06).
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final e = evenement;
    final (icone, titre) = iconeTitreEvenement(l, e.type);
    final p = e.position;
    final positionnable = const {
      'debut',
      'position_automatique',
      'position_manuelle',
      'sos',
      'fin',
    }.contains(e.type);
    final details = [
      if (e.texte != null && e.texte!.isNotEmpty) e.texte!,
      if (e.dureeSecondes != null) fmtSeconds(e.dureeSecondes!),
      if (p != null)
        '${p.latitude.toStringAsFixed(5)}, ${p.longitude.toStringAsFixed(5)}'
      else if (positionnable)
        l.gpsUnavailable,
    ];
    final sos = e.type == 'sos';
    // RG-JRN-11 : incident ou avarie mis en évidence, comme l'alerte SOS.
    final enEvidence = sos || e.type == 'incident';
    return ListTile(
      contentPadding: EdgeInsets.zero,
      onTap: onTap,
      trailing: onTap == null ? null : const Icon(Icons.more_vert),
      leading: Icon(icone, color: enEvidence ? NlColors.alert : NlColors.teal),
      title: Text(
        '${fmtTime(e.heure)} · $titre',
        style: TextStyle(
          fontWeight: FontWeight.w600,
          color: enEvidence ? NlColors.alert : null,
        ),
      ),
      subtitle: details.isEmpty ? null : Text(details.join('\n')),
    );
  }
}

/// Destination choisie sur une carte (RG-NAV-04) : un toucher place le point,
/// « Valider » le rend.
class DestinationCarteScreen extends StatefulWidget {
  const DestinationCarteScreen({super.key, this.initiale});
  final PositionGps? initiale;

  @override
  State<DestinationCarteScreen> createState() => _DestinationCarteScreenState();
}

class _DestinationCarteScreenState extends State<DestinationCarteScreen> {
  LatLng? point;

  @override
  void initState() {
    super.initState();
    final p = widget.initiale;
    if (p != null) point = LatLng(p.latitude, p.longitude);
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final p = point;
    return Scaffold(
      appBar: AppBar(
        title: Text(l.destinationOnMap),
        actions: [
          TextButton(
            key: const Key('destination-validate'),
            onPressed: p == null
                ? null
                : () => Navigator.of(context).pop(
                    PositionGps(
                      latitude: p.latitude,
                      longitude: p.longitude,
                      heureAcquisition: DateTime.now(),
                    ),
                  ),
            child: Text(l.validate),
          ),
        ],
      ),
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.all(12),
            child: Text(l.destinationMapHint),
          ),
          Expanded(
            child: FlutterMap(
              key: const Key('destination-map'),
              options: MapOptions(
                // Sans position connue : les côtes françaises.
                initialCenter: p ?? const LatLng(47.0, -2.5),
                initialZoom: p == null ? 6 : 11,
                backgroundColor: const Color(0xFFDCEFF8),
                onTap: (_, q) => setState(() => point = q),
              ),
              children: [
                if (SeaMap.tilesEnabled) ...[
                  TileLayer(
                    urlTemplate:
                        'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
                    userAgentPackageName: 'fr.nautilink.nautilink',
                  ),
                  TileLayer(
                    urlTemplate:
                        'https://tiles.openseamap.org/seamark/{z}/{x}/{y}.png',
                    userAgentPackageName: 'fr.nautilink.nautilink',
                  ),
                ],
                if (p != null)
                  MarkerLayer(
                    markers: [
                      Marker(
                        point: p,
                        width: 40,
                        height: 40,
                        alignment: Alignment.topCenter,
                        child: const Icon(
                          Icons.place,
                          color: NlColors.alert,
                          size: 40,
                        ),
                      ),
                    ],
                  ),
                // RG-NAV-29, D-180 : mention des fonds de carte.
                const MentionCarte(),
              ],
            ),
          ),
          if (p != null)
            Padding(
              padding: const EdgeInsets.all(12),
              child: Text(
                l.destinationPoint(
                  '${p.latitude.toStringAsFixed(5)}, ${p.longitude.toStringAsFixed(5)}',
                ),
              ),
            ),
          const PiedDePage(),
        ],
      ),
    );
  }
}

// ------------------------------------------------- paramètres navigation

/// « Paramètres navigation » (RG-NAV-42, D-216) : bateau, destination,
/// personnes à bord, fréquence et personnes alertées avec leurs cases de la
/// navigation en cours, changés par le serveur ; hors connexion, gardés sur
/// le téléphone et envoyés au retour (RG-COM-05).
class ParametresNavigationScreen extends StatefulWidget {
  const ParametresNavigationScreen({super.key});

  @override
  State<ParametresNavigationScreen> createState() =>
      _ParametresNavigationScreenState();
}

class _ParametresNavigationScreenState
    extends State<ParametresNavigationScreen> {
  String? bateauId;
  int personnes = 1;
  int frequence = 60;
  final destination = TextEditingController();

  /// Destination choisie sur une carte (RG-NAV-04, D-221).
  PositionGps? point;
  final email = <String>{}, sms = <String>{}, seulement = <String>{};
  bool pret = false, envoi = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (pret) return;
    pret = true;
    final depot = _depot(context);
    final n = depot.conduite.enCours;
    if (n == null) return;
    bateauId = n.bateauId;
    personnes = n.personnesABord.clamp(1, maxPersonnesABord).toInt();
    frequence = n.frequenceMinutes;
    destination.text = n.destination ?? '';
    point = n.destinationPosition;
    for (final c in depot.contacts) {
      if (n.personnesAlertees.contains(c.id)) email.add(c.id);
      if (n.recoitSms(c.id)) sms.add(c.id);
      if (n.alerteSeule(c.id)) seulement.add(c.id);
    }
  }

  @override
  void dispose() {
    destination.dispose();
    super.dispose();
  }

  Future<void> _enregistrer() async {
    final depot = _depot(context);
    final l = AppLocalizations.of(context);
    final messager = ScaffoldMessenger.of(context);
    setState(() => envoi = true);
    final refus = await depot.changerParametres(
      bateau: depot.bateaux.where((b) => b.id == bateauId).firstOrNull,
      destination: destination.text,
      destinationPosition: point,
      personnesABord: personnes,
      frequenceMinutes: frequence,
      casesAmis: NavigationLocale.cases(
        [for (final c in depot.contacts) c.id],
        email: email,
        sms: depot.canalSms.disponible ? sms : null,
        seulement: seulement,
      ),
    );
    if (!mounted) return;
    setState(() => envoi = false);
    final attente = depot.conduite.enCours?.parametresEnAttente != null;
    final texte = refus != null
        ? (refus.message.isNotEmpty ? refus.message : l.errorGeneric)
        : (attente ? l.voyageParamsPending : l.voyageParamsSaved);
    messager.showSnackBar(
      SnackBar(content: Text(texte, key: const Key('params-result'))),
    );
    if (refus == null) Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    final depot = _depot(context);
    final l = AppLocalizations.of(context);
    final bateaux = depot.bateaux;
    final amis = depot.contacts;
    final smsCircuit = depot.canalSms.disponible;
    final petit = Theme.of(context).textTheme.bodySmall;
    if (!frequencies.contains(frequence)) frequence = 60;
    Widget coche(String cle, Set<String> s, String id, bool possible) => Center(
      child: Checkbox(
        key: Key('params-$cle-$id'),
        value: s.contains(id),
        onChanged: possible
            ? (v) => setState(() => v == true ? s.add(id) : s.remove(id))
            : null,
      ),
    );
    return Scaffold(
      appBar: AppBar(title: Text(l.voyageParams)),
      body: ListView(
        padding: const EdgeInsets.all(20),
        children: [
          if (bateaux.any((b) => b.id == bateauId)) ...[
            DropdownButtonFormField<String>(
              key: const Key('params-boat'),
              isExpanded: true,
              initialValue: bateauId,
              decoration: InputDecoration(
                labelText: l.boat,
                border: const OutlineInputBorder(),
              ),
              items: [
                for (final b in bateaux)
                  DropdownMenuItem(value: b.id, child: Text(b.nom)),
              ],
              onChanged: (v) => setState(() => bateauId = v ?? bateauId),
            ),
            const SizedBox(height: 16),
          ],
          TextField(
            key: const Key('params-destination'),
            controller: destination,
            decoration: InputDecoration(
              labelText: l.destinationOptional,
              border: const OutlineInputBorder(),
            ),
          ),
          // RG-NAV-04, D-221 : ou un point choisi sur une carte.
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              key: const Key('params-destination-map'),
              icon: const Icon(Icons.map_outlined),
              label: Text(l.destinationOnMap),
              onPressed: () async {
                final p = await Navigator.of(context).push<PositionGps>(
                  MaterialPageRoute(
                    builder: (_) => DestinationCarteScreen(
                      initiale: point ?? depot.positions.derniereConnue,
                    ),
                  ),
                );
                if (p != null && mounted) setState(() => point = p);
              },
            ),
          ),
          if (point != null)
            ListTile(
              contentPadding: EdgeInsets.zero,
              leading: const Icon(Icons.place, color: NlColors.teal),
              title: Text(
                l.destinationPoint(coordonnees(point!)),
                key: const Key('params-destination-point'),
              ),
              trailing: IconButton(
                key: const Key('params-destination-remove'),
                tooltip: l.destinationRemovePoint,
                icon: const Icon(Icons.close),
                onPressed: () => setState(() => point = null),
              ),
            ),
          const SizedBox(height: 16),
          DropdownButtonFormField<int>(
            key: const Key('params-persons'),
            isExpanded: true,
            initialValue: personnes,
            menuMaxHeight: 320,
            decoration: InputDecoration(
              labelText: l.personsOnBoard,
              border: const OutlineInputBorder(),
            ),
            items: [
              for (var i = 1; i <= maxPersonnesABord; i++)
                DropdownMenuItem(value: i, child: Text('$i')),
            ],
            onChanged: (v) => setState(() => personnes = v ?? personnes),
          ),
          const SizedBox(height: 16),
          DropdownButtonFormField<int>(
            key: const Key('params-frequency'),
            isExpanded: true,
            initialValue: frequence,
            decoration: InputDecoration(
              labelText: l.autoFrequency,
              border: const OutlineInputBorder(),
            ),
            items: [
              for (final f in frequencies)
                DropdownMenuItem(value: f, child: Text(frequencyLabel(l, f))),
            ],
            onChanged: (v) => setState(() => frequence = v ?? frequence),
          ),
          const SizedBox(height: 20),
          Text(
            l.alertedPersons,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          if (amis.isEmpty)
            Text(l.noAlertablePerson)
          else
            Table(
              columnWidths: const {
                0: FlexColumnWidth(),
                1: FixedColumnWidth(76),
                2: FixedColumnWidth(60),
                3: FixedColumnWidth(60),
              },
              defaultVerticalAlignment: TableCellVerticalAlignment.middle,
              children: [
                TableRow(
                  children: [
                    const SizedBox.shrink(),
                    Center(
                      child: Text(
                        l.alertOnly,
                        style: petit,
                        textAlign: TextAlign.center,
                      ),
                    ),
                    Center(child: Text(l.alertByEmail, style: petit)),
                    if (smsCircuit)
                      Center(child: Text(l.alertBySms, style: petit)),
                  ],
                ),
                for (final c in amis)
                  TableRow(
                    children: [
                      Text(c.nom),
                      coche('only', seulement, c.id, true),
                      coche(
                        'email',
                        email,
                        c.id,
                        (c.email?.trim().isNotEmpty ?? false) ||
                            c.utilisateurId != null,
                      ),
                      if (smsCircuit)
                        coche(
                          'sms',
                          sms,
                          c.id,
                          c.telephone?.trim().isNotEmpty ?? false,
                        ),
                    ],
                  ),
              ],
            ),
          const SizedBox(height: 20),
          FilledButton(
            key: const Key('params-save'),
            onPressed: envoi ? null : _enregistrer,
            child: Text(l.save),
          ),
          const SizedBox(height: 16),
          const PiedDePage(),
        ],
      ),
    );
  }
}
