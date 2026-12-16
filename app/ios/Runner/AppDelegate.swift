import Flutter
import MessageUI
import UIKit

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  private let sms = SmsPrerempli()

  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    sms.brancher(engineBridge.applicationRegistrar.messenger())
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
