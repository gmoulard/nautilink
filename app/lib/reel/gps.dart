import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:geolocator/geolocator.dart';

import '../depot/depot.dart';
import 'flux_gps.dart';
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

  late final _flux = FluxGps<Position>(
    ({required pas, required premierPlan}) => Geolocator.getPositionStream(
      locationSettings: _reglages(pas, premierPlan),
    ),
  );

  LocationSettings _reglages(Duration pas, bool premierPlan) {
    final precision = pas == pasGpsRapide
        ? LocationAccuracy.bestForNavigation
        : LocationAccuracy.high;
    if (!kIsWeb && defaultTargetPlatform == TargetPlatform.android) {
      return AndroidSettings(
        accuracy: precision,
        // RG-NAV-91 : altitude au-dessus du niveau de la mer.
        useMSLAltitude: true,
        intervalDuration: pas,
        foregroundNotificationConfig: premierPlan
            ? ForegroundNotificationConfig(
                notificationTitle: titreNotification,
                notificationText: texteNotification,
                notificationChannelName: 'Navigation en cours',
                enableWakeLock: true,
                setOngoing: true,
              )
            : null,
      );
    }
    if (!kIsWeb && defaultTargetPlatform == TargetPlatform.iOS) {
      // RG-IOS-08 : autorisation « Pendant l'utilisation », navigation
      // démarrée à l'écran puis poursuivie en arrière-plan (mode
      // `location` de Info.plist), indicateur bleu affiché ; pause
      // automatique désactivée, sinon un bateau au mouillage perdrait
      // ses positions (étude localisation iPhone § 2.3).
      return AppleSettings(
        accuracy: precision,
        activityType: ActivityType.otherNavigation,
        pauseLocationUpdatesAutomatically: false,
        allowBackgroundLocationUpdates: premierPlan,
        showBackgroundLocationIndicator: premierPlan,
      );
    }
    return LocationSettings(accuracy: precision);
  }

  @override
  Stream<PositionGps> suivre(Duration frequence) async* {
    if (await _autorisee(false) != null) return;
    yield* _flux
        .navigation(frequence)
        .transform(
          StreamTransformer.fromHandlers(
            handleData: (p, s) => s.add(_derniere = _depuis(p)),
            handleError: (e, _, _) => debugPrint('Suivi des positions : $e'),
          ),
        );
  }

  /// Quand « Instruments » ou « Polaire en direct » est ouvert, mesures du
  /// flux continu, une par seconde ; sinon une position demandée toutes les
  /// 5 minutes (RG-NAV-70 ; frequence_gps.dart), et celles que la
  /// navigation reçoit déjà. Une position rendue deux fois garde son heure
  /// d'acquisition : le filtre l'ignore.
  @override
  Stream<MesureVitesse> mesuresVitesse() {
    late final StreamController<MesureVitesse> c;
    StreamSubscription<Position>? abonnement;
    var ouvert = false;

    void donner(Position p) {
      _derniere = _depuis(p);
      if (c.isClosed) return;
      c.add(
        MesureVitesse(
          heure: p.timestamp,
          metresParSeconde: p.speed,
          degres: p.heading,
          latitude: p.latitude,
          longitude: p.longitude,
          precisionMetres: p.accuracy > 0 ? p.accuracy : null,
          // Android : 0 si inconnue ; iPhone : négative si inconnue.
          precisionVitesse: p.speedAccuracy > 0 ? p.speedAccuracy : null,
          altitude: p.altitudeAccuracy > 0 ? p.altitude : null,
        ),
      );
    }

    Future<void> demander() async {
      while (ouvert) {
        if (ecransGpsRapides.value == 0) {
          try {
            final p = await Geolocator.getCurrentPosition(
              locationSettings:
                  !kIsWeb && defaultTargetPlatform == TargetPlatform.android
                  ? AndroidSettings(
                      accuracy: LocationAccuracy.bestForNavigation,
                      timeLimit: delaiAcquisition,
                      useMSLAltitude: true,
                    )
                  : LocationSettings(
                      accuracy: LocationAccuracy.bestForNavigation,
                      timeLimit: delaiAcquisition,
                    ),
            );
            if (ouvert) donner(p);
          } catch (e) {
            debugPrint('Vitesse et route : $e');
          }
        }
        await attendreMesureGps(DateTime.now());
      }
    }

    c = StreamController<MesureVitesse>(
      onListen: () async {
        ouvert = true;
        if (await _autorisee(true) != null || !ouvert) return;
        abonnement = _flux.ecouter().listen(donner);
        unawaited(demander());
      },
      onCancel: () async {
        ouvert = false;
        await abonnement?.cancel();
      },
    );
    return c.stream;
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
