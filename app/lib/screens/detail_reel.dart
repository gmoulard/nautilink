import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../reel/journal_affiche.dart';
import '../data.dart';
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/api.dart';
import '../reel/depot_reel.dart';
import '../reel/exports.dart';
import '../reel/medias.dart';
import '../reel/suivi.dart';
import '../theme.dart';
import 'connexion.dart' show messageErreur;
import 'navigation_reel.dart' show EnregistrementVocal, openStartReel;
import 'pied.dart';
import 'source_photo.dart';
import 'recapitulatif_reel.dart' show texteMeteo;
import 'suivi_reel.dart'
    show
        AlertesSosSuivi,
        AmisSuivi,
        CarteSuivi,
        EvenementSuiviTile,
        FicheBateauSuivi;
import 'polaire.dart';
import 'polaire_directe.dart';

/// Écran de détail d'une navigation du navigateur, ouvert depuis
/// « Navigations enregistrées » (RG-NAV-41, D-200) : en lecture seule,
/// informations en gras, carte du tracé et journal de bord, comme le
/// récapitulatif (RG-NAV-13) ; en bas, le lien « Modification » vers l'écran
/// où tout se modifie. L'écran de conduite d'une navigation en cours ne
/// change pas.
class DetailNavigationScreen extends StatefulWidget {
  const DetailNavigationScreen({
    super.key,
    required this.navigationId,
    this.pas = const Duration(seconds: 30),
    this.apresFin = false,
  });
  final String navigationId;

  /// Ouvert par « Terminer la navigation » (TODO-6.72) : même écran que
  /// depuis la liste des navigations, avec le retour à l'accueil (flèche de
  /// la barre de titre et bouton en bas, D-190).
  final bool apresFin;

  /// Relecture d'une navigation en cours ; vide : pas de minuterie (essais).
  final Duration? pas;

  @override
  State<DetailNavigationScreen> createState() => _DetailNavigationScreenState();
}

class _DetailNavigationScreenState extends State<DetailNavigationScreen> {
  SuiviNavigation? suivi;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (suivi != null) return;
    final d = DepotScope.of(context) as DepotReel;
    suivi = SuiviNavigation(
      api: d.api,
      navigationId: widget.navigationId,
      pas: widget.pas,
    )..charger();
  }

  @override
  void dispose() {
    suivi?.dispose();
    super.dispose();
  }

  Future<void> _modifier(SuiviNavigation s) async {
    final supprimee = await Navigator.of(context).push<bool>(
      MaterialPageRoute(builder: (_) => ModificationNavigationScreen(suivi: s)),
    );
    if (!mounted) return;
    if (supprimee == true) {
      Navigator.of(context).pop();
      return;
    }
    await s.recharger();
  }

  /// Navigations suivante (flèche gauche) et précédente (flèche droite) du
  /// même bateau, données par le serveur (RG-WEB-13, D-202) : l'écran est
  /// remplacé par celui de la voisine.
  Widget _voisines(AppLocalizations l, Map<String, Object?> brut) {
    final suivante = brut['suivanteId'];
    final precedente = brut['precedenteId'];
    if (suivante is! String && precedente is! String) {
      return const SizedBox.shrink();
    }
    void ouvrir(String id) => Navigator.of(context).pushReplacement(
      MaterialPageRoute(
        builder: (_) =>
            DetailNavigationScreen(navigationId: id, pas: widget.pas),
      ),
    );
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Row(
        children: [
          if (suivante is String)
            TextButton.icon(
              key: const Key('detail-next'),
              onPressed: () => ouvrir(suivante),
              icon: const Icon(Icons.arrow_back),
              label: Text(l.detailNext),
            ),
          const Spacer(),
          if (precedente is String)
            TextButton.icon(
              key: const Key('detail-previous'),
              onPressed: () => ouvrir(precedente),
              icon: const Icon(Icons.arrow_forward),
              label: Text(l.detailPrevious),
              iconAlignment: IconAlignment.end,
            ),
        ],
      ),
    );
  }

  bool _derniere(DetailNavigation d) {
    final r = d.resume;
    if (d.brut['role'] != 'navigateur' || d.brut['etat'] != 'terminee') {
      return false;
    }
    return !DepotScope.of(context).navigations.any(
      (n) =>
          !n.commeAmi &&
          !n.enCours &&
          n.id != r.id &&
          n.bateauId == r.bateauId &&
          n.debut.isAfter(r.debut),
    );
  }

  /// Écran de démarrage prérempli avec les réglages de cette navigation
  /// (RG-NAV-81) ; connexion nécessaire.
  Future<void> _relancer(Map<String, Object?> detail) async {
    final depot = DepotScope.of(context) as DepotReel;
    final l = AppLocalizations.of(context);
    final messages = ScaffoldMessenger.of(context);
    if (depot.horsConnexion) {
      messages.showSnackBar(SnackBar(content: Text(l.pageOffline)));
      return;
    }
    try {
      await openStartReel(context, reprise: detail);
    } catch (e) {
      messages.showSnackBar(SnackBar(content: Text(messageErreur(l, e))));
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final s = suivi!;
    return ListenableBuilder(
      listenable: s,
      builder: (context, _) {
        final d = s.detail;
        if (s.chargement) {
          return Scaffold(
            appBar: AppBar(),
            body: const PageAvecPied(child: CircularProgressIndicator()),
          );
        }
        if (d == null) {
          return Scaffold(
            appBar: AppBar(),
            body: PageAvecPied(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Text(l.followLoadError),
              ),
            ),
          );
        }
        final r = d.resume;
        final modifiable =
            d.brut['role'] == 'navigateur' && d.brut['etat'] != 'corbeille';
        return Scaffold(
          appBar: AppBar(
            leading: widget.apresFin
                ? IconButton(
                    key: const Key('recap-back'),
                    icon: const Icon(Icons.arrow_back),
                    tooltip: l.recapBackHome,
                    onPressed: () =>
                        Navigator.of(context).popUntil((r) => r.isFirst),
                  )
                : null,
            title: Text(r.nom, key: const Key('detail-title')),
          ),
          body: RefreshIndicator(
            onRefresh: s.recharger,
            child: ListView(
              key: const Key('detail'),
              physics: const AlwaysScrollableScrollPhysics(),
              padding: const EdgeInsets.all(16),
              children: [
                _voisines(l, d.brut),
                if (r.enCours)
                  Text(
                    l.live,
                    style: const TextStyle(
                      color: NlColors.alert,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                // RG-NAV-50 : exports une fois la navigation terminée (D-260).
                if (!r.enCours) ...[
                  const SizedBox(height: 8),
                  BarreExports(
                    key: const Key('detail-exports'),
                    prefixe: 'export-detail',
                    exporterAu: (ctx, f) => exporter(
                      ctx,
                      DepotScope.of(context) as DepotReel,
                      cheminExportNavigation(r.id, f),
                      f,
                    ),
                  ),
                ],
                // « Reprendre » (RG-NAV-81) : dernière navigation terminée
                // du bateau ; grisé quand ce téléphone en mène déjà une
                // (RG-NAV-39).
                if (_derniere(d)) ...[
                  const SizedBox(height: 8),
                  FilledButton(
                    key: const Key('detail-relancer'),
                    onPressed:
                        (DepotScope.of(
                              context,
                            ) as DepotReel).conduite.enCours !=
                            null
                        ? null
                        : () => _relancer(d.brut),
                    child: Text(l.relaunchVoyage),
                  ),
                ],
                // Rubriques dans l'ordre de la page du Web (RG-WEB-12, D-414) :
                // informations, carte, alertes SOS, polaire, bateau, lien
                // public, amis, journal de bord, puis « Modification ».
                _Rubrique(l.detailInfoTitle),
                if (r.numero != null) InfoGras(l.detailNumber, '${r.numero}'),
                InfoGras(l.boat, r.bateauNom),
                if (d.personnesABord != null)
                  InfoGras(l.personsOnBoard, '${d.personnesABord}'),
                InfoGras(l.recapSkipper, d.chefDeBord ?? d.navigateur?.nom),
                InfoGras(l.infoDeparture, fmtDate(l, r.debut.toLocal())),
                InfoGras(l.infoDeparturePlace, d.lieuDepart),
                if (d.destination != null)
                  InfoGras(l.infoDestination, d.destination),
                if (r.fin != null) ...[
                  InfoGras(l.infoArrival, fmtDate(l, r.fin!.toLocal())),
                  InfoGras(l.infoArrivalPlace, d.lieuArrivee),
                ],
                if (d.meteoDepart != null)
                  InfoGras(l.infoWeatherStart, texteMeteo(l, d.meteoDepart!)),
                if (d.meteoArrivee != null)
                  InfoGras(l.infoWeatherEnd, texteMeteo(l, d.meteoArrivee!)),
                if (r.dureeMinutes != null)
                  InfoGras(
                    l.infoDuration,
                    fmtDuration(l, Duration(minutes: r.dureeMinutes!)),
                  ),
                if (r.distanceMetres != null)
                  InfoGras(
                    l.infoDistance,
                    l.distanceNm(fmtMilles(l, r.distanceMetres!)),
                  ),
                if (s.trace.isNotEmpty) ...[
                  _Rubrique(l.detailMapTitle),
                  SizedBox(
                    height: 260,
                    child: CarteSuivi(
                      trace: s.trace,
                      enCours: r.enCours,
                      retards: s.indicesEnRetard,
                      reduite: true,
                    ),
                  ),
                ],
                if (s.alertes.isNotEmpty) AlertesSosSuivi(alertes: s.alertes),
                // « SMS envoyés par NautiLink », après les alertes SOS, comme
                // sur le Web (RG-SMS-14).
                SmsServeurDetail(
                  depot: DepotScope.of(context) as DepotReel,
                  navigationId: r.id,
                ),
                // « Polaire de la navigation », une fois terminée (RG-NAV-52) ;
                // après les alertes SOS, comme sur le Web.
                if (!r.enCours) ...[
                  const SizedBox(height: 16),
                  PolaireVitesses(
                    key: const Key('detail-polaire'),
                    depot: DepotScope.of(context) as DepotReel,
                    chemin: '/v1/navigations/${r.id}/polaire',
                    titre: l.voyagePolar,
                    // Pas assez de points : pas de section (RG-NAV-72).
                    masquerSiVide: true,
                    suite: Builder(
                      builder: (context) =>
                          // « Rejouer la polaire » (RG-NAV-63).
                          OutlinedButton.icon(
                            key: const Key('detail-rejouer-polaire'),
                            icon: const Icon(Icons.replay),
                            label: Text(l.replayPolar),
                            onPressed: () => Navigator.of(context).push(
                              MaterialPageRoute(
                                builder: (_) => PolaireDirecteScreen(
                                  depot: DepotScope.of(context) as DepotReel,
                                  navigationId: r.id,
                                  enCours: false,
                                  rejouer: true,
                                ),
                              ),
                            ),
                          ),
                    ),
                  ),
                ],
                if (d.fiche != null)
                  FicheBateauSuivi(fiche: d.fiche!, titre: l.boat),
                if (d.brut['role'] == 'navigateur' &&
                    d.brut['lienPublic'] is String)
                  _LienPublic(lien: d.brut['lienPublic'] as String),
                if (d.amis.isNotEmpty) AmisSuivi(amis: d.amis),
                const SizedBox(height: 16),
                Text(l.logbook, style: Theme.of(context).textTheme.titleMedium),
                SelectionArea(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      for (final e in journalAffiche(
                        s.journal,
                        (e) => e.type,
                        (e) => e.lieu,
                      ).reversed)
                        EvenementSuiviTile(evenement: e, suivi: s),
                    ],
                  ),
                ),
                if (modifiable) ...[
                  const SizedBox(height: 16),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: TextButton.icon(
                      key: const Key('detail-edit'),
                      icon: const Icon(Icons.edit),
                      label: Text(l.detailEdit),
                      onPressed: () => _modifier(s),
                    ),
                  ),
                ],
                if (widget.apresFin) ...[
                  const SizedBox(height: 16),
                  FilledButton(
                    key: const Key('recap-home'),
                    onPressed: () =>
                        Navigator.of(context).popUntil((r) => r.isFirst),
                    child: Text(l.recapBackHome),
                  ),
                ],
                const PiedDePage(),
              ],
            ),
          ),
        );
      },
    );
  }
}

/// Titre d'une rubrique de l'écran de détail, comme les sections de la
/// page du Web (RG-WEB-12).
class _Rubrique extends StatelessWidget {
  const _Rubrique(this.titre);
  final String titre;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 16, bottom: 4),
    child: Text(titre, style: Theme.of(context).textTheme.titleMedium),
  );
}

/// Section « Lien public » du navigateur (RG-PAR-15, D-233) : le lien de la
/// navigation, ouvert sans compte, et « Copier le lien ».
class _LienPublic extends StatelessWidget {
  const _LienPublic({required this.lien});
  final String lien;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return Padding(
      key: const Key('detail-public-link'),
      padding: const EdgeInsets.only(top: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            l.publicLinkTitle,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          Text(l.publicLinkHelp),
          const SizedBox(height: 4),
          SelectableText(lien),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              key: const Key('detail-copy-public-link'),
              icon: const Icon(Icons.copy),
              label: Text(l.invitationCopyLink),
              onPressed: () async {
                await Clipboard.setData(ClipboardData(text: lien));
                if (!context.mounted) return;
                ScaffoldMessenger.of(context)
                    .showSnackBar(SnackBar(content: Text(l.linkCopied)));
              },
            ),
          ),
        ],
      ),
    );
  }
}

/// Une information de l'écran de détail : intitulé, puis valeur en gras
/// (RG-NAV-41).
class InfoGras extends StatelessWidget {
  const InfoGras(this.intitule, this.valeur, {super.key});
  final String intitule;
  final String? valeur;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 2),
    child: Text.rich(
      TextSpan(
        children: [
          TextSpan(text: '$intitule : '),
          TextSpan(
            text: valeur ?? '—',
            style: const TextStyle(fontWeight: FontWeight.w700),
          ),
        ],
      ),
    ),
  );
}

/// Écran « Modification » d'une navigation (RG-NAV-41, D-200) : nom et chef
/// de bord ; une fois la navigation terminée, destination, bateau et heures
/// (RG-NAV-22 ; pas de bateau pendant la navigation, D-199) ; textes et
/// suppression des éléments du journal (RG-JRN-06, RG-JRN-07) ; ajout de
/// notes et de photos (RG-JRN-05) et suppression de la navigation
/// (RG-NAV-20), une fois terminée. Rend `true` quand la navigation a été
/// supprimée.
class ModificationNavigationScreen extends StatefulWidget {
  const ModificationNavigationScreen({super.key, required this.suivi});
  final SuiviNavigation suivi;

  @override
  State<ModificationNavigationScreen> createState() =>
      _ModificationNavigationScreenState();
}

class _ModificationNavigationScreenState
    extends State<ModificationNavigationScreen> {
  late final TextEditingController nom;
  late final TextEditingController chef;
  late final TextEditingController destination;
  final ajout = TextEditingController();
  String? bateauId;
  late DateTime debut;
  DateTime? fin;
  FichierMedia? photo;
  FichierMedia? vocal;
  int? dureeVocal;
  String? photoId;
  bool occupe = false;

  DetailNavigation get d => widget.suivi.detail!;
  bool get terminee => d.brut['etat'] == 'terminee';

  @override
  void initState() {
    super.initState();
    nom = TextEditingController(text: d.resume.nom);
    chef = TextEditingController(text: d.chefDeBord ?? '');
    destination = TextEditingController(text: d.destination ?? '');
    bateauId = d.resume.bateauId;
    debut = d.resume.debut.toLocal();
    fin = d.resume.fin?.toLocal();
  }

  @override
  void dispose() {
    nom.dispose();
    chef.dispose();
    destination.dispose();
    ajout.dispose();
    super.dispose();
  }

  DepotReel get depot => DepotScope.of(context) as DepotReel;

  /// Action sur le serveur, avec le message d'erreur en cas d'échec ; vrai
  /// si elle a réussi.
  Future<bool> _faire(Future<void> Function() action, {String? ok}) async {
    final l = AppLocalizations.of(context);
    setState(() => occupe = true);
    try {
      await action();
      await widget.suivi.recharger();
      if (mounted && ok != null) {
        ScaffoldMessenger.of(context)
          ..hideCurrentSnackBar()
          ..showSnackBar(SnackBar(content: Text(ok)));
      }
      return true;
    } catch (err) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(
              err is HorsConnexion
                  ? l.eventChangeOffline
                  : messageErreur(l, err),
            ),
          ),
        );
      }
      return false;
    } finally {
      if (mounted) setState(() => occupe = false);
    }
  }

  Future<void> _enregistrer() async {
    final l = AppLocalizations.of(context);
    final champs = <String, Object?>{};
    final n = nom.text.trim();
    if (n.isNotEmpty && n != d.resume.nom) champs['nom'] = n;
    final c = chef.text.trim();
    if (c != (d.chefDeBord ?? '')) champs['chefDeBord'] = c;
    if (terminee) {
      final dest = destination.text.trim();
      if (dest != (d.destination ?? '')) {
        champs['destination'] = dest.isEmpty ? null : {'texte': dest};
      }
      if (bateauId != null && bateauId != d.resume.bateauId) {
        champs['bateauId'] = bateauId;
      }
      final f = fin;
      if (f != null && f.isBefore(debut)) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(l.detailEndBeforeStart)));
        return;
      }
      if (!debut.isAtSameMomentAs(d.resume.debut)) {
        champs['debut'] = heureRfc3339(debut);
      }
      if (f != null &&
          (d.resume.fin == null || !f.isAtSameMomentAs(d.resume.fin!))) {
        champs['fin'] = heureRfc3339(f);
      }
    }
    if (champs.isEmpty) return;
    await _faire(
      () => depot.modifierNavigation(d.resume.id, champs),
      ok: l.detailSaved,
    );
  }

  Future<DateTime?> _choisirHeure(DateTime initiale) async {
    final jour = await showDatePicker(
      context: context,
      initialDate: initiale,
      firstDate: DateTime(2020),
      lastDate: DateTime.now().add(const Duration(days: 1)),
    );
    if (jour == null || !mounted) return null;
    final h = await showTimePicker(
      context: context,
      initialTime: TimeOfDay.fromDateTime(initiale),
    );
    if (h == null) return null;
    return DateTime(jour.year, jour.month, jour.day, h.hour, h.minute);
  }

  Future<void> _evenement(EvenementSuivi e) async {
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
          ],
        ),
      ),
    );
    if (choix == null || !mounted) return;
    if (choix == 'modifier') {
      final texte = await _saisir(l.eventEdit, e.texte ?? '');
      if (texte == null) return;
      await _faire(
        () => depot.changerEvenementDe(d.resume.id, e.id, texte: texte),
        ok: l.detailSaved,
      );
      return;
    }
    if (!await _confirmer(l.eventDeleteConfirm, l.eventDelete)) return;
    await _faire(
      () => depot.changerEvenementDe(d.resume.id, e.id, supprimer: true),
    );
  }

  Future<String?> _saisir(String titre, String initial) {
    final l = AppLocalizations.of(context);
    final c = TextEditingController(text: initial);
    return showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(titre),
        content: TextField(
          key: const Key('detail-event-text'),
          controller: c,
          maxLines: 4,
          maxLength: 4000,
          autofocus: true,
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(l.cancel),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, c.text),
            child: Text(l.save),
          ),
        ],
      ),
    );
  }

  Future<bool> _confirmer(String question, String action) async {
    final l = AppLocalizations.of(context);
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        content: Text(question),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(l.cancel),
          ),
          TextButton(
            key: const Key('detail-confirm'),
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(action),
          ),
        ],
      ),
    );
    return ok == true;
  }

  /// Photo ou note vocale : un seul fichier par ajout, comme sur la page
  /// « Modification » du Web (RG-JRN-05, D-414).
  Future<void> _prendrePhoto() async {
    final medias = depot.medias;
    if (medias == null) return;
    final galerie = await choisirSourcePhoto(context);
    if (galerie == null) return;
    final id = depot.file.nouvelId();
    final f = await medias.photo(id, galerie: galerie);
    if (f == null || !mounted) return;
    setState(() {
      photo = f;
      vocal = null;
      dureeVocal = null;
      photoId = id;
    });
  }

  /// Note vocale d'une minute au plus (RG-JRN-04), enregistrée comme
  /// pendant la navigation.
  Future<void> _enregistrerVocal() async {
    final l = AppLocalizations.of(context);
    final medias = depot.medias;
    if (medias == null) return;
    final id = depot.file.nouvelId();
    if (!await medias.commencerVocal(id)) {
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(l.micRefused)));
      }
      return;
    }
    if (!mounted) return;
    final r = await showDialog<(FichierMedia, int)>(
      context: context,
      barrierDismissible: false,
      builder: (_) => EnregistrementVocal(medias: medias),
    );
    if (r == null || !mounted) return;
    setState(() {
      vocal = r.$1;
      dureeVocal = r.$2;
      photo = null;
      photoId = id;
    });
  }

  /// « Ajouter » : envoyé tout de suite, ou gardé sur le téléphone et envoyé
  /// au retour de la connexion (RG-COM-05).
  Future<void> _ajouter() async {
    final l = AppLocalizations.of(context);
    final texte = ajout.text.trim();
    if (texte.isEmpty && photo == null && vocal == null) return;
    final id = photoId ?? depot.file.nouvelId();
    setState(() => occupe = true);
    try {
      final etat = await depot.ajouterAuJournal(
        d.resume.id,
        evenementId: id,
        texte: texte,
        photo: photo,
        vocal: vocal,
        dureeSecondes: dureeVocal,
      );
      if (etat.recu) await widget.suivi.recharger();
      if (!mounted) return;
      ScaffoldMessenger.of(context)
        ..hideCurrentSnackBar()
        ..showSnackBar(
          SnackBar(
            content: Text(
              etat.refuse
                  ? messageErreur(l, etat.refus!)
                  : etat.recu
                  ? l.detailAdded
                  : l.detailAddPending,
            ),
          ),
        );
      if (!etat.refuse) {
        setState(() {
          ajout.clear();
          photo = null;
          vocal = null;
          dureeVocal = null;
          photoId = null;
        });
      }
    } catch (err) {
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(messageErreur(l, err))));
      }
    } finally {
      if (mounted) setState(() => occupe = false);
    }
  }

  Future<void> _supprimer() async {
    final l = AppLocalizations.of(context);
    if (!await _confirmer(l.detailDeleteConfirm, l.detailDelete)) return;
    setState(() => occupe = true);
    try {
      await depot.supprimerNavigation(d.resume.id);
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(l.detailDeleted)));
      Navigator.of(context).pop(true);
    } catch (err) {
      if (!mounted) return;
      setState(() => occupe = false);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            err is HorsConnexion ? l.eventChangeOffline : messageErreur(l, err),
          ),
        ),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final s = widget.suivi;
    final bateaux = depot.bateaux;
    return ListenableBuilder(
      listenable: s,
      builder: (context, _) => Scaffold(
        appBar: AppBar(title: Text(l.detailEditTitle)),
        body: AbsorbPointer(
          absorbing: occupe,
          child: ListView(
            key: const Key('detail-edit-page'),
            padding: const EdgeInsets.all(16),
            children: [
              TextField(
                key: const Key('detail-name'),
                controller: nom,
                maxLength: 200,
                decoration: InputDecoration(labelText: l.name),
              ),
              TextField(
                key: const Key('detail-skipper'),
                controller: chef,
                maxLength: 200,
                decoration: InputDecoration(
                  labelText: l.recapSkipper,
                  helperText: l.detailSkipperHint,
                ),
              ),
              if (terminee) ...[
                TextField(
                  key: const Key('detail-destination'),
                  controller: destination,
                  maxLength: 200,
                  decoration: InputDecoration(labelText: l.infoDestination),
                ),
                DropdownButtonFormField<String>(
                  key: const Key('detail-boat'),
                  initialValue: bateaux.any((b) => b.id == bateauId)
                      ? bateauId
                      : null,
                  decoration: InputDecoration(labelText: l.boat),
                  items: [
                    for (final b in bateaux)
                      DropdownMenuItem(value: b.id, child: Text(b.nom)),
                  ],
                  onChanged: (v) => setState(() => bateauId = v),
                ),
                const SizedBox(height: 8),
                ListTile(
                  key: const Key('detail-start'),
                  contentPadding: EdgeInsets.zero,
                  title: Text(l.detailStart),
                  subtitle: Text(fmtDate(l, debut)),
                  trailing: const Icon(Icons.schedule),
                  onTap: () async {
                    final h = await _choisirHeure(debut);
                    if (h != null) setState(() => debut = h);
                  },
                ),
                if (fin != null)
                  ListTile(
                    key: const Key('detail-end'),
                    contentPadding: EdgeInsets.zero,
                    title: Text(l.detailEnd),
                    subtitle: Text(fmtDate(l, fin!)),
                    trailing: const Icon(Icons.schedule),
                    onTap: () async {
                      final h = await _choisirHeure(fin!);
                      if (h != null) setState(() => fin = h);
                    },
                  ),
                Text(
                  l.detailHoursHint,
                  style: Theme.of(context).textTheme.bodySmall,
                ),
              ] else
                Text(
                  l.detailLaterFields,
                  key: const Key('detail-later'),
                  style: Theme.of(context).textTheme.bodySmall,
                ),
              const SizedBox(height: 12),
              FilledButton(
                key: const Key('detail-save'),
                onPressed: _enregistrer,
                child: Text(l.save),
              ),
              const SizedBox(height: 24),
              Text(l.logbook, style: Theme.of(context).textTheme.titleMedium),
              for (final e in journalAffiche(
                s.journal,
                (e) => e.type,
                (e) => e.lieu,
              ).reversed)
                if (const {
                  'note',
                  'photo',
                  'note_vocale',
                  'ajout',
                  'incident',
                }.contains(e.type))
                  ListTile(
                    key: Key('detail-event-${e.id}'),
                    contentPadding: EdgeInsets.zero,
                    title: Text(fmtDate(l, e.heure)),
                    subtitle: Text(e.texte ?? '—'),
                    trailing: const Icon(Icons.more_vert),
                    onTap: () => _evenement(e),
                  ),
              if (terminee) ...[
                const SizedBox(height: 24),
                Text(
                  l.detailAddTitle,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                TextField(
                  key: const Key('detail-add-text'),
                  controller: ajout,
                  maxLines: 3,
                  maxLength: 4000,
                  decoration: InputDecoration(labelText: l.detailAddText),
                ),
                if (depot.medias != null)
                  OutlinedButton.icon(
                    key: const Key('detail-add-photo'),
                    icon: const Icon(Icons.photo_camera_outlined),
                    label: Text(photo == null ? l.detailAddPhoto : l.photo),
                    onPressed: _prendrePhoto,
                  ),
                if (depot.medias != null)
                  OutlinedButton.icon(
                    key: const Key('detail-add-voice'),
                    icon: const Icon(Icons.mic_none),
                    label: Text(
                      vocal == null ? l.detailAddVoice : l.voiceButton,
                    ),
                    onPressed: _enregistrerVocal,
                  ),
                Text(
                  l.detailAddHint,
                  style: Theme.of(context).textTheme.bodySmall,
                ),
                const SizedBox(height: 8),
                FilledButton(
                  key: const Key('detail-add'),
                  onPressed: _ajouter,
                  child: Text(l.detailAdd),
                ),
                const SizedBox(height: 32),
                OutlinedButton.icon(
                  key: const Key('detail-delete'),
                  // Rouge foncé lisible sur le turquoise clair (AA, D-207).
                  style: OutlinedButton.styleFrom(
                    foregroundColor:
                        Theme.of(context).brightness == Brightness.dark
                        ? NlColors.betaFgDark
                        : NlColors.betaFg,
                  ),
                  icon: const Icon(Icons.delete_outline),
                  label: Text(l.detailDelete),
                  onPressed: _supprimer,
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

/// « SMS envoyés par NautiLink » (RG-SMS-14, D-313) : SMS envoyés par le
/// serveur pour cette navigation (`GET /v1/navigations/{id}/sms-serveur`),
/// avec type, heure, ami et statut, comme la page du Web ; rien s'il n'y en
/// a pas ou si la liste ne peut pas être lue.
class SmsServeurDetail extends StatefulWidget {
  const SmsServeurDetail({
    super.key,
    required this.depot,
    required this.navigationId,
  });
  final DepotReel depot;
  final String navigationId;

  @override
  State<SmsServeurDetail> createState() => _SmsServeurDetailState();
}

class _SmsServeurDetailState extends State<SmsServeurDetail> {
  List<Map>? sms;

  @override
  void initState() {
    super.initState();
    _lire();
  }

  Future<void> _lire() async {
    try {
      final r = await widget.depot.api.appel(
        'GET',
        '/v1/navigations/${widget.navigationId}/sms-serveur',
      );
      if (mounted && r is List) {
        setState(() => sms = r.whereType<Map>().toList());
      }
    } catch (e) {
      debugPrint('SMS du serveur : $e');
    }
  }

  static String type(AppLocalizations l, String? t) => switch (t) {
    'sos' => 'SOS',
    'retard' => l.smsServerTypeOverdue,
    'debut' => l.smsServerTypeStart,
    'fin' => l.smsServerTypeEnd,
    'position_manuelle' => l.smsServerTypePosition,
    'note' => l.smsServerTypeNote,
    'photo' => l.smsServerTypePhoto,
    'note_vocale' => l.smsServerTypeVoice,
    'incident' => l.smsServerTypeIncident,
    _ => t ?? '',
  };

  static String statut(AppLocalizations l, String? s, String? livraison) =>
      switch (livraison) {
        'DELIVERED' => l.smsServerDelivered,
        'NOT_DELIVERED' ||
        'BAD_DESTINATION' ||
        'BLACKLISTED_NUMBER' ||
        'NOT_ALLOWED' => l.smsServerNotDelivered,
        _ => switch (s) {
          'a_envoyer' => l.smsServerPending,
          'envoye' => l.smsServerSent,
          'echec' => l.smsServerFailed,
          'plafond' => l.smsServerLimit,
          'sans_abonnement' => l.smsServerNoSubscription,
          'non_configure' => l.smsServerNotSetUp,
          _ => s ?? '',
        },
      };

  @override
  Widget build(BuildContext context) {
    final liste = sms;
    if (liste == null || liste.isEmpty) return const SizedBox.shrink();
    final l = AppLocalizations.of(context);
    return Column(
      key: const Key('detail-sms-serveur'),
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _Rubrique(l.smsServerTitle),
        Text(l.smsServerHint, style: Theme.of(context).textTheme.bodySmall),
        for (final x in liste)
          ListTile(
            dense: true,
            contentPadding: EdgeInsets.zero,
            title: Text(
              type(l, x['type'] as String?),
              style: const TextStyle(fontWeight: FontWeight.w600),
            ),
            subtitle: Text(
              [
                if (DateTime.tryParse('${x['creeLe']}') case final h?)
                  fmtDate(l, h.toLocal()),
                [
                  if ('${x['nom'] ?? ''}'.isNotEmpty) x['nom'],
                  if ('${x['telephone'] ?? ''}'.isNotEmpty)
                    '(${x['telephone']})',
                ].join(' '),
                statut(l, x['statut'] as String?, x['livraison'] as String?),
              ].where((e) => e.isNotEmpty).join(' · '),
            ),
          ),
      ],
    );
  }
}
