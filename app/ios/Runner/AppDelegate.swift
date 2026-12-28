import CoreLocation
import CoreMotion
import Flutter
import MessageUI
import UIKit
import UserNotifications

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  private let sms = SmsPrerempli()
  private let reprise = RepriseNavigation()
  private let champ = ChampMagnetique()

  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    reprise.auLancement(launchOptions)
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    sms.brancher(engineBridge.applicationRegistrar.messenger())
    reprise.brancher(engineBridge.applicationRegistrar.messenger())
    champ.brancher(engineBridge.applicationRegistrar.messenger())
    // Alarme de batterie (RG-NAV-76) : charge en pour cent, -1 inconnue.
    FlutterMethodChannel(
      name: "fr.nautilink/batterie", binaryMessenger: engineBridge.applicationRegistrar.messenger()
    ).setMethodCallHandler { appel, resultat in
      guard appel.method == "niveau" else {
        resultat(FlutterMethodNotImplemented)
        return
      }
      UIDevice.current.isBatteryMonitoringEnabled = true
      let n = UIDevice.current.batteryLevel
      resultat(n < 0 ? -1 : Int((n * 100).rounded()))
    }
  }
}

/// Champ magnétique calibré du « Cap à la boussole » (RG-NAV-90), canal
/// `fr.nautilink/champ-magnetique` (`lib/reel/cap_boussole.dart`) : x, y, z en
/// microteslas, dans les axes du téléphone ; rien tant qu'iOS ne l'a pas
/// calibré.
final class ChampMagnetique: NSObject, FlutterStreamHandler {
  private let mouvement = CMMotionManager()

  func brancher(_ messager: FlutterBinaryMessenger) {
    FlutterEventChannel(name: "fr.nautilink/champ-magnetique", binaryMessenger: messager)
      .setStreamHandler(self)
  }

  func onListen(withArguments arguments: Any?, eventSink events: @escaping FlutterEventSink)
    -> FlutterError?
  {
    guard mouvement.isDeviceMotionAvailable else { return nil }
    mouvement.deviceMotionUpdateInterval = 0.066
    mouvement.startDeviceMotionUpdates(using: .xArbitraryCorrectedZVertical, to: .main) { m, _ in
      guard let champ = m?.magneticField, champ.accuracy != .uncalibrated else { return }
      events([champ.field.x, champ.field.y, champ.field.z])
    }
    return nil
  }

  func onCancel(withArguments arguments: Any?) -> FlutterError? {
    mouvement.stopDeviceMotionUpdates()
    return nil
  }
}

/// SMS préremplis de l'iPhone (RG-IOS-02, D-303), canal `fr.nautilink/sms` :
/// la fenêtre de message d'iOS s'ouvre avec les destinataires et le texte, et
/// le navigateur appuie lui-même sur « Envoyer ».
final class SmsPrerempli: NSObject, MFMessageComposeViewControllerDelegate {
  private var canal: FlutterMethodChannel?

  func brancher(_ messager: FlutterBinaryMessenger) {
    let c = FlutterMethodChannel(name: "fr.nautilink/sms", binaryMessenger: messager)
    c.setMethodCallHandler { [weak self] appel, resultat in
      guard appel.method == "ouvrirPrerempli" else {
        resultat(FlutterMethodNotImplemented)
        return
      }
      let a = appel.arguments as? [String: Any]
      guard let numeros = a?["numeros"] as? [String], let texte = a?["texte"] as? String else {
        resultat(false)
        return
      }
      self?.ouvrir(numeros, texte, resultat)
    }
    canal = c
  }

  /// Rend vrai dès que la fenêtre est ouverte, faux si l'appareil n'envoie pas
  /// de SMS ou si aucune fenêtre ne peut la présenter ; à sa fermeture, la
  /// méthode `fin` dit si « Envoyer » a été touché.
  private func ouvrir(_ numeros: [String], _ texte: String, _ resultat: @escaping FlutterResult) {
    guard MFMessageComposeViewController.canSendText(), var parent = racine() else {
      resultat(false)
      return
    }
    while let suivant = parent.presentedViewController {
      if suivant is MFMessageComposeViewController {
        resultat(false)
        return
      }
      parent = suivant
    }
    let message = MFMessageComposeViewController()
    message.recipients = numeros
    message.body = texte
    message.messageComposeDelegate = self
    parent.present(message, animated: true) { resultat(true) }
  }

  private func racine() -> UIViewController? {
    let fenetres = UIApplication.shared.connectedScenes
      .compactMap { $0 as? UIWindowScene }
      .flatMap { $0.windows }
    return (fenetres.first { $0.isKeyWindow } ?? fenetres.first)?.rootViewController
  }

  func messageComposeViewController(
    _ controller: MFMessageComposeViewController,
    didFinishWith result: MessageComposeResult
  ) {
    controller.dismiss(animated: true)
    // « Envoyer » touché ou annulé : le SMS est déclaré au serveur s'il est
    // parti (RG-SMS-12, D-313).
    canal?.invokeMethod("fin", arguments: ["envoye": result == .sent])
  }
}

/// Reprise d'une navigation après une fermeture ou un redémarrage de l'iPhone
/// (RG-IOS-08, RG-NAV-12, D-455, D-21dec26-12:33-725), canal
/// `fr.nautilink/reprise` (`lib/reel/reprise_iphone.dart`). Pendant une
/// navigation, avec l'autorisation « Toujours », l'application suit les
/// changements de position importants (environ 500 mètres) : iOS la relance
/// alors en arrière-plan même fermée, et une notification invite le
/// navigateur à la rouvrir. Sans « Toujours », rien ne bloque : pas de suivi,
/// pas de notification. La navigation en cours est celle que l'application
/// marque dans ses préférences (`flutter.navigation_en_cours`), comme pour
/// `RedemarrageRecepteur.kt` sur Android.
final class RepriseNavigation: NSObject, CLLocationManagerDelegate {
  private let gestionnaire = CLLocationManager()
  private var enAttente: [FlutterResult] = []
  private var retour: NSObjectProtocol?

  private static let cleNavigation = "flutter.navigation_en_cours"
  private static let cleTitre = "nautilink.reprise.titre"
  private static let cleTexte = "nautilink.reprise.texte"
  private static let identifiant = "nautilink.reprise"

  override init() {
    super.init()
    gestionnaire.delegate = self
  }

  private var navigationEnCours: Bool {
    UserDefaults.standard.bool(forKey: Self.cleNavigation)
  }

  private var statut: CLAuthorizationStatus { gestionnaire.authorizationStatus }

  private var nomAutorisation: String {
    switch statut {
    case .authorizedAlways: return "toujours"
    case .authorizedWhenInUse: return "utilisation"
    case .denied, .restricted: return "refusee"
    default: return "inconnue"
    }
  }

  /// Au lancement : navigation en cours et « Toujours » donnée, le suivi
  /// reprend ; lancement par iOS pour un changement de position important
  /// (application fermée ou téléphone redémarré), la notification part.
  func auLancement(_ options: [UIApplication.LaunchOptionsKey: Any]?) {
    guard navigationEnCours else {
      gestionnaire.stopMonitoringSignificantLocationChanges()
      return
    }
    guard statut == .authorizedAlways else { return }
    gestionnaire.startMonitoringSignificantLocationChanges()
    if options?[.location] != nil {
      notifier()
    }
  }

  func brancher(_ messager: FlutterBinaryMessenger) {
    let canal = FlutterMethodChannel(name: "fr.nautilink/reprise", binaryMessenger: messager)
    canal.setMethodCallHandler { [weak self] appel, resultat in
      guard let self = self else { return }
      switch appel.method {
      case "autorisation":
        resultat(self.nomAutorisation)
      case "demanderToujours":
        self.demanderToujours(resultat)
      case "suivre":
        let a = appel.arguments as? [String: Any]
        self.suivre(
          a?["actif"] as? Bool ?? false,
          titre: a?["titre"] as? String ?? "",
          texte: a?["texte"] as? String ?? "")
        resultat(nil)
      case "notifier":
        // Question « navigation longue » sans réseau (RG-NAV-85).
        let a = appel.arguments as? [String: Any]
        self.notifier(
          "nautilink.question",
          titre: a?["titre"] as? String ?? "NautiLink",
          texte: a?["texte"] as? String ?? "")
        resultat(nil)
      case "ouvrirReglages":
        if let url = URL(string: UIApplication.openSettingsURLString) {
          UIApplication.shared.open(url)
        }
        resultat(nil)
      default:
        resultat(FlutterMethodNotImplemented)
      }
    }
  }

  /// Notifications, puis « Toujours » : iOS ne propose « Toujours » qu'une
  /// fois, après « Pendant l'utilisation ». La réponse arrive par le
  /// changement d'autorisation, ou au retour dans l'application quand le
  /// navigateur garde « Pendant l'utilisation » (pas de changement).
  private func demanderToujours(_ resultat: @escaping FlutterResult) {
    if statut == .authorizedAlways || statut == .denied || statut == .restricted {
      resultat(nomAutorisation)
      return
    }
    UNUserNotificationCenter.current().requestAuthorization(options: [.alert, .sound]) { _, _ in
      DispatchQueue.main.async {
        self.enAttente.append(resultat)
        self.retour = NotificationCenter.default.addObserver(
          forName: UIApplication.didBecomeActiveNotification, object: nil, queue: .main
        ) { [weak self] _ in
          self?.rendre()
        }
        self.gestionnaire.requestAlwaysAuthorization()
      }
    }
  }

  private func rendre() {
    if let r = retour {
      NotificationCenter.default.removeObserver(r)
      retour = nil
    }
    let nom = nomAutorisation
    let attente = enAttente
    enAttente = []
    attente.forEach { $0(nom) }
  }

  /// Début ou fin d'une navigation sur ce téléphone ; textes vides : ceux
  /// déjà gardés.
  private func suivre(_ actif: Bool, titre: String, texte: String) {
    let d = UserDefaults.standard
    if !titre.isEmpty { d.set(titre, forKey: Self.cleTitre) }
    if !texte.isEmpty { d.set(texte, forKey: Self.cleTexte) }
    if actif && statut == .authorizedAlways {
      gestionnaire.startMonitoringSignificantLocationChanges()
    } else if !actif {
      gestionnaire.stopMonitoringSignificantLocationChanges()
      UNUserNotificationCenter.current().removeDeliveredNotifications(withIdentifiers: [Self.identifiant])
    }
  }

  /// « Navigation en cours : rouvrez NautiLink pour continuer à envoyer vos
  /// positions. » dans la langue de l'application ; une seule à la fois.
  private func notifier() {
    let d = UserDefaults.standard
    notifier(
      Self.identifiant,
      titre: d.string(forKey: Self.cleTitre) ?? "NautiLink",
      texte: d.string(forKey: Self.cleTexte)
        ?? "Navigation en cours : rouvrez NautiLink pour continuer à envoyer vos positions.")
  }

  private func notifier(_ identifiant: String, titre: String, texte: String) {
    let contenu = UNMutableNotificationContent()
    contenu.title = titre
    contenu.body = texte
    contenu.sound = .default
    UNUserNotificationCenter.current().add(
      UNNotificationRequest(identifier: identifiant, content: contenu, trigger: nil))
  }

  func locationManagerDidChangeAuthorization(_ manager: CLLocationManager) {
    if navigationEnCours && statut == .authorizedAlways {
      gestionnaire.startMonitoringSignificantLocationChanges()
    }
    if !enAttente.isEmpty && statut != .notDetermined {
      rendre()
    }
  }

  func locationManager(_ manager: CLLocationManager, didUpdateLocations locations: [CLLocation]) {}

  func locationManager(_ manager: CLLocationManager, didFailWithError error: Error) {}
}
