import 'package:flutter/material.dart';
import 'package:latlong2/latlong.dart' show LatLng;
import 'package:url_launcher/url_launcher.dart';

import '../config.dart';
import '../data.dart';
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../main.dart';
import '../reel/achats.dart';
import '../reel/depot_reel.dart';
import '../reel/exports.dart';
import '../theme.dart';
import 'apercu_trace.dart';
import 'pied.dart';
import 'polaire.dart';
import 'compte.dart';
import 'compte_par_defaut.dart';
import 'connexion.dart';
import 'dashboard.dart';
import 'detail_reel.dart';
import 'memo.dart';
import 'navigation.dart';
import 'navigation_reel.dart';
import 'suivi_reel.dart';

/// Écran d'accueil de l'application mobile (cahier des charges §5.2).
class HomeScreen extends StatelessWidget {
  const HomeScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final state = AppScope.of(context);
    final depot = DepotScope.of(context);
    final l = AppLocalizations.of(context);
    final demo = depot.demonstration;
    final quota = depot.quota;
    final enCours = depot.navigationEnCours;
    final profil = depot.profil;
    // D-178, TODO-5.14 : dans la vraie application, les trois boutons de
    // l'accueil sont de la même couleur (SOS à part) ; la démonstration,
    // figée (D-144), garde « Reprendre » et « Navigations enregistrées » en
    // contour.
    Widget bouton({
      required VoidCallback? onPressed,
      required IconData icon,
      required String label,
    }) => demo
        ? OutlinedButton.icon(
            onPressed: onPressed,
            icon: Icon(icon),
            label: Text(label),
          )
        : FilledButton.icon(
            onPressed: onPressed,
            icon: Icon(icon),
            label: Text(label),
          );
    final contenu = <Widget>[
      // Clôture automatique apprise du serveur (RG-ECO-12).
      if (!demo) const NavigationCloturee(),
      // Lien de confirmation ouvert : message jusqu'à sa fermeture (D-285).
      if (depot is DepotReel && depot.adresseConfirmee) ...[
        Card(
          key: const Key('email-confirmed'),
          child: ListTile(
            leading: const Icon(Icons.mark_email_read_outlined),
            title: Text(l.emailConfirmed),
            trailing: IconButton(
              tooltip: l.close,
              icon: const Icon(Icons.close),
              onPressed: depot.oublierAdresseConfirmee,
            ),
          ),
        ),
        const SizedBox(height: 12),
      ],
      // RG-CPT-09 ne vaut pas pour un compte par défaut (RG-CPT-21, D-283).
      if (!demo &&
          profil != null &&
          !profil.emailVerifie &&
          !profil.parDefaut) ...[
        _EmailNonVerifie(email: profil.email),
        const SizedBox(height: 12),
      ],
      if (!demo && enCours != null) ...[
        const SizedBox(height: 12),
        Text(
          l.voyageInProgress(enCours.nom),
          key: const Key('voyage-in-progress'),
          style: const TextStyle(fontWeight: FontWeight.w600),
        ),
      ],
      const SizedBox(height: 20),
      FilledButton.icon(
        // D-177, RG-NAV-39 : un téléphone sans navigation, démarrée ou
        // rejointe, peut en démarrer une, même si une autre est en cours
        // sur un autre bateau du compte.
        onPressed:
            (demo
                ? state.current != null
                : (depot as DepotReel).conduite.enCours != null)
            ? null
            : () => demo ? openStart(context) : openStartReel(context),
        icon: const Icon(Icons.play_arrow),
        label: Text(l.startVoyage),
      ),
      const SizedBox(height: 12),
      bouton(
        onPressed: (demo ? state.current == null : enCours == null)
            ? null
            : () => demo
                  ? Navigator.of(context).push(
                      MaterialPageRoute(
                        builder: (_) => const NavigationScreen(),
                      ),
                    )
                  : openNavigationReel(context),
        icon: Icons.restore,
        label: l.resumeVoyage,
      ),
      const SizedBox(height: 12),
      bouton(
        onPressed: () => Navigator.of(context).push(
          MaterialPageRoute(
            builder: (_) => demo
                ? const DashboardScreen(onlyMine: true)
                : const SavedVoyagesScreen(),
          ),
        ),
        icon: Icons.history,
        // « Log de nav » dans la vraie application (D-253).
        label: demo ? l.savedVoyages : l.logNav,
      ),
      const SizedBox(height: 32),
      SosButton(
        onPressed: () => demo ? confirmSos(context) : confirmSosReel(context),
      ),
      const SizedBox(height: 8),
      Text(
        l.homeDistressHint,
        textAlign: TextAlign.center,
        style: Theme.of(context).textTheme.bodySmall,
      ),
      // Lien vers les règles de sécurité, sous le SOS (D-166).
      if (!demo)
        TextButton.icon(
          key: const Key('home-memo'),
          icon: const Icon(Icons.health_and_safety_outlined),
          label: Text(l.homeSecurityRules),
          onPressed: () => openSecurityMemo(context),
        ),
      const SizedBox(height: 24),
      // Sponsor : le guidon de la SRT seul, sans texte (D-131).
      Center(
        child: Image.asset(
          'assets/sponsor-srt.png',
          key: const Key('home-sponsor'),
          height: 44,
          semanticLabel: l.sponsorLogoLabel,
        ),
      ),
      const SizedBox(height: 8),
      // RG-ECO-10 : « Version gratuite » ou « Version abonné », vers
      // « Offre et abonnement » (D-131).
      Center(
        child: TextButton(
          key: const Key('home-version'),
          onPressed: () =>
              Navigator.of(context)
                  .push(MaterialPageRoute(builder: (_) => const QuotaScreen())),
          child: Text(
            quota?.abonnementActif == true
                ? l.homeSubscriberVersion
                : l.homeFreeVersion,
            style: const TextStyle(decoration: TextDecoration.underline),
          ),
        ),
      ),
      if (demo) ...[
        // Mémo sécurité en mer intégré, lisible hors connexion (RG-SOS-22).
        TextButton.icon(
          icon: const Icon(Icons.health_and_safety_outlined),
          label: Text(l.homeSecurityMemo),
          onPressed: () => openSecurityMemo(context),
        ),
        // Petit lien vers le site de présentation (TODO-3.13).
        Center(
          child: InkWell(
            onTap: () => launchUrl(
              Uri.parse(siteUrl),
              mode: LaunchMode.externalApplication,
            ),
            child: Text(
              l.footerSiteLink,
              style: Theme.of(context).textTheme.bodySmall
                  ?.copyWith(decoration: TextDecoration.underline),
            ),
          ),
        ),
      ],
      // Pied de page en fin de page, mémo compris (D-166).
      const PiedDePage(),
    ];
    PopupMenuItem<String> entree(String v, IconData icone, String texte) =>
        PopupMenuItem(
          value: v,
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(icone, size: 20),
              const SizedBox(width: 12),
              Flexible(child: Text(texte)),
            ],
          ),
        );
    final menu = PopupMenuButton<String>(
      onSelected: (v) {
        if (v == 'logout') {
          depot.deconnecter();
          return;
        }
        if (v == 'couverture') {
          // Carte publique de la couverture du réseau mobile, ouverte dans
          // le navigateur Internet (RG-NAV-64, D-408).
          launchUrl(
            Uri.parse(carteCouvertureUrl),
            mode: LaunchMode.externalApplication,
          );
          return;
        }
        if (v == 'connexion') {
          // Connexion à un compte existant, puis fusion ou mise de côté du
          // compte sans mot de passe (RG-CPT-22, RG-CPT-23, D-293).
          Navigator.of(context)
              .push(MaterialPageRoute(builder: (_) => const ConnexionScreen()));
          return;
        }
        final page = switch (v) {
          'contacts' => const ContactsScreen(),
          'params' => const SettingsScreen(),
          'quota' => const QuotaScreen(),
          'sos' => const SosHistoryScreen(),
          'assistance' => const AssistanceScreen(),
          _ => const DashboardScreen(),
        };
        Navigator.of(context).push(MaterialPageRoute(builder: (_) => page));
      },
      // Autres écrans (cahier des charges §5.5, TODO-5.7).
      // D-248 : un petit logo devant chaque entrée.
      itemBuilder: (_) => [
        entree('contacts', Icons.people_outline, l.menuContacts),
        entree('params', Icons.settings_outlined, l.menuSettings),
        entree('quota', Icons.data_usage, l.menuQuota),
        if (demo)
          entree('web', Icons.dashboard_outlined, l.menuDashboard)
        else ...[
          // Vue ami : navigations des amis dans « Navigations
          // enregistrées » (RG-IOS-05, RG-AND-09, D-234).
          entree('sos', Icons.warning_amber_rounded, l.menuSosHistory),
          // « Mon compte » est une rubrique de « Paramètres » (D-252).
          entree('couverture', Icons.signal_cellular_alt, l.menuCoverage),
          entree('assistance', Icons.help_outline, l.menuAssistance),
          // Compte sans mot de passe : pas de déconnexion, qui le perdrait ;
          // « Se connecter » ouvre la connexion (RG-CPT-22, D-281, D-293).
          if (depot is DepotReel && depot.compteParDefaut)
            entree('connexion', Icons.login, l.loginButton)
          else
            entree('logout', Icons.logout, l.logout),
        ],
      ],
    );
    if (demo) {
      // Démonstration figée (D-144) : barre de titre et bandeau d'origine.
      return Scaffold(
        appBar: AppBar(title: Text(l.appTitle), actions: [menu]),
        body: Column(
          children: [
            const DemoBanner(),
            Expanded(
              child: RadarBackground(
                child: ListView(
                  padding: const EdgeInsets.all(20),
                  physics: const AlwaysScrollableScrollPhysics(),
                  children: contenu,
                ),
              ),
            ),
          ],
        ),
      );
    }
    // Vraie application (D-178) : bandeau photo du bateau et vague blanche en
    // haut, menu ⋮ posé sur la photo ; plus de bandeau « Version bêta ».
    final theme = Theme.of(context);
    return Scaffold(
      body: RadarBackground(
        // Actualisation de l'accueil en tirant la liste (D-135).
        child: RefreshIndicator(
          onRefresh: depot.actualiser,
          child: ListView(
            padding: EdgeInsets.zero,
            physics: const AlwaysScrollableScrollPhysics(),
            children: [
              BandeauPhoto(
                actions: Material(
                  color: theme.scaffoldBackgroundColor.withValues(alpha: .85),
                  shape: const CircleBorder(),
                  clipBehavior: Clip.antiAlias,
                  child: menu,
                ),
              ),
              const BandeauHorsConnexion(),
              // Plus de bandeau du compte sans mot de passe sur l'accueil
              // (D-283) : il reste dans « Paramètres » (RG-CPT-22).
              // RG-ADM-06 : annonces de l'administrateur, jusqu'à leur fermeture.
              if (depot is DepotReel)
                for (final a in depot.annonces)
                  Padding(
                    padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
                    child: Material(
                      color: NlColors.teal,
                      borderRadius: BorderRadius.circular(22),
                      child: ListTile(
                        key: Key('annonce-${a.id}'),
                        dense: true,
                        leading: const Icon(
                          Icons.campaign,
                          color: NlColors.white,
                        ),
                        title: Text(
                          a.texte,
                          style: const TextStyle(color: NlColors.white),
                        ),
                        trailing: IconButton(
                          tooltip: l.close,
                          icon: const Icon(Icons.close, color: NlColors.white),
                          onPressed: () => depot.fermerAnnonce(a.id),
                        ),
                      ),
                    ),
                  ),
              Center(
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 560),
                  child: Padding(
                    padding: const EdgeInsets.fromLTRB(20, 0, 20, 0),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: contenu,
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Fonction de la vraie application pas encore réalisée (démarrage TODO-5.2,
/// SOS TODO-5.5, écran de navigation TODO-5.3).
Future<void> showNotYet(BuildContext context) {
  final l = AppLocalizations.of(context);
  return showDialog<void>(
    context: context,
    builder: (ctx) => AlertDialog(
      content: Text('${l.notYetAvailable}\n\n${l.homeDistressHint}'),
      actions: [
        TextButton(onPressed: () => Navigator.pop(ctx), child: Text(l.ok)),
      ],
    ),
  );
}

/// Adresse non confirmée : démarrage et invitations bloqués (RG-CPT-09).
class _EmailNonVerifie extends StatefulWidget {
  const _EmailNonVerifie({required this.email});
  final String email;

  @override
  State<_EmailNonVerifie> createState() => _EmailNonVerifieState();
}

class _EmailNonVerifieState extends State<_EmailNonVerifie> {
  String? _message;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(l.emailNotVerified(widget.email)),
            TextButton(
              onPressed: () async {
                final depot = DepotScope.of(context) as DepotReel;
                String m;
                try {
                  await depot.renvoyerLienVerification();
                  m = l.linkSent;
                } catch (e) {
                  m = messageErreur(l, e);
                }
                if (mounted) setState(() => _message = m);
              },
              child: Text(l.resendLink),
            ),
            if (_message != null) Text(_message!),
          ],
        ),
      ),
    );
  }
}

/// Titre d'une ligne du log de nav, comme sur l'Application web (D-156,
/// TODO-5.17) : « n° 3 · 26-nov-26 14:00-18:00 7 milles vers Toulon » ;
/// numéro de la navigation pour son bateau (RG-NAV-40), heures locales du
/// téléphone, « en cours » sans fin, milles arrondis (« 0,4 mille » sous un
/// mille), « vers » la destination, sinon le lieu d'arrivée, sinon rien.
String titreLog(AppLocalizations l, ResumeNavigation n) {
  String d2(int v) => v.toString().padLeft(2, '0');
  final d = n.debut.toLocal();
  final mois = l.logMonths.split(',');
  final s = StringBuffer();
  if (n.numero != null && n.numero! > 0) s.write(l.logNumber(n.numero!));
  s.write('${d2(d.day)}-${mois[d.month - 1]}-${d2(d.year % 100)} ');
  s.write('${fmtTime(d)}-');
  s.write(n.fin == null ? l.logUnderWay : fmtTime(n.fin!.toLocal()));
  final m = (n.distanceMetres ?? 0) / 1852;
  String decimal(double v) {
    final t = v.toStringAsFixed(1);
    return l.localeName.startsWith('en') ? t : t.replaceAll('.', ',');
  }

  if (m < 1) {
    s.write(' ${l.logMile(decimal(m))}');
  } else if (m.round() == 1) {
    s.write(' ${l.logMile('1')}');
  } else {
    s.write(' ${l.logMiles('${m.round()}')}');
  }
  final vers = n.destination ?? (n.fin != null ? n.lieuArrivee : null);
  if (vers != null && vers.isNotEmpty) s.write(' ${l.logTowards(vers)}');
  return s.toString();
}

/// En-tête de la carte d'une navigation du log de nav (RG-NAV-78) :
/// « n° 16 · 16-déc-26 18:10 0,0 mille » ; numéro, date et heure de début
/// (heure locale du téléphone) et distance, sans heure de fin ni destination.
String enteteLog(AppLocalizations l, ResumeNavigation n) {
  String d2(int v) => v.toString().padLeft(2, '0');
  final d = n.debut.toLocal();
  final mois = l.logMonths.split(',');
  final s = StringBuffer();
  if (n.numero != null && n.numero! > 0) s.write(l.logNumber(n.numero!));
  s.write('${d2(d.day)}-${mois[d.month - 1]}-${d2(d.year % 100)} ');
  s.write(fmtTime(d));
  final m = (n.distanceMetres ?? 0) / 1852;
  if (m < 1) {
    final t = m.toStringAsFixed(1);
    s.write(
      ' ${l.logMile(l.localeName.startsWith('en') ? t : t.replaceAll('.', ','))}',
    );
  } else if (m.round() == 1) {
    s.write(' ${l.logMile('1')}');
  } else {
    s.write(' ${l.logMiles('${m.round()}')}');
  }
  return s.toString();
}

/// Navigations rangées par bateau, les bateaux dans l'ordre alphabétique
/// (D-246) ; dans chaque bateau, comme le log de nav de l'Application web
/// (D-156) : en cours d'abord, puis de la plus récente à la plus ancienne.
List<(String, List<ResumeNavigation>)> logParBateau(
  List<ResumeNavigation> navigations,
) {
  final triees = [...navigations]
    ..sort((a, b) {
      if (a.enCours != b.enCours) return a.enCours ? -1 : 1;
      return b.debut.compareTo(a.debut);
    });
  final groupes = <String, (String, List<ResumeNavigation>)>{};
  for (final n in triees) {
    final cle = '${n.bateauId}|${n.bateauNom}';
    groupes.putIfAbsent(cle, () => (n.bateauNom ?? '', [])).$2.add(n);
  }
  return groupes.values.toList()
    ..sort((a, b) => _cleTri(a.$1).compareTo(_cleTri(b.$1)));
}

/// Nom sans majuscules ni accents, pour l'ordre alphabétique (« Éole »
/// entre « Alizé » et « Mistral »).
String _cleTri(String nom) {
  const avec = 'àâäáãåçéèêëíìîïñóòôöõúùûüýÿœæ';
  const sans = 'aaaaaaceeeeiiiinooooouuuuyy';
  final b = StringBuffer();
  for (final c in nom.toLowerCase().split('')) {
    final i = avec.indexOf(c);
    b.write(i < 0 ? c : (i < sans.length ? sans[i] : (c == 'œ' ? 'oe' : 'ae')));
  }
  return b.toString();
}

/// « Navigations enregistrées » de la vraie application : liste reçue du
/// serveur, au format du log de nav de l'Application web (« Log de nav de
/// `<bateau>` », une ligne par navigation, TODO-5.17) ; hors connexion, la
/// dernière liste reçue, marquée « hors connexion », et l'écran de détail
/// ne s'ouvre pas (cahier des charges §5.2, RG-COM-06). Une navigation
/// choisie s'ouvre sur l'écran de détail de l'application (RG-NAV-41).
/// Les navigations des amis y sont aussi, sous « Mes amis en mer », sans
/// filtre (D-249) ; elles s'ouvrent sur la page en lecture seule de la vue
/// ami (RG-AND-09, RG-IOS-05, D-234).
class SavedVoyagesScreen extends StatefulWidget {
  const SavedVoyagesScreen({super.key});

  @override
  State<SavedVoyagesScreen> createState() => _SavedVoyagesScreenState();
}

class _SavedVoyagesScreenState extends State<SavedVoyagesScreen> {
  /// Logs de nav ouverts ou fermés par le navigateur (D-246) ; sans choix,
  /// seul le log du premier bateau du navigateur est ouvert.
  final Map<String, bool> ouverts = {};
  List<ResumeNavigation> amis = const [];

  /// Aperçu de la trace de chaque navigation (RG-NAV-78), par identifiant :
  /// d'abord la copie du téléphone, puis la lecture du serveur.
  Map<String, List<LatLng>> apercus = const {};

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final d = DepotScope.of(context);
      if (d is! DepotReel) return;
      _chargerAmis();
      _chargerApercus();
      // RG-AND-02 : autorisation des notifications au moment où elle sert.
      d.preparerNotifications();
    });
  }

  /// Navigations des amis, relues du serveur ; hors connexion, aucune.
  Future<void> _chargerAmis() async {
    final d = DepotScope.of(context);
    if (d is! DepotReel || d.horsConnexion) return;
    try {
      final r = await d.api.appelObjet(
        'GET',
        '/v1/navigations',
        parametres: {'role': 'ami'},
      );
      final l = [
        for (final n in (r['navigations'] as List?) ?? const [])
          ?ResumeNavigation.depuisJson(n),
      ].where((n) => n.commeAmi).toList();
      if (mounted) setState(() => amis = l);
    } catch (_) {
      // Liste des amis laissée telle quelle (connexion perdue, etc.).
    }
  }

  /// Aperçus des navigations, en cours comprises : copie gardée sur le
  /// téléphone (affichée hors connexion), puis `GET /v1/navigations/traces`
  /// page par page ; la copie est réécrite à la fin d'une lecture complète.
  Future<void> _chargerApercus() async {
    final d = DepotScope.of(context);
    if (d is! DepotReel) return;
    try {
      final copie = await d.base.lireCopie(cleCopieApercus);
      if (copie != null && mounted && apercus.isEmpty) {
        setState(() => apercus = apercusDepuisJson(copie.valeur));
      }
    } catch (_) {
      // Copie illisible : les aperçus sont relus du serveur.
    }
    if (d.horsConnexion) return;
    try {
      final lus = <String, List<LatLng>>{};
      String? curseur;
      for (var page = 0; page < 10; page++) {
        final r = await d.api.appelObjet(
          'GET',
          '/v1/navigations/traces',
          parametres: {'etat': 'toutes', 'curseur': ?curseur},
        );
        lus.addAll(apercusDeTraces(r['traces']));
        curseur = r['curseurSuivant'] as String?;
        if (curseur == null) break;
      }
      if (mounted) setState(() => apercus = lus);
      await d.base.ecrireCopie(
        cleCopieApercus,
        apercusEnJson(lus),
        DateTime.now(),
      );
    } catch (_) {
      // Aperçus laissés tels quels (connexion perdue, serveur plus ancien).
    }
  }

  /// « Reprendre » (RG-NAV-81) : réglages de la navigation relus du
  /// serveur, puis écran de démarrage prérempli ; connexion nécessaire.
  Future<void> _relancer(String id) async {
    final d = DepotScope.of(context) as DepotReel;
    final l = AppLocalizations.of(context);
    final messages = ScaffoldMessenger.of(context);
    if (d.horsConnexion) {
      messages.showSnackBar(SnackBar(content: Text(l.pageOffline)));
      return;
    }
    try {
      final detail = await d.api.appelObjet('GET', '/v1/navigations/$id');
      if (!mounted) return;
      await openStartReel(context, reprise: detail);
    } catch (e) {
      messages.showSnackBar(SnackBar(content: Text(messageErreur(l, e))));
    }
  }

  Future<void> _actualiser() async {
    await DepotScope.of(context).actualiser();
    await _chargerAmis();
    await _chargerApercus();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final depot = DepotScope.of(context);
    final reel = depot is DepotReel;
    final recue = reel ? depot.navigationsRecuesLe : null;
    final mine = depot.navigations.where((n) => !n.commeAmi).toList();
    final suivies = amis;
    // RG-NAV-78 : une carte par navigation, en-tête « n° · date heure de
    // début · distance » et aperçu de la trace sur toute sa largeur.
    Widget ligne(ResumeNavigation n) => Card(
      key: Key('carte-log-${n.id}'),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ListTile(
              title: Text(
                enteteLog(l, n),
                style: const TextStyle(fontWeight: FontWeight.w700),
              ),
              trailing: n.enCours
                  ? Chip(label: Text(l.inProgress))
                  : Icon(reel ? Icons.chevron_right : Icons.open_in_new),
            ),
            if (apercus[n.id] case final points?)
              ApercuTrace(
                key: Key('apercu-${n.id}'),
                points: points,
              ),
            // « Reprendre » (RG-NAV-81) : navigation terminée du navigateur ;
            // grisé quand ce téléphone en mène déjà une (RG-NAV-39).
            if (reel && !n.enCours && !n.commeAmi)
              Padding(
                padding: const EdgeInsets.all(8),
                child: FilledButton(
                  key: Key('relancer-${n.id}'),
                  onPressed: depot.conduite.enCours != null
                      ? null
                      : () => _relancer(n.id),
                  child: Text(l.relaunchVoyage),
                ),
              ),
          ],
        ),
        onTap: () {
          if (depot.horsConnexion) {
            ScaffoldMessenger.of(context)
                .showSnackBar(SnackBar(content: Text(l.pageOffline)));
            return;
          }
          // Écran de détail dans l'application (RG-NAV-41, D-200) ; page
          // en lecture seule pour la navigation d'un ami (RG-AND-09).
          if (reel) {
            Navigator.of(context).push(
              MaterialPageRoute(
                builder: (_) => n.commeAmi
                    ? NavigationSuivieScreen(navigationId: n.id)
                    : DetailNavigationScreen(navigationId: n.id),
              ),
            );
            return;
          }
          launchUrl(
            Uri.parse(voyagePageUrl(n.id)),
            mode: LaunchMode.externalApplication,
          );
        },
      ),
    );
    // D-246 : chaque titre « Log de nav de <bateau> » ouvre ou ferme sa
    // liste ; bateaux du navigateur d'abord, puis ceux des amis.
    String? premier;
    List<Widget> log(List<ResumeNavigation> liste, String groupe) => [
      for (final (bateau, navigations) in logParBateau(liste))
        ...() {
          final cle = '$groupe|$bateau';
          // Seul le premier bateau du navigateur est ouvert ; ceux des
          // amis sont fermés.
          if (groupe == 'navigateur') premier ??= cle;
          final ouvert = ouverts[cle] ?? cle == premier;
          return [
            InkWell(
              key: Key('log-$cle'),
              borderRadius: BorderRadius.circular(8),
              onTap: () => setState(() => ouverts[cle] = !ouvert),
              child: Padding(
                padding: const EdgeInsets.only(top: 8, bottom: 4),
                child: Row(
                  children: [
                    Expanded(
                      child: Wrap(
                        crossAxisAlignment: WrapCrossAlignment.center,
                        spacing: 8,
                        children: [
                          Text(switch (navigations.first.nomNavigateur) {
                            final String n => l.logOfSkipperBoat(n, bateau),
                            null => l.logOfBoat(bateau),
                          }, style: Theme.of(context).textTheme.titleMedium),
                          // RG-NAV-48 : « Export : CSV PDF GPX YAML ».
                          if (depot is DepotReel &&
                              navigations.first.bateauId != null)
                            BarreExports(
                              key: Key('exports-$cle'),
                              prefixe: 'export-log',
                              exporterAu: (ctx, f) => exporter(
                                ctx,
                                depot,
                                cheminExportLog(navigations.first.bateauId!, f),
                                f,
                              ),
                            ),
                        ],
                      ),
                    ),
                    Icon(ouvert ? Icons.expand_less : Icons.expand_more),
                  ],
                ),
              ),
            ),
            if (ouvert)
              for (final n in navigations) ligne(n),
            // « Polaire du bateau » sous son log de nav (RG-NAV-52, D-372).
            if (ouvert &&
                depot is DepotReel &&
                navigations.first.bateauId != null &&
                navigations.any((n) => !n.enCours))
              // Repliée, comme sur l'Application web ; lue à l'ouverture.
              ExpansionTile(
                key: Key('polaire-$cle'),
                tilePadding: EdgeInsets.zero,
                childrenPadding: EdgeInsets.zero,
                shape: const Border(),
                collapsedShape: const Border(),
                leading: Icon(Icons.sailing, color: couleurIcone(context)),
                title: Text(l.boatPolar),
                children: [
                  PolaireVitesses(
                    depot: depot,
                    chemin: '/v1/bateaux/${navigations.first.bateauId}/polaire',
                  ),
                ],
              ),
          ];
        }(),
    ];
    return Scaffold(
      appBar: AppBar(title: Text(l.logNav)),
      body: RefreshIndicator(
        onRefresh: _actualiser,
        child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(16),
          children: [
            if (depot.horsConnexion)
              Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: Text(
                  l.savedOffline(recue == null ? '—' : fmtDate(l, recue)),
                  style: const TextStyle(fontWeight: FontWeight.w600),
                ),
              ),
            if (mine.isEmpty && suivies.isEmpty) Text(l.noSavedVoyages),
            ...log(mine, 'navigateur'),
            if (suivies.isNotEmpty) ...[
              Padding(
                padding: const EdgeInsets.only(top: 16, bottom: 4),
                child: Text(
                  l.filterFriend,
                  style: Theme.of(context).textTheme.titleLarge,
                ),
              ),
              ...log(suivies, 'ami'),
            ],
            const PiedDePage(),
          ],
        ),
      ),
    );
  }
}

/// Page d'une navigation sur l'Application web (`<chemin>/navigations/<id>`,
/// TODO-6.2), sur le domaine de l'Application web (D-237).
String voyagePageUrl(String id) => '$kWebUrl/navigations/$id';

/// Carte publique « Couverture réseau » de l'Application web : couverture
/// de l'Arcep par opérateur et trous de réseau vécus (RG-NAV-64, D-408).
const carteCouvertureUrl = '$kWebUrl/couverture';

/// Forum de l'Application web (RG-WEB-17, D-413).
const forumUrl = '$kWebUrl/forum';

Future<void> openStart(BuildContext context) async {
  final state = AppScope.of(context);
  final l = AppLocalizations.of(context);
  if (!state.firstVoyageReminderSeen) {
    // Rappel avant la première navigation sur ce téléphone (RG-NAV-23).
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
    state.seeFirstReminder();
  }
  if (!context.mounted) return;
  Navigator.of(context)
      .push(MaterialPageRoute(builder: (_) => const StartScreen()));
}

class SmsSettings extends StatelessWidget {
  const SmsSettings({super.key, required this.state});
  final AppState state;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        SwitchListTile(
          title: Text(
            AppLocalizations.of(context).smsEnabled,
            style: const TextStyle(fontWeight: FontWeight.w700),
          ),
          value: state.smsEnabled,
          onChanged: (v) {
            state.smsEnabled = v;
            state.touch();
          },
        ),
        for (final k in state.smsByType.keys)
          SwitchListTile(
            title: Text(smsTypeLabel(AppLocalizations.of(context), k)),
            value: state.smsByType[k]!,
            onChanged: state.smsEnabled
                ? (v) {
                    state.smsByType[k] = v;
                    state.touch();
                  }
                : null,
          ),
      ],
    );
  }
}

/// Offre et abonnement (RG-ECO-09, D-367) : navigation gratuite sans limite,
/// ce qui est limité sans abonnement, abonnement.
class QuotaScreen extends StatelessWidget {
  const QuotaScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final depot = DepotScope.of(context);
    final q = depot.quota;
    final l = AppLocalizations.of(context);
    final recu = q?.recuLe;
    return Scaffold(
      appBar: AppBar(title: Text(l.menuQuota)),
      body: RadarBackground(
        child: ListView(
          padding: const EdgeInsets.all(20),
          children: [
            Text(
              l.quotaHeading,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 12),
            // RG-ECO-13 à RG-ECO-15 : limites de l'offre gratuite.
            if (q?.abonnementActif != true) Text(l.freeOfferText),
            const SizedBox(height: 8),
            // Dernier état reçu, avec son heure (RG-COM-06).
            if (!depot.demonstration && recu != null)
              Text(l.quotaAsOf(fmtDate(l, recu))),
            const SizedBox(height: 24),
            Card(
              child: ListTile(
                title: Text(l.subscriptionTitle),
                subtitle: Text(l.subscriptionText),
              ),
            ),
            const SizedBox(height: 12),
            // Achat intégré Google Play ou App Store (RG-ECO-11, RG-IOS-07) ;
            // hors connexion, souscription impossible (RG-COM-06).
            if (!depot.demonstration && q?.abonnementActif != true) ...[
              const BoutonAbonnement(),
              const SizedBox(height: 12),
            ],
            // RG-ECO-10 : page d'information sur l'abonnement du site.
            OutlinedButton.icon(
              icon: const Icon(Icons.open_in_new),
              label: Text(l.subscriptionMore),
              onPressed: () => launchUrl(
                Uri.parse(subscriptionInfoUrl),
                mode: LaunchMode.externalApplication,
              ),
            ),
            const PiedDePage(),
          ],
        ),
      ),
    );
  }
}

/// « Souscrire l'abonnement » : achat unique de 10 ans par le magasin du
/// téléphone, vérifié par le serveur (RG-ECO-06, RG-ECO-11).
class BoutonAbonnement extends StatefulWidget {
  const BoutonAbonnement({super.key});

  @override
  State<BoutonAbonnement> createState() => _BoutonAbonnementState();
}

class _BoutonAbonnementState extends State<BoutonAbonnement> {
  String? prix;
  bool achat = false;

  AchatsAbonnement? get _achats {
    final d = DepotScope.of(context);
    return d is DepotReel ? d.achats : null;
  }

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      final p = await _achats?.prix();
      if (mounted && p != null) setState(() => prix = p);
    });
  }

  Future<void> _acheter() async {
    final l = AppLocalizations.of(context);
    final depot = DepotScope.of(context);
    void dire(String m) =>
        ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(m)));
    if (depot.horsConnexion) return dire(l.subscribeOffline);
    // RG-CPT-22 : un compte sans mot de passe se protège avant de s'abonner.
    if (depot is DepotReel && depot.compteParDefaut) {
      return expliquerLimite(context, l.subscribeProtect);
    }
    final a = _achats;
    if (a == null) return dire(l.subscribeNotYet);
    setState(() => achat = true);
    ResultatAchat r;
    try {
      r = await a.acheter();
    } catch (e) {
      debugPrint('Achat : $e');
      r = ResultatAchat.indisponible;
    }
    if (!mounted) return;
    setState(() => achat = false);
    dire(switch (r) {
      ResultatAchat.ouvert => l.subscribeDone,
      ResultatAchat.annule => l.subscribeCanceled,
      ResultatAchat.refuse => l.subscribeRefused,
      ResultatAchat.indisponible => l.subscribeNotYet,
      ResultatAchat.enAttente => l.subscribePending,
    });
    if (r == ResultatAchat.ouvert) await depot.actualiser();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return FilledButton(
      key: const Key('subscribe'),
      onPressed: achat ? null : _acheter,
      child: achat
          ? const SizedBox(
              height: 20,
              width: 20,
              child: CircularProgressIndicator(strokeWidth: 2),
            )
          : Text(prix == null ? l.subscribe : l.subscribePrice(prix!)),
    );
  }
}
