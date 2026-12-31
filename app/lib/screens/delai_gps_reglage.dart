import 'package:flutter/material.dart';

import '../data.dart';
import '../l10n/app_localizations.dart';

/// « Positions GPS » de « Paramètres » (RG-PRM-14) : trois profils, et
/// « Personnalisé » avec une barre de 1 seconde à 1 heure.
class ReglageDelaiGps extends StatefulWidget {
  const ReglageDelaiGps({
    super.key,
    required this.secondes,
    required this.choisir,
  });
  final int secondes;
  final void Function(int secondes) choisir;

  @override
  State<ReglageDelaiGps> createState() => _ReglageDelaiGpsState();
}

class _ReglageDelaiGpsState extends State<ReglageDelaiGps> {
  static const _profils = [900, 300, 10];

  /// « Personnalisé » touché : il reste choisi même sur la valeur d'un profil.
  bool _perso = false;

  /// Cran en cours de glissement, pas encore enregistré.
  int? _cran;

  int get _cranActuel {
    var i = 0;
    for (var k = 0; k < cransDelaiGps.length; k++) {
      if (cransDelaiGps[k] <= widget.secondes) i = k;
    }
    return i;
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final theme = Theme.of(context);
    final perso = _perso || !_profils.contains(widget.secondes);
    final cran = _cran ?? _cranActuel;
    final secondes = _cran == null ? widget.secondes : cransDelaiGps[cran];
    final aide = theme.textTheme.bodySmall;

    Widget profil(int? valeur, String nom, String description, String cle) {
      final choisi = valeur == null ? perso : !perso && valeur == secondes;
      return Padding(
        padding: const EdgeInsets.only(bottom: 8),
        child: ListTile(
          key: Key(cle),
          selected: choisi,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12),
            side: BorderSide(
              color: choisi
                  ? theme.colorScheme.primary
                  : theme.colorScheme.outlineVariant,
              width: choisi ? 2 : 1,
            ),
          ),
          title: Text(nom, style: const TextStyle(fontWeight: FontWeight.w700)),
          subtitle: Text(description),
          trailing: Text(
            libelleFrequenceSecondes(l, valeur ?? secondes),
            style: theme.textTheme.titleSmall,
          ),
          onTap: () {
            setState(() => _perso = valeur == null);
            if (valeur != null) widget.choisir(valeur);
          },
        ),
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l.gpsDelayTitle,
          key: const Key('settings-gps-delay'),
          style: theme.textTheme.titleMedium,
        ),
        const SizedBox(height: 4),
        Text(l.gpsDelayHint, style: aide),
        const SizedBox(height: 12),
        profil(900, l.gpsCruise, l.gpsCruiseHint, 'gps-cruise'),
        profil(300, l.gpsNormal, l.gpsNormalHint, 'gps-normal'),
        profil(10, l.gpsRace, l.gpsRaceHint, 'gps-race'),
        profil(null, l.gpsCustom, l.gpsCustomHint, 'gps-custom'),
        if (perso) ...[
          Slider(
            key: const Key('gps-slider'),
            value: cran.toDouble(),
            max: (cransDelaiGps.length - 1).toDouble(),
            divisions: cransDelaiGps.length - 1,
            label: libelleFrequenceSecondes(l, cransDelaiGps[cran]),
            semanticFormatterCallback: (v) =>
                libelleFrequenceSecondes(l, cransDelaiGps[v.round()]),
            onChanged: (v) => setState(() => _cran = v.round()),
            onChangeEnd: (v) {
              setState(() => _cran = null);
              widget.choisir(cransDelaiGps[v.round()]);
            },
          ),
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text('1 s', style: aide),
              Text('1 h', style: aide),
            ],
          ),
        ],
        if (secondes < 60) ...[
          const SizedBox(height: 8),
          Text(l.gpsBatteryWarning, style: aide),
        ],
      ],
    );
  }
}
