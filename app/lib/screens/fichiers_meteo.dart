import 'package:flutter/material.dart';

import '../data.dart';
import '../l10n/app_localizations.dart';
import '../reel/api.dart';
import '../reel/depot_reel.dart';
import '../reel/fichiers_meteo.dart';
import '../reel/grib2.dart';

/// Message d'un fichier refusé, dans la langue de l'interface.
String messageFichierMeteo(AppLocalizations l, ErreurFichierMeteo e) =>
    identical(e, ErreurFichierMeteo.sansVent)
    ? l.weatherFileNoWind
    : identical(e, ErreurFichierMeteo.pasGrib)
    ? l.weatherFileNotGrib
    : l.weatherFileTooBig;

/// « Importer un fichier météo » (RG-NAV-61) : choix dans les fichiers du
/// téléphone, lecture tout de suite, envoi par la file ; message du
/// résultat en bas de l'écran.
Future<void> importerFichierMeteo(
  BuildContext context,
  DepotReel depot,
  String bateauId,
) async {
  final l = AppLocalizations.of(context);
  final messager = ScaffoldMessenger.of(context);
  final choix = await depot.choisirFichierMeteo();
  if (choix == null) return;
  final (nom, octets) = choix;
  String message;
  try {
    await depot.meteo.importer(bateauId, nom, octets);
    message = l.weatherFileImported;
  } on ErreurFichierMeteo catch (e) {
    message = messageFichierMeteo(l, e);
  }
  messager
    ..removeCurrentSnackBar()
    ..showSnackBar(SnackBar(content: Text(message)));
}

/// « 17 déc. 2026, 10:00 → 16:00 », la date de fin seulement si elle change.
String _heures(AppLocalizations l, DateTime debut, DateTime fin) =>
    debut.year == fin.year && debut.month == fin.month && debut.day == fin.day
    ? '${fmtDate(l, debut)} → ${fmtTime(fin)}'
    : '${fmtDate(l, debut)} → ${fmtDate(l, fin)}';

String _coord(double v, String plus, String moins) =>
    '${v.abs().toStringAsFixed(1)}° ${v < 0 ? moins : plus}';

/// Liste « Fichiers météo » d'un bateau, avec « Supprimer », et
/// « Importer un fichier météo » (RG-NAV-61), sous son log de nav.
class FichiersMeteoBateau extends StatefulWidget {
  const FichiersMeteoBateau({
    super.key,
    required this.depot,
    required this.bateauId,
    this.lectureSeule = false,
  });
  final DepotReel depot;
  final String bateauId;

  /// Écran de navigation (D-387) : la liste seule, sans aide, sans
  /// « Supprimer » ni « Importer un fichier météo », rien sans fichier.
  final bool lectureSeule;

  @override
  State<FichiersMeteoBateau> createState() => _FichiersMeteoBateauState();
}

class _FichiersMeteoBateauState extends State<FichiersMeteoBateau> {
  @override
  void initState() {
    super.initState();
    widget.depot.meteo.actualiser(widget.bateauId);
  }

  Future<void> _supprimer(FichierMeteo f) async {
    final l = AppLocalizations.of(context);
    final messager = ScaffoldMessenger.of(context);
    try {
      await widget.depot.meteo.supprimer(f);
    } on HorsConnexion {
      messager.showSnackBar(
        SnackBar(content: Text(l.weatherFileDeleteOffline)),
      );
    } on ErreurApi catch (e) {
      messager.showSnackBar(SnackBar(content: Text(e.message)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return ListenableBuilder(
      listenable: widget.depot.meteo,
      builder: (context, _) {
        final fichiers = widget.depot.meteo.du(widget.bateauId);
        final lecture = widget.lectureSeule;
        if (lecture && fichiers.isEmpty) return const SizedBox.shrink();
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (!lecture) ...[
              Text(
                l.weatherFilesHelp,
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const SizedBox(height: 8),
            ],
            if (fichiers.isEmpty)
              Text(l.noWeatherFile, key: const Key('meteo-aucun'))
            else
              for (final f in fichiers)
                ListTile(
                  key: Key('meteo-${f.id}'),
                  contentPadding: EdgeInsets.zero,
                  title: Text(f.nom),
                  subtitle: Text(
                    [
                      l.weatherFileDetails(
                        '${_coord(f.latMin, 'N', 'S')} – '
                        '${_coord(f.latMax, 'N', 'S')}, '
                        '${_coord(f.lonMin, 'E', 'W')} – '
                        '${_coord(f.lonMax, 'E', 'W')}',
                        _heures(l, f.debut.toLocal(), f.fin.toLocal()),
                        fmtDate(l, f.importeLe.toLocal()),
                      ),
                      if (!f.envoye) l.weatherFileWaiting,
                    ].join('\n'),
                  ),
                  trailing: lecture
                      ? null
                      : TextButton(
                          key: Key('meteo-supprimer-${f.id}'),
                          onPressed: () => _supprimer(f),
                          child: Text(l.weatherFileDelete),
                        ),
                ),
            if (!lecture) ...[
              const SizedBox(height: 8),
              OutlinedButton.icon(
                key: const Key('meteo-importer'),
                onPressed: () => importerFichierMeteo(
                  context,
                  widget.depot,
                  widget.bateauId,
                ),
                icon: const Icon(Icons.upload_file),
                label: Text(l.importWeatherFile),
              ),
            ],
          ],
        );
      },
    );
  }
}

/// Ligne « Vent prévu (GRIB) : 14 nœuds du 250° à 15:00 » de l'écran de
/// navigation (RG-NAV-62) ; rien sans fichier qui couvre le moment.
class LigneVentGrib extends StatelessWidget {
  const LigneVentGrib({
    super.key,
    required this.depot,
    required this.bateauId,
    required this.lat,
    required this.lon,
    required this.heure,
  });
  final DepotReel depot;
  final String bateauId;
  final double lat, lon;
  final DateTime heure;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return ListenableBuilder(
      listenable: depot.meteo,
      builder: (context, _) {
        final v = depot.meteo.ventPrevu(bateauId, lat, lon, heure);
        if (v == null) return const SizedBox.shrink();
        return Padding(
          padding: const EdgeInsets.only(top: 4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                l.forecastWindGrib(
                  v.vitesseNoeuds.round().toString(),
                  (v.directionDegres.round() % 360).toString().padLeft(3, '0'),
                  fmtTime(v.heure.toLocal()),
                ),
                key: const Key('vent-grib'),
              ),
              if (v.hauteurVaguesM != null)
                Text(
                  l.forecastWavesGrib(
                    v.hauteurVaguesM!.toStringAsFixed(1).replaceAll('.', ','),
                  ),
                  key: const Key('vagues-grib'),
                ),
            ],
          ),
        );
      },
    );
  }
}
