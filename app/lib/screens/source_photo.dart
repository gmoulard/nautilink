import 'package:flutter/material.dart';

import '../l10n/app_localizations.dart';

/// « Photo » (RG-JRN-15) : prendre une photo ou en choisir une existante ;
/// rend vrai pour une photo existante, `null` si le navigateur annule.
Future<bool?> choisirSourcePhoto(BuildContext context) {
  final l = AppLocalizations.of(context);
  return showModalBottomSheet<bool>(
    context: context,
    builder: (ctx) => SafeArea(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          ListTile(
            key: const Key('photo-prendre'),
            leading: const Icon(Icons.photo_camera_outlined),
            title: Text(l.photoTake),
            onTap: () => Navigator.pop(ctx, false),
          ),
          ListTile(
            key: const Key('photo-choisir'),
            leading: const Icon(Icons.photo_library_outlined),
            title: Text(l.photoChoose),
            onTap: () => Navigator.pop(ctx, true),
          ),
        ],
      ),
    ),
  );
}
