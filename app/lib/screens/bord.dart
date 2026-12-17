import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../l10n/app_localizations.dart';
import '../reel/api.dart';
import '../reel/conduite.dart';
import '../reel/depot_reel.dart';
import '../theme.dart' show LibelleBouton;

/// Boutons « Moteur », « Voilure » et « Vent » de l'écran de navigation
/// (RG-NAV-53, D-372) : pour son navigateur, pas sur une navigation
/// rejointe. Chaque changement passe par « Paramètres navigation » et
/// s'inscrit au journal de bord ; hors connexion, il part au retour du
/// réseau. Les boîtes s'ouvrent sous le thème de l'écran, mode nuit
/// compris.
class BoutonsBord extends StatelessWidget {
  const BoutonsBord({super.key, required this.depot, required this.n});
  final DepotReel depot;
  final NavigationLocale n;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final vent = n.ventSaisi;
    final ventValable =
        vent != null && vent.valableA(depot.conduite.maintenant);
    return Row(
      children: [
        Expanded(
          child: _BoutonBord(
            key: const Key('bord-moteur'),
            icon: n.moteur ? Icons.settings_suggest : Icons.settings_outlined,
            titre: l.engine,
            etat: n.moteur ? l.engineOn : l.engineOff,
            annonce: l.engineState(n.moteur ? l.engineOn : l.engineOff),
            onPressed: () => _changer(context, moteur: !n.moteur),
          ),
        ),
        const SizedBox(width: 8),
        Expanded(
          child: _BoutonBord(
            key: const Key('bord-voilure'),
            icon: Icons.sailing,
            titre: l.sails,
            etat: n.voilure.isEmpty ? l.noSail : n.voilure.join(', '),
            annonce: l.sailsState(
              n.voilure.isEmpty ? l.noSail : n.voilure.join(', '),
            ),
            onPressed: () => _voilure(context),
          ),
        ),
        const SizedBox(width: 8),
        Expanded(
          child: _BoutonBord(
            key: const Key('bord-vent'),
            icon: Icons.air,
            titre: l.wind,
            etat: ventValable ? texteVent(l, vent) : l.windForecast,
            annonce: l.windState(
              ventValable ? texteVent(l, vent) : l.windForecast,
            ),
            onPressed: () => _vent(context, ventValable ? vent : null),
          ),
        ),
      ],
    );
  }

  Future<void> _changer(
    BuildContext context, {
    bool? moteur,
    List<String>? voilure,
    VentSaisi? vent,
  }) async {
    final messager = ScaffoldMessenger.of(context);
    final ErreurApi? refus = await depot.changerParametres(
      moteur: moteur,
      voilure: voilure,
      vent: vent,
    );
    if (refus != null) {
      messager.showSnackBar(SnackBar(content: Text(refus.message)));
    }
  }

  Future<void> _voilure(BuildContext context) async {
    final bateau = depot.bateaux.where((b) => b.id == n.bateauId).firstOrNull;
    // Sans voile sur la fiche : voilure par défaut (RG-BAT-01, TODO-6.67).
    final fiche = bateau?.voiles ?? const <String>[];
    final voiles = <String>[
      ...fiche.isNotEmpty
          ? fiche
          : AppLocalizations.of(context).defaultSails.split(','),
    ];
    for (final v in n.voilure) {
      if (!voiles.any((x) => x.toLowerCase() == v.toLowerCase())) voiles.add(v);
    }
    final r = await showDialog<List<String>>(
      context: context,
      builder: (_) => _BoiteVoilure(voiles: voiles, actuelle: n.voilure),
    );
    if (r == null || !context.mounted) return;
    await _changer(context, voilure: r);
  }

  Future<void> _vent(BuildContext context, VentSaisi? actuel) async {
    final r = await showDialog<(double, double)>(
      context: context,
      builder: (_) => _BoiteVent(actuel: actuel),
    );
    if (r == null || !context.mounted) return;
    await _changer(
      context,
      vent: VentSaisi(
        vitesseNoeuds: r.$1,
        directionDegres: r.$2,
        heure: depot.conduite.maintenant,
      ),
    );
  }
}

/// Choix de la voilure : voiles de la fiche du bateau, cochées, et « Autre
/// voile ». Les champs vivent avec la boîte, fermeture comprise.
class _BoiteVoilure extends StatefulWidget {
  const _BoiteVoilure({required this.voiles, required this.actuelle});
  final List<String> voiles, actuelle;

  @override
  State<_BoiteVoilure> createState() => _BoiteVoilureState();
}

class _BoiteVoilureState extends State<_BoiteVoilure> {
  late final choisies = {
    for (final v in widget.voiles)
      if (widget.actuelle.any((x) => x.toLowerCase() == v.toLowerCase())) v,
  };
  final autre = TextEditingController();

  @override
  void dispose() {
    autre.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return AlertDialog(
      title: Text(l.sails),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final v in widget.voiles)
              CheckboxListTile(
                key: Key('voile-$v'),
                contentPadding: EdgeInsets.zero,
                title: Text(v),
                value: choisies.contains(v),
                onChanged: (c) => setState(
                  () => c == true ? choisies.add(v) : choisies.remove(v),
                ),
              ),
            if (widget.voiles.isEmpty) ...[
              Text(l.noSailsInSheet),
              const SizedBox(height: 16),
            ],
            TextField(
              key: const Key('voile-autre'),
              controller: autre,
              maxLength: 40,
              decoration: InputDecoration(labelText: l.otherSail),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(l.cancel),
        ),
        FilledButton(
          key: const Key('voilure-enregistrer'),
          onPressed: () => Navigator.pop(context, [
            for (final v in widget.voiles)
              if (choisies.contains(v)) v,
            if (autre.text.trim().isNotEmpty) autre.text.trim(),
          ]),
          child: Text(l.saveSails),
        ),
      ],
    );
  }
}

/// Saisie du vent : force en nœuds et direction d'où il vient.
class _BoiteVent extends StatefulWidget {
  const _BoiteVent({required this.actuel});
  final VentSaisi? actuel;

  @override
  State<_BoiteVent> createState() => _BoiteVentState();
}

class _BoiteVentState extends State<_BoiteVent> {
  static String _nombre(double v) =>
      v == v.roundToDouble() ? v.toInt().toString() : v.toString();
  late final vitesse = TextEditingController(
    text: widget.actuel == null ? '' : _nombre(widget.actuel!.vitesseNoeuds),
  );
  late final direction = TextEditingController(
    text: widget.actuel == null ? '' : _nombre(widget.actuel!.directionDegres),
  );

  @override
  void dispose() {
    vitesse.dispose();
    direction.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final lu = lireVent(vitesse.text, direction.text);
    return AlertDialog(
      title: Text(l.wind),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(l.windHelp),
            const SizedBox(height: 12),
            TextField(
              key: const Key('vent-vitesse'),
              controller: vitesse,
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
              ),
              inputFormatters: [
                FilteringTextInputFormatter.allow(RegExp(r'[0-9.,]')),
              ],
              decoration: InputDecoration(labelText: l.windSpeedKnots),
              onChanged: (_) => setState(() {}),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('vent-direction'),
              controller: direction,
              keyboardType: TextInputType.number,
              inputFormatters: [FilteringTextInputFormatter.digitsOnly],
              decoration: InputDecoration(
                labelText: l.windFrom,
                errorText:
                    lu == null &&
                        vitesse.text.isNotEmpty &&
                        direction.text.isNotEmpty
                    ? l.windInvalid
                    : null,
                errorMaxLines: 3,
              ),
              onChanged: (_) => setState(() {}),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(l.cancel),
        ),
        FilledButton(
          key: const Key('vent-enregistrer'),
          onPressed: lu == null ? null : () => Navigator.pop(context, lu),
          child: Text(l.saveWind),
        ),
      ],
    );
  }
}

/// Vent saisi lisible : force de 0 à 100 nœuds (virgule ou point),
/// direction de 0 à 359 degrés ; sinon nul.
(double, double)? lireVent(String vitesse, String direction) {
  final v = double.tryParse(vitesse.trim().replaceAll(',', '.'));
  final d = double.tryParse(direction.trim());
  if (v == null || d == null || v < 0 || v > 100 || d < 0 || d >= 360) {
    return null;
  }
  return (v, d);
}

/// « 14,5 nœuds du 250° » (« 14.5 » en anglais).
String texteVent(AppLocalizations l, VentSaisi v) {
  var n = ((v.vitesseNoeuds * 10).round() / 10).toString();
  if (n.endsWith('.0')) n = n.substring(0, n.length - 2);
  if (l.localeName != 'en') n = n.replaceAll('.', ',');
  return l.windValue(n, v.directionDegres.round().toString().padLeft(3, '0'));
}

/// Bouton de bord : icône, titre à la taille commune des boutons de l'écran
/// de navigation (D-339), état en petit dessous (« marche », « GV, Génois »,
/// « 14,5 nœuds du 250° »), coupé s'il est trop long.
class _BoutonBord extends StatelessWidget {
  const _BoutonBord({
    super.key,
    required this.icon,
    required this.titre,
    required this.etat,
    required this.annonce,
    required this.onPressed,
  });
  final IconData icon;

  /// [annonce] : « Moteur : marche », lu par le lecteur d'écran.
  final String titre, etat, annonce;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) => Semantics(
    label: annonce,
    excludeSemantics: true,
    button: true,
    child: FilledButton(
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
          LibelleBouton(titre),
          Text(
            etat,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w400),
          ),
        ],
      ),
    ),
  );
}
