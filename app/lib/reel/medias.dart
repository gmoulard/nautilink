import 'package:flutter/foundation.dart';
import 'package:flutter_image_compress/flutter_image_compress.dart';
import 'package:gal/gal.dart';
import 'package:image_picker/image_picker.dart';
import 'package:record/record.dart';

import 'lecture_fichier.dart' as fichiers;

/// Image de fond d'écran choisie dans la galerie du téléphone (RG-PRM-08),
/// réduite à 2000 pixels de large.
Future<(Uint8List, String)?> choisirImageDansGalerie() async {
  final x = await ImagePicker().pickImage(
    source: ImageSource.gallery,
    maxWidth: 2000,
    imageQuality: 85,
  );
  if (x == null) return null;
  final png =
      x.mimeType == 'image/png' || x.name.toLowerCase().endsWith('.png');
  return (await x.readAsBytes(), png ? 'image/png' : 'image/jpeg');
}

/// Fichier d'une photo ou d'une note vocale, gardé sur le téléphone jusqu'à
/// son dépôt sur le serveur (`PUT /v1/fichiers/{id}`).
class FichierMedia {
  const FichierMedia(this.chemin, this.tailleOctets);
  final String chemin;
  final int tailleOctets;
}

/// Photos et notes vocales du téléphone (TODO-5.4).
abstract class Medias {
  /// « Photo » : appareil photo du téléphone (RG-AND-06), ou photo existante
  /// si [galerie] (RG-JRN-15) ; réduite pour approcher 1 Mo (RG-JRN-08) ;
  /// vide si le navigateur annule.
  Future<FichierMedia?> photo(String evenementId, {bool galerie = false});

  /// « Vocal » : commence l'enregistrement, AAC dans un fichier `.m4a`
  /// (RG-JRN-04, D-53) ; faux si le micro est refusé.
  Future<bool> commencerVocal(String evenementId);

  /// Arrête l'enregistrement et rend son fichier.
  Future<FichierMedia?> arreterVocal();

  /// Abandonne l'enregistrement en cours.
  Future<void> annulerVocal();

  /// Efface la copie gardée sur le téléphone, une fois le fichier déposé.
  Future<void> oublier(String evenementId);
}

/// Appareil photo (paquet `image_picker`, sans autorisation `CAMERA` :
/// l'application appareil photo du téléphone prend la photo, RG-AND-06) et
/// micro (paquet `record`, autorisation `RECORD_AUDIO` demandée au premier
/// « Vocal », RG-AND-02).
class MediasTelephone implements Medias {
  final _photos = ImagePicker();
  AudioRecorder? _micro;
  String? _cheminVocal;

  @override
  Future<FichierMedia?> photo(String evenementId, {bool galerie = false}) async {
    // L'original d'abord : la galerie le reçoit tel quel (RG-JRN-14).
    final x = await _photos.pickImage(
      source: galerie ? ImageSource.gallery : ImageSource.camera,
    );
    if (x == null) return null;
    final chemin = '${await fichiers.dossierEnvois()}/$evenementId.jpg';
    if (kIsWeb) {
      await x.saveTo(chemin);
    } else {
      if (!galerie) await _copierDansGalerie(x.path);
      // Copie réduite en JPEG pour le journal (RG-JRN-08).
      final reduite = await FlutterImageCompress.compressAndGetFile(
        x.path,
        chemin,
        minWidth: 1536,
        minHeight: 1536,
        quality: 80,
      );
      if (reduite == null) return null;
    }
    return FichierMedia(chemin, await fichiers.tailleFichier(chemin));
  }

  /// Copie de la photo dans la galerie du téléphone (RG-JRN-14) ; refusée ou
  /// impossible, la photo reste au journal de bord.
  Future<void> _copierDansGalerie(String chemin) async {
    try {
      if (!await Gal.hasPermission() && !await Gal.requestPermission()) return;
      await Gal.putImage(chemin);
    } catch (e) {
      debugPrint('Photo non copiée dans la galerie : $e');
    }
  }

  @override
  Future<bool> commencerVocal(String evenementId) async {
    final m = _micro ??= AudioRecorder();
    if (!await m.hasPermission()) return false;
    final chemin = '${await fichiers.dossierEnvois()}/$evenementId.m4a';
    // Mono, 32 kbit/s : environ 240 ko par minute (étude des notes vocales).
    await m.start(
      const RecordConfig(
        encoder: AudioEncoder.aacLc,
        bitRate: 32000,
        sampleRate: 22050,
        numChannels: 1,
      ),
      path: chemin,
    );
    _cheminVocal = chemin;
    return true;
  }

  @override
  Future<FichierMedia?> arreterVocal() async {
    final chemin = await _micro?.stop() ?? _cheminVocal;
    _cheminVocal = null;
    if (chemin == null) return null;
    try {
      return FichierMedia(chemin, await fichiers.tailleFichier(chemin));
    } catch (e) {
      debugPrint('Note vocale : $e');
      return null;
    }
  }

  @override
  Future<void> annulerVocal() async {
    _cheminVocal = null;
    await _micro?.cancel();
  }

  @override
  Future<void> oublier(String evenementId) async {
    try {
      final d = await fichiers.dossierEnvois();
      await fichiers.effacerFichier('$d/$evenementId.jpg');
      await fichiers.effacerFichier('$d/$evenementId.m4a');
    } catch (e) {
      debugPrint('Effacement du fichier : $e');
    }
  }
}
