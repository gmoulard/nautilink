import 'package:flutter/material.dart';

import '../data.dart';
import '../depot/modeles.dart';
import '../l10n/app_localizations.dart';
import '../reel/depot_reel.dart';
import 'connexion.dart' show messageErreur;

/// « Corbeille » de « Paramètres » (RG-NAV-20, RG-NAV-30) : navigations
/// supprimées, gardées 30 jours, chacune avec « Restaurer », comme la page
/// « Corbeille » de l'Application web (`GET /v1/corbeille`,
/// `POST /v1/navigations/{id}/restauration`).
class CorbeilleScreen extends StatefulWidget {
  const CorbeilleScreen({super.key, required this.depot});
  final DepotReel depot;

  @override
  State<CorbeilleScreen> createState() => _CorbeilleScreenState();
}

class _CorbeilleScreenState extends State<CorbeilleScreen> {
  List<(ResumeNavigation, DateTime?)>? liste;
  Object? erreur;

  @override
  void initState() {
    super.initState();
    _lire();
  }

  Future<void> _lire() async {
    try {
      final r = await widget.depot.api.appel('GET', '/v1/corbeille');
      final l = <(ResumeNavigation, DateTime?)>[];
      for (final j in r is List ? r : const []) {
        final n = ResumeNavigation.depuisJson(j);
        if (n == null) continue;
        final d = DateTime.tryParse(
          '${(j as Map)['supprimeeDefinitivementLe'] ?? ''}',
        );
        l.add((n, d?.toLocal()));
      }
      if (mounted) setState(() => liste = l);
    } catch (e) {
      if (mounted) setState(() => erreur = e);
    }
  }

  Future<void> _restaurer(ResumeNavigation n) async {
    final l = AppLocalizations.of(context);
    final messager = ScaffoldMessenger.of(context);
    try {
      await widget.depot.api.appel(
        'POST',
        '/v1/navigations/${n.id}/restauration',
      );
      setState(() => liste?.removeWhere((x) => x.$1.id == n.id));
      messager.showSnackBar(SnackBar(content: Text(l.trashRestored)));
      await widget.depot.actualiser();
    } catch (e) {
      messager.showSnackBar(SnackBar(content: Text(messageErreur(l, e))));
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final e = erreur;
    final ls = liste;
    return Scaffold(
      appBar: AppBar(title: Text(l.trashTitle)),
      body: ListView(
        key: const Key('trash'),
        padding: const EdgeInsets.all(16),
        children: [
          Text(l.trashHint),
          const SizedBox(height: 12),
          if (e != null)
            Text(messageErreur(l, e))
          else if (ls == null)
            const Center(child: CircularProgressIndicator())
          else if (ls.isEmpty)
            Text(l.trashEmpty, key: const Key('trash-empty'))
          else
            for (final (n, d) in ls)
              Card(
                child: ListTile(
                  title: Text(n.nom),
                  subtitle: Text(
                    [
                      ?n.bateauNom,
                      fmtDate(l, n.debut.toLocal()),
                      if (d != null) l.trashDeletedOn(fmtDate(l, d)),
                    ].join('\n'),
                  ),
                  trailing: TextButton(
                    key: Key('trash-restore-${n.id}'),
                    onPressed: () => _restaurer(n),
                    child: Text(l.trashRestore),
                  ),
                ),
              ),
        ],
      ),
    );
  }
}
