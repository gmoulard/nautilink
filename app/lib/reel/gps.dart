import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:geolocator/geolocator.dart';

import '../depot/depot.dart';
import 'frequence_gps.dart';

/// Position non disponible (Web, essais) : aucune position, aucun suivi.
class PositionsIndisponibles implements SourcePosition {
  const PositionsIndisponibles();

  @override
  Future<PositionGps?> positionActuelle({bool demander = false}) async => null;

  @override
  PositionGps? get derniereConnue => null;

  @override
  CauseSansPosition? get causeSansPosition => CauseSansPosition.refusee;

  @override
  Stream<PositionGps> suivre(Duration frequence) => const Stream.empty();

  @override
  Stream<MesureVitesse> mesuresVitesse() => const Stream.empty();
}

/// GPS du téléphone (paquet `geolocator`) : fonctionne sans Internet ni réseau
/// mobile (RG-GPS-01) ; chaque position porte son heure d'acquisition
/// (RG-GPS-02).
///
/// - Position actuelle : le GPS n'est allumé que le temps de l'acquisition
///   (RG-GPS-06), avec un délai maximal [delaiAcquisition] ; sans réponse,
///   rien n'est rendu.
/// - Autorisation : localisation précise demandée au moment où elle sert,
///   à l'écran (RG-AND-02) ; refusée, la navigation se déroule sans positions
///   et l'autorisation est redemandée à chaque acquisition faite à l'écran
///   (RG-AND-03). Position approximative seulement : traitée comme un refus
///   (inutilisable en mer, étude des autorisations Android).
/// - Suivi : sur Android, flux de positions à la fréquence de la navigation,
///   porté par le service de premier plan de type `location` de `geolocator`
///   avec sa notification permanente : la minuterie est celle du service de
///   localisation, sans alarme exacte (RG-AND-05).
class GpsTelephone implements SourcePosition {
  GpsTelephone({
    this.delaiAcquisition = const Duration(seconds: 45),
    this.titreNotification = 'NautiLink : navigation en cours',
    this.texteNotification =
        'Positions enregistrées à la fréquence de la navigation.',
  });

  final Duration delaiAcquisition;
  final String titreNotification;
  final String texteNotification;

  PositionGps? _derniere;

  @override
  PositionGps? get derniereConnue => _derniere;

  CauseSansPosition? _cause;

  @override
  CauseSansPosition? get causeSansPosition => _cause;

  static PositionGps _depuis(Position p) {
    final v = vitesseEtRoute(p.speed, p.heading);
    return PositionGps(
      latitude: p.latitude,
      longitude: p.longitude,
      heureAcquisition: p.timestamp.toLocal(),
      precisionMetres: p.accuracy > 0 ? p.accuracy : null,
      vitesseNoeuds: v?.$1,
      routeDegres: v?.$2,
    );
  }

  /// Vrai si la localisation précise est déjà accordée (sans demande).
  Future<bool> autorisee() async => await _autorisee(false) == null;

  /// Vide si la localisation précise est accordée, sinon la cause ; avec
  /// [demander], la demande est faite (boîte du système).
  Future<CauseSansPosition?> _autorisee(bool demander) async {
    try {
      if (!await Geolocator.isLocationServiceEnabled()) {
        return CauseSansPosition.systemeCoupe;
      }
      var a = await Geolocator.checkPermission();
      if (demander && a == LocationPermission.denied) {
        a = await Geolocator.requestPermission();
      }
      if (a != LocationPermission.always &&
          a != LocationPermission.whileInUse) {
        return CauseSansPosition.refusee;
      }
      if (!kIsWeb && defaultTargetPlatform == TargetPlatform.android) {
        final precision = await Geolocator.getLocationAccuracy();
        if (precision == LocationAccuracyStatus.reduced) {
          return CauseSansPosition.refusee;
        }
      }
      return null;
    } catch (e) {
      debugPrint('Autorisation de localisation : $e');
      return CauseSansPosition.refusee;
    }
  }

  @override
  Future<PositionGps?> positionActuelle({bool demander = false}) async {
    _cause = await _autorisee(demander);
    if (_cause != null) return null;
    try {
      final p = await Geolocator.getCurrentPosition(
        locationSettings: LocationSettings(
          accuracy: LocationAccuracy.high,
          timeLimit: delaiAcquisition,
        ),
      );
      return _derniere = _depuis(p);
    } catch (e) {
      debugPrint('Position actuelle : $e');
      _cause = CauseSansPosition.delai;
      return null;
    }
  }

  @override
  Stream<PositionGps> suivre(Duration frequence) {
    late StreamController<PositionGps> c;
    StreamSubscription<Position>? abonnement;
    c = StreamController<PositionGps>(
      onListen: () async {
        if (await _autorisee(false) != null) return;
        final LocationSettings reglages;
        if (!kIsWeb && defaultTargetPlatform == TargetPlatform.android) {
          reglages = AndroidSettings(
            accuracy: LocationAccuracy.high,
            intervalDuration: frequence,
            foregroundNotificationConfig: ForegroundNotificationConfig(
              notificationTitle: titreNotification,
              notificationText: texteNotification,
              notificationChannelName: 'Navigation en cours',
              enableWakeLock: true,
              setOngoing: true,
            ),
          );
        } else if (!kIsWeb && defaultTargetPlatform == TargetPlatform.iOS) {
          // RG-IOS-08 : autorisation « Pendant l'utilisation », navigation
          // démarrée à l'écran puis poursuivie en arrière-plan (mode
          // `location` de Info.plist), indicateur bleu affiché ; pause
          // automatique désactivée, sinon un bateau au mouillage perdrait
          // ses positions (étude localisation iPhone § 2.3).
          reglages = AppleSettings(
            accuracy: LocationAccuracy.high,
            activityType: ActivityType.otherNavigation,
            pauseLocationUpdatesAutomatically: false,
            allowBackgroundLocationUpdates: true,
            showBackgroundLocationIndicator: true,
          );
        } else {
          reglages = const LocationSettings(accuracy: LocationAccuracy.high);
        }
        if (c.isClosed) return;
        abonnement = Geolocator.getPositionStream(locationSettings: reglages)
            .listen(
              (p) => c.add(_derniere = _depuis(p)),
              onError: (Object e) => debugPrint('Suivi des positions : $e'),
            );
      },
      onCancel: () async {
        await abonnement?.cancel();
        abonnement = null;
      },
    );
    return c.stream;
  }

  /// Position demandée toutes les 5 secondes sur « Vitesse & cap »,
  /// « Polaire en direct » et « Carte », toutes les 5 minutes sinon
  /// (RG-NAV-70, D-447 ; frequence_gps.dart) : le flux de
  /// [suivre] peut être partagé par `geolocator` à la fréquence de la
  /// navigation, trop lente pour un affichage en direct. Une position rendue
  /// deux fois garde son heure d'acquisition : le filtre l'ignore.
  @override
  Stream<MesureVitesse> mesuresVitesse() async* {
    if (await _autorisee(true) != null) return;
    while (true) {
      try {
        final p = await Geolocator.getCurrentPosition(
          locationSettings: LocationSettings(
            accuracy: LocationAccuracy.bestForNavigation,
            timeLimit: delaiAcquisition,
          ),
        );
        _derniere = _depuis(p);
        yield MesureVitesse(
          heure: p.timestamp,
          metresParSeconde: p.speed,
          degres: p.heading,
          latitude: p.latitude,
          longitude: p.longitude,
          precisionMetres: p.accuracy > 0 ? p.accuracy : null,
          // Android : 0 si inconnue ; iPhone : négative si inconnue.
          precisionVitesse: p.speedAccuracy > 0 ? p.speedAccuracy : null,
        );
      } catch (e) {
        debugPrint('Vitesse et route : $e');
      }
      await attendreMesureGps(DateTime.now());
    }
  }
}

/// Vitesse en nœuds et route en degrés d'après le GPS (m/s, degrés), quand
/// les deux sont connues et dans les bornes de l'API (RG-NAV-51) ; sinon
/// nulle : le serveur calcule alors la vitesse entre deux positions.
(double, double)? vitesseEtRoute(double vitesseMs, double cap) {
  if (!vitesseMs.isFinite || !cap.isFinite || vitesseMs < 0 || cap < 0) {
    return null;
  }
  final noeuds = vitesseMs * 3600 / 1852;
  if (noeuds > 100) return null;
  return ((noeuds * 100).roundToDouble() / 100, (cap.roundToDouble()) % 360);
}
