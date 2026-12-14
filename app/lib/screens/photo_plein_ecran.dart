import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:path_provider/path_provider.dart';
import 'package:share_plus/share_plus.dart';

import '../l10n/app_localizations.dart';

/// Envoi de la photo au menu de partage du téléphone (RG-JRN-12).
typedef PartagePhoto = Future<void> Function(
  Uint8List octets,
  String nom,
  Rect? origine,
);

Future<void> partagerPhoto(Uint8List octets, String nom, Rect? origine) async {
  final dir = await getTemporaryDirectory();
  final f = File('${dir.path}/$nom');
  await f.writeAsBytes(octets);
  await SharePlus.instance.share(
    ShareParams(
      files: [XFile(f.path, mimeType: 'image/jpeg')],
      sharePositionOrigin: origine,
    ),
  );
}

/// Photo du journal en plein écran, agrandie à deux doigts, avec
/// « Partager » (RG-JRN-12, D-327).
class PhotoPleinEcran extends StatelessWidget {
  const PhotoPleinEcran({
    super.key,
    required this.octets,
    required this.nom,
    this.partager = partagerPhoto,
  });

  final Uint8List octets;
  final String nom;
  final PartagePhoto partager;

  static Future<void> ouvrir(
    BuildContext context,
    Uint8List octets,
    String nom, {
    PartagePhoto partager = partagerPhoto,
  }) => Navigator.of(context).push(
    MaterialPageRoute<void>(
      fullscreenDialog: true,
      builder: (_) =>
          PhotoPleinEcran(octets: octets, nom: nom, partager: partager),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return Scaffold(
      backgroundColor: Colors.black,
      appBar: AppBar(
        backgroundColor: Colors.black,
        foregroundColor: Colors.white,
        leading: IconButton(
          key: const Key('photo-fermer'),
          icon: const Icon(Icons.close),
          tooltip: l.photoClose,
          onPressed: () => Navigator.of(context).pop(),
        ),
        actions: [
          Builder(
            builder: (bouton) => TextButton.icon(
              key: const Key('photo-partager'),
              style: TextButton.styleFrom(foregroundColor: Colors.white),
              icon: const Icon(Icons.share),
              label: Text(l.photoShare),
              onPressed: () async {
                final boite = bouton.findRenderObject() as RenderBox?;
                final origine = boite == null
                    ? null
                    : boite.localToGlobal(Offset.zero) & boite.size;
                try {
                  await partager(octets, nom, origine);
                } catch (e) {
                  debugPrint('Partage de la photo : $e');
                  if (bouton.mounted) {
                    ScaffoldMessenger.of(
                      bouton,
                    ).showSnackBar(SnackBar(content: Text(l.photoShareFailed)));
                  }
                }
              },
            ),
          ),
        ],
      ),
      body: SafeArea(
        child: InteractiveViewer(
          key: const Key('photo-zoom'),
          minScale: 1,
          maxScale: 6,
          child: Center(child: Image.memory(octets, fit: BoxFit.contain)),
        ),
      ),
    );
  }
}
