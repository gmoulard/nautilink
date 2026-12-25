import 'package:flutter/foundation.dart';
import 'package:gal/gal.dart';

/// Copie dans la galerie du téléphone une photo prise dans l'application
/// (RG-JRN-14). Un refus ou un échec ne bloque rien : la photo reste au journal.
Future<void> enregistrerDansGalerie(Uint8List octets, String nom) async {
  try {
    // Autorisation demandée à la première photo (iPhone, Android 10 et moins).
    if (!await Gal.hasPermission() && !await Gal.requestPermission()) return;
    await Gal.putImageBytes(octets, name: nom);
  } catch (e) {
    debugPrint('Galerie : $e');
  }
}
