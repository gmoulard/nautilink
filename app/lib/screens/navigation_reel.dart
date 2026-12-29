import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart' show LatLng;
import 'package:url_launcher/url_launcher.dart';

import '../reel/journal_affiche.dart';
import '../reel/route_voile_source.dart';
import '../reel/tuiles_prechargement.dart';
import '../data.dart';
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/api.dart';
import '../reel/conduite.dart';
import '../reel/cap_boussole.dart';
import '../reel/depot_reel.dart';
import '../reel/meteo_instant.dart';
import '../reel/file_attente.dart';
import '../reel/gps.dart';
import '../reel/historique_vitesse.dart' show heureMinute;
import '../reel/medias.dart';
import '../reel/sms.dart';
import '../reel/sms_navigation.dart';
import '../reel/telephone.dart';
import '../theme.dart';
import 'pied.dart';
import 'source_photo.dart';
import 'recapitulatif_reel.dart';
import 'bateaux.dart' show FicheBateauScreen;
import 'compte_par_defaut.dart';
import 'couverture_calque.dart';
import 'connexion.dart';
import 'dashboard.dart' show SeaMap;
import 'detail_reel.dart' show DetailNavigationScreen;
import 'home.dart';
import 'mode_nuit.dart';
import 'navigation.dart';
import 'suivi_reel.dart';
import 'polaire_directe.dart';
import 'vitesse_cap.dart';
import 'carte_cap.dart';
import 'instrument_meteo.dart';
import 'instrument_tangage.dart';
import 'instrument_rose_courbes.dart';
import 'instruments.dart';

/// Écrans de la navigation de la vraie application (D-127) : mêmes écrans que
/// la démonstration (`navigation.dart`), branchés sur le serveur par
/// [ConduiteNavigation] et la file d'attente.

DepotReel _depot(BuildContext context) => DepotScope.of(context) as DepotReel;

/// Résultat de chaque circuit d'un envoi, affiché dans la fenêtre « OK »
/// (RG-COM-03) : serveur, puis SMS (Android seulement, RG-IOS-02).
/// Cause d'une position manquante, dite à l'écran (RG-AND-03, RG-IOS-11).
String? texteCauseSansPosition(AppLocalizations l, CauseSansPosition? c) =>
    switch (c) {
      CauseSansPosition.refusee => l.positionCauseDenied,
      CauseSansPosition.systemeCoupe => l.positionCauseOff,
      CauseSansPosition.delai => l.positionCauseTimeout,
      null => null,
    };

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

/// Explication de l'autorisation d'envoi de SMS, au démarrage d'une
/// navigation et non au premier SOS (RG-AND-02, étude des autorisations
/// § 4), quand un ami a un numéro ou que le navigateur reçoit la copie
/// des SMS ; « Ouvrir les paramètres » mène à la page de l'application
/// dans les paramètres d'Android, sans demande à l'écran, qu'Android bloque
/// pour une application installée hors Google Play (D-286).
Future<void> demanderSms(BuildContext context, DepotReel depot) async {
  final canal = depot.canalSms;
  // iPhone : aucune permission à demander (D-303).
  if (!canal.automatique || await canal.autorise()) return;
  // Amis avec un numéro, ou copie des SMS au navigateur (RG-SMS-08).
  final utile =
      (depot.profil?.telephone?.trim().isNotEmpty ?? false) ||
      depot.contacts.any((c) => c.telephone?.isNotEmpty ?? false);
  if (!utile || !context.mounted) return;
  final l = AppLocalizations.of(context);
  final ok = await showDialog<bool>(
    context: context,
    builder: (ctx) => AlertDialog(
      icon: const Icon(Icons.sms_outlined, color: NlColors.teal, size: 36),
      title: Text(l.smsPermissionTitle),
      content: Text(l.smsPermissionExplain),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(ctx, false),
          child: Text(l.later),
        ),
        FilledButton(
          onPressed: () => Navigator.pop(ctx, true),
          child: Text(l.smsPermissionOpen),
        ),
      ],
    ),
  );
  if (ok == true) await canal.ouvrirParametres();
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

/// iPhone, au premier « Démarrer navigation » réussi (RG-IOS-08,
/// D-21dec26-12:33-725) : une phrase explique pourquoi, puis iOS demande
/// « Toujours ». Refusée, rien ne bloque : la navigation continue avec
/// « Pendant l'utilisation », sans relance ni notification.
Future<void> proposerToujours(BuildContext context, DepotReel depot) async {
  final r = depot.reprise;
  if (r == null || depot.session.toujoursPropose) return;
  try {
    if (await r.autorisation() == 'toujours') {
      await depot.session.proposerToujours();
      return;
    }
    if (!context.mounted) return;
    final l = AppLocalizations.of(context);
    await showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (ctx) => AlertDialog(
        key: const Key('proposer-toujours'),
        icon: const Icon(Icons.location_on, color: NlColors.teal, size: 36),
        title: Text(l.alwaysTitle),
        content: Text(l.alwaysExplain),
        actions: [
          FilledButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(l.continueLabel),
          ),
        ],
      ),
    );
    await depot.session.proposerToujours();
    await r.demanderToujours();
  } catch (e) {
    debugPrint('Toujours : $e');
  }
}

// ---------------------------------------------------------------- démarrage

/// Bateau de la dernière navigation du compte ; `null` sans navigation.
String? _dernierBateau(DepotReel depot) {
  String? dernier;
  DateTime? plusRecent;
  for (final n in depot.navigations) {
    if (n.bateauId == null) continue;
    if (plusRecent == null || n.debut.isAfter(plusRecent)) {
      plusRecent = n.debut;
      dernier = n.bateauId;
    }
  }
  return dernier;
}

/// « Démarrer navigation » de la vraie application : écran de démarrage,
/// sans rappel avant la première navigation (RG-NAV-23 abandonnée, D-280).
/// [reprise] : détail de la navigation reprise par « Reprendre »
/// (RG-NAV-81), dont les réglages préremplissent l'écran.
Future<void> openStartReel(
  BuildContext context, {
  Map<String, Object?>? reprise,
}) async {
  final depot = _depot(context);
  var bateaux = depot.bateaux;
  if (!context.mounted) return;
  if (bateaux.isEmpty) {
    // Compte sans bateau : « Mon bateau » (voilier) créé d'office, puis
    // l'écran de démarrage (RG-NAV-34, D-294).
    try {
      await depot.enregistrerBateau(null, {
        'nom': 'Mon bateau',
        'type': 'voilier',
      });
    } catch (e) {
      if (!context.mounted) return;
      final l = AppLocalizations.of(context);
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(messageErreur(l, e))));
      return;
    }
    if (!context.mounted) return;
    bateaux = depot.bateaux;
    if (!context.mounted || bateaux.isEmpty) return;
  }
  // Bateau de la dernière navigation du compte, choisi d'office (RG-NAV-34).
  var dernier = _dernierBateau(depot);
  final fiche = reprise?['fiche'] ?? reprise?['bateau'];
  if (fiche is Map && fiche['id'] is String) dernier = fiche['id'] as String;
  if (!context.mounted) return;
  await Navigator.of(context).push(
    MaterialPageRoute(
      builder: (_) => StartReelScreen(
        bateaux: bateaux,
        bateauInitialId: dernier,
        reprise: reprise,
      ),
    ),
  );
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
  const StartReelScreen({
    super.key,
    required this.bateaux,
    this.bateauInitialId,
    this.reprise,
  });
  final List<BateauNl> bateaux;

  /// Navigation reprise (RG-NAV-81), lue du serveur.
  final Map<String, Object?>? reprise;

  /// Bateau de la dernière navigation du compte : choisi d'office ; sans
  /// lui, le premier de la liste.
  final String? bateauInitialId;

  @override
  State<StartReelScreen> createState() => _StartReelScreenState();
}

class _StartReelScreenState extends State<StartReelScreen> {
  /// Bateaux du menu ; refaits après « Ajouter un bateau ».
  late List<BateauNl> bateaux = List.of(widget.bateaux);
  late int bateau = () {
    final i = widget.bateaux.indexWhere((b) => b.id == widget.bateauInitialId);
    return i < 0 ? 0 : i;
  }();
  int? personnes;

  /// Personnes cochées « E-mail » (alertes du serveur : e-mails et
  /// notifications) et « SMS » (SMS du téléphone), toutes cochées au départ
  /// (RG-NAV-25, D-166).
  Set<String>? alertees;
  Set<String>? alerteesSms;

  Map<String, bool>? smsParType;
  bool? smsActifs;
  bool envoi = false;
  late final destination = TextEditingController(
    text: switch (widget.reprise?['destination']) {
      {'texte': final String t} => t,
      _ => '',
    },
  );

  /// Amis décochés « E-mail » et « SMS » dans la navigation reprise ; un ami
  /// absent de ses cases reste coché (RG-NAV-25, RG-NAV-81).
  late final Set<String> _sansEmail = _decoches('email');
  late final Set<String> _sansSms = _decoches('sms');

  Set<String> _decoches(String canal) => {
    for (final c in (widget.reprise?['casesAmis'] as List?) ?? const [])
      if (c is Map && c['contactId'] is String && c[canal] == false)
        c['contactId'] as String,
  };

  /// Chef de bord (RG-NAV-35) : prérempli avec le nom du navigateur.
  TextEditingController? chef;

  /// Personnes ajoutées par « Ajouter une personne » (RG-NAV-26) : nouveaux
  /// contacts, cochés, enregistrés au démarrage avec le périmètre choisi
  /// (RG-PAR-02) ; « Cette navigation seulement » vise la navigation qui
  /// démarre.
  final nouvelles = <({String id, Contact c, String perimetre})>[];

  @override
  void dispose() {
    destination.dispose();
    chef?.dispose();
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
      frequenceParDefaut: p?.frequenceParDefaut ?? 30,
    );
  }

  static const _typesSms = {
    'debut': SmsType.start,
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
                      value: p?.smsParType[e.key] ?? smsParDefaut(e.key),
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

  /// « Ajouter un bateau » du menu : la fiche d'un nouveau bateau s'ouvre ;
  /// au retour, la liste est refaite et le bateau créé est choisi.
  Future<void> _ajouterBateau() async {
    final depot = _depot(context);
    final avant = {for (final b in bateaux) b.id};
    final choisi = bateaux[bateau].id;
    await Navigator.of(
      context,
    ).push(MaterialPageRoute(builder: (_) => FicheBateauScreen(depot: depot)));
    final liste = depot.bateaux;
    if (!mounted) return;
    setState(() {
      bateaux = liste;
      final neuf = liste.indexWhere((b) => !avant.contains(b.id));
      final garde = liste.indexWhere((b) => b.id == choisi);
      bateau = neuf >= 0 ? neuf : (garde >= 0 ? garde : 0);
    });
  }

  Future<void> _demarrer() async {
    final depot = _depot(context);
    final l = AppLocalizations.of(context);
    // RG-CPT-20 : compte par défaut sans nom, nom demandé avant le premier
    // envoi aux amis ; sans ami, personne n'est prévenu : pas de nom (D-397).
    final sansAmi = _alertables(depot).isEmpty && nouvelles.isEmpty;
    if (!sansAmi && !await demanderNomSiBesoin(context)) return;
    if (!mounted) return;
    setState(() => envoi = true);
    try {
      await _expliquerPosition();
      if (!mounted) return;
      await demanderSms(context, depot);
      if (!mounted) return;
      await proposerBatterie(context, depot);
      await depot.autoriserAvisDeCloture();
      // Notification après une relance par iOS (D-21dec26-12:33-725).
      depot.textesReprise = (l.resumeNotifTitle, l.resumeNotifText);
      final n = await depot.demarrer(
        bateau: bateaux[bateau],
        personnesABord: personnes!,
        personnesAlertees: alertees!.toList(),
        personnesSms: depot.canalSms.disponible ? alerteesSms!.toList() : null,
        casesAmis: NavigationLocale.cases(
          [
            for (final c in _alertables(depot)) c.id,
            for (final x in nouvelles) x.id,
          ],
          email: alertees!,
          sms: depot.canalSms.disponible ? alerteesSms! : null,
        ),
        destination: destination.text,
        parametres: _parametres(depot),
        surCarte: () => choisirPositionSurCarte(context),
        chefDeBord: chef?.text,
      );
      if (!mounted) return;
      await proposerToujours(context, depot);
      if (!mounted) return;
      await _enregistrerNouvelles(depot, n.id);
      final etat = await depot.file.etat('demarrage:${n.id}');
      // Lien public donné par le serveur, pour le SMS de début (D-247).
      if (etat.recu) await depot.relireLienPublic();
      // SMS de début (RG-NAV-08, RG-SMS-03), laissé au serveur sans la
      // permission quand il a reçu le début (D-350).
      final sms = depot.canalSms.disponible
          ? await depot.sms.ordinaire(
              n,
              'debut',
              defaut: depot.parametres,
              position: n.journal.firstOrNull?.position,
              recu: etat.recu,
            )
          : null;
      // Plus de SMS météo : la météo du départ part par l'e-mail du
      // serveur (RG-SMS-10, RG-NOT-07, D-411).
      if (!mounted) return;
      await Navigator.of(context).pushReplacement(
        MaterialPageRoute(
          builder: (_) => NavigationReelScreen(
            resultat: (
              l.voyageStarted,
              [
                ...lignesResultat(l, etat, sms: sms),
                // Début sans position : la cause (RG-AND-03, RG-IOS-11).
                if (n.journal.firstOrNull?.position == null)
                  ?texteCauseSansPosition(l, depot.positions.causeSansPosition),
              ],
            ),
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
    personnes ??= depot.session.dernierNombrePersonnes
        .clamp(1, maxPersonnesABord)
        .toInt();
    chef ??= TextEditingController(
      text:
          (widget.reprise?['chefDeBord'] as String?) ??
          depot.profil?.nom.trim() ??
          '',
    );
    final smsCircuit = depot.canalSms.disponible;
    alertees ??= {
      for (final c in alertables)
        if (_emailPossible(c) && !_sansEmail.contains(c.id)) c.id,
    };
    alerteesSms ??= {
      for (final c in alertables)
        if (_smsPossible(c) && !_sansSms.contains(c.id)) c.id,
    };
    // TODO-5.14, D-298 : amis dans un tableau sans bordure, colonnes nom,
    // « E-mail » et « SMS » (RG-IOS-02).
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
                // RG-NAV-02 : menu déroulant de tous les bateaux, même avec
                // un seul, avec « Ajouter un bateau » en dernier ; celui de
                // la dernière navigation est choisi d'office.
                DropdownButtonFormField<int>(
                  key: const Key('start-boat'),
                  isExpanded: true,
                  initialValue: bateau,
                  decoration: InputDecoration(
                    labelText: l.boat,
                    border: const OutlineInputBorder(),
                  ),
                  items: [
                    for (var i = 0; i < bateaux.length; i++)
                      DropdownMenuItem(value: i, child: Text(bateaux[i].nom)),
                    DropdownMenuItem(
                      value: -1,
                      key: const Key('start-boat-add'),
                      child: Row(
                        children: [
                          const Icon(Icons.add),
                          const SizedBox(width: 8),
                          Flexible(child: Text(l.boatAdd)),
                        ],
                      ),
                    ),
                  ],
                  onChanged: (v) {
                    if (v == -1) {
                      unawaited(_ajouterBateau());
                    } else {
                      setState(() => bateau = v ?? 0);
                    }
                  },
                ),
                const SizedBox(height: 16),
                // RG-NAV-04, D-331 : destination facultative, tapée ou
                // nommée d'après un point touché sur une carte (la cible à
                // droite du champ) ; seul le nom du lieu est gardé.
                ChampDestination(
                  key: const Key('start-destination-row'),
                  controller: destination,
                  champKey: const Key('start-destination'),
                  cibleKey: const Key('start-destination-map'),
                  labelText: l.destinationOptional,
                  hintText: l.destinationHint,
                  initiale: () => depot.positions.derniereConnue,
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
                // RG-NAV-35 : chef de bord, prérempli avec le nom du
                // navigateur, modifiable pour cette navigation.
                TextField(
                  key: const Key('start-skipper'),
                  controller: chef,
                  maxLength: 200,
                  textCapitalization: TextCapitalization.words,
                  decoration: InputDecoration(
                    labelText: l.recapSkipper,
                    prefixIcon: const Icon(Icons.person),
                    border: const OutlineInputBorder(),
                  ),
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
                // RG-NAV-25 : amis alertés, tous cochés.
                Text(
                  l.alertedFriends,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                const SizedBox(height: 4),
                // D-359 : sans aucun ami, personne ne recevra le SOS.
                if (alertables.isEmpty && nouvelles.isEmpty)
                  Text(
                    l.noAlertablePerson,
                    key: const Key('start-no-friend'),
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.error,
                      fontWeight: FontWeight.bold,
                    ),
                  )
                else
                  // RG-NAV-25, D-298 : cases « E-mail » et « SMS » par ami ;
                  // le SOS part à tous les amis.
                  Table(
                    key: const Key('alerted-table'),
                    columnWidths: const {
                      0: FlexColumnWidth(),
                      1: FixedColumnWidth(60),
                      2: FixedColumnWidth(60),
                    },
                    defaultVerticalAlignment: TableCellVerticalAlignment.middle,
                    children: [
                      TableRow(
                        children: [
                          const SizedBox.shrink(),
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
                // RG-IOS-02, RG-IOS-04 : sur iPhone, SMS préremplis à envoyer
                // soi-même ; amis sans e-mail.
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
                // Plus d'encadré « Sans autorisation d'envoi de SMS… » ni
                // « Vous n'avez aucun ami… » / « aucun ami coché » (D-280).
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
class NavigationReelScreen extends StatelessWidget {
  const NavigationReelScreen({super.key, this.resultat});

  /// Résultat du démarrage à afficher à l'ouverture (RG-COM-03).
  final (String, List<String>)? resultat;

  /// Le thème de nuit est au-dessus de l'état de l'écran : ses boîtes de
  /// dialogue le prennent aussi (RG-NAV-46).
  @override
  Widget build(BuildContext context) =>
      ThemeNuit(child: _NavigationReel(resultat: resultat));
}

class _NavigationReel extends StatefulWidget {
  const _NavigationReel({this.resultat});
  final (String, List<String>)? resultat;

  @override
  State<_NavigationReel> createState() => _NavigationReelScreenState();
}

class _NavigationReelScreenState extends State<_NavigationReel> {
  Timer? ticker;
  bool envoi = false;
  bool propositionOuverte = false;

  /// Fin confirmée, envoi en cours : l'écran dit « Navigation terminée, en
  /// cours d'envoi » au lieu de « Aucune navigation en cours » (D-166).
  bool finEnCours = false;

  /// RG-NAV-24 : « Terminer la navigation » ou « Continuer » après 2 heures
  /// sans éloignement de plus de 10 mètres.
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
        // D-454 : heure réelle de la fin, demandée après la proposition.
        final finReelle = await _demanderFinReelle(depot);
        propositionOuverte = false;
        if (finReelle == null || !mounted) return;
        await _terminer(depot, confirme: true, finReelle: finReelle);
      } else {
        await depot.conduite.continuer();
        propositionOuverte = false;
      }
    });
  }

  /// RG-NAV-85, RG-NAV-86 : « Est-ce une navigation longue ? », puis chaque
  /// semaine « Faut-il continuer la navigation ? » ; la fenêtre se ferme
  /// seule si la réponse vient d'ailleurs ou si la navigation est arrêtée.
  void _demanderNavigationLongue(DepotReel depot) {
    final c = depot.conduite;
    if (propositionOuverte || envoi || !c.questionLongue) return;
    propositionOuverte = true;
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      await c.verifierQuestionLongue(); // le délai de réponse commence
      if (!mounted || !c.questionLongue) {
        propositionOuverte = false;
        return;
      }
      final l = AppLocalizations.of(context);
      final deja = c.dejaLongue;
      var fermee = false;
      final fin = await showDialog<bool>(
        context: context,
        barrierDismissible: false,
        builder: (ctx) => PopScope(
          canPop: false,
          child: ListenableBuilder(
            listenable: c,
            builder: (ctx, _) {
              final arret = c.arretSansReponseLe;
              if (arret == null && !fermee) {
                fermee = true;
                WidgetsBinding.instance.addPostFrameCallback((_) {
                  if (ctx.mounted) Navigator.pop(ctx);
                });
              }
              void repondre(bool fin) {
                if (fermee) return;
                fermee = true;
                Navigator.pop(ctx, fin);
              }

              return AlertDialog(
                key: const Key('question-longue'),
                title: Text(
                  deja ? l.longVoyageContinueQuestion : l.longVoyageQuestion,
                ),
                content: Text(
                  [
                    deja ? l.longVoyageContinueText : l.longVoyageText,
                    if (arret != null) l.longVoyageStop(fmtTime(arret)),
                  ].join(' '),
                ),
                actions: [
                  TextButton(
                    key: const Key('question-longue-continuer'),
                    onPressed: () => repondre(false),
                    child: Text(deja ? l.continueLabel : l.longVoyage),
                  ),
                  FilledButton(
                    onPressed: () => repondre(true),
                    child: Text(l.endVoyage),
                  ),
                ],
              );
            },
          ),
        ),
      );
      if (fin == false) await c.confirmerNavigationLongue();
      propositionOuverte = false;
      if (fin == true && mounted) await _terminer(depot, confirme: true);
    });
  }

  /// D-454 : « À quelle heure la navigation s'est-elle réellement
  /// terminée ? », heure proposée : le début de l'immobilité du bateau,
  /// modifiable (« Modifier l'heure »), ramenée entre le début de la
  /// navigation et maintenant. Rend nul sur « Annuler ».
  Future<DateTime?> _demanderFinReelle(DepotReel depot) async {
    final l = AppLocalizations.of(context);
    final c = depot.conduite;
    var heure = c.bornerFin(c.debutImmobilite ?? c.maintenant);
    return showDialog<DateTime>(
      context: context,
      barrierDismissible: false,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, majEtat) => AlertDialog(
          title: Text(l.realEndQuestion),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                heureMinute(heure),
                key: const Key('fin-reelle-heure'),
                style: Theme.of(ctx).textTheme.headlineMedium,
              ),
              TextButton(
                key: const Key('fin-reelle-modifier'),
                onPressed: () async {
                  final h = await showTimePicker(
                    context: ctx,
                    initialTime: TimeOfDay.fromDateTime(heure),
                  );
                  if (h == null) return;
                  var choisie = DateTime(
                    heure.year,
                    heure.month,
                    heure.day,
                    h.hour,
                    h.minute,
                  );
                  // Une heure à venir désigne la veille (navigation de nuit).
                  if (choisie.isAfter(c.maintenant)) {
                    choisie = choisie.subtract(const Duration(days: 1));
                  }
                  majEtat(() => heure = c.bornerFin(choisie));
                },
                child: Text(l.changeTime),
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx),
              child: Text(l.cancel),
            ),
            FilledButton(
              key: const Key('fin-reelle-terminer'),
              onPressed: () => Navigator.pop(ctx, heure),
              child: Text(l.endVoyage),
            ),
          ],
        ),
      ),
    );
  }

  /// Envoi par le navigateur, puis SMS prérempli de ce [type] (RG-SMS-03),
  /// puis résultat de chaque circuit (RG-COM-03).
  Future<void> _envoyer(
    String titre,
    String type,
    Future<EtatEnvoi?> Function() f,
  ) async {
    if (envoi) return;
    final l = AppLocalizations.of(context);
    final depot = _depot(context);
    setState(() => envoi = true);
    EtatEnvoi? etat;
    (IssueSms, int)? sms;
    String? cause;
    try {
      etat = await f();
      final n = depot.conduite.enCours;
      // Position manquante : la cause (RG-AND-03, RG-IOS-11).
      if (etat != null && n != null && n.journal.isNotEmpty) {
        if (n.journal.last.position == null) {
          cause = texteCauseSansPosition(l, depot.positions.causeSansPosition);
        }
      }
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
    await showSendResult(context, etat.refuse ? l.sendRefused : titre, [
      ...lignesResultat(l, etat, sms: sms),
      ?cause,
    ]);
  }

  /// « Terminer la navigation » : confirmation, fin envoyée (ou gardée sans
  /// Internet, RG-NAV-14), résultat, puis récapitulatif de la navigation
  /// dans l'application, sans ouvrir l'Application web (RG-NAV-13, D-190) ;
  /// hors connexion, fait avec les données du téléphone.
  Future<void> _terminer(
    DepotReel depot, {
    bool confirme = false,
    DateTime? finReelle,
  }) async {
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
    final fin = finReelle == null
        ? depot.conduite.maintenant
        : depot.conduite.bornerFin(finReelle);
    final r = await depot.terminer(finReelle: finReelle);
    if (r == null) {
      if (!mounted) return;
      setState(() {
        envoi = false;
        finEnCours = false;
      });
      return;
    }
    final (_, etat) = r;
    // Écran quitté pendant l'envoi : les SMS de fin partent quand même.
    // SMS de fin (RG-NAV-13, RG-SMS-03), avec la position de fin ; laissé au
    // serveur sans la permission quand il a reçu la fin (D-350).
    final sms = avant != null && depot.canalSms.disponible && !etat.refuse
        ? await depot.sms.ordinaire(
            avant,
            'fin',
            defaut: depot.parametres,
            position: depot.conduite.derniereFin,
            recu: etat.recu,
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
    // Fin reçue : l'écran d'une navigation ouverte depuis la liste
    // (TODO-6.72) ; sinon, récapitulatif fait sur le téléphone (RG-NAV-14).
    await nav.pushReplacement(
      MaterialPageRoute<void>(
        builder: (_) => etat.recu
            ? DetailNavigationScreen(navigationId: avant.id, apresFin: true)
            : RecapitulatifScreen(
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
          builder: (_) =>
              ThemeNuit(child: NavigationSuivieScreen(navigationId: n.id)),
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
  /// D-225) ; pour un incident, texte et pièce jointe facultatifs,
  /// photo ou note vocale, photo ou note vocale (RG-JRN-11, D-165).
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
              // RG-JRN-11 : texte obligatoire pour une note, facultatif pour
              // un incident ; sans texte, la fenêtre d'une note reste ouverte.
              onPressed: () {
                final texte = sansModele(c.text, modele);
                if (texte.isEmpty && !incident) return;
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
      if (!mounted) return null;
      final galerie = await choisirSourcePhoto(context);
      if (galerie == null) return null;
      final f = await medias.photo(id, galerie: galerie);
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
      builder: (_) => EnregistrementVocal(medias: medias),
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
      final etat = await _incident(depot, s);
      // GPS sans position : celle de l'incident se choisit sur la carte et
      // part comme une position manuelle (RG-WEB-05, D-302, D-414).
      if (etat != null &&
          !etat.refuse &&
          mounted &&
          depot.positions.causeSansPosition != null) {
        final choisie = await choisirPositionSurCarte(context);
        if (choisie != null) await depot.conduite.positionChoisie(choisie);
      }
      return etat;
    });
  }

  bool _ouvreMeteo = false;

  /// « Météo » (RG-NAV-45, D-346) : ouvre directement le site choisi dans
  /// « Paramètres » ; sans réponse du serveur, propose la météo marine de
  /// Météo-France.
  Future<void> _meteo(DepotReel depot, PositionGps? position) async {
    if (_ouvreMeteo) return;
    _ouvreMeteo = true;
    final l = AppLocalizations.of(context);
    String? lien;
    try {
      lien = await depot.lienMeteo(position) ?? meteoMarineUrl;
    } catch (_) {
      if (!mounted) return;
      lien = await showDialog<String>(
        context: context,
        builder: (c) => AlertDialog(
          content: Text(l.weatherSitesError, key: const Key('weather-error')),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(c).pop(),
              child: Text(l.cancel),
            ),
            TextButton(
              key: const Key('weather-fallback'),
              onPressed: () => Navigator.of(c).pop(meteoMarineUrl),
              child: Text(l.weatherMeteoFrance),
            ),
          ],
        ),
      );
    } finally {
      _ouvreMeteo = false;
    }
    if (lien != null) await ouvrirLien(Uri.parse(lien));
  }

  /// Instruments de « Instruments », dans l'ordre (RG-NAV-73,
  /// D-20dec26-17:58-54, D-20dec26-20:07-940) : « Rose & courbes »,
  /// « Vitesse & cap », « Polaire en direct », « Carte », « Tangage & roulis ».
  /// Météo à la dernière position connue du GPS (RG-NAV-83) ; nul sans
  /// position ou sans réponse du serveur.
  Future<MeteoInstant?> _meteoInstant(DepotReel depot, String id) async {
    final p =
        depot.positions.derniereConnue ??
        await depot.positions.positionActuelle();
    if (p == null) return null;
    final r = await depot.api.appelObjet(
      'GET',
      '/v1/navigations/$id/meteo-instant',
      parametres: {'latitude': '${p.latitude}', 'longitude': '${p.longitude}'},
    );
    await garderMeteo(r);
    return MeteoInstant.depuisJson(r);
  }

  /// Demande la météo avant l'ouverture de l'instrument (RG-NAV-83), au plus
  /// une fois par minute.
  DateTime? _meteoPrechargee;

  void _prechargerMeteo(DepotReel depot, String id) {
    final t = DateTime.now();
    if (_meteoPrechargee != null &&
        t.difference(_meteoPrechargee!) < const Duration(minutes: 1)) {
      return;
    }
    final m = derniereMeteoInstant;
    if (m != null && t.difference(m.releveeLe) < const Duration(minutes: 10)) {
      return;
    }
    _meteoPrechargee = t;
    unawaited(releverUneFois(() => _meteoInstant(depot, id)));
  }

  List<Instrument> _instruments(
    DepotReel depot,
    String navigationId,
    CapBoussole? boussole,
  ) {
    final c = depot.conduite;
    Map<String, Object?>? vent() => c.enCours?.dernierVent;
    List<MesureVitesse> journal() => depot.journalGps.pour(c.enCours?.id);
    // L'écran « Instruments » garde lui-même l'écran allumé.
    Future<void> rien(bool _) async {}
    return [
      // La rose et les courbes sur une seule page ; la rose gère elle-même
      // le toucher et le glissement, le doigt règle les courbes.
      Instrument(
        cle: 'rose-courbes',
        nom: (l) => l.instrumentRose,
        bordSeulement: true,
        construire: (_, aller) => InstrumentRoseCourbes(
          boussole: boussole,
          positions: depot.positions,
          unite: depot.uniteVitesse,
          ventRecu: vent,
          journal: journal,
          aller: aller,
        ),
      ),
      Instrument(
        cle: 'vitesse-cap',
        nom: (l) => l.speedCourseButton,
        construire: (_, _) => VitesseCapScreen(
          boussole: boussole,
          positions: depot.positions,
          unite: depot.uniteVitesse,
          ventRecu: vent,
          journal: journal,
          ecranAllume: rien,
          boutonsDuBas: false,
        ),
      ),
      Instrument(
        cle: 'polaire',
        nom: (l) => l.livePolar,
        construire: (_, _) => PolaireDirecteScreen(
          depot: depot,
          navigationId: navigationId,
          ecranAllume: rien,
          barre: false,
        ),
      ),
      Instrument(
        cle: 'carte',
        nom: (l) => l.mapButton,
        bordSeulement: true,
        toucherSuivant: false,
        construire: (_, _) => CarteCapScreen(
          boussole: boussole,
          positions: depot.positions,
          journal: journal,
          retour: false,
          couverture: couvertureDuTelephone(depot),
          unite: depot.uniteVitesse,
          route: (de, vers) =>
              demanderRouteVoile(depot.api, navigationId, de, vers),
        ),
      ),
      // Horizon artificiel : roulis et tangage (RG-NAV-80, D-22dec26-12:00-214).
      Instrument(
        cle: 'tangage',
        nom: (l) => l.instrumentTangage,
        construire: (_, _) => const InstrumentTangage(),
      ),
      // Baromètre et températures (RG-NAV-83).
      Instrument(
        cle: 'meteo',
        nom: (l) => l.instrumentMeteo,
        construire: (_, _) => InstrumentMeteo(
          relever: () => _meteoInstant(depot, navigationId),
          altitudes: () => depot.positions
              .mesuresVitesse()
              .map((m) => m.altitude)
              .where((h) => h != null)
              .cast<double>(),
        ),
      ),
    ];
  }

  List<Widget> _boutons(DepotReel depot, AppLocalizations l) {
    final c = depot.conduite;
    final medias = depot.medias;
    return [
      // D-387 : « Position », « Note », « Photo », « Vocal » sur une ligne ;
      // « Moteur », « Voilure », « Vent » (RG-NAV-53) sont dans « Polaire en
      // direct ».
      Row(
        children: [
          Expanded(
            child: BoutonCompact(
              key: const Key('send-position'),
              icon: Icons.my_location,
              label: l.positionButton,
              onPressed: envoi
                  ? null
                  : () => _envoyer(
                      l.positionSent,
                      'position_manuelle',
                      () => c.positionManuelle(
                        surCarte: () => choisirPositionSurCarte(context),
                      ),
                    ),
            ),
          ),
          const SizedBox(width: 8),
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
                  : () async {
                      final galerie = await choisirSourcePhoto(context);
                      if (galerie == null || !mounted) return;
                      _envoyer(l.photoSent, 'photo', () async {
                        final id = depot.file.nouvelId();
                        final f = await medias.photo(id, galerie: galerie);
                        if (f == null) return null;
                        return c.photo(id, f.chemin, f.tailleOctets);
                      });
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
                        builder: (_) => EnregistrementVocal(medias: medias),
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
      if (!mounted) return;
      setState(() {});
      // Clôture automatique annoncée par le serveur (RG-ECO-05).
      unawaited(_depot(context).relireQuota());
    });
    // Mode nuit resté choisi depuis la dernière ouverture (RG-NAV-46).
    if (modeNuit.value) unawaited(barresSysteme(true));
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
    if (modeNuit.value) unawaited(barresSysteme(false));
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
                  : Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        const NavigationCloturee(),
                        Text(l.noVoyageInProgress),
                      ],
                    ),
            ),
          );
        }
        _prechargerMeteo(depot, n.id);
        final maintenant = depot.conduite.maintenant;
        final refus = n.refus;
        final cloture = depot.cloturePrevue;
        _demanderNavigationLongue(depot);
        _proposerFin(depot);
        return Scaffold(
          appBar: AppBar(
            title: Text(n.bateauNom),
            actions: const [BoutonModeNuit(taille: 44), SizedBox(width: 12)],
          ),
          body: Column(
            children: [
              const BandeauHorsConnexion(),
              Expanded(
                child: RadarBackground(
                  child: _PoliceCommune(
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
                        // RG-ECO-05 : quota épuisé, puis dernière heure.
                        if (cloture != null)
                          AvisCloture(cloture: cloture, maintenant: maintenant),
                        // RG-NAV-10, D-229 : un seul chronomètre.
                        // RG-NAV-56, D-373, TODO-6.70 : dernier vent de
                        // Météo-France reçu, gardé sans réseau avec son
                        // heure, sous le chronomètre.
                        Chronos(
                          depuisDebut: maintenant.difference(n.debut),
                          // RG-NAV-10, D-232, TODO-6.71 : distance
                          // parcourue après le temps écoulé.
                          distance: fmtMillesChrono(l, n.distanceParcourue),
                          vent: texteDernierVent(l, n.dernierVent),
                        ),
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
                        // RG-NAV-45, D-346 : « Météo » (site choisi dans
                        // « Paramètres ») ; RG-NAV-37, D-248 : « Windy » (prévision
                        // AROME centrée sur la dernière position connue).
                        Row(
                          children: [
                            Expanded(
                              child: BoutonCompact(
                                key: const Key('weather-link'),
                                icon: Icons.cloud_outlined,
                                label: l.weatherButton,
                                onPressed: () =>
                                    _meteo(depot, n.dernierePositionConnue),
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
                            // D-20dec26-17:58-54 : « Instruments », à la place
                            // de « Vitesse & cap », « Polaire en direct » et
                            // « Carte », turquoise comme « Météo » et « Windy »
                            // (RG-NAV-73, D-20dec26-20:07-940).
                            const SizedBox(width: 8),
                            Expanded(
                              child: BoutonCompact(
                                key: const Key('instruments-ouvrir'),
                                icon: Icons.explore_outlined,
                                label: l.instrumentsButton,
                                onPressed: () {
                                  _prechargerMeteo(depot, n.id);
                                  // RG-NAV-90 : écoutée tant que
                                  // « Instruments » est ouvert.
                                  final boussole = depot.capBoussole
                                      ? CapBoussole(depot.positions)
                                      : null;
                                  unawaited(
                                    Navigator.of(context)
                                        .push(
                                          MaterialPageRoute<void>(
                                            builder: (_) => InstrumentsScreen(
                                              instruments: _instruments(
                                                depot,
                                                n.id,
                                                boussole,
                                              ),
                                            ),
                                          ),
                                        )
                                        .whenComplete(
                                          () => boussole?.dispose(),
                                        ),
                                  );
                                },
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 12),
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
                            key: const Key('terminer-navigation'),
                            style: FilledButton.styleFrom(
                              // Quatre lignes de boutons de la même hauteur
                              // (RG-NAV-73).
                              minimumSize: const Size.fromHeight(
                                BoutonCompact.hauteur,
                              ),
                              padding: const EdgeInsets.symmetric(
                                horizontal: 20,
                              ),
                            ),
                            icon: const Icon(Icons.sports_score), // D-248
                            onPressed: envoi ? null : () => _terminer(depot),
                            label: LibelleBouton(l.endVoyage),
                          ),
                        const SizedBox(height: 20),
                        Text(
                          l.logbook,
                          style: Theme.of(context).textTheme.titleMedium,
                        ),
                        // Texte du journal sélectionnable et copiable pendant
                        // la navigation (TODO-20dec26-13:45-402).
                        SelectionArea(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              for (final e in journalAffiche(
                                n.journal,
                                (e) => e.type,
                                (e) => e.lieu,
                              ).reversed)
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
                            ],
                          ),
                        ),
                        // Lien public de la navigation, visible dès le
                        // démarrage, à copier (RG-PAR-15), sous la conduite
                        // et au-dessus de « Paramètres navigation »
                        // (D-22dec26-12:20-2).
                        if ((n.lienPublic ?? '').isNotEmpty) ...[
                          const SizedBox(height: 8),
                          _LienPublicEnCours(lien: n.lienPublic!),
                          const SizedBox(height: 8),
                        ],
                        // RG-NAV-42 : « Paramètres navigation » sous le journal.
                        Align(
                          alignment: Alignment.centerLeft,
                          child: TextButton.icon(
                            key: const Key('voyage-params'),
                            icon: const Icon(Icons.tune),
                            label: Text(l.voyageParams),
                            onPressed: () => Navigator.of(context).push(
                              MaterialPageRoute(
                                builder: (_) => const ThemeNuit(
                                  child: ParametresNavigationScreen(),
                                ),
                              ),
                            ),
                          ),
                        ),
                        const PiedDePage(),
                      ],
                    ),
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

/// Message de l'écran de navigation (RG-ECO-05, D-39) : quota épuisé et heure
/// de la clôture automatique, puis, 1 heure avant, la clôture proche.
class AvisCloture extends StatelessWidget {
  const AvisCloture({
    super.key,
    required this.cloture,
    required this.maintenant,
  });
  final DateTime cloture;
  final DateTime maintenant;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final proche = !maintenant.isBefore(
      cloture.subtract(const Duration(hours: 1)),
    );
    return CarteErreur(
      child: ListTile(
        key: Key(proche ? 'closure-soon' : 'closure-planned'),
        leading: Icon(
          proche ? Icons.timer_outlined : Icons.data_usage,
          color: NlColors.alert,
        ),
        // Lu par le lecteur d'écran quand il apparaît (RG-PRM-05).
        title: Semantics(
          liveRegion: true,
          child: Text(
            proche
                ? l.quotaClosureSoon(fmtTime(cloture))
                : l.quotaClosurePlanned(fmtDate(l, cloture)),
          ),
        ),
        subtitle: Align(
          alignment: Alignment.centerLeft,
          child: TextButton(
            onPressed: () => Navigator.of(context)
                .push(MaterialPageRoute(builder: (_) => const QuotaScreen())),
            child: Text(l.menuQuota),
          ),
        ),
      ),
    );
  }
}

/// Navigation clôturée automatiquement par le serveur (RG-ECO-12), sur
/// l'accueil et l'écran de navigation, jusqu'à la fermeture du message.
class NavigationCloturee extends StatelessWidget {
  const NavigationCloturee({super.key});

  @override
  Widget build(BuildContext context) {
    final depot = _depot(context);
    final c = depot.navigationCloturee;
    if (c == null) return const SizedBox.shrink();
    final l = AppLocalizations.of(context);
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: CarteErreur(
        child: ListTile(
          key: const Key('voyage-closed'),
          leading: const Icon(Icons.timer_off_outlined, color: NlColors.alert),
          title: Text(
            c.id == null
                ? l.voyageClosed(c.nom, fmtDate(l, c.le))
                : l.voyageStoppedNoAnswer(c.nom, fmtDate(l, c.le)),
          ),
          // RG-NAV-87 : mêmes boutons que la page de l'Application web.
          subtitle: c.id == null
              ? null
              : Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: Row(
                    children: [
                      Expanded(
                        child: FilledButton(
                          key: const Key('arret-arrive'),
                          onPressed: depot.confirmerArrivee,
                          child: Text(l.iHaveArrived),
                        ),
                      ),
                      const SizedBox(width: 8),
                      Expanded(
                        child: OutlinedButton(
                          key: const Key('arret-continuer'),
                          onPressed: () async {
                            final messages = ScaffoldMessenger.of(context);
                            final refus = await depot.continuerApresArret();
                            if (refus != null) {
                              messages.showSnackBar(
                                SnackBar(content: Text(refus.message)),
                              );
                            }
                          },
                          child: Text(l.continueLabel),
                        ),
                      ),
                    ],
                  ),
                ),
          trailing: IconButton(
            tooltip: l.close,
            icon: const Icon(Icons.close),
            onPressed: depot.oublierCloture,
          ),
        ),
      ),
    );
  }
}

/// Même taille de police pour tous les boutons de l'écran de navigation
/// (D-339), d'après la largeur que les rangées leur laissent.
class _PoliceCommune extends StatelessWidget {
  const _PoliceCommune({required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, contraintes) {
      final l = AppLocalizations.of(context);
      final largeur = contraintes.maxWidth - 32; // marges de la liste
      final deux = (largeur - 12) / 2 - 12, quatre = (largeur - 24) / 4 - 12;
      // RG-NAV-73 : « Météo », « Windy », « Instruments » sur une ligne.
      final trois = (largeur - 16) / 3 - 12;
      return TaillePoliceBoutons(
        taille: TaillePoliceBoutons.calculer(context, [
          for (final t in [l.panButton, l.sosButton]) (t, deux),
          for (final t in [
            l.weatherButton,
            l.weatherWindy,
            l.instrumentsButton,
          ])
            (t, trois),
          // D-387 : « Position », « Note », « Photo », « Vocal ».
          for (final t in [
            l.positionButton,
            l.noteButton,
            l.photoButton,
            l.voiceButton,
          ])
            (t, quatre),
          // Icône, espace et marges du bouton en pleine largeur.
          (l.endVoyage, largeur - 80),
        ]),
        child: child,
      );
    },
  );
}

/// Bouton « Note », « Photo », « Météo »… de l'écran de navigation : icône
/// au-dessus du libellé, qui tient sur une ligne et se réduit au besoin, sans
/// jamais être coupé (TODO-5.14 : « Phot / o » constaté à 390 px).
class BoutonCompact extends StatelessWidget {
  const BoutonCompact({
    super.key,
    required this.icon,
    required this.label,
    required this.onPressed,
    this.bleu = false,
  });

  /// Hauteur des boutons de l'écran de navigation : ses quatre lignes ont
  /// la même (RG-NAV-73), celle de « PAN - Incident » et « SOS - Mayday ».
  static const hauteur = 72.0;

  final IconData icon;
  final String label;
  final VoidCallback? onPressed;

  /// Bleu des écrans de mesure, « Vitesse & cap » et « Polaire en direct »
  /// (D-387) ; le mode nuit garde ses couleurs (RG-NAV-46).
  final bool bleu;

  @override
  Widget build(BuildContext context) => FilledButton(
    style: FilledButton.styleFrom(
      backgroundColor: bleu && !estNuit(context) ? boutonBleu(context) : null,
      foregroundColor: bleu && !estNuit(context)
          ? boutonBleuTexte(context)
          : null,
      minimumSize: const Size.fromHeight(hauteur),
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 8),
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(22)),
    ),
    onPressed: onPressed,
    child: Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 24),
        const SizedBox(height: 2),
        LibelleBouton(label),
      ],
    ),
  );
}

/// Le chronomètre de l'écran de navigation (RG-NAV-10, D-229) : durée
/// depuis le début et distance parcourue, à la même taille, sans intitulé
/// (D-402), et dessous le dernier vent reçu (RG-NAV-56, TODO-6.70).
class Chronos extends StatelessWidget {
  const Chronos({
    super.key,
    required this.depuisDebut,
    this.distance,
    this.vent,
  });

  final Duration depuisDebut;

  /// Distance parcourue, « 12,3 milles » (TODO-6.71) ; `null` : rien.
  final String? distance;

  /// Dernier vent reçu, déjà mis en texte ; `null` sans vent.
  final TexteDernierVent? vent;

  @override
  Widget build(BuildContext context) {
    const chiffres = [FontFeature.tabularFigures()];
    const taille = 28.0; // durée et distance à la même taille (D-402)
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          children: [
            Wrap(
              alignment: WrapAlignment.center,
              crossAxisAlignment: WrapCrossAlignment.end,
              spacing: 12,
              children: [
                Text(
                  fmtChrono(depuisDebut),
                  key: const Key('since-start'),
                  style: const TextStyle(
                    fontFamily: kMonoFont,
                    fontSize: taille,
                    fontWeight: FontWeight.w600,
                    fontFeatures: chiffres,
                  ),
                ),
                if (distance case final d?)
                  Text(
                    d,
                    key: const Key('distance-travelled'),
                    style: const TextStyle(
                      fontFamily: kMonoFont,
                      fontSize: taille,
                      fontWeight: FontWeight.w600,
                      fontFeatures: chiffres,
                    ),
                  ),
              ],
            ),
            // Toujours deux lignes, abrégées si elles ne tiennent pas (D-420).
            if (vent case final v?)
              LignesDernierVent(v, key: const Key('latest-wind')),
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
  // RG-NAV-33, D-414 : reprise sans question, positions automatiques
  // d'office ; une navigation que ce téléphone avait rejointe le reste
  // (RG-NAV-39 : la fin reste au téléphone qui l'a démarrée).
  final rejointe =
      depot.navigationInconnue != null &&
      await depot.envoieLesPositionsAutomatiques() == false;
  await depot.reprendre(rejointe: rejointe);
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
/// l'alerte lui est rattachée ; sinon à un bateau du compte, choisi s'il y
/// en a plusieurs, avant la confirmation (D-142).
Future<void> confirmSosReel(BuildContext context) async {
  final depot = _depot(context);
  final l = AppLocalizations.of(context);
  BateauNl? bateau;
  if (depot.conduite.enCours == null) {
    // Bateau de la dernière navigation en tête de liste (RG-SOS-15).
    final dernier = _dernierBateau(depot);
    final bateaux = [
      ...depot.bateaux.where((b) => b.id == dernier),
      ...depot.bateaux.where((b) => b.id != dernier),
    ];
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

  /// « Position du SOS » envoyée après l'alerte (RG-SOS-23).
  PositionGps? positionGps;

  /// Cause de l'absence de « Position du SOS » (RG-AND-03, RG-IOS-11).
  String? causeGps;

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
    return d.sms.secondSos(b, b?.nom ?? n?.bateauNom ?? '', lien: _lienSos(d));
  }

  /// Lien vers la navigation du SOS (RG-SMS-09) ; hors navigation, la
  /// dernière navigation du bateau.
  String? _lienSos(DepotReel d) => d.sms.lienSos(
    d.conduite.enCours,
    widget.bateau?.id ?? d.conduite.enCours?.bateauId,
    d.navigations,
  );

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
    // 1. Dernière position connue, sans attendre le GPS (RG-SOS-23).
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
    // 4. « Position du SOS » dès que le GPS répond (RG-SOS-23, D-411).
    final g = await d.conduite.positionGpsApresSos(id);
    if (!mounted) return;
    if (g == null) {
      // Pas de position du GPS : la cause (RG-AND-03, RG-IOS-11), puis la
      // carte pour choisir la position du SOS (TODO-5.100, RG-WEB-05).
      setState(
        () =>
            causeGps = texteCauseSansPosition(l, d.positions.causeSansPosition),
      );
      await _surCarte();
      return;
    }
    await _positionTrouvee(g);
  }

  /// Position du SOS choisie sur la carte faute de GPS (TODO-5.100,
  /// RG-WEB-05, D-212) : envoyée au serveur marquée « choisie sur la
  /// carte » (second e-mail « Position du SOS »), puis par SMS (Android).
  Future<void> _surCarte() async {
    final id = alerteId;
    if (id == null || positionGps != null) return;
    final c = await choisirPositionSurCarte(context);
    if (c == null || !mounted) return;
    await _depot(context).file.positionSos(id, c.versJson());
    if (mounted) await _positionTrouvee(c);
  }

  Future<void> _positionTrouvee(PositionGps g) async {
    final d = _depot(context);
    final l = AppLocalizations.of(context);
    final id = alerteId!;
    setState(() => positionGps = g);
    final b =
        widget.bateau ??
        d.bateaux
            .where((x) => x.id == d.conduite.enCours?.bateauId)
            .firstOrNull;
    final nom = b?.nom ?? d.conduite.enCours?.bateauNom ?? '';
    await d.sms.positionSos(
      alerteId: id,
      navigation: d.conduite.enCours,
      texte: [
        '${(g.choisieSurCarte ? l.sosPositionChosenSms : l.sosPositionSms)(nom, _coord(g), heureEnvoyee(l, g.heureAcquisition))}'
            ' : ${lienCarte(g)}',
        if (_lienSos(d) case final lien?) l.smsFollowLine(lien),
      ].join('\n'),
    );
  }

  static String _coord(PositionGps p) =>
      '${p.latitude.toStringAsFixed(5)}, ${p.longitude.toStringAsFixed(5)}';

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
      leading: Icon(icone, color: couleur ?? couleurIcone(context)),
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
          leading: Icon(i, color: couleur ?? couleurIcone(context)),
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
            if (positionGps case final g?)
              Container(
                key: const Key('sos-position-gps'),
                child: ligne(
                  Icons.my_location,
                  l.sosPositionSent(
                    g.choisieSurCarte
                        ? '${_coord(g)} (${l.positionChosenOnMap})'
                        : _coord(g),
                    heureEnvoyee(l, g.heureAcquisition),
                  ),
                  null,
                ),
              ),
            if (causeGps case final c?)
              Container(
                key: const Key('sos-position-cause'),
                child: ligne(Icons.location_disabled, c, null),
              ),
            if (causeGps != null && positionGps == null)
              OutlinedButton.icon(
                key: const Key('sos-position-map'),
                onPressed: _surCarte,
                icon: const Icon(Icons.map_outlined),
                label: Text(l.sosPositionChooseOnMap),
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
/// automatique (RG-JRN-04), sans mention de la limite à l'écran (D-166,
/// proposition appliquée en attendant). Rend le fichier et la durée en
/// secondes.
class EnregistrementVocal extends StatefulWidget {
  const EnregistrementVocal({super.key, required this.medias});
  final Medias medias;

  @override
  State<EnregistrementVocal> createState() => _EnregistrementVocalState();
}

class _EnregistrementVocalState extends State<EnregistrementVocal> {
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
/// serveur (RG-JRN-10).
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
    final meteo = e.type == 'meteo' ? texteMeteoJournal(l, e.vent) : null;
    // Position automatique sur une seule ligne : heure, lieu, position
    // (TODO-6.74).
    final auto = e.type == 'position_automatique' && p != null;
    final details = [
      ?meteo,
      if (e.texte != null && e.texte!.isNotEmpty) e.texte!,
      if (e.dureeSecondes != null) fmtSeconds(e.dureeSecondes!),
      if (p != null && !auto)
        '${p.latitude.toStringAsFixed(5)}, ${p.longitude.toStringAsFixed(5)}'
            '${p.choisieSurCarte ? ' (${l.positionChosenOnMap})' : ''}'
      else if (p == null && positionnable)
        l.gpsUnavailable,
    ];
    final sos = e.type == 'sos';
    // RG-JRN-11 : incident ou avarie mis en évidence, comme l'alerte SOS.
    final enEvidence = sos || e.type == 'incident';
    return ListTile(
      contentPadding: EdgeInsets.zero,
      onTap: onTap,
      trailing: onTap == null ? null : const Icon(Icons.more_vert),
      leading: Icon(
        icone,
        color: enEvidence ? NlColors.alert : couleurIcone(context),
      ),
      title: Text(
        auto
            ? '${fmtTime(e.heure)} · ${e.lieu == null ? '' : '${e.lieu} · '}${p.latitude.toStringAsFixed(5)}, ${p.longitude.toStringAsFixed(5)}'
            : '${fmtTime(e.heure)} · $titre',
        style: TextStyle(
          fontWeight: FontWeight.w600,
          color: enEvidence ? NlColors.alert : null,
        ),
      ),
      subtitle: details.isEmpty ? null : Text(details.join('\n')),
    );
  }
}

/// Champ de la destination (RG-NAV-04, D-331), un peu raccourci pour
/// laisser à sa droite une petite cible : elle ouvre
/// [DestinationCarteScreen], dont le nom du lieu choisi remplit le champ.
class ChampDestination extends StatelessWidget {
  const ChampDestination({
    super.key,
    required this.controller,
    required this.labelText,
    required this.initiale,
    this.hintText,
    this.champKey,
    this.cibleKey,
    this.onNomChoisi,
  });

  final TextEditingController controller;
  final String labelText;
  final String? hintText;
  final Key? champKey, cibleKey;

  /// Point où centrer la carte : la dernière position connue.
  final PositionGps? Function() initiale;

  /// Appelé quand un nom choisi sur la carte remplit le champ.
  final VoidCallback? onNomChoisi;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return Row(
      children: [
        Expanded(
          child: TextField(
            key: champKey,
            controller: controller,
            textCapitalization: TextCapitalization.sentences,
            decoration: InputDecoration(
              labelText: labelText,
              hintText: hintText,
              border: const OutlineInputBorder(),
            ),
          ),
        ),
        const SizedBox(width: 4),
        IconButton(
          key: cibleKey,
          tooltip: l.destinationOnMap,
          color: couleurIcone(context),
          icon: const Icon(Icons.gps_fixed),
          onPressed: () async {
            final nom = await Navigator.of(context).push<String>(
              MaterialPageRoute(
                builder: (_) => DestinationCarteScreen(initiale: initiale()),
              ),
            );
            if (nom != null && nom.isNotEmpty) {
              controller.text = nom;
              onNomChoisi?.call();
            }
          },
        ),
      ],
    );
  }
}

/// Position choisie sur une carte quand le GPS n'en donne pas (RG-WEB-05,
/// D-414) : « Position », début de la navigation, incident. Vide si la
/// personne revient sans valider.
Future<PositionGps?> choisirPositionSurCarte(BuildContext context) {
  final d = _depot(context);
  return Navigator.of(context).push<PositionGps>(
    MaterialPageRoute(
      builder: (_) => PositionCarteScreen(
        initiale: d.positions.derniereConnue,
        cause: texteCauseSansPosition(
          AppLocalizations.of(context),
          d.positions.causeSansPosition,
        ),
      ),
    ),
  );
}

/// Carte de [choisirPositionSurCarte] : un toucher place le point,
/// « Valider » le rend, marqué « choisie sur la carte ».
class PositionCarteScreen extends StatefulWidget {
  const PositionCarteScreen({super.key, this.initiale, this.cause});
  final PositionGps? initiale;
  final String? cause;

  @override
  State<PositionCarteScreen> createState() => _PositionCarteScreenState();
}

class _PositionCarteScreenState extends State<PositionCarteScreen> {
  LatLng? point;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final p = point;
    final i = widget.initiale;
    final centre = i == null ? null : LatLng(i.latitude, i.longitude);
    return Scaffold(
      appBar: AppBar(
        title: Text(l.positionMapTitle),
        actions: [
          TextButton(
            key: const Key('position-map-validate'),
            onPressed: p == null
                ? null
                : () => Navigator.of(context).pop(
                    PositionGps(
                      latitude: p.latitude,
                      longitude: p.longitude,
                      heureAcquisition: DateTime.now(),
                      choisieSurCarte: true,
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
            child: Text(
              [?widget.cause, l.positionMapHint].join('\n'),
              key: const Key('position-map-hint'),
            ),
          ),
          Expanded(
            child: FlutterMap(
              key: const Key('position-map'),
              options: MapOptions(
                initialCenter: centre ?? const LatLng(47.0, -2.5),
                initialZoom: centre == null ? 6 : 11,
                backgroundColor: fondDeCarte(),
                onTap: (_, q) => setState(() => point = q),
              ),
              children: [
                if (SeaMap.tilesEnabled) ...[
                  TileLayer(
                    urlTemplate: modeleFondCarte,
                    tileBuilder: tuileNuit,
                    tileProvider: fondsEnCache(),
                    userAgentPackageName: 'fr.nautilink.nautilink',
                  ),
                  TileLayer(
                    urlTemplate: modeleBaliseCarte,
                    tileBuilder: tuileNuit,
                    tileProvider: fondsEnCache(),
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
                MentionCarte(nuit: modeNuit.value),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Destination choisie sur une carte (RG-NAV-04, D-331) : un toucher place
/// le point, le serveur en donne le nom (`GET /v1/lieu`) et « Valider » rend
/// ce nom, jamais les coordonnées.
class DestinationCarteScreen extends StatefulWidget {
  const DestinationCarteScreen({super.key, this.initiale});
  final PositionGps? initiale;

  @override
  State<DestinationCarteScreen> createState() => _DestinationCarteScreenState();
}

enum _EtatNom { attente, recherche, trouve, sansNom, erreur }

class _DestinationCarteScreenState extends State<DestinationCarteScreen> {
  LatLng? point;
  String? nom;
  _EtatNom etat = _EtatNom.attente;
  int _demande = 0;

  Future<void> _poser(LatLng q) async {
    final n = ++_demande;
    setState(() {
      point = q;
      nom = null;
      etat = _EtatNom.recherche;
    });
    String? trouve;
    var e = _EtatNom.sansNom;
    try {
      trouve = await _depot(context).nomDuLieu(q.latitude, q.longitude);
      if (trouve != null) e = _EtatNom.trouve;
    } catch (_) {
      e = _EtatNom.erreur;
    }
    if (!mounted || n != _demande) return;
    setState(() {
      nom = trouve;
      etat = e;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final p = point;
    final i = widget.initiale;
    final centre = i == null ? null : LatLng(i.latitude, i.longitude);
    final texte = switch (etat) {
      _EtatNom.attente => l.destinationMapHint,
      _EtatNom.recherche => l.destinationSearching,
      _EtatNom.trouve => nom!,
      _EtatNom.sansNom => l.destinationNoName,
      _EtatNom.erreur => l.destinationNameError,
    };
    return Scaffold(
      appBar: AppBar(
        title: Text(l.destinationOnMap),
        actions: [
          TextButton(
            key: const Key('destination-validate'),
            onPressed: etat == _EtatNom.trouve
                ? () => Navigator.of(context).pop(nom)
                : null,
            child: Text(l.validate),
          ),
        ],
      ),
      body: Column(
        children: [
          Expanded(
            child: FlutterMap(
              key: const Key('destination-map'),
              options: MapOptions(
                // Sans position connue : les côtes françaises.
                initialCenter: centre ?? const LatLng(47.0, -2.5),
                initialZoom: centre == null ? 6 : 11,
                backgroundColor: fondDeCarte(),
                onTap: (_, q) => _poser(q),
              ),
              children: [
                if (SeaMap.tilesEnabled) ...[
                  TileLayer(
                    urlTemplate: modeleFondCarte,
                    tileBuilder: tuileNuit,
                    tileProvider: fondsEnCache(),
                    userAgentPackageName: 'fr.nautilink.nautilink',
                  ),
                  TileLayer(
                    urlTemplate: modeleBaliseCarte,
                    tileBuilder: tuileNuit,
                    tileProvider: fondsEnCache(),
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
                MentionCarte(nuit: modeNuit.value),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(12),
            child: Row(
              children: [
                if (etat == _EtatNom.recherche)
                  const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                else
                  Icon(
                    etat == _EtatNom.trouve ? Icons.place : Icons.info_outline,
                    color: couleurIcone(context),
                  ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    texte,
                    key: const Key('destination-name'),
                    style: etat == _EtatNom.trouve
                        ? const TextStyle(fontWeight: FontWeight.w600)
                        : null,
                  ),
                ),
              ],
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
/// personnes à bord et personnes alertées avec leurs cases de la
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
  final destination = TextEditingController();

  /// Destination choisie sur une carte (RG-NAV-04, D-221).
  PositionGps? point;
  final email = <String>{}, sms = <String>{};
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
    destination.text = n.destination ?? '';
    point = n.destinationPosition;
    for (final c in depot.contacts) {
      if (n.personnesAlertees.contains(c.id)) email.add(c.id);
      if (n.recoitSms(c.id)) sms.add(c.id);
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
      casesAmis: NavigationLocale.cases(
        [for (final c in depot.contacts) c.id],
        email: email,
        sms: depot.canalSms.disponible ? sms : null,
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
          // RG-NAV-04, D-221, D-331 : la cible nomme un point de la carte.
          ChampDestination(
            controller: destination,
            champKey: const Key('params-destination'),
            cibleKey: const Key('params-destination-map'),
            labelText: l.destinationOptional,
            initiale: () => depot.positions.derniereConnue,
            // Un nom choisi sur la carte remplace l'ancien point.
            onNomChoisi: () => setState(() => point = null),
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
          const SizedBox(height: 20),
          Text(
            l.alertedFriends,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          if (amis.isEmpty)
            Text(l.noAlertablePerson)
          else
            Table(
              columnWidths: const {
                0: FlexColumnWidth(),
                1: FixedColumnWidth(60),
                2: FixedColumnWidth(60),
              },
              defaultVerticalAlignment: TableCellVerticalAlignment.middle,
              children: [
                TableRow(
                  children: [
                    const SizedBox.shrink(),
                    Center(child: Text(l.alertByEmail, style: petit)),
                    if (smsCircuit)
                      Center(child: Text(l.alertBySms, style: petit)),
                  ],
                ),
                for (final c in amis)
                  TableRow(
                    children: [
                      Text(c.nom),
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

/// Lien public de la navigation en cours (RG-PAR-15) : texte sélectionnable
/// et « Copier le lien ».
class _LienPublicEnCours extends StatelessWidget {
  const _LienPublicEnCours({required this.lien});
  final String lien;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return Column(
      key: const Key('voyage-public-link'),
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(l.publicLinkTitle, style: Theme.of(context).textTheme.labelLarge),
        SelectableText(lien, key: const Key('voyage-public-link-text')),
        TextButton.icon(
          key: const Key('voyage-copy-public-link'),
          icon: const Icon(Icons.copy),
          label: Text(l.invitationCopyLink),
          onPressed: () async {
            await Clipboard.setData(ClipboardData(text: lien));
            if (!context.mounted) return;
            ScaffoldMessenger.of(context)
                .showSnackBar(SnackBar(content: Text(l.linkCopied)));
          },
        ),
      ],
    );
  }
}
