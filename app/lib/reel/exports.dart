import 'dart:io';

import 'package:flutter/material.dart';
import 'package:path_provider/path_provider.dart';
import 'package:share_plus/share_plus.dart';

import '../l10n/app_localizations.dart';
import 'api.dart';
import 'depot_reel.dart';

/// Exports du log de nav d'un bateau (RG-NAV-48, D-369) et d'une navigation
/// (RG-NAV-50, D-370) : CSV, PDF, GPX et YAML, les mêmes fichiers que
/// l'Application web, demandés à l'API (RG-NAV-49) puis proposés au partage
/// du téléphone (enregistrer, envoyer, ouvrir dans une autre application).
/// Sans réseau, un message et rien d'autre.

/// Formats proposés, dans l'ordre des boutons ; `pol` : « Polaire », la
/// polaire des vitesses pour les logiciels de routage (RG-NAV-54, D-372).
const formatsExport = ['csv', 'pdf', 'gpx', 'yaml', 'pol'];

const typesExport = {
  'csv': 'text/csv',
  'pdf': 'application/pdf',
  'gpx': 'application/gpx+xml',
  'yaml': 'application/yaml',
  'pol': 'text/plain',
  'json': 'application/json',
};

/// « Mes données » de « Mon compte » (RG-DON-02) : mêmes fichiers que
/// l'Application web.
const cheminExportDonnees = '/v1/compte/export.json';
const cheminExportTraces = '/v1/compte/traces.gpx';

/// Chemin de l'API du log de nav du bateau [bateauId] au [format].
String cheminExportLog(String bateauId, String format) => format == 'pol'
    ? '/v1/bateaux/$bateauId/polaire.pol'
    : '/v1/bateaux/$bateauId/log.$format';

/// Chemin de l'API de la navigation [id] au [format].
String cheminExportNavigation(String id, String format) => switch (format) {
  'pdf' => '/v1/navigations/$id/pdf',
  'gpx' => '/v1/navigations/$id/trace.gpx',
  'pol' => '/v1/navigations/$id/polaire.pol',
  _ => '/v1/navigations/$id/export.$format',
};

/// Nom du fichier donné par le serveur (`Content-Disposition`), sinon
/// [defaut].
String nomDuFichier(String? disposition, String defaut) {
  final m = RegExp(r'filename="([^"/\\]+)"').firstMatch(disposition ?? '');
  return m?.group(1) ?? defaut;
}

/// Envoi d'un fichier au menu de partage du téléphone.
typedef PartageFichier = Future<void> Function(
  List<int> octets,
  String nom,
  String typeMedia,
  Rect? origine,
);

Future<void> partagerFichier(
  List<int> octets,
  String nom,
  String typeMedia,
  Rect? origine,
) async {
  final dir = await getTemporaryDirectory();
  final f = File('${dir.path}/$nom');
  await f.writeAsBytes(octets);
  await SharePlus.instance.share(
    ShareParams(
      files: [XFile(f.path, mimeType: typeMedia)],
      sharePositionOrigin: origine,
    ),
  );
}

/// Partage utilisé par [exporter] ; remplacé par les essais.
PartageFichier partageExports = partagerFichier;

/// Demande le fichier [chemin] au serveur puis le propose au partage ;
/// sans réseau ou en cas de refus, un message.
Future<void> exporter(
  BuildContext context,
  DepotReel depot,
  String chemin,
  String format,
) async {
  final l = AppLocalizations.of(context);
  final messager = ScaffoldMessenger.of(context);
  final boite = context.findRenderObject() as RenderBox?;
  final origine = boite == null
      ? null
      : boite.localToGlobal(Offset.zero) & boite.size;
  void dire(String s) => messager.showSnackBar(SnackBar(content: Text(s)));
  if (depot.horsConnexion) {
    dire(l.exportOffline);
    return;
  }
  try {
    final r = await depot.api.requete('GET', chemin);
    if (!r.reussie) throw ErreurApi.depuis(r);
    await partageExports(
      r.octets,
      nomDuFichier(r.entetes['content-disposition'], 'nautilink.$format'),
      typesExport[format] ?? 'application/octet-stream',
      origine,
    );
  } on HorsConnexion {
    dire(l.exportOffline);
  } on ErreurApi catch (e) {
    dire(e.message);
  }
}

/// « Export : CSV PDF GPX YAML » ; [prefixe] distingue les clés des
/// boutons (`<prefixe>-csv`…). Boutons de largeur égale ; chaque libellé
/// tient sur une ligne, jamais coupé au milieu d'un mot : réduit s'il le
/// faut, en grands caractères compris (TODO-20dec26-15:55-529).
class BarreExports extends StatelessWidget {
  const BarreExports({
    super.key,
    required this.prefixe,
    required this.exporterAu,
  });

  final String prefixe;
  final void Function(BuildContext context, String format) exporterAu;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return Row(
      children: [
        Text(l.exportLabel),
        for (final f in formatsExport)
          Expanded(
            child: Builder(
              builder: (ctx) => TextButton(
                key: Key('$prefixe-$f'),
                style: TextButton.styleFrom(
                  minimumSize: const Size(44, 44),
                  padding: const EdgeInsets.symmetric(horizontal: 6),
                ),
                onPressed: () => exporterAu(ctx, f),
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Text(
                    f == 'pol' ? l.exportPolar : f.toUpperCase(),
                    maxLines: 1,
                    softWrap: false,
                  ),
                ),
              ),
            ),
          ),
      ],
    );
  }
}
