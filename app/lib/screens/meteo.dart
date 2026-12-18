import 'dart:async';

import 'package:flutter/material.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/api.dart';
import '../reel/depot_reel.dart';
import '../theme.dart';
import 'connexion.dart' show messageErreur;
import 'pied.dart';

DepotReel _depot(BuildContext context) => DepotScope.of(context) as DepotReel;

/// « Météo » de « Paramètres » (RG-NAV-45, D-346) : site ouvert par le bouton
/// « Météo » de l'écran de navigation, choisi dans la liste commune à tous les
/// navigateurs, les plus choisis en premier. « Ajouter un site météo » : le
/// serveur vérifie l'adresse (réponse 200) avant de l'enregistrer.
class MeteoScreen extends StatefulWidget {
  const MeteoScreen({super.key});

  @override
  State<MeteoScreen> createState() => _MeteoScreenState();
}

class _MeteoScreenState extends State<MeteoScreen> {
  List<SiteMeteo>? sites;
  bool erreur = false;
  bool _demande = false;
  bool _occupe = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_demande) return;
    _demande = true;
    unawaited(_charger());
  }

  Future<void> _charger() async {
    final depot = _depot(context);
    List<SiteMeteo>? recus;
    try {
      recus = await depot.sitesMeteo(null);
    } catch (_) {
      recus = null;
    }
    if (!mounted) return;
    setState(() {
      erreur = recus == null;
      sites = recus ?? sites;
    });
  }

  Future<void> _choisir(SiteMeteo s) async {
    if (_occupe || s.choisi) return;
    setState(() => _occupe = true);
    final l = AppLocalizations.of(context);
    final messager = ScaffoldMessenger.of(context);
    try {
      await _depot(context).choisirSiteMeteo(s.id);
      if (mounted) await _charger();
    } catch (e) {
      messager.showSnackBar(SnackBar(content: Text(messageErreur(l, e))));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  Future<void> _ajouter() async {
    final ajoute = await Navigator.of(context).push<bool>(
      MaterialPageRoute(builder: (_) => const AjoutSiteMeteoScreen()),
    );
    if (ajoute != true || !mounted) return;
    // D-439 : choisi par son auteur, proposé aux autres après acceptation.
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(AppLocalizations.of(context).weatherSiteToReview)),
    );
    await _charger();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final liste = sites;
    return Scaffold(
      appBar: AppBar(title: Text(l.weatherButton)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(l.weatherSitesHelp),
          const SizedBox(height: 12),
          if (erreur) ...[
            Text(l.weatherSitesError, key: const Key('weather-error')),
            const SizedBox(height: 12),
            OutlinedButton(
              key: const Key('weather-retry'),
              onPressed: () {
                setState(() => erreur = false);
                unawaited(_charger());
              },
              child: Text(l.retry),
            ),
            const SizedBox(height: 12),
          ] else if (liste == null)
            const Center(child: CircularProgressIndicator()),
          for (final s in liste ?? const <SiteMeteo>[])
            Card(
              child: ListTile(
                key: Key('weather-site-${s.id}'),
                selected: s.choisi,
                leading: Icon(
                  s.choisi
                      ? Icons.radio_button_checked
                      : Icons.radio_button_unchecked,
                  color: couleurIcone(context),
                ),
                title: Text(s.nom),
                subtitle: Text(s.hote),
                trailing: Semantics(
                  label: l.weatherChosenBy(s.choix),
                  excludeSemantics: true,
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      const Icon(Icons.person_outline, size: 18),
                      const SizedBox(width: 4),
                      Text('${s.choix}'),
                    ],
                  ),
                ),
                onTap: _occupe ? null : () => _choisir(s),
              ),
            ),
          const SizedBox(height: 16),
          if (liste != null)
            FilledButton.icon(
              key: const Key('weather-add'),
              icon: const Icon(Icons.add),
              onPressed: _ajouter,
              label: Text(l.weatherAddSite),
            ),
          const PiedDePage(),
        ],
      ),
    );
  }
}

/// Nom et adresse d'un nouveau site météo (RG-NAV-45).
class AjoutSiteMeteoScreen extends StatefulWidget {
  const AjoutSiteMeteoScreen({super.key});

  @override
  State<AjoutSiteMeteoScreen> createState() => _AjoutSiteMeteoScreenState();
}

class _AjoutSiteMeteoScreenState extends State<AjoutSiteMeteoScreen> {
  final nom = TextEditingController();
  final adresse = TextEditingController();
  bool envoi = false;
  String? refus;

  @override
  void dispose() {
    nom.dispose();
    adresse.dispose();
    super.dispose();
  }

  Future<void> _enregistrer() async {
    final l = AppLocalizations.of(context);
    if (nom.text.trim().isEmpty || adresse.text.trim().isEmpty) {
      setState(() => refus = l.weatherSiteMissing);
      return;
    }
    final depot = _depot(context);
    setState(() {
      envoi = true;
      refus = null;
    });
    String? message;
    try {
      await depot.ajouterSiteMeteo(nom.text.trim(), adresse.text.trim());
    } on ErreurApi catch (e) {
      message = e.message.isEmpty ? l.weatherSitesError : e.message;
    } catch (_) {
      message = l.weatherSitesError;
    }
    if (!mounted) return;
    if (message == null) {
      Navigator.of(context).pop(true);
      return;
    }
    setState(() {
      envoi = false;
      refus = message;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final r = refus;
    return Scaffold(
      appBar: AppBar(title: Text(l.weatherAddSite)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          TextField(
            key: const Key('weather-name'),
            controller: nom,
            maxLength: 60,
            textCapitalization: TextCapitalization.sentences,
            decoration: InputDecoration(labelText: l.weatherSiteName),
          ),
          const SizedBox(height: 8),
          TextField(
            key: const Key('weather-url'),
            controller: adresse,
            keyboardType: TextInputType.url,
            autocorrect: false,
            enableSuggestions: false,
            decoration: InputDecoration(
              labelText: l.weatherSiteUrl,
              hintText: 'https://',
            ),
          ),
          const SizedBox(height: 8),
          Text(
            l.weatherSiteUrlHelp('{latitude}', '{longitude}', '{commune}'),
            style: Theme.of(context).textTheme.bodySmall,
          ),
          if (r != null) ...[
            const SizedBox(height: 12),
            MessageErreur(r, key: const Key('weather-refused')),
          ],
          const SizedBox(height: 16),
          FilledButton(
            key: const Key('weather-save'),
            onPressed: envoi ? null : _enregistrer,
            child: Text(envoi ? l.weatherChecking : l.weatherCheckAndAdd),
          ),
          const PiedDePage(),
        ],
      ),
    );
  }
}
