import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_de.dart';
import 'app_localizations_en.dart';
import 'app_localizations_es.dart';
import 'app_localizations_fr.dart';
import 'app_localizations_it.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of AppLocalizations
/// returned by `AppLocalizations.of(context)`.
///
/// Applications need to include `AppLocalizations.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'l10n/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: AppLocalizations.localizationsDelegates,
///   supportedLocales: AppLocalizations.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the AppLocalizations.supportedLocales
/// property.
abstract class AppLocalizations {
  AppLocalizations(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static AppLocalizations of(BuildContext context) {
    return Localizations.of<AppLocalizations>(context, AppLocalizations)!;
  }

  static const LocalizationsDelegate<AppLocalizations> delegate =
      _AppLocalizationsDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('de'),
    Locale('en'),
    Locale('es'),
    Locale('fr'),
    Locale('it'),
  ];

  /// No description provided for @appTitle.
  ///
  /// In fr, this message translates to:
  /// **'NautiLink'**
  String get appTitle;

  /// No description provided for @demoBanner.
  ///
  /// In fr, this message translates to:
  /// **'Version bêta · Démonstration : rien n\'est réellement envoyé'**
  String get demoBanner;

  /// No description provided for @sponsorText.
  ///
  /// In fr, this message translates to:
  /// **'Sponsorisée par la SRT'**
  String get sponsorText;

  /// No description provided for @sponsorLogoLabel.
  ///
  /// In fr, this message translates to:
  /// **'Guidon de la SRT'**
  String get sponsorLogoLabel;

  /// No description provided for @rightsReserved.
  ///
  /// In fr, this message translates to:
  /// **'Tous droits réservés'**
  String get rightsReserved;

  /// No description provided for @buildInfo.
  ///
  /// In fr, this message translates to:
  /// **'V{version} · build {build} · commit {commit}'**
  String buildInfo(String version, String build, String commit);

  /// No description provided for @buildLocal.
  ///
  /// In fr, this message translates to:
  /// **'version locale'**
  String get buildLocal;

  /// No description provided for @buildCommit.
  ///
  /// In fr, this message translates to:
  /// **'Commit {commit}'**
  String buildCommit(String commit);

  /// No description provided for @footerSiteLink.
  ///
  /// In fr, this message translates to:
  /// **'Site de NautiLink'**
  String get footerSiteLink;

  /// No description provided for @sosButton.
  ///
  /// In fr, this message translates to:
  /// **'SOS - Mayday'**
  String get sosButton;

  /// No description provided for @panButton.
  ///
  /// In fr, this message translates to:
  /// **'PAN - Incident'**
  String get panButton;

  /// No description provided for @cancel.
  ///
  /// In fr, this message translates to:
  /// **'Annuler'**
  String get cancel;

  /// No description provided for @close.
  ///
  /// In fr, this message translates to:
  /// **'Fermer'**
  String get close;

  /// No description provided for @ok.
  ///
  /// In fr, this message translates to:
  /// **'OK'**
  String get ok;

  /// No description provided for @continueLabel.
  ///
  /// In fr, this message translates to:
  /// **'Continuer'**
  String get continueLabel;

  /// No description provided for @save.
  ///
  /// In fr, this message translates to:
  /// **'Enregistrer'**
  String get save;

  /// No description provided for @back.
  ///
  /// In fr, this message translates to:
  /// **'Retour'**
  String get back;

  /// No description provided for @noVoyageInProgress.
  ///
  /// In fr, this message translates to:
  /// **'Aucune navigation en cours.'**
  String get noVoyageInProgress;

  /// No description provided for @logbook.
  ///
  /// In fr, this message translates to:
  /// **'Journal de bord'**
  String get logbook;

  /// No description provided for @voyageParams.
  ///
  /// In fr, this message translates to:
  /// **'Paramètres navigation'**
  String get voyageParams;

  /// No description provided for @voyageParamsSaved.
  ///
  /// In fr, this message translates to:
  /// **'Paramètres de la navigation enregistrés et inscrits au journal de bord.'**
  String get voyageParamsSaved;

  /// No description provided for @voyageParamsPending.
  ///
  /// In fr, this message translates to:
  /// **'Paramètres de la navigation gardés sur le téléphone, envoyés au retour de la connexion.'**
  String get voyageParamsPending;

  /// No description provided for @distanceNm.
  ///
  /// In fr, this message translates to:
  /// **'{distance} milles'**
  String distanceNm(String distance);

  /// No description provided for @chooseTitle.
  ///
  /// In fr, this message translates to:
  /// **'NautiLink · démonstration'**
  String get chooseTitle;

  /// No description provided for @chooseQuestion.
  ///
  /// In fr, this message translates to:
  /// **'Que voulez-vous essayer ?'**
  String get chooseQuestion;

  /// No description provided for @chooseNavigatorTitle.
  ///
  /// In fr, this message translates to:
  /// **'Le navigateur à bord'**
  String get chooseNavigatorTitle;

  /// No description provided for @chooseNavigatorText.
  ///
  /// In fr, this message translates to:
  /// **'L\'application mobile : démarrer une navigation, envoyer sa position, noter, déclencher un SOS.'**
  String get chooseNavigatorText;

  /// No description provided for @chooseFollowerTitle.
  ///
  /// In fr, this message translates to:
  /// **'L\'ami, sur l\'Application web'**
  String get chooseFollowerTitle;

  /// No description provided for @chooseFollowerText.
  ///
  /// In fr, this message translates to:
  /// **'Le tableau de bord : navigations en cours et passées, carte du tracé, journal de bord.'**
  String get chooseFollowerText;

  /// No description provided for @warningTitle.
  ///
  /// In fr, this message translates to:
  /// **'Avertissement'**
  String get warningTitle;

  /// No description provided for @warningHeading.
  ///
  /// In fr, this message translates to:
  /// **'Version bêta et responsabilité'**
  String get warningHeading;

  /// No description provided for @warningSection1Title.
  ///
  /// In fr, this message translates to:
  /// **'1. Version bêta'**
  String get warningSection1Title;

  /// No description provided for @warningSection1Body.
  ///
  /// In fr, this message translates to:
  /// **'NautiLink est actuellement proposé en version bêta, c\'est-à-dire en phase de test. Ses fonctions (suivi de position, envoi de SMS et d\'e-mails, alertes SOS, journal de bord) peuvent présenter des erreurs, des retards ou des interruptions, liés notamment à la couverture du réseau mobile, à l\'accès à Internet, à la réception GPS, à l\'état ou aux réglages du téléphone. La continuité et l\'exactitude du service ne sont pas garanties pendant cette phase.'**
  String get warningSection1Body;

  /// No description provided for @warningSection2Title.
  ///
  /// In fr, this message translates to:
  /// **'2. NautiLink n\'est pas un équipement de sécurité'**
  String get warningSection2Title;

  /// No description provided for @warningSection2Body.
  ///
  /// In fr, this message translates to:
  /// **'NautiLink n\'est pas un équipement de sécurité au sens de la réglementation maritime. Il ne remplace ni le matériel d\'armement et de sécurité obligatoire (radio VHF, moyens de signalisation, balise de détresse, etc.), ni les procédures officielles d\'alerte. En cas de détresse, alertez d\'abord les secours par le canal 16 de la VHF, le 196 ou le 112. Une alerte transmise par NautiLink, ou son absence de transmission, ne peut pas être considérée comme une alerte des secours.'**
  String get warningSection2Body;

  /// No description provided for @warningSection3Title.
  ///
  /// In fr, this message translates to:
  /// **'3. Responsabilité du chef de bord'**
  String get warningSection3Title;

  /// No description provided for @warningSection3Body.
  ///
  /// In fr, this message translates to:
  /// **'Le chef de bord reste seul responsable de la conduite du navire, de la sécurité des personnes embarquées, de la préparation de la sortie et du respect de la réglementation en vigueur.'**
  String get warningSection3Body;

  /// No description provided for @warningSection4Title.
  ///
  /// In fr, this message translates to:
  /// **'4. Limitation de responsabilité'**
  String get warningSection4Title;

  /// No description provided for @warningSection4Body.
  ///
  /// In fr, this message translates to:
  /// **'Dans toute la mesure permise par la loi, l\'éditeur de NautiLink ne saurait être tenu responsable des dommages indirects résultant d\'un dysfonctionnement, d\'une interruption ou d\'une indisponibilité du service, ni d\'une utilisation de l\'application non conforme à sa destination ou au présent avertissement.\n\nCette limitation ne s\'applique pas aux dommages corporels, ni en cas de faute lourde ou intentionnelle de l\'éditeur. Elle ne prive pas l\'utilisateur ayant la qualité de consommateur des droits que lui reconnaît la loi, notamment le Code de la consommation, auquel il ne peut être dérogé.'**
  String get warningSection4Body;

  /// No description provided for @warningAccept.
  ///
  /// In fr, this message translates to:
  /// **'J\'ai lu et j\'accepte cet avertissement'**
  String get warningAccept;

  /// No description provided for @menuContacts.
  ///
  /// In fr, this message translates to:
  /// **'Mes amis'**
  String get menuContacts;

  /// No description provided for @menuSettings.
  ///
  /// In fr, this message translates to:
  /// **'Paramètres'**
  String get menuSettings;

  /// No description provided for @menuQuota.
  ///
  /// In fr, this message translates to:
  /// **'Offre et abonnement'**
  String get menuQuota;

  /// No description provided for @menuDashboard.
  ///
  /// In fr, this message translates to:
  /// **'Tableau de bord (Web)'**
  String get menuDashboard;

  /// No description provided for @homeFreeVersion.
  ///
  /// In fr, this message translates to:
  /// **'Version gratuite'**
  String get homeFreeVersion;

  /// No description provided for @homeSubscriberVersion.
  ///
  /// In fr, this message translates to:
  /// **'Version abonné'**
  String get homeSubscriberVersion;

  /// No description provided for @startVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Démarrer navigation'**
  String get startVoyage;

  /// No description provided for @resumeVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Reprendre la dernière navigation'**
  String get resumeVoyage;

  /// No description provided for @savedVoyages.
  ///
  /// In fr, this message translates to:
  /// **'Navigations enregistrées'**
  String get savedVoyages;

  /// No description provided for @relaunchVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Reprendre'**
  String get relaunchVoyage;

  /// Bouton de l'accueil et titre de l'écran des navigations enregistrées de la vraie application (D-253).
  ///
  /// In fr, this message translates to:
  /// **'Log de nav'**
  String get logNav;

  /// No description provided for @homeDistressHint.
  ///
  /// In fr, this message translates to:
  /// **'En cas de détresse, alertez d\'abord par le canal 16 de la VHF ou le 196.'**
  String get homeDistressHint;

  /// No description provided for @homeSecurityMemo.
  ///
  /// In fr, this message translates to:
  /// **'Mémo sécurité en mer'**
  String get homeSecurityMemo;

  /// No description provided for @firstVoyageTitle.
  ///
  /// In fr, this message translates to:
  /// **'Avant votre première navigation'**
  String get firstVoyageTitle;

  /// No description provided for @firstVoyageText.
  ///
  /// In fr, this message translates to:
  /// **'NautiLink est en version bêta et n\'est pas un équipement de sécurité. En cas de détresse, alertez d\'abord les secours par le canal 16 de la VHF ou le 196.'**
  String get firstVoyageText;

  /// No description provided for @understood.
  ///
  /// In fr, this message translates to:
  /// **'J\'ai compris'**
  String get understood;

  /// No description provided for @defaultFrequency.
  ///
  /// In fr, this message translates to:
  /// **'Fréquence par défaut'**
  String get defaultFrequency;

  /// No description provided for @sosAlwaysSent.
  ///
  /// In fr, this message translates to:
  /// **'Les SMS SOS partent toujours, quels que soient ces réglages.'**
  String get sosAlwaysSent;

  /// No description provided for @smsEnabled.
  ///
  /// In fr, this message translates to:
  /// **'SMS activés'**
  String get smsEnabled;

  /// No description provided for @quotaHeading.
  ///
  /// In fr, this message translates to:
  /// **'Navigation gratuite, sans limite de temps'**
  String get quotaHeading;

  /// No description provided for @subscriptionTitle.
  ///
  /// In fr, this message translates to:
  /// **'Abonnement'**
  String get subscriptionTitle;

  /// No description provided for @subscriptionText.
  ///
  /// In fr, this message translates to:
  /// **'15 € pour 10 ans, sans renouvellement automatique : photos et notes vocales gardées sans limite, et SMS envoyés par NautiLink quand votre téléphone ne l\'a pas fait (SOS, alerte de retard, début, fin).'**
  String get subscriptionText;

  /// No description provided for @freeOfferText.
  ///
  /// In fr, this message translates to:
  /// **'Photos et notes vocales : gardées au moins 7 jours, puis les plus anciennes peuvent être effacées du serveur si la place manque. NautiLink n\'envoie aucun SMS depuis son serveur, même pour un SOS : il part par e-mail, par notification et par les SMS de votre téléphone.'**
  String get freeOfferText;

  /// No description provided for @mediaErased.
  ///
  /// In fr, this message translates to:
  /// **'Fichier effacé du serveur : plus de 7 jours, version gratuite.'**
  String get mediaErased;

  /// No description provided for @subscriptionMore.
  ///
  /// In fr, this message translates to:
  /// **'En savoir plus sur l\'abonnement'**
  String get subscriptionMore;

  /// No description provided for @menuSosHistory.
  ///
  /// In fr, this message translates to:
  /// **'Alertes SOS'**
  String get menuSosHistory;

  /// No description provided for @menuAssistance.
  ///
  /// In fr, this message translates to:
  /// **'Assistance'**
  String get menuAssistance;

  /// No description provided for @menuCoverage.
  ///
  /// In fr, this message translates to:
  /// **'Couverture réseau'**
  String get menuCoverage;

  /// No description provided for @contactAdd.
  ///
  /// In fr, this message translates to:
  /// **'Ajouter un contact'**
  String get contactAdd;

  /// No description provided for @contactName.
  ///
  /// In fr, this message translates to:
  /// **'Nom'**
  String get contactName;

  /// No description provided for @contactPhone.
  ///
  /// In fr, this message translates to:
  /// **'Téléphone'**
  String get contactPhone;

  /// No description provided for @contactEmail.
  ///
  /// In fr, this message translates to:
  /// **'E-mail'**
  String get contactEmail;

  /// No description provided for @contactPhoneOrEmail.
  ///
  /// In fr, this message translates to:
  /// **'Indiquez un numéro de téléphone ou une adresse e-mail.'**
  String get contactPhoneOrEmail;

  /// No description provided for @contactSave.
  ///
  /// In fr, this message translates to:
  /// **'Enregistrer'**
  String get contactSave;

  /// No description provided for @contactDelete.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer le contact'**
  String get contactDelete;

  /// No description provided for @contactDeleteConfirm.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer {name} de vos contacts ? Ses accès à vos navigations sont retirés.'**
  String contactDeleteConfirm(String name);

  /// No description provided for @contactPending.
  ///
  /// In fr, this message translates to:
  /// **'Modification gardée sur le téléphone, envoyée au retour de la connexion'**
  String get contactPending;

  /// No description provided for @contactsOffline.
  ///
  /// In fr, this message translates to:
  /// **'Hors connexion : liste gardée sur le téléphone, utilisable pour le SOS ; vos modifications partiront au retour de la connexion.'**
  String get contactsOffline;

  /// No description provided for @contactRefused.
  ///
  /// In fr, this message translates to:
  /// **'Modification refusée par le serveur : {message}'**
  String contactRefused(String message);

  /// No description provided for @followerNeedsVerifiedEmail.
  ///
  /// In fr, this message translates to:
  /// **'Confirmez votre adresse e-mail pour inviter vos amis à suivre vos navigations.'**
  String get followerNeedsVerifiedEmail;

  /// No description provided for @scopeTitle.
  ///
  /// In fr, this message translates to:
  /// **'Ce que l\'ami voit'**
  String get scopeTitle;

  /// No description provided for @scopeNavigator.
  ///
  /// In fr, this message translates to:
  /// **'Toutes mes navigations (présentes et futures, historique compris)'**
  String get scopeNavigator;

  /// No description provided for @scopeVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Une seule navigation'**
  String get scopeVoyage;

  /// No description provided for @scopeChooseVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Navigation'**
  String get scopeChooseVoyage;

  /// No description provided for @scopeNoVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Aucune navigation à partager pour l\'instant.'**
  String get scopeNoVoyage;

  /// No description provided for @scopeChange.
  ///
  /// In fr, this message translates to:
  /// **'Changer le périmètre'**
  String get scopeChange;

  /// No description provided for @invitationNone.
  ///
  /// In fr, this message translates to:
  /// **'Pas encore invité'**
  String get invitationNone;

  /// No description provided for @invitationSent.
  ///
  /// In fr, this message translates to:
  /// **'Invitation envoyée, pas encore acceptée'**
  String get invitationSent;

  /// No description provided for @invitationNotSent.
  ///
  /// In fr, this message translates to:
  /// **'Invitation non envoyée'**
  String get invitationNotSent;

  /// No description provided for @invitationAccepted.
  ///
  /// In fr, this message translates to:
  /// **'Invitation acceptée'**
  String get invitationAccepted;

  /// No description provided for @invitationCancelled.
  ///
  /// In fr, this message translates to:
  /// **'Invitation annulée'**
  String get invitationCancelled;

  /// No description provided for @invitationExpired.
  ///
  /// In fr, this message translates to:
  /// **'Invitation expirée : valable un mois, elle n\'a pas été acceptée'**
  String get invitationExpired;

  /// No description provided for @invitationResend.
  ///
  /// In fr, this message translates to:
  /// **'Renvoyer l\'invitation'**
  String get invitationResend;

  /// No description provided for @invitationResendOffline.
  ///
  /// In fr, this message translates to:
  /// **'Renvoi de l\'invitation impossible hors connexion.'**
  String get invitationResendOffline;

  /// No description provided for @inviteByEmail.
  ///
  /// In fr, this message translates to:
  /// **'Inviter par e-mail'**
  String get inviteByEmail;

  /// No description provided for @inviteByPhone.
  ///
  /// In fr, this message translates to:
  /// **'Inviter par téléphone'**
  String get inviteByPhone;

  /// No description provided for @invitationEmailSent.
  ///
  /// In fr, this message translates to:
  /// **'Invitation envoyée par e-mail à {email}, avec copie à votre adresse.'**
  String invitationEmailSent(String email);

  /// No description provided for @invitationLink.
  ///
  /// In fr, this message translates to:
  /// **'Lien d\'invitation à transmettre'**
  String get invitationLink;

  /// No description provided for @invitationLinkHint.
  ///
  /// In fr, this message translates to:
  /// **'Ce lien mène à la connexion ou à la création d\'un compte NautiLink ; ce n\'est jamais un accès public.'**
  String get invitationLinkHint;

  /// No description provided for @invitationSendSms.
  ///
  /// In fr, this message translates to:
  /// **'Envoyer par SMS'**
  String get invitationSendSms;

  /// No description provided for @invitationCopyLink.
  ///
  /// In fr, this message translates to:
  /// **'Copier le lien'**
  String get invitationCopyLink;

  /// No description provided for @linkCopied.
  ///
  /// In fr, this message translates to:
  /// **'Lien copié.'**
  String get linkCopied;

  /// No description provided for @invitationCancel.
  ///
  /// In fr, this message translates to:
  /// **'Annuler l\'invitation'**
  String get invitationCancel;

  /// No description provided for @followerRemove.
  ///
  /// In fr, this message translates to:
  /// **'Retirer l\'ami de toutes mes navigations'**
  String get followerRemove;

  /// No description provided for @followerRemoveConfirm.
  ///
  /// In fr, this message translates to:
  /// **'Retirer {name} de toutes vos navigations, présentes et futures ? L\'effet est immédiat.'**
  String followerRemoveConfirm(String name);

  /// No description provided for @smsInviteOffline.
  ///
  /// In fr, this message translates to:
  /// **'Invitation par SMS impossible hors connexion : le lien vient du serveur.'**
  String get smsInviteOffline;

  /// No description provided for @settingsSynced.
  ///
  /// In fr, this message translates to:
  /// **'Réglages synchronisés avec le Web ; hors connexion, la modification part au retour.'**
  String get settingsSynced;

  /// No description provided for @settingsIphone.
  ///
  /// In fr, this message translates to:
  /// **'Sur iPhone, les SMS s\'ouvrent préremplis et vous appuyez sur « Envoyer ».'**
  String get settingsIphone;

  /// No description provided for @sosHistoryEmpty.
  ///
  /// In fr, this message translates to:
  /// **'Aucune alerte SOS.'**
  String get sosHistoryEmpty;

  /// No description provided for @sosHistoryOffline.
  ///
  /// In fr, this message translates to:
  /// **'Hors connexion : alertes de ce téléphone et dernier historique reçu le {date}.'**
  String sosHistoryOffline(String date);

  /// No description provided for @sosAlertTitle.
  ///
  /// In fr, this message translates to:
  /// **'SOS · {date}'**
  String sosAlertTitle(String date);

  /// No description provided for @sosAlertPending.
  ///
  /// In fr, this message translates to:
  /// **'Alerte encore sur le téléphone, envoyée au retour de la connexion'**
  String get sosAlertPending;

  /// No description provided for @sosPositionLast.
  ///
  /// In fr, this message translates to:
  /// **'Dernière position connue'**
  String get sosPositionLast;

  /// No description provided for @sosPositionNone.
  ///
  /// In fr, this message translates to:
  /// **'Aucune position'**
  String get sosPositionNone;

  /// No description provided for @sosSmsPending.
  ///
  /// In fr, this message translates to:
  /// **'en attente'**
  String get sosSmsPending;

  /// No description provided for @sosHistorySmsAccepted.
  ///
  /// In fr, this message translates to:
  /// **'accepté pour envoi'**
  String get sosHistorySmsAccepted;

  /// No description provided for @sosSmsDelivered.
  ///
  /// In fr, this message translates to:
  /// **'livraison confirmée'**
  String get sosSmsDelivered;

  /// No description provided for @sosSmsFailed.
  ///
  /// In fr, this message translates to:
  /// **'échec'**
  String get sosSmsFailed;

  /// No description provided for @sosEmailsSent.
  ///
  /// In fr, this message translates to:
  /// **'E-mail envoyé à {count} adresse(s)'**
  String sosEmailsSent(String count);

  /// No description provided for @sosHistoryProblem.
  ///
  /// In fr, this message translates to:
  /// **'Problème : {text}'**
  String sosHistoryProblem(String text);

  /// No description provided for @assistanceWrite.
  ///
  /// In fr, this message translates to:
  /// **'Écrire à l\'équipe NautiLink'**
  String get assistanceWrite;

  /// No description provided for @assistanceWriteHint.
  ///
  /// In fr, this message translates to:
  /// **'Par e-mail : contact@nautilink.org'**
  String get assistanceWriteHint;

  /// No description provided for @assistanceOffline.
  ///
  /// In fr, this message translates to:
  /// **'Contact de l\'équipe impossible sans Internet.'**
  String get assistanceOffline;

  /// No description provided for @assistanceWarning.
  ///
  /// In fr, this message translates to:
  /// **'Avertissement bêta'**
  String get assistanceWarning;

  /// No description provided for @assistanceMemoHint.
  ///
  /// In fr, this message translates to:
  /// **'Canal 16 de la VHF, 196'**
  String get assistanceMemoHint;

  /// No description provided for @subscribe.
  ///
  /// In fr, this message translates to:
  /// **'Souscrire l\'abonnement'**
  String get subscribe;

  /// No description provided for @subscribeNotYet.
  ///
  /// In fr, this message translates to:
  /// **'L\'achat de l\'abonnement par Google Play ou par l\'App Store n\'est pas encore ouvert dans l\'application.'**
  String get subscribeNotYet;

  /// No description provided for @subscribeOffline.
  ///
  /// In fr, this message translates to:
  /// **'Souscription impossible sans Internet.'**
  String get subscribeOffline;

  /// No description provided for @boat.
  ///
  /// In fr, this message translates to:
  /// **'Bateau'**
  String get boat;

  /// No description provided for @destinationOptional.
  ///
  /// In fr, this message translates to:
  /// **'Destination (facultative)'**
  String get destinationOptional;

  /// No description provided for @destinationHint.
  ///
  /// In fr, this message translates to:
  /// **'Adresse ou lieu'**
  String get destinationHint;

  /// No description provided for @personsOnBoard.
  ///
  /// In fr, this message translates to:
  /// **'Personnes à bord'**
  String get personsOnBoard;

  /// No description provided for @onePersonLess.
  ///
  /// In fr, this message translates to:
  /// **'Une personne de moins'**
  String get onePersonLess;

  /// No description provided for @onePersonMore.
  ///
  /// In fr, this message translates to:
  /// **'Une personne de plus'**
  String get onePersonMore;

  /// No description provided for @autoFrequency.
  ///
  /// In fr, this message translates to:
  /// **'Fréquence d\'envoi automatique'**
  String get autoFrequency;

  /// No description provided for @alertedPersons.
  ///
  /// In fr, this message translates to:
  /// **'Personnes alertées'**
  String get alertedPersons;

  /// No description provided for @addPerson.
  ///
  /// In fr, this message translates to:
  /// **'Ajouter une personne'**
  String get addPerson;

  /// No description provided for @voyageSettings.
  ///
  /// In fr, this message translates to:
  /// **'Paramètres de cette navigation'**
  String get voyageSettings;

  /// No description provided for @noSosChecked.
  ///
  /// In fr, this message translates to:
  /// **'Aucun ami coché : personne ne recevra vos SMS SOS.'**
  String get noSosChecked;

  /// No description provided for @sendStart.
  ///
  /// In fr, this message translates to:
  /// **'Début de navigation'**
  String get sendStart;

  /// No description provided for @addPersonText.
  ///
  /// In fr, this message translates to:
  /// **'La personne rejoint vos amis et sera alertée pendant cette navigation.'**
  String get addPersonText;

  /// No description provided for @name.
  ///
  /// In fr, this message translates to:
  /// **'Nom'**
  String get name;

  /// No description provided for @phone.
  ///
  /// In fr, this message translates to:
  /// **'Téléphone'**
  String get phone;

  /// No description provided for @email.
  ///
  /// In fr, this message translates to:
  /// **'E-mail'**
  String get email;

  /// No description provided for @emailOrName.
  ///
  /// In fr, this message translates to:
  /// **'E-mail ou nom'**
  String get emailOrName;

  /// No description provided for @phoneNeededForSos.
  ///
  /// In fr, this message translates to:
  /// **'Un numéro de téléphone est nécessaire pour recevoir les SMS SOS.'**
  String get phoneNeededForSos;

  /// No description provided for @add.
  ///
  /// In fr, this message translates to:
  /// **'Ajouter'**
  String get add;

  /// No description provided for @smsPrefilled.
  ///
  /// In fr, this message translates to:
  /// **'SMS prérempli pour vos amis'**
  String get smsPrefilled;

  /// No description provided for @smsDisabled.
  ///
  /// In fr, this message translates to:
  /// **'SMS désactivés'**
  String get smsDisabled;

  /// No description provided for @serverSent.
  ///
  /// In fr, this message translates to:
  /// **'Serveur : envoyé'**
  String get serverSent;

  /// No description provided for @nothingReallySent.
  ///
  /// In fr, this message translates to:
  /// **'(démonstration : rien n\'est réellement envoyé)'**
  String get nothingReallySent;

  /// No description provided for @voyageEnded.
  ///
  /// In fr, this message translates to:
  /// **'Navigation terminée ?'**
  String get voyageEnded;

  /// No description provided for @stationaryText.
  ///
  /// In fr, this message translates to:
  /// **'Vous ne vous êtes pas éloigné de plus de 10 mètres depuis 2 heures.'**
  String get stationaryText;

  /// No description provided for @endVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Terminer la navigation'**
  String get endVoyage;

  /// No description provided for @realEndQuestion.
  ///
  /// In fr, this message translates to:
  /// **'À quelle heure la navigation s\'est-elle réellement terminée ?'**
  String get realEndQuestion;

  /// No description provided for @changeTime.
  ///
  /// In fr, this message translates to:
  /// **'Modifier l\'heure'**
  String get changeTime;

  /// No description provided for @alwaysTitle.
  ///
  /// In fr, this message translates to:
  /// **'Prévenir si l\'application est fermée'**
  String get alwaysTitle;

  /// No description provided for @alwaysExplain.
  ///
  /// In fr, this message translates to:
  /// **'Pour vous prévenir si NautiLink est fermée pendant une navigation, l\'iPhone va vous demander d\'autoriser la localisation « Toujours ».'**
  String get alwaysExplain;

  /// No description provided for @resumeNotifTitle.
  ///
  /// In fr, this message translates to:
  /// **'NautiLink'**
  String get resumeNotifTitle;

  /// No description provided for @resumeNotifText.
  ///
  /// In fr, this message translates to:
  /// **'Navigation en cours : rouvrez NautiLink pour continuer à envoyer vos positions.'**
  String get resumeNotifText;

  /// No description provided for @alwaysRefused.
  ///
  /// In fr, this message translates to:
  /// **'Localisation « Toujours » non autorisée : NautiLink ne pourra pas vous prévenir si elle est fermée pendant une navigation.'**
  String get alwaysRefused;

  /// No description provided for @openPhoneSettings.
  ///
  /// In fr, this message translates to:
  /// **'Ouvrir les réglages'**
  String get openPhoneSettings;

  /// No description provided for @batteryAlarmTitle.
  ///
  /// In fr, this message translates to:
  /// **'Batterie à {n} %'**
  String batteryAlarmTitle(int n);

  /// No description provided for @batteryAlarmText.
  ///
  /// In fr, this message translates to:
  /// **'Ce mode lit le GPS très souvent et consomme beaucoup de batterie. Quittez-le et restez sur l\'écran de navigation.'**
  String get batteryAlarmText;

  /// No description provided for @batteryAlarmLeave.
  ///
  /// In fr, this message translates to:
  /// **'Quitter cet écran'**
  String get batteryAlarmLeave;

  /// No description provided for @batteryAlarmStay.
  ///
  /// In fr, this message translates to:
  /// **'Rester'**
  String get batteryAlarmStay;

  /// No description provided for @endVoyageQuestion.
  ///
  /// In fr, this message translates to:
  /// **'Terminer la navigation ?'**
  String get endVoyageQuestion;

  /// No description provided for @end.
  ///
  /// In fr, this message translates to:
  /// **'Terminer'**
  String get end;

  /// No description provided for @validateSend.
  ///
  /// In fr, this message translates to:
  /// **'Valider l\'envoi'**
  String get validateSend;

  /// No description provided for @demoMenu.
  ///
  /// In fr, this message translates to:
  /// **'Démonstration'**
  String get demoMenu;

  /// No description provided for @demoStationary.
  ///
  /// In fr, this message translates to:
  /// **'Démo : simuler 2 h sans bouger'**
  String get demoStationary;

  /// No description provided for @sinceStart.
  ///
  /// In fr, this message translates to:
  /// **'Depuis le début'**
  String get sinceStart;

  /// No description provided for @sendPosition.
  ///
  /// In fr, this message translates to:
  /// **'Envoyer position'**
  String get sendPosition;

  /// No description provided for @positionButton.
  ///
  /// In fr, this message translates to:
  /// **'Position'**
  String get positionButton;

  /// No description provided for @mapButton.
  ///
  /// In fr, this message translates to:
  /// **'Carte'**
  String get mapButton;

  /// No description provided for @mapWaitingPosition.
  ///
  /// In fr, this message translates to:
  /// **'En attente de la position…'**
  String get mapWaitingPosition;

  /// No description provided for @speedCourseButton.
  ///
  /// In fr, this message translates to:
  /// **'Vitesse & cap'**
  String get speedCourseButton;

  /// No description provided for @speedLabel.
  ///
  /// In fr, this message translates to:
  /// **'Vitesse'**
  String get speedLabel;

  /// No description provided for @courseLabel.
  ///
  /// In fr, this message translates to:
  /// **'Route'**
  String get courseLabel;

  /// No description provided for @rawGpsLabel.
  ///
  /// In fr, this message translates to:
  /// **'GPS brut'**
  String get rawGpsLabel;

  /// No description provided for @knotsUnit.
  ///
  /// In fr, this message translates to:
  /// **'nœuds'**
  String get knotsUnit;

  /// No description provided for @speedUnitSetting.
  ///
  /// In fr, this message translates to:
  /// **'Unité de vitesse'**
  String get speedUnitSetting;

  /// No description provided for @speedUnitHint.
  ///
  /// In fr, this message translates to:
  /// **'Pour l’écran « Vitesse & cap » ; gardée sur ce téléphone.'**
  String get speedUnitHint;

  /// No description provided for @mapCacheSetting.
  ///
  /// In fr, this message translates to:
  /// **'Cache des cartes'**
  String get mapCacheSetting;

  /// No description provided for @mapCacheHint.
  ///
  /// In fr, this message translates to:
  /// **'Fonds de carte gardés sur ce téléphone, même sans réseau ; au démarrage, ceux à 15 milles autour de vous sont téléchargés ou mis à jour. Taille maximale appliquée au prochain démarrage.'**
  String get mapCacheHint;

  /// No description provided for @mapCacheSize.
  ///
  /// In fr, this message translates to:
  /// **'{n} Mo'**
  String mapCacheSize(int n);

  /// No description provided for @courseLastMinutes.
  ///
  /// In fr, this message translates to:
  /// **'Cap des 10 dernières minutes'**
  String get courseLastMinutes;

  /// No description provided for @fullScreenOpen.
  ///
  /// In fr, this message translates to:
  /// **'Afficher en pleine page'**
  String get fullScreenOpen;

  /// No description provided for @fullScreenClose.
  ///
  /// In fr, this message translates to:
  /// **'Revenir à la vitesse et à la route'**
  String get fullScreenClose;

  /// No description provided for @nightMode.
  ///
  /// In fr, this message translates to:
  /// **'Mode nuit'**
  String get nightMode;

  /// No description provided for @dayMode.
  ///
  /// In fr, this message translates to:
  /// **'Mode jour'**
  String get dayMode;

  /// No description provided for @backToMessages.
  ///
  /// In fr, this message translates to:
  /// **'Retour'**
  String get backToMessages;

  /// No description provided for @positionSent.
  ///
  /// In fr, this message translates to:
  /// **'Position envoyée'**
  String get positionSent;

  /// No description provided for @noteButton.
  ///
  /// In fr, this message translates to:
  /// **'Note'**
  String get noteButton;

  /// No description provided for @noteTitle.
  ///
  /// In fr, this message translates to:
  /// **'Note'**
  String get noteTitle;

  /// No description provided for @noteHint.
  ///
  /// In fr, this message translates to:
  /// **'Votre note'**
  String get noteHint;

  /// No description provided for @noteSent.
  ///
  /// In fr, this message translates to:
  /// **'Note envoyée'**
  String get noteSent;

  /// No description provided for @incidentHint.
  ///
  /// In fr, this message translates to:
  /// **'Décrivez l\'incident ou l\'avarie (facultatif)'**
  String get incidentHint;

  /// No description provided for @incidentAttachment.
  ///
  /// In fr, this message translates to:
  /// **'Pièce jointe (facultative)'**
  String get incidentAttachment;

  /// No description provided for @attachmentNone.
  ///
  /// In fr, this message translates to:
  /// **'Aucune'**
  String get attachmentNone;

  /// No description provided for @attachmentPhoto.
  ///
  /// In fr, this message translates to:
  /// **'Photo'**
  String get attachmentPhoto;

  /// No description provided for @attachmentVoice.
  ///
  /// In fr, this message translates to:
  /// **'Note vocale'**
  String get attachmentVoice;

  /// No description provided for @incidentSent.
  ///
  /// In fr, this message translates to:
  /// **'Incident - avarie envoyé'**
  String get incidentSent;

  /// No description provided for @photoButton.
  ///
  /// In fr, this message translates to:
  /// **'Photo'**
  String get photoButton;

  /// No description provided for @photoTake.
  ///
  /// In fr, this message translates to:
  /// **'Prendre une photo'**
  String get photoTake;

  /// No description provided for @photoChoose.
  ///
  /// In fr, this message translates to:
  /// **'Choisir dans mes photos'**
  String get photoChoose;

  /// No description provided for @photoSent.
  ///
  /// In fr, this message translates to:
  /// **'Photo envoyée'**
  String get photoSent;

  /// No description provided for @voiceButton.
  ///
  /// In fr, this message translates to:
  /// **'Vocal'**
  String get voiceButton;

  /// No description provided for @voiceSent.
  ///
  /// In fr, this message translates to:
  /// **'Note vocale envoyée'**
  String get voiceSent;

  /// No description provided for @recording.
  ///
  /// In fr, this message translates to:
  /// **'Enregistrement en cours'**
  String get recording;

  /// No description provided for @recordingHint.
  ///
  /// In fr, this message translates to:
  /// **'1 minute au plus. Votre voix est envoyée telle quelle, sans transcription.'**
  String get recordingHint;

  /// No description provided for @stopAndSend.
  ///
  /// In fr, this message translates to:
  /// **'Arrêter et envoyer'**
  String get stopAndSend;

  /// No description provided for @photo.
  ///
  /// In fr, this message translates to:
  /// **'Photo'**
  String get photo;

  /// No description provided for @samplePhoto.
  ///
  /// In fr, this message translates to:
  /// **'{time} · photo d\'exemple'**
  String samplePhoto(String time);

  /// No description provided for @listenVoice.
  ///
  /// In fr, this message translates to:
  /// **'Écoute de la note vocale'**
  String get listenVoice;

  /// No description provided for @recordingDefault.
  ///
  /// In fr, this message translates to:
  /// **'Enregistrement'**
  String get recordingDefault;

  /// No description provided for @noSoundRecorded.
  ///
  /// In fr, this message translates to:
  /// **'{recording}\nDémonstration : aucun son n\'est enregistré.'**
  String noSoundRecorded(String recording);

  /// No description provided for @sosQuestion.
  ///
  /// In fr, this message translates to:
  /// **'Envoyer un SOS - Mayday ?'**
  String get sosQuestion;

  /// No description provided for @sosConfirmText.
  ///
  /// In fr, this message translates to:
  /// **'Vos amis recevront votre position et la fiche du bateau. Alertez aussi les secours : canal 16 de la VHF ou 196.'**
  String get sosConfirmText;

  /// No description provided for @sosProblem.
  ///
  /// In fr, this message translates to:
  /// **'Problème rencontré (facultatif)'**
  String get sosProblem;

  /// No description provided for @sosProblemHint.
  ///
  /// In fr, this message translates to:
  /// **'Voie d\'eau, avarie moteur, blessé…'**
  String get sosProblemHint;

  /// No description provided for @sosProblemTemplate.
  ///
  /// In fr, this message translates to:
  /// **'Détresse sur {boat} : '**
  String sosProblemTemplate(String boat);

  /// No description provided for @incidentTemplate.
  ///
  /// In fr, this message translates to:
  /// **'Avarie sur {boat} : '**
  String incidentTemplate(String boat);

  /// No description provided for @sosSmsProcedure.
  ///
  /// In fr, this message translates to:
  /// **'Appelez d\'abord {name} au {phone}, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS).'**
  String sosSmsProcedure(String name, String phone);

  /// No description provided for @sosSmsProcedureNoPhone.
  ///
  /// In fr, this message translates to:
  /// **'Appelez d\'abord {name}, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS).'**
  String sosSmsProcedureNoPhone(String name);

  /// No description provided for @sosConfirm.
  ///
  /// In fr, this message translates to:
  /// **'Confirmer le SOS'**
  String get sosConfirm;

  /// No description provided for @sosAfterTitle.
  ///
  /// In fr, this message translates to:
  /// **'Que faire maintenant'**
  String get sosAfterTitle;

  /// No description provided for @sosAfterIntro.
  ///
  /// In fr, this message translates to:
  /// **'Votre SOS est parti vers vos amis. Il ne remplace pas les secours.'**
  String get sosAfterIntro;

  /// No description provided for @sosAfterStep1.
  ///
  /// In fr, this message translates to:
  /// **'Alertez les secours maintenant : VHF canal 16 (ou bouton de détresse ASN de la VHF), ou téléphone 196 (CROSS), 112 si le 196 ne répond pas.'**
  String get sosAfterStep1;

  /// No description provided for @sosAfterStep2.
  ///
  /// In fr, this message translates to:
  /// **'À la VHF : « MAYDAY MAYDAY MAYDAY », ici {boat} (3 fois), votre position, ce qui se passe, nombre de personnes à bord, aide demandée. Répétez sans réponse.'**
  String sosAfterStep2(String boat);

  /// No description provided for @sosAfterStep3.
  ///
  /// In fr, this message translates to:
  /// **'Déclenchez la balise de détresse (EPIRB ou PLB) si vous en avez une.'**
  String get sosAfterStep3;

  /// No description provided for @sosAfterStep4.
  ///
  /// In fr, this message translates to:
  /// **'Gilets pour tous ; restez avec le bateau tant qu\'il flotte ; préparez radeau et feux (fumigène orange de jour, feu rouge à main la nuit).'**
  String get sosAfterStep4;

  /// No description provided for @sosAfterStep5.
  ///
  /// In fr, this message translates to:
  /// **'Gardez le téléphone allumé et la VHF en veille sur le canal 16.'**
  String get sosAfterStep5;

  /// No description provided for @sosAfterUnknownBoat.
  ///
  /// In fr, this message translates to:
  /// **'le nom de votre bateau'**
  String get sosAfterUnknownBoat;

  /// No description provided for @sosAlert.
  ///
  /// In fr, this message translates to:
  /// **'Alerte SOS'**
  String get sosAlert;

  /// No description provided for @sosNoSmsSent.
  ///
  /// In fr, this message translates to:
  /// **'Démonstration : aucun SMS n\'est réellement parti.'**
  String get sosNoSmsSent;

  /// No description provided for @sosSmsAccepted.
  ///
  /// In fr, this message translates to:
  /// **'SMS SOS accepté pour envoi · {phone}'**
  String sosSmsAccepted(String phone);

  /// No description provided for @sosCopyNavigator.
  ///
  /// In fr, this message translates to:
  /// **'Copie au navigateur'**
  String get sosCopyNavigator;

  /// No description provided for @sosCopyNavigatorDetail.
  ///
  /// In fr, this message translates to:
  /// **'SMS et e-mail en copie (RG-SMS-08, RG-NOT-03)'**
  String get sosCopyNavigatorDetail;

  /// No description provided for @sosServer.
  ///
  /// In fr, this message translates to:
  /// **'Serveur'**
  String get sosServer;

  /// No description provided for @sosServerDetail.
  ///
  /// In fr, this message translates to:
  /// **'Alerte reçue · e-mail aux amis'**
  String get sosServerDetail;

  /// No description provided for @dashboard.
  ///
  /// In fr, this message translates to:
  /// **'Tableau de bord'**
  String get dashboard;

  /// No description provided for @filterAll.
  ///
  /// In fr, this message translates to:
  /// **'Toutes'**
  String get filterAll;

  /// No description provided for @filterNavigator.
  ///
  /// In fr, this message translates to:
  /// **'Comme navigateur'**
  String get filterNavigator;

  /// No description provided for @filterFollower.
  ///
  /// In fr, this message translates to:
  /// **'Mes amis en mer'**
  String get filterFollower;

  /// No description provided for @inProgress.
  ///
  /// In fr, this message translates to:
  /// **'En cours'**
  String get inProgress;

  /// No description provided for @history.
  ///
  /// In fr, this message translates to:
  /// **'Historique'**
  String get history;

  /// No description provided for @live.
  ///
  /// In fr, this message translates to:
  /// **'En direct'**
  String get live;

  /// No description provided for @voyageCardFollowed.
  ///
  /// In fr, this message translates to:
  /// **' · suivie ({navigator})'**
  String voyageCardFollowed(String navigator);

  /// No description provided for @infoDeparture.
  ///
  /// In fr, this message translates to:
  /// **'Départ'**
  String get infoDeparture;

  /// No description provided for @infoDeparturePlace.
  ///
  /// In fr, this message translates to:
  /// **'Lieu de départ'**
  String get infoDeparturePlace;

  /// No description provided for @infoWeatherStart.
  ///
  /// In fr, this message translates to:
  /// **'Météo au départ'**
  String get infoWeatherStart;

  /// No description provided for @infoArrival.
  ///
  /// In fr, this message translates to:
  /// **'Arrivée'**
  String get infoArrival;

  /// No description provided for @infoArrivalPlace.
  ///
  /// In fr, this message translates to:
  /// **'Lieu d\'arrivée'**
  String get infoArrivalPlace;

  /// No description provided for @infoWeatherEnd.
  ///
  /// In fr, this message translates to:
  /// **'Météo à l\'arrivée'**
  String get infoWeatherEnd;

  /// No description provided for @infoDestination.
  ///
  /// In fr, this message translates to:
  /// **'Destination'**
  String get infoDestination;

  /// No description provided for @infoDuration.
  ///
  /// In fr, this message translates to:
  /// **'Durée'**
  String get infoDuration;

  /// No description provided for @infoDistance.
  ///
  /// In fr, this message translates to:
  /// **'Distance'**
  String get infoDistance;

  /// No description provided for @infoNavigator.
  ///
  /// In fr, this message translates to:
  /// **'Navigateur'**
  String get infoNavigator;

  /// No description provided for @rename.
  ///
  /// In fr, this message translates to:
  /// **'Renommer'**
  String get rename;

  /// No description provided for @renameVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Renommer la navigation'**
  String get renameVoyage;

  /// No description provided for @exportPdf.
  ///
  /// In fr, this message translates to:
  /// **'Exporter en PDF'**
  String get exportPdf;

  /// No description provided for @exportPdfSoon.
  ///
  /// In fr, this message translates to:
  /// **'Export PDF : disponible dans la version réelle.'**
  String get exportPdfSoon;

  /// No description provided for @me.
  ///
  /// In fr, this message translates to:
  /// **'Moi'**
  String get me;

  /// No description provided for @eventStart.
  ///
  /// In fr, this message translates to:
  /// **'Début de navigation'**
  String get eventStart;

  /// No description provided for @eventWeather.
  ///
  /// In fr, this message translates to:
  /// **'Météo'**
  String get eventWeather;

  /// No description provided for @weatherLogWind.
  ///
  /// In fr, this message translates to:
  /// **'Vent {force} nœuds, rafales {gusts} nœuds, {direction}°'**
  String weatherLogWind(String force, String gusts, String direction);

  /// No description provided for @weatherLogWindNoGusts.
  ///
  /// In fr, this message translates to:
  /// **'Vent {force} nœuds, {direction}°'**
  String weatherLogWindNoGusts(String force, String direction);

  /// No description provided for @eventAutoPosition.
  ///
  /// In fr, this message translates to:
  /// **'Position automatique'**
  String get eventAutoPosition;

  /// No description provided for @eventManualPosition.
  ///
  /// In fr, this message translates to:
  /// **'Position envoyée'**
  String get eventManualPosition;

  /// No description provided for @eventNote.
  ///
  /// In fr, this message translates to:
  /// **'Note'**
  String get eventNote;

  /// No description provided for @eventPhoto.
  ///
  /// In fr, this message translates to:
  /// **'Photo'**
  String get eventPhoto;

  /// No description provided for @eventVoice.
  ///
  /// In fr, this message translates to:
  /// **'Note vocale'**
  String get eventVoice;

  /// No description provided for @eventIncident.
  ///
  /// In fr, this message translates to:
  /// **'Incident - avarie'**
  String get eventIncident;

  /// No description provided for @eventSos.
  ///
  /// In fr, this message translates to:
  /// **'Alerte SOS'**
  String get eventSos;

  /// No description provided for @eventEnd.
  ///
  /// In fr, this message translates to:
  /// **'Fin de navigation'**
  String get eventEnd;

  /// No description provided for @eventFrequency.
  ///
  /// In fr, this message translates to:
  /// **'Fréquence : {frequency}'**
  String eventFrequency(String frequency);

  /// No description provided for @frequencyMinutes.
  ///
  /// In fr, this message translates to:
  /// **'{count, plural, =1{1 minute} other{{count} minutes}}'**
  String frequencyMinutes(int count);

  /// No description provided for @frequencyHours.
  ///
  /// In fr, this message translates to:
  /// **'{count, plural, =1{1 heure} other{{count} heures}}'**
  String frequencyHours(int count);

  /// No description provided for @frequencyDays.
  ///
  /// In fr, this message translates to:
  /// **'{count, plural, =1{1 jour} other{{count} jours}}'**
  String frequencyDays(int count);

  /// No description provided for @durationHoursMinutes.
  ///
  /// In fr, this message translates to:
  /// **'{hours} h {minutes} min'**
  String durationHoursMinutes(int hours, String minutes);

  /// No description provided for @dateTime.
  ///
  /// In fr, this message translates to:
  /// **'{date}, {time}'**
  String dateTime(String date, String time);

  /// No description provided for @nearPlace.
  ///
  /// In fr, this message translates to:
  /// **'à {distance} milles de {place}'**
  String nearPlace(String distance, String place);

  /// No description provided for @smsTypeStart.
  ///
  /// In fr, this message translates to:
  /// **'Début de navigation'**
  String get smsTypeStart;

  /// No description provided for @smsTypeAutoPosition.
  ///
  /// In fr, this message translates to:
  /// **'Positions automatiques'**
  String get smsTypeAutoPosition;

  /// No description provided for @smsTypeManualPosition.
  ///
  /// In fr, this message translates to:
  /// **'Positions manuelles'**
  String get smsTypeManualPosition;

  /// No description provided for @smsTypeNote.
  ///
  /// In fr, this message translates to:
  /// **'Notes écrites'**
  String get smsTypeNote;

  /// No description provided for @smsTypePhoto.
  ///
  /// In fr, this message translates to:
  /// **'Photos'**
  String get smsTypePhoto;

  /// No description provided for @smsTypeVoice.
  ///
  /// In fr, this message translates to:
  /// **'Notes vocales'**
  String get smsTypeVoice;

  /// No description provided for @smsTypeIncident.
  ///
  /// In fr, this message translates to:
  /// **'Incidents - avaries'**
  String get smsTypeIncident;

  /// No description provided for @smsTypeEnd.
  ///
  /// In fr, this message translates to:
  /// **'Fin de navigation'**
  String get smsTypeEnd;

  /// No description provided for @sosSmsBoat.
  ///
  /// In fr, this message translates to:
  /// **'SOS {name}, {type}, {length}, {registration}.'**
  String sosSmsBoat(
    String name,
    String type,
    String length,
    String registration,
  );

  /// Premier SMS SOS de la vraie application : longueur en pieds, largeur en mètres (RG-SOS-07, D-245).
  ///
  /// In fr, this message translates to:
  /// **'SOS {name}, {type}, longueur {length}, largeur {width}, {registration}.'**
  String sosSmsBoatSize(
    String name,
    String type,
    String length,
    String width,
    String registration,
  );

  /// Unité de la longueur du bateau (D-245).
  ///
  /// In fr, this message translates to:
  /// **'pieds'**
  String get unitFeet;

  /// No description provided for @sosSmsPersons.
  ///
  /// In fr, this message translates to:
  /// **'{count, plural, =1{1 personne à bord.} other{{count} personnes à bord.}}'**
  String sosSmsPersons(int count);

  /// No description provided for @sosSmsProblem.
  ///
  /// In fr, this message translates to:
  /// **'Problème : {problem}.'**
  String sosSmsProblem(String problem);

  /// No description provided for @sosSmsChief.
  ///
  /// In fr, this message translates to:
  /// **'Chef de bord : {name}.'**
  String sosSmsChief(String name);

  /// No description provided for @sosSmsPosition.
  ///
  /// In fr, this message translates to:
  /// **'Position {position} à {time}.'**
  String sosSmsPosition(String position, String time);

  /// No description provided for @betaBanner.
  ///
  /// In fr, this message translates to:
  /// **'Version bêta'**
  String get betaBanner;

  /// No description provided for @offlineSince.
  ///
  /// In fr, this message translates to:
  /// **'Hors connexion · données du {date}'**
  String offlineSince(String date);

  /// No description provided for @loginTitle.
  ///
  /// In fr, this message translates to:
  /// **'Connexion'**
  String get loginTitle;

  /// No description provided for @loginButton.
  ///
  /// In fr, this message translates to:
  /// **'Se connecter'**
  String get loginButton;

  /// No description provided for @password.
  ///
  /// In fr, this message translates to:
  /// **'Mot de passe'**
  String get password;

  /// No description provided for @passwordMin.
  ///
  /// In fr, this message translates to:
  /// **'8 caractères au moins'**
  String get passwordMin;

  /// No description provided for @forgotPassword.
  ///
  /// In fr, this message translates to:
  /// **'Mot de passe oublié ?'**
  String get forgotPassword;

  /// No description provided for @forgotGoogleReminder.
  ///
  /// In fr, this message translates to:
  /// **'Compte créé avec Google ou Apple ? Il n\'a pas de mot de passe tant que vous n\'en avez pas choisi un avec « Mot de passe oublié ? ».'**
  String get forgotGoogleReminder;

  /// No description provided for @createAccount.
  ///
  /// In fr, this message translates to:
  /// **'Créer un compte'**
  String get createAccount;

  /// No description provided for @createAccountTitle.
  ///
  /// In fr, this message translates to:
  /// **'Création du compte'**
  String get createAccountTitle;

  /// No description provided for @createAccountButton.
  ///
  /// In fr, this message translates to:
  /// **'Créer mon compte'**
  String get createAccountButton;

  /// No description provided for @continueGoogle.
  ///
  /// In fr, this message translates to:
  /// **'Continuer avec Google'**
  String get continueGoogle;

  /// No description provided for @continueApple.
  ///
  /// In fr, this message translates to:
  /// **'Continuer avec Apple'**
  String get continueApple;

  /// No description provided for @providerUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'Connexion par Google ou Apple : pas encore disponible.'**
  String get providerUnavailable;

  /// Échec de Google ou d'Apple sur le téléphone, avec la raison donnée (RG-CPT-27).
  ///
  /// In fr, this message translates to:
  /// **'La connexion par {fournisseur} n\'a pas abouti ({raison}).'**
  String loginProviderFailed(String fournisseur, String raison);

  /// No description provided for @loginOffline.
  ///
  /// In fr, this message translates to:
  /// **'Connexion impossible sans Internet.'**
  String get loginOffline;

  /// Serveur chargé (503, 429) : nouvel essai automatique (TODO-5.121).
  ///
  /// In fr, this message translates to:
  /// **'Serveur très chargé, nouvel essai dans {duree}.'**
  String serverBusy(String duree);

  /// No description provided for @sessionExpired.
  ///
  /// In fr, this message translates to:
  /// **'Votre session a expiré : reconnectez-vous.'**
  String get sessionExpired;

  /// No description provided for @errorGeneric.
  ///
  /// In fr, this message translates to:
  /// **'Le serveur n\'a pas pu traiter la demande.'**
  String get errorGeneric;

  /// No description provided for @fieldRequired.
  ///
  /// In fr, this message translates to:
  /// **'Champ obligatoire'**
  String get fieldRequired;

  /// No description provided for @forgotTitle.
  ///
  /// In fr, this message translates to:
  /// **'Mot de passe oublié'**
  String get forgotTitle;

  /// No description provided for @forgotText.
  ///
  /// In fr, this message translates to:
  /// **'Indiquez l\'adresse e-mail de votre compte : vous recevrez un lien, valable 1 heure, pour choisir un nouveau mot de passe.'**
  String get forgotText;

  /// No description provided for @forgotSend.
  ///
  /// In fr, this message translates to:
  /// **'Recevoir le lien'**
  String get forgotSend;

  /// No description provided for @forgotSent.
  ///
  /// In fr, this message translates to:
  /// **'Si un compte existe pour cette adresse, un e-mail vient de partir. Le lien est valable 1 heure.'**
  String get forgotSent;

  /// No description provided for @warningNewVersion.
  ///
  /// In fr, this message translates to:
  /// **'L\'avertissement a changé : lisez-le et acceptez-le pour continuer.'**
  String get warningNewVersion;

  /// No description provided for @emailNotVerified.
  ///
  /// In fr, this message translates to:
  /// **'Confirmez votre adresse e-mail ({email}) avec le lien reçu : sans confirmation, vous ne pouvez ni démarrer une navigation ni inviter.'**
  String emailNotVerified(String email);

  /// No description provided for @resendLink.
  ///
  /// In fr, this message translates to:
  /// **'Recevoir un nouveau lien'**
  String get resendLink;

  /// No description provided for @emailConfirmed.
  ///
  /// In fr, this message translates to:
  /// **'Adresse e-mail confirmée.'**
  String get emailConfirmed;

  /// No description provided for @linkSent.
  ///
  /// In fr, this message translates to:
  /// **'Lien envoyé.'**
  String get linkSent;

  /// No description provided for @logout.
  ///
  /// In fr, this message translates to:
  /// **'Se déconnecter'**
  String get logout;

  /// No description provided for @quotaAsOf.
  ///
  /// In fr, this message translates to:
  /// **'État du {date}'**
  String quotaAsOf(String date);

  /// No description provided for @quotaClosurePlanned.
  ///
  /// In fr, this message translates to:
  /// **'Quota de navigation gratuite épuisé : la navigation continue, puis sera clôturée automatiquement le {date}. Un abonnement annule la clôture. Le SOS reste disponible.'**
  String quotaClosurePlanned(String date);

  /// No description provided for @quotaClosureSoon.
  ///
  /// In fr, this message translates to:
  /// **'Clôture automatique à {time} : quota de navigation gratuite épuisé. Un abonnement annule la clôture. Le SOS reste disponible.'**
  String quotaClosureSoon(String time);

  /// No description provided for @longVoyageQuestion.
  ///
  /// In fr, this message translates to:
  /// **'Est-ce une navigation longue ?'**
  String get longVoyageQuestion;

  /// No description provided for @longVoyageContinueQuestion.
  ///
  /// In fr, this message translates to:
  /// **'Faut-il continuer la navigation ?'**
  String get longVoyageContinueQuestion;

  /// No description provided for @longVoyageText.
  ///
  /// In fr, this message translates to:
  /// **'Une navigation longue continue une semaine au plus avant une nouvelle question.'**
  String get longVoyageText;

  /// No description provided for @longVoyageContinueText.
  ///
  /// In fr, this message translates to:
  /// **'Si vous continuez, la question reviendra dans une semaine.'**
  String get longVoyageContinueText;

  /// No description provided for @longVoyageStop.
  ///
  /// In fr, this message translates to:
  /// **'Sans réponse de votre part, la navigation sera arrêtée à {time}.'**
  String longVoyageStop(String time);

  /// No description provided for @longVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Navigation longue'**
  String get longVoyage;

  /// No description provided for @eventLongVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Navigation longue confirmée'**
  String get eventLongVoyage;

  /// No description provided for @voyageStoppedNoAnswer.
  ///
  /// In fr, this message translates to:
  /// **'Navigation « {name} » arrêtée automatiquement le {date}, sans réponse de votre part. Vos amis ne savent pas si vous êtes arrivé.'**
  String voyageStoppedNoAnswer(String name, String date);

  /// No description provided for @iHaveArrived.
  ///
  /// In fr, this message translates to:
  /// **'Je suis arrivé'**
  String get iHaveArrived;

  /// No description provided for @voyageClosed.
  ///
  /// In fr, this message translates to:
  /// **'Navigation « {name} » clôturée automatiquement le {date} : quota de navigation gratuite épuisé depuis 24 heures.'**
  String voyageClosed(String name, String date);

  /// No description provided for @voyageInProgress.
  ///
  /// In fr, this message translates to:
  /// **'Navigation en cours : {name}'**
  String voyageInProgress(String name);

  /// No description provided for @notYetAvailable.
  ///
  /// In fr, this message translates to:
  /// **'Pas encore disponible dans cette version de l\'application.'**
  String get notYetAvailable;

  /// No description provided for @savedOffline.
  ///
  /// In fr, this message translates to:
  /// **'Hors connexion : dernière liste reçue le {date}'**
  String savedOffline(String date);

  /// No description provided for @noSavedVoyages.
  ///
  /// In fr, this message translates to:
  /// **'Aucune navigation enregistrée.'**
  String get noSavedVoyages;

  /// No description provided for @pageOffline.
  ///
  /// In fr, this message translates to:
  /// **'La page de la navigation sera disponible au retour de la connexion.'**
  String get pageOffline;

  /// No description provided for @exportLabel.
  ///
  /// In fr, this message translates to:
  /// **'Export :'**
  String get exportLabel;

  /// No description provided for @exportOffline.
  ///
  /// In fr, this message translates to:
  /// **'Pas de réseau : rien n\'a été exporté.'**
  String get exportOffline;

  /// No description provided for @serverQueued.
  ///
  /// In fr, this message translates to:
  /// **'Serveur : en attente, envoi au retour de la connexion'**
  String get serverQueued;

  /// No description provided for @voyageStarted.
  ///
  /// In fr, this message translates to:
  /// **'Navigation démarrée'**
  String get voyageStarted;

  /// No description provided for @startRefused.
  ///
  /// In fr, this message translates to:
  /// **'Démarrage refusé'**
  String get startRefused;

  /// No description provided for @startQuotaExhausted.
  ///
  /// In fr, this message translates to:
  /// **'Quota de navigation gratuite épuisé : la navigation ne peut pas démarrer. Des minutes redeviendront disponibles le {date}. Vous pouvez aussi vous abonner.'**
  String startQuotaExhausted(String date);

  /// No description provided for @startQuotaExhaustedNoDate.
  ///
  /// In fr, this message translates to:
  /// **'Quota de navigation gratuite épuisé : la navigation ne peut pas démarrer. Attendez que des minutes redeviennent disponibles, ou abonnez-vous.'**
  String get startQuotaExhaustedNoDate;

  /// No description provided for @locationTitle.
  ///
  /// In fr, this message translates to:
  /// **'Votre position'**
  String get locationTitle;

  /// No description provided for @locationExplain.
  ///
  /// In fr, this message translates to:
  /// **'NautiLink va demander l\'accès à la position précise du téléphone. Elle sert aux positions automatiques et manuelles de la navigation et au SOS, même sans Internet. Sans elle, la navigation se déroule sans positions.'**
  String get locationExplain;

  /// No description provided for @gpsUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'GPS non disponible'**
  String get gpsUnavailable;

  /// No description provided for @noAlertablePerson.
  ///
  /// In fr, this message translates to:
  /// **'Aucun ami dans votre liste : personne ne recevra votre alerte SOS. Ajoutez un ami ci-dessous.'**
  String get noAlertablePerson;

  /// No description provided for @voyageRefused.
  ///
  /// In fr, this message translates to:
  /// **'Refusé par le serveur : {message}'**
  String voyageRefused(String message);

  /// No description provided for @lastAndNextPosition.
  ///
  /// In fr, this message translates to:
  /// **'Envois position {last} ok, prochain {next}'**
  String lastAndNextPosition(String last, String next);

  /// No description provided for @sendRefused.
  ///
  /// In fr, this message translates to:
  /// **'Envoi refusé'**
  String get sendRefused;

  /// No description provided for @micRefused.
  ///
  /// In fr, this message translates to:
  /// **'Accès au micro refusé : la note vocale ne peut pas être enregistrée.'**
  String get micRefused;

  /// No description provided for @recordingHintReal.
  ///
  /// In fr, this message translates to:
  /// **'Votre voix est envoyée telle quelle, sans transcription.'**
  String get recordingHintReal;

  /// No description provided for @sosReelNoBoat.
  ///
  /// In fr, this message translates to:
  /// **'Aucun bateau dans votre compte : NautiLink ne peut pas envoyer l\'alerte. Alertez les secours : canal 16 de la VHF ou 196.'**
  String get sosReelNoBoat;

  /// No description provided for @sosReelChooseBoat.
  ///
  /// In fr, this message translates to:
  /// **'Bateau en détresse'**
  String get sosReelChooseBoat;

  /// No description provided for @sosReelSearching.
  ///
  /// In fr, this message translates to:
  /// **'Recherche de la position…'**
  String get sosReelSearching;

  /// No description provided for @sosReelSending.
  ///
  /// In fr, this message translates to:
  /// **'Envoi de l\'alerte au serveur…'**
  String get sosReelSending;

  /// No description provided for @sosReelServerReceived.
  ///
  /// In fr, this message translates to:
  /// **'Serveur : alerte reçue, e-mails envoyés à vos amis'**
  String get sosReelServerReceived;

  /// No description provided for @sosReelServerQueued.
  ///
  /// In fr, this message translates to:
  /// **'Serveur : alerte gardée sur le téléphone, envoyée en priorité au retour de la connexion'**
  String get sosReelServerQueued;

  /// No description provided for @sosReelSmsOpened.
  ///
  /// In fr, this message translates to:
  /// **'SMS SOS prérempli ouvert dans l\'application SMS : appuyez sur « Envoyer ».'**
  String get sosReelSmsOpened;

  /// No description provided for @sosReelSmsFailed.
  ///
  /// In fr, this message translates to:
  /// **'L\'application SMS n\'a pas pu s\'ouvrir : aucun SMS SOS n\'est parti.'**
  String get sosReelSmsFailed;

  /// No description provided for @sosReelSmsNoContact.
  ///
  /// In fr, this message translates to:
  /// **'Aucun ami avec un numéro : pas de SMS SOS.'**
  String get sosReelSmsNoContact;

  /// No description provided for @sosReelSmsLastKnown.
  ///
  /// In fr, this message translates to:
  /// **'Dernière position connue, pas nécessairement la position actuelle : {position} le {date}.'**
  String sosReelSmsLastKnown(String position, String date);

  /// No description provided for @sosReelSmsNoPosition.
  ///
  /// In fr, this message translates to:
  /// **'GPS indisponible : aucune position connue.'**
  String get sosReelSmsNoPosition;

  /// No description provided for @sosReelSailboat.
  ///
  /// In fr, this message translates to:
  /// **'voilier'**
  String get sosReelSailboat;

  /// No description provided for @sosReelMotorboat.
  ///
  /// In fr, this message translates to:
  /// **'bateau à moteur'**
  String get sosReelMotorboat;

  /// No description provided for @voyageFinished.
  ///
  /// In fr, this message translates to:
  /// **'Navigation terminée'**
  String get voyageFinished;

  /// No description provided for @smsHeader.
  ///
  /// In fr, this message translates to:
  /// **'NautiLink {boat} — {kind} à {time}.'**
  String smsHeader(String boat, String kind, String time);

  /// No description provided for @smsKindStart.
  ///
  /// In fr, this message translates to:
  /// **'début de navigation'**
  String get smsKindStart;

  /// No description provided for @smsKindPosition.
  ///
  /// In fr, this message translates to:
  /// **'position'**
  String get smsKindPosition;

  /// No description provided for @smsKindNote.
  ///
  /// In fr, this message translates to:
  /// **'note'**
  String get smsKindNote;

  /// No description provided for @smsKindPhoto.
  ///
  /// In fr, this message translates to:
  /// **'photo'**
  String get smsKindPhoto;

  /// No description provided for @smsKindVoice.
  ///
  /// In fr, this message translates to:
  /// **'note vocale'**
  String get smsKindVoice;

  /// No description provided for @smsKindIncident.
  ///
  /// In fr, this message translates to:
  /// **'incident - avarie'**
  String get smsKindIncident;

  /// No description provided for @smsKindEnd.
  ///
  /// In fr, this message translates to:
  /// **'fin de navigation'**
  String get smsKindEnd;

  /// No description provided for @smsDestination.
  ///
  /// In fr, this message translates to:
  /// **'Destination : {destination}.'**
  String smsDestination(String destination);

  /// No description provided for @smsPositionLine.
  ///
  /// In fr, this message translates to:
  /// **'Position {position} : {link}'**
  String smsPositionLine(String position, String link);

  /// No description provided for @smsGpsUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'GPS NON DISPONIBLE'**
  String get smsGpsUnavailable;

  /// No description provided for @smsNoteLine.
  ///
  /// In fr, this message translates to:
  /// **'Note : {text}'**
  String smsNoteLine(String text);

  /// No description provided for @smsPhotoLine.
  ///
  /// In fr, this message translates to:
  /// **'Photo : {link}'**
  String smsPhotoLine(String link);

  /// No description provided for @smsVoiceLine.
  ///
  /// In fr, this message translates to:
  /// **'Note vocale : {link}'**
  String smsVoiceLine(String link);

  /// No description provided for @smsIncidentLine.
  ///
  /// In fr, this message translates to:
  /// **'Détails : {link}'**
  String smsIncidentLine(String link);

  /// No description provided for @smsFollowLine.
  ///
  /// In fr, this message translates to:
  /// **'Suivre la navigation : {link}'**
  String smsFollowLine(String link);

  /// No description provided for @sosSmsSecond.
  ///
  /// In fr, this message translates to:
  /// **'SOS {name} (suite). Port d\'attache : {port}. Moteur : {engine}. Autonomie : {range}. Carburant : {fuel}. Vitesse : {speed}. Largeur : {width}. Tirant d\'eau : {draft}.'**
  String sosSmsSecond(
    String name,
    String port,
    String engine,
    String range,
    String fuel,
    String speed,
    String width,
    String draft,
  );

  /// No description provided for @smsResultAuto.
  ///
  /// In fr, this message translates to:
  /// **'SMS : envoyé automatiquement à {count, plural, =1{1 destinataire} other{{count} destinataires}}'**
  String smsResultAuto(int count);

  /// No description provided for @smsResultServer.
  ///
  /// In fr, this message translates to:
  /// **'SMS : NautiLink l\'envoie à vos amis dans une dizaine de minutes'**
  String get smsResultServer;

  /// No description provided for @smsResultPrefilled.
  ///
  /// In fr, this message translates to:
  /// **'SMS : prérempli dans l\'application SMS, appuyez sur « Envoyer »'**
  String get smsResultPrefilled;

  /// No description provided for @smsResultOff.
  ///
  /// In fr, this message translates to:
  /// **'SMS : désactivés pour ce type d\'envoi'**
  String get smsResultOff;

  /// No description provided for @smsResultNoRecipient.
  ///
  /// In fr, this message translates to:
  /// **'SMS : aucun ami coché avec un numéro de téléphone'**
  String get smsResultNoRecipient;

  /// No description provided for @smsResultNoPermission.
  ///
  /// In fr, this message translates to:
  /// **'SMS : pas d\'autorisation d\'envoi, position envoyée au serveur seulement'**
  String get smsResultNoPermission;

  /// No description provided for @smsResultFailed.
  ///
  /// In fr, this message translates to:
  /// **'SMS : l\'application SMS n\'a pas pu s\'ouvrir'**
  String get smsResultFailed;

  /// No description provided for @smsPermissionTitle.
  ///
  /// In fr, this message translates to:
  /// **'Envoi de SMS'**
  String get smsPermissionTitle;

  /// No description provided for @smsPermissionExplain.
  ///
  /// In fr, this message translates to:
  /// **'NautiLink envoie lui-même les SMS SOS et les SMS de la navigation à vos amis, même écran éteint. Dans les paramètres d\'Android, ouvrez « Autorisations », puis « SMS », et choisissez « Autoriser ». Si SMS est grisé, touchez d\'abord ⋮ en haut à droite, puis « Autoriser les paramètres restreints ». Sans cette autorisation, le SMS SOS s\'ouvrira prérempli et les positions automatiques partiront au serveur seulement.'**
  String get smsPermissionExplain;

  /// No description provided for @smsPermissionOpen.
  ///
  /// In fr, this message translates to:
  /// **'Ouvrir les paramètres'**
  String get smsPermissionOpen;

  /// No description provided for @smsAutoFailed.
  ///
  /// In fr, this message translates to:
  /// **'SMS non envoyé à {phone}'**
  String smsAutoFailed(String phone);

  /// No description provided for @retry.
  ///
  /// In fr, this message translates to:
  /// **'Réessayer'**
  String get retry;

  /// No description provided for @sosSmsAutoSent.
  ///
  /// In fr, this message translates to:
  /// **'SMS SOS envoyés automatiquement : {count}'**
  String sosSmsAutoSent(int count);

  /// No description provided for @sosSmsRetrying.
  ///
  /// In fr, this message translates to:
  /// **'SMS SOS en échec : nouvel essai chaque minute'**
  String get sosSmsRetrying;

  /// No description provided for @sosSmsStopRetry.
  ///
  /// In fr, this message translates to:
  /// **'Arrêter les nouveaux essais des SMS'**
  String get sosSmsStopRetry;

  /// No description provided for @batteryTitle.
  ///
  /// In fr, this message translates to:
  /// **'Positions écran éteint'**
  String get batteryTitle;

  /// No description provided for @batteryExplain.
  ///
  /// In fr, this message translates to:
  /// **'Pour que les positions automatiques continuent écran éteint, autorisez NautiLink à ignorer l\'optimisation de la batterie à l\'écran suivant, et laissez les notifications de NautiLink activées.'**
  String get batteryExplain;

  /// No description provided for @batterySamsung.
  ///
  /// In fr, this message translates to:
  /// **'Sur Samsung : Paramètres > Batterie > Limites d\'utilisation en arrière-plan, mettez NautiLink dans les applications « jamais en veille ».'**
  String get batterySamsung;

  /// No description provided for @batteryXiaomi.
  ///
  /// In fr, this message translates to:
  /// **'Sur Xiaomi : activez le « Démarrage automatique » de NautiLink, réglez son économiseur de batterie sur « Aucune restriction » et verrouillez-la dans les applications récentes.'**
  String get batteryXiaomi;

  /// No description provided for @batteryOther.
  ///
  /// In fr, this message translates to:
  /// **'Si votre téléphone a ses propres réglages d\'économie de batterie, autorisez NautiLink à fonctionner en arrière-plan.'**
  String get batteryOther;

  /// No description provided for @batteryOpen.
  ///
  /// In fr, this message translates to:
  /// **'Ouvrir le réglage'**
  String get batteryOpen;

  /// No description provided for @later.
  ///
  /// In fr, this message translates to:
  /// **'Plus tard'**
  String get later;

  /// No description provided for @iosStartWarning.
  ///
  /// In fr, this message translates to:
  /// **'Sur iPhone, les SMS ne partent pas tout seuls : le message s\'ouvre prérempli et vous appuyez sur « Envoyer », y compris pour un SOS. Les positions automatiques ne partent pas par SMS.'**
  String get iosStartWarning;

  /// No description provided for @iosStartNoEmail.
  ///
  /// In fr, this message translates to:
  /// **'Amis sans e-mail, qui ne seront pas prévenus : {names}'**
  String iosStartNoEmail(String names);

  /// No description provided for @iosSosOffline.
  ///
  /// In fr, this message translates to:
  /// **'Sans Internet, l\'alerte au serveur ne peut pas partir de l\'iPhone. Elle partira automatiquement dès le retour de la connexion. Envoyez le SMS prérempli et alertez les secours maintenant : canal 16 de la VHF ou 196.'**
  String get iosSosOffline;

  /// No description provided for @followFollowers.
  ///
  /// In fr, this message translates to:
  /// **'Amis'**
  String get followFollowers;

  /// No description provided for @followBoatSheet.
  ///
  /// In fr, this message translates to:
  /// **'Fiche du bateau'**
  String get followBoatSheet;

  /// No description provided for @followSosAlerts.
  ///
  /// In fr, this message translates to:
  /// **'Alertes SOS de la navigation'**
  String get followSosAlerts;

  /// No description provided for @followNoPosition.
  ///
  /// In fr, this message translates to:
  /// **'Aucune position reçue.'**
  String get followNoPosition;

  /// No description provided for @followLoadError.
  ///
  /// In fr, this message translates to:
  /// **'Navigation inaccessible : vérifiez la connexion, ou l\'accès a été retiré.'**
  String get followLoadError;

  /// No description provided for @followListen.
  ///
  /// In fr, this message translates to:
  /// **'Écouter'**
  String get followListen;

  /// No description provided for @followStop.
  ///
  /// In fr, this message translates to:
  /// **'Arrêter'**
  String get followStop;

  /// No description provided for @followFileMissing.
  ///
  /// In fr, this message translates to:
  /// **'Fichier pas encore reçu par le serveur.'**
  String get followFileMissing;

  /// No description provided for @photoOpen.
  ///
  /// In fr, this message translates to:
  /// **'Ouvrir la photo en grand'**
  String get photoOpen;

  /// No description provided for @photoClose.
  ///
  /// In fr, this message translates to:
  /// **'Fermer'**
  String get photoClose;

  /// No description provided for @photoShare.
  ///
  /// In fr, this message translates to:
  /// **'Partager'**
  String get photoShare;

  /// No description provided for @photoShareFailed.
  ///
  /// In fr, this message translates to:
  /// **'Impossible de partager la photo.'**
  String get photoShareFailed;

  /// No description provided for @boatHomePort.
  ///
  /// In fr, this message translates to:
  /// **'Port d\'attache'**
  String get boatHomePort;

  /// No description provided for @boatLength.
  ///
  /// In fr, this message translates to:
  /// **'Longueur'**
  String get boatLength;

  /// No description provided for @boatWidth.
  ///
  /// In fr, this message translates to:
  /// **'Largeur'**
  String get boatWidth;

  /// No description provided for @boatRegistration.
  ///
  /// In fr, this message translates to:
  /// **'Immatriculation'**
  String get boatRegistration;

  /// No description provided for @boatEngine.
  ///
  /// In fr, this message translates to:
  /// **'Moteur'**
  String get boatEngine;

  /// No description provided for @boatDraft.
  ///
  /// In fr, this message translates to:
  /// **'Tirant d\'eau'**
  String get boatDraft;

  /// No description provided for @scopeThisVoyage.
  ///
  /// In fr, this message translates to:
  /// **'Cette navigation seulement'**
  String get scopeThisVoyage;

  /// No description provided for @addPersonPending.
  ///
  /// In fr, this message translates to:
  /// **'Nouveau contact, enregistré au démarrage'**
  String get addPersonPending;

  /// No description provided for @settingsLanguage.
  ///
  /// In fr, this message translates to:
  /// **'Langue'**
  String get settingsLanguage;

  /// No description provided for @languageFrench.
  ///
  /// In fr, this message translates to:
  /// **'Français'**
  String get languageFrench;

  /// No description provided for @languageEnglish.
  ///
  /// In fr, this message translates to:
  /// **'English (anglais)'**
  String get languageEnglish;

  /// No description provided for @destinationOnMap.
  ///
  /// In fr, this message translates to:
  /// **'Choisir sur la carte'**
  String get destinationOnMap;

  /// No description provided for @destinationMapHint.
  ///
  /// In fr, this message translates to:
  /// **'Touchez la carte à l\'endroit de la destination.'**
  String get destinationMapHint;

  /// No description provided for @destinationSearching.
  ///
  /// In fr, this message translates to:
  /// **'Recherche du nom du lieu…'**
  String get destinationSearching;

  /// No description provided for @destinationNoName.
  ///
  /// In fr, this message translates to:
  /// **'Aucun nom de lieu pour ce point : touchez plus près de la côte ou d\'un port.'**
  String get destinationNoName;

  /// No description provided for @destinationNameError.
  ///
  /// In fr, this message translates to:
  /// **'Nom du lieu indisponible : vérifiez la connexion à Internet.'**
  String get destinationNameError;

  /// No description provided for @validate.
  ///
  /// In fr, this message translates to:
  /// **'Valider'**
  String get validate;

  /// No description provided for @eventEdit.
  ///
  /// In fr, this message translates to:
  /// **'Modifier'**
  String get eventEdit;

  /// No description provided for @eventDelete.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer'**
  String get eventDelete;

  /// No description provided for @eventDeleteConfirm.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer cet élément du journal ?'**
  String get eventDeleteConfirm;

  /// No description provided for @eventChangeOffline.
  ///
  /// In fr, this message translates to:
  /// **'Modification impossible sans Internet : réessayez au retour de la connexion.'**
  String get eventChangeOffline;

  /// No description provided for @eventFullLog.
  ///
  /// In fr, this message translates to:
  /// **'Voir dans le journal complet'**
  String get eventFullLog;

  /// No description provided for @subscribeDone.
  ///
  /// In fr, this message translates to:
  /// **'Abonnement ouvert pour 10 ans : merci !'**
  String get subscribeDone;

  /// No description provided for @subscribeRefused.
  ///
  /// In fr, this message translates to:
  /// **'Paiement non confirmé : l\'abonnement n\'est pas ouvert.'**
  String get subscribeRefused;

  /// No description provided for @subscribeCanceled.
  ///
  /// In fr, this message translates to:
  /// **'Achat abandonné.'**
  String get subscribeCanceled;

  /// No description provided for @subscribePending.
  ///
  /// In fr, this message translates to:
  /// **'Paiement reçu par le magasin : l\'abonnement sera ouvert au retour de la connexion.'**
  String get subscribePending;

  /// No description provided for @subscribePrice.
  ///
  /// In fr, this message translates to:
  /// **'Souscrire l\'abonnement — {price}'**
  String subscribePrice(String price);

  /// No description provided for @pushTitle.
  ///
  /// In fr, this message translates to:
  /// **'Notifications de mes amis en mer'**
  String get pushTitle;

  /// No description provided for @pushStart.
  ///
  /// In fr, this message translates to:
  /// **'Début de navigation'**
  String get pushStart;

  /// No description provided for @pushEnd.
  ///
  /// In fr, this message translates to:
  /// **'Fin de navigation'**
  String get pushEnd;

  /// No description provided for @pushPhoto.
  ///
  /// In fr, this message translates to:
  /// **'Nouvelle photo'**
  String get pushPhoto;

  /// No description provided for @pushSosAlways.
  ///
  /// In fr, this message translates to:
  /// **'Les alertes SOS sont toujours notifiées.'**
  String get pushSosAlways;

  /// No description provided for @inviteSmsSent.
  ///
  /// In fr, this message translates to:
  /// **'Invitation envoyée par SMS, avec la copie à votre numéro.'**
  String get inviteSmsSent;

  /// Heure envoyée aux amis (RG-PRM-07) : heure locale du téléphone, puis UTC.
  ///
  /// In fr, this message translates to:
  /// **'{local} ({utc} UTC)'**
  String timeWithUtc(String local, String utc);

  /// Titre de la liste des amis alertés au démarrage et dans « Paramètres navigation » (RG-NAV-25, D-298).
  ///
  /// In fr, this message translates to:
  /// **'Amis alertés'**
  String get alertedFriends;

  /// No description provided for @alertByEmail.
  ///
  /// In fr, this message translates to:
  /// **'E-mail'**
  String get alertByEmail;

  /// No description provided for @alertBySms.
  ///
  /// In fr, this message translates to:
  /// **'SMS'**
  String get alertBySms;

  /// Bouton « Météo » de l'écran de navigation et titre du choix du site (RG-NAV-45, D-346).
  ///
  /// In fr, this message translates to:
  /// **'Météo'**
  String get weatherButton;

  /// Ligne « Météo » de « Paramètres » (RG-NAV-45, D-346).
  ///
  /// In fr, this message translates to:
  /// **'Choisir le site ouvert par le bouton « Météo »'**
  String get weatherSettingHint;

  /// No description provided for @weatherSitesHelp.
  ///
  /// In fr, this message translates to:
  /// **'Le site choisi s\'ouvre avec le bouton « Météo » de l\'écran de navigation. Liste commune à tous les navigateurs, les sites les plus choisis en premier.'**
  String get weatherSitesHelp;

  /// No description provided for @weatherSitesError.
  ///
  /// In fr, this message translates to:
  /// **'Le serveur ne répond pas : vérifiez votre connexion à Internet.'**
  String get weatherSitesError;

  /// No description provided for @weatherAddSite.
  ///
  /// In fr, this message translates to:
  /// **'Ajouter un site météo'**
  String get weatherAddSite;

  /// No description provided for @weatherSiteName.
  ///
  /// In fr, this message translates to:
  /// **'Nom du site'**
  String get weatherSiteName;

  /// No description provided for @weatherSiteUrl.
  ///
  /// In fr, this message translates to:
  /// **'Adresse (URL)'**
  String get weatherSiteUrl;

  /// No description provided for @weatherSiteMissing.
  ///
  /// In fr, this message translates to:
  /// **'Donnez un nom et une adresse.'**
  String get weatherSiteMissing;

  /// No description provided for @weatherSiteToReview.
  ///
  /// In fr, this message translates to:
  /// **'Site vérifié et ajouté : vous pouvez le choisir ; il sera proposé aux autres une fois accepté par un administrateur.'**
  String get weatherSiteToReview;

  /// No description provided for @weatherCheckAndAdd.
  ///
  /// In fr, this message translates to:
  /// **'Vérifier et ajouter'**
  String get weatherCheckAndAdd;

  /// No description provided for @weatherChecking.
  ///
  /// In fr, this message translates to:
  /// **'Vérification du site…'**
  String get weatherChecking;

  /// No description provided for @weatherSiteUrlHelp.
  ///
  /// In fr, this message translates to:
  /// **'L\'adresse est vérifiée avant l\'enregistrement : le site doit répondre. Pour l\'ouvrir à l\'endroit du bateau, mettez {latitude}, {longitude} ou {town} dans l\'adresse.'**
  String weatherSiteUrlHelp(String latitude, String longitude, String town);

  /// No description provided for @weatherChosenBy.
  ///
  /// In fr, this message translates to:
  /// **'Choisi par {count} navigateurs'**
  String weatherChosenBy(int count);

  /// Météo marine de Météo-France, proposée quand le serveur est injoignable (RG-NAV-45).
  ///
  /// In fr, this message translates to:
  /// **'Météo-France'**
  String get weatherMeteoFrance;

  /// Bouton de la prévision AROME sur Windy (RG-NAV-37, D-248).
  ///
  /// In fr, this message translates to:
  /// **'Windy'**
  String get weatherWindy;

  /// No description provided for @voyageEndingSending.
  ///
  /// In fr, this message translates to:
  /// **'Navigation terminée, en cours d\'envoi'**
  String get voyageEndingSending;

  /// No description provided for @homeSecurityRules.
  ///
  /// In fr, this message translates to:
  /// **'Règles de sécurité en mer'**
  String get homeSecurityRules;

  /// No description provided for @loginSubtitle.
  ///
  /// In fr, this message translates to:
  /// **'Accédez à votre compte NautiLink'**
  String get loginSubtitle;

  /// No description provided for @showPassword.
  ///
  /// In fr, this message translates to:
  /// **'Afficher le mot de passe'**
  String get showPassword;

  /// No description provided for @hidePassword.
  ///
  /// In fr, this message translates to:
  /// **'Masquer le mot de passe'**
  String get hidePassword;

  /// No description provided for @mapAttribution.
  ///
  /// In fr, this message translates to:
  /// **'Fond de carte © les contributeurs d\'OpenStreetMap · balisage © OpenSeaMap'**
  String get mapAttribution;

  /// No description provided for @contactsFriends.
  ///
  /// In fr, this message translates to:
  /// **'Chaque contact est un ami : il peut suivre vos navigations et reçoit leurs messages par les canaux cochés au démarrage (« E-mail », « SMS »). Vos alertes SOS lui parviennent toujours, par tous les canaux connus, cochés ou non.'**
  String get contactsFriends;

  /// No description provided for @filterFriend.
  ///
  /// In fr, this message translates to:
  /// **'Mes amis en mer'**
  String get filterFriend;

  /// No description provided for @joinedInfo.
  ///
  /// In fr, this message translates to:
  /// **'Navigation rejointe : vous ajoutez positions, notes, photos, notes vocales et SOS, et ce téléphone envoie aussi les positions automatiques ; la fin reste sur le téléphone qui l\'a démarrée.'**
  String get joinedInfo;

  /// No description provided for @recapBackHome.
  ///
  /// In fr, this message translates to:
  /// **'Retour à l\'accueil'**
  String get recapBackHome;

  /// No description provided for @recapSkipper.
  ///
  /// In fr, this message translates to:
  /// **'Chef de bord'**
  String get recapSkipper;

  /// No description provided for @recapOffline.
  ///
  /// In fr, this message translates to:
  /// **'Récapitulatif fait avec les données du téléphone : la fin sera envoyée au serveur au retour de la connexion.'**
  String get recapOffline;

  /// No description provided for @weatherWind.
  ///
  /// In fr, this message translates to:
  /// **'vent {speed} nœuds'**
  String weatherWind(String speed);

  /// No description provided for @weatherSea.
  ///
  /// In fr, this message translates to:
  /// **'mer {state}'**
  String weatherSea(String state);

  /// No description provided for @weatherUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'Météo indisponible'**
  String get weatherUnavailable;

  /// No description provided for @deleteAccount.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer mon compte'**
  String get deleteAccount;

  /// No description provided for @deleteAccountHint.
  ///
  /// In fr, this message translates to:
  /// **'Suppression immédiate et définitive'**
  String get deleteAccountHint;

  /// No description provided for @deleteAccountText.
  ///
  /// In fr, this message translates to:
  /// **'Votre compte est supprimé tout de suite et définitivement, avec vos bateaux, vos navigations, vos journaux de bord, vos photos, vos notes vocales, vos amis et les accès donnés et reçus. Vos amis ne voient plus vos navigations. Rien ne peut être récupéré.'**
  String get deleteAccountText;

  /// No description provided for @deleteAccountSubscription.
  ///
  /// In fr, this message translates to:
  /// **'Votre abonnement est perdu, sans remboursement. Les sauvegardes du serveur s\'en vident sous 30 jours.'**
  String get deleteAccountSubscription;

  /// No description provided for @deleteAccountConfirm.
  ///
  /// In fr, this message translates to:
  /// **'Je veux supprimer mon compte et toutes ses données'**
  String get deleteAccountConfirm;

  /// No description provided for @deleteAccountPassword.
  ///
  /// In fr, this message translates to:
  /// **'Mot de passe'**
  String get deleteAccountPassword;

  /// No description provided for @deleteAccountNoPassword.
  ///
  /// In fr, this message translates to:
  /// **'Compte créé avec Google ou Apple : la suppression se confirme sans nouvelle connexion.'**
  String get deleteAccountNoPassword;

  /// No description provided for @deleteAccountDone.
  ///
  /// In fr, this message translates to:
  /// **'Votre compte et toutes ses données sont supprimés.'**
  String get deleteAccountDone;

  /// No description provided for @footerPrivacy.
  ///
  /// In fr, this message translates to:
  /// **'Confidentialité'**
  String get footerPrivacy;

  /// No description provided for @footerNavigator.
  ///
  /// In fr, this message translates to:
  /// **'Navigateur : {name}'**
  String footerNavigator(String name);

  /// No description provided for @logOfBoat.
  ///
  /// In fr, this message translates to:
  /// **'Log de nav de {boat}'**
  String logOfBoat(String boat);

  /// No description provided for @logOfSkipperBoat.
  ///
  /// In fr, this message translates to:
  /// **'Log de nav de {skipper} sur {boat}'**
  String logOfSkipperBoat(String skipper, String boat);

  /// No description provided for @logNumber.
  ///
  /// In fr, this message translates to:
  /// **'n° {number} · '**
  String logNumber(int number);

  /// No description provided for @logMonths.
  ///
  /// In fr, this message translates to:
  /// **'jan,fév,mar,avr,mai,jun,jul,aoû,sep,oct,nov,déc'**
  String get logMonths;

  /// No description provided for @logUnderWay.
  ///
  /// In fr, this message translates to:
  /// **'en cours'**
  String get logUnderWay;

  /// No description provided for @logMile.
  ///
  /// In fr, this message translates to:
  /// **'{miles} mille'**
  String logMile(String miles);

  /// No description provided for @logMiles.
  ///
  /// In fr, this message translates to:
  /// **'{miles} milles'**
  String logMiles(String miles);

  /// No description provided for @logTowards.
  ///
  /// In fr, this message translates to:
  /// **'vers {place}'**
  String logTowards(String place);

  /// No description provided for @detailNumber.
  ///
  /// In fr, this message translates to:
  /// **'Numéro'**
  String get detailNumber;

  /// No description provided for @detailInfoTitle.
  ///
  /// In fr, this message translates to:
  /// **'Informations'**
  String get detailInfoTitle;

  /// No description provided for @detailMapTitle.
  ///
  /// In fr, this message translates to:
  /// **'Carte'**
  String get detailMapTitle;

  /// No description provided for @backgroundTitle.
  ///
  /// In fr, this message translates to:
  /// **'Fond d\'écran'**
  String get backgroundTitle;

  /// No description provided for @backgroundDefault.
  ///
  /// In fr, this message translates to:
  /// **'Image par défaut : le voilier sur la mer. Vous pouvez la remplacer par votre propre image, dans l\'application et sur le Web.'**
  String get backgroundDefault;

  /// No description provided for @backgroundCustom.
  ///
  /// In fr, this message translates to:
  /// **'Votre image est le fond de l\'application et de l\'Application web, sur ce compte.'**
  String get backgroundCustom;

  /// No description provided for @backgroundFormat.
  ///
  /// In fr, this message translates to:
  /// **'Format : photo JPEG ou PNG, 5 Mo au plus, au moins 600 pixels de large (1000 ou plus conseillés), de préférence en hauteur comme l\'image par défaut (1000 × 2787 pixels). Elle est toujours affichée sur toute la largeur de l\'écran, depuis son haut : le haut de l\'image se voit derrière le bandeau. Sous l\'image, quand l\'écran est plus long qu\'elle, le fond est bleu clair.'**
  String get backgroundFormat;

  /// No description provided for @backgroundChoose.
  ///
  /// In fr, this message translates to:
  /// **'Choisir une image'**
  String get backgroundChoose;

  /// No description provided for @backgroundReplace.
  ///
  /// In fr, this message translates to:
  /// **'Remplacer l\'image'**
  String get backgroundReplace;

  /// No description provided for @backgroundReset.
  ///
  /// In fr, this message translates to:
  /// **'Revenir à l\'image par défaut'**
  String get backgroundReset;

  /// No description provided for @backgroundOffline.
  ///
  /// In fr, this message translates to:
  /// **'Pas de connexion : le fond d\'écran se change quand Internet est disponible.'**
  String get backgroundOffline;

  /// Bouton flèche gauche de l'écran de détail : navigation suivante du même bateau (RG-WEB-13).
  ///
  /// In fr, this message translates to:
  /// **'Suivante'**
  String get detailNext;

  /// Bouton flèche droite de l'écran de détail : navigation précédente du même bateau (RG-WEB-13).
  ///
  /// In fr, this message translates to:
  /// **'Précédente'**
  String get detailPrevious;

  /// No description provided for @detailEdit.
  ///
  /// In fr, this message translates to:
  /// **'Modification'**
  String get detailEdit;

  /// No description provided for @detailEditTitle.
  ///
  /// In fr, this message translates to:
  /// **'Modification de la navigation'**
  String get detailEditTitle;

  /// No description provided for @detailSkipperHint.
  ///
  /// In fr, this message translates to:
  /// **'Laissé vide : vous-même.'**
  String get detailSkipperHint;

  /// No description provided for @detailStart.
  ///
  /// In fr, this message translates to:
  /// **'Début'**
  String get detailStart;

  /// No description provided for @detailEnd.
  ///
  /// In fr, this message translates to:
  /// **'Fin'**
  String get detailEnd;

  /// No description provided for @detailHoursHint.
  ///
  /// In fr, this message translates to:
  /// **'Heures du téléphone. Changer les heures ne change pas votre quota ; les positions en dehors des nouvelles heures sont gardées mais n\'apparaissent plus sur le tracé.'**
  String get detailHoursHint;

  /// No description provided for @detailLaterFields.
  ///
  /// In fr, this message translates to:
  /// **'La destination, le bateau et les heures se modifient une fois la navigation terminée.'**
  String get detailLaterFields;

  /// No description provided for @detailEndBeforeStart.
  ///
  /// In fr, this message translates to:
  /// **'La fin ne peut pas précéder le début.'**
  String get detailEndBeforeStart;

  /// No description provided for @detailSaved.
  ///
  /// In fr, this message translates to:
  /// **'Modifications enregistrées.'**
  String get detailSaved;

  /// No description provided for @detailAddTitle.
  ///
  /// In fr, this message translates to:
  /// **'Ajouter au journal'**
  String get detailAddTitle;

  /// No description provided for @detailAddText.
  ///
  /// In fr, this message translates to:
  /// **'Texte ou information'**
  String get detailAddText;

  /// No description provided for @detailAddPhoto.
  ///
  /// In fr, this message translates to:
  /// **'Ajouter une photo'**
  String get detailAddPhoto;

  /// No description provided for @detailAddVoice.
  ///
  /// In fr, this message translates to:
  /// **'Ajouter une note vocale'**
  String get detailAddVoice;

  /// No description provided for @detailAddHint.
  ///
  /// In fr, this message translates to:
  /// **'L\'ajout prend l\'heure à laquelle vous le faites et se place à la fin du journal.'**
  String get detailAddHint;

  /// No description provided for @detailAdd.
  ///
  /// In fr, this message translates to:
  /// **'Ajouter'**
  String get detailAdd;

  /// No description provided for @detailAdded.
  ///
  /// In fr, this message translates to:
  /// **'Ajout enregistré dans le journal.'**
  String get detailAdded;

  /// No description provided for @detailAddPending.
  ///
  /// In fr, this message translates to:
  /// **'Ajout gardé sur le téléphone, envoyé au retour de la connexion.'**
  String get detailAddPending;

  /// No description provided for @detailDelete.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer la navigation'**
  String get detailDelete;

  /// No description provided for @detailDeleteConfirm.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer cette navigation ? Elle passe dans la corbeille de l\'Application web, d\'où elle se restaure pendant 30 jours ; vos amis n\'y ont plus accès.'**
  String get detailDeleteConfirm;

  /// No description provided for @detailDeleted.
  ///
  /// In fr, this message translates to:
  /// **'Navigation mise dans la corbeille.'**
  String get detailDeleted;

  /// No description provided for @distanceTravelled.
  ///
  /// In fr, this message translates to:
  /// **'Distance parcourue : {distance} milles'**
  String distanceTravelled(String distance);

  /// No description provided for @publicLinkTitle.
  ///
  /// In fr, this message translates to:
  /// **'Lien public'**
  String get publicLinkTitle;

  /// No description provided for @publicLinkHelp.
  ///
  /// In fr, this message translates to:
  /// **'Toute personne qui a ce lien voit cette page sans compte, en lecture seule, sans la liste des amis.'**
  String get publicLinkHelp;

  /// No description provided for @publicLinkSetting.
  ///
  /// In fr, this message translates to:
  /// **'Lien public pour mes nouvelles navigations'**
  String get publicLinkSetting;

  /// No description provided for @publicLinkSettingHelp.
  ///
  /// In fr, this message translates to:
  /// **'Chaque navigation reçoit son propre lien : toute personne qui l\'a voit la page de la navigation sans compte, jusqu\'à trois mois après sa fin. Vous pouvez le désactiver navigation par navigation.'**
  String get publicLinkSettingHelp;

  /// No description provided for @menuAccount.
  ///
  /// In fr, this message translates to:
  /// **'Mon compte'**
  String get menuAccount;

  /// No description provided for @accountEmail.
  ///
  /// In fr, this message translates to:
  /// **'Adresse e-mail :'**
  String get accountEmail;

  /// No description provided for @accountEmailNotVerified.
  ///
  /// In fr, this message translates to:
  /// **'(pas encore confirmée)'**
  String get accountEmailNotVerified;

  /// No description provided for @accountPhoneHint.
  ///
  /// In fr, this message translates to:
  /// **'Au format international, par exemple +33 6 12 34 56 78. Il reçoit la copie des SMS envoyés à vos amis.'**
  String get accountPhoneHint;

  /// No description provided for @accountReceiveSms.
  ///
  /// In fr, this message translates to:
  /// **'Recevoir les SMS des navigations que je suis'**
  String get accountReceiveSms;

  /// No description provided for @accountFollowTitle.
  ///
  /// In fr, this message translates to:
  /// **'Quand je suis une navigation'**
  String get accountFollowTitle;

  /// No description provided for @accountFollowHelp.
  ///
  /// In fr, this message translates to:
  /// **'Ces réglages valent pour tous les navigateurs que vous suivez. Les alertes SOS et les alertes de retard arrivent toujours.'**
  String get accountFollowHelp;

  /// No description provided for @accountEmailsStart.
  ///
  /// In fr, this message translates to:
  /// **'E-mail au début d\'une navigation'**
  String get accountEmailsStart;

  /// No description provided for @settingsBoats.
  ///
  /// In fr, this message translates to:
  /// **'Bateaux'**
  String get settingsBoats;

  /// No description provided for @settingsVoyageSms.
  ///
  /// In fr, this message translates to:
  /// **'Navigation et SMS'**
  String get settingsVoyageSms;

  /// No description provided for @boatsNone.
  ///
  /// In fr, this message translates to:
  /// **'Vous n\'avez pas encore de bateau.'**
  String get boatsNone;

  /// No description provided for @boatAdd.
  ///
  /// In fr, this message translates to:
  /// **'Ajouter un bateau'**
  String get boatAdd;

  /// No description provided for @boatNew.
  ///
  /// In fr, this message translates to:
  /// **'Nouveau bateau'**
  String get boatNew;

  /// No description provided for @boatType.
  ///
  /// In fr, this message translates to:
  /// **'Type'**
  String get boatType;

  /// No description provided for @boatSailboat.
  ///
  /// In fr, this message translates to:
  /// **'Voilier'**
  String get boatSailboat;

  /// No description provided for @boatMotorboat.
  ///
  /// In fr, this message translates to:
  /// **'Bateau à moteur'**
  String get boatMotorboat;

  /// No description provided for @boatLengthFeet.
  ///
  /// In fr, this message translates to:
  /// **'Longueur (pieds)'**
  String get boatLengthFeet;

  /// No description provided for @boatWidthMeters.
  ///
  /// In fr, this message translates to:
  /// **'Largeur (m)'**
  String get boatWidthMeters;

  /// No description provided for @boatAutonomy.
  ///
  /// In fr, this message translates to:
  /// **'Autonomie'**
  String get boatAutonomy;

  /// No description provided for @boatFuel.
  ///
  /// In fr, this message translates to:
  /// **'Capacité en carburant (L)'**
  String get boatFuel;

  /// No description provided for @boatSpeed.
  ///
  /// In fr, this message translates to:
  /// **'Vitesse (nœuds)'**
  String get boatSpeed;

  /// No description provided for @boatDraftMeters.
  ///
  /// In fr, this message translates to:
  /// **'Tirant d\'eau (m)'**
  String get boatDraftMeters;

  /// No description provided for @boatNumberInvalid.
  ///
  /// In fr, this message translates to:
  /// **'Nombre invalide'**
  String get boatNumberInvalid;

  /// No description provided for @boatSaved.
  ///
  /// In fr, this message translates to:
  /// **'Fiche enregistrée.'**
  String get boatSaved;

  /// No description provided for @boatPhoto.
  ///
  /// In fr, this message translates to:
  /// **'Photo du bateau'**
  String get boatPhoto;

  /// No description provided for @boatPhotoChoose.
  ///
  /// In fr, this message translates to:
  /// **'Choisir une photo'**
  String get boatPhotoChoose;

  /// No description provided for @boatPhotoHint.
  ///
  /// In fr, this message translates to:
  /// **'Photo au format JPEG, 5 Mo au plus.'**
  String get boatPhotoHint;

  /// No description provided for @boatDelete.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer le bateau'**
  String get boatDelete;

  /// No description provided for @boatDeleteTitle.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer ce bateau ?'**
  String get boatDeleteTitle;

  /// No description provided for @boatDeleteBody.
  ///
  /// In fr, this message translates to:
  /// **'Le bateau « {nom} » sera supprimé définitivement.'**
  String boatDeleteBody(String nom);

  /// No description provided for @boatDeleteTripsTitle.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer aussi ses navigations ?'**
  String get boatDeleteTripsTitle;

  /// No description provided for @boatDeleteConfirm.
  ///
  /// In fr, this message translates to:
  /// **'Supprimer'**
  String get boatDeleteConfirm;

  /// No description provided for @boatDeleted.
  ///
  /// In fr, this message translates to:
  /// **'Bateau supprimé.'**
  String get boatDeleted;

  /// No description provided for @sosYourName.
  ///
  /// In fr, this message translates to:
  /// **'Votre nom (facultatif)'**
  String get sosYourName;

  /// No description provided for @continueWithoutPassword.
  ///
  /// In fr, this message translates to:
  /// **'Continuer sans compte'**
  String get continueWithoutPassword;

  /// No description provided for @continueWithoutPasswordText.
  ///
  /// In fr, this message translates to:
  /// **'Avertissement bêta, puis compte gardé sur ce téléphone, sans e-mail ni mot de passe.'**
  String get continueWithoutPasswordText;

  /// No description provided for @defaultAccountBanner.
  ///
  /// In fr, this message translates to:
  /// **'Compte sans mot de passe : perdu si vous changez de téléphone.'**
  String get defaultAccountBanner;

  /// No description provided for @protectAccount.
  ///
  /// In fr, this message translates to:
  /// **'Protéger mon compte'**
  String get protectAccount;

  /// No description provided for @signInLink.
  ///
  /// In fr, this message translates to:
  /// **'Se connecter'**
  String get signInLink;

  /// No description provided for @firstLaunchTitle.
  ///
  /// In fr, this message translates to:
  /// **'Bienvenue sur NautiLink'**
  String get firstLaunchTitle;

  /// No description provided for @protectText.
  ///
  /// In fr, this message translates to:
  /// **'Ajoutez un e-mail et un mot de passe, ou votre compte Google ou Apple : c\'est le même compte, vos données restent.'**
  String get protectText;

  /// No description provided for @protectDone.
  ///
  /// In fr, this message translates to:
  /// **'Compte protégé. Confirmez votre adresse avec le lien reçu par e-mail.'**
  String get protectDone;

  /// No description provided for @protectDoneProvider.
  ///
  /// In fr, this message translates to:
  /// **'Compte protégé.'**
  String get protectDoneProvider;

  /// No description provided for @protectEmailTaken.
  ///
  /// In fr, this message translates to:
  /// **'Cette adresse a déjà un compte : un lien lui a été envoyé pour choisir de fusionner les deux comptes.'**
  String get protectEmailTaken;

  /// No description provided for @defaultAccountLabel.
  ///
  /// In fr, this message translates to:
  /// **'Identifiant (à citer à l\'assistance)'**
  String get defaultAccountLabel;

  /// No description provided for @nameRequiredTitle.
  ///
  /// In fr, this message translates to:
  /// **'Votre nom'**
  String get nameRequiredTitle;

  /// No description provided for @nameRequiredText.
  ///
  /// In fr, this message translates to:
  /// **'Vos amis verront ce nom dans les messages envoyés pour vous.'**
  String get nameRequiredText;

  /// No description provided for @phoneOptional.
  ///
  /// In fr, this message translates to:
  /// **'Téléphone (facultatif)'**
  String get phoneOptional;

  /// No description provided for @limitFriends.
  ///
  /// In fr, this message translates to:
  /// **'Un compte sans mot de passe a au plus 2 amis. Protégez votre compte pour en ajouter d\'autres.'**
  String get limitFriends;

  /// No description provided for @subscribeProtect.
  ///
  /// In fr, this message translates to:
  /// **'Protégez d\'abord votre compte pour vous abonner.'**
  String get subscribeProtect;

  /// No description provided for @addFriendOffline.
  ///
  /// In fr, this message translates to:
  /// **'Ajout d\'un ami possible au retour de la connexion.'**
  String get addFriendOffline;

  /// No description provided for @absorbTitle.
  ///
  /// In fr, this message translates to:
  /// **'Compte sans mot de passe de ce téléphone'**
  String get absorbTitle;

  /// No description provided for @absorbText.
  ///
  /// In fr, this message translates to:
  /// **'Ce téléphone portait un compte sans mot de passe, avec des amis ou des navigations. Les ajouter au compte auquel vous venez de vous connecter ? Sinon, il reste sur ce téléphone et vous le retrouverez en vous déconnectant.'**
  String get absorbText;

  /// No description provided for @absorbMerge.
  ///
  /// In fr, this message translates to:
  /// **'Fusionner'**
  String get absorbMerge;

  /// No description provided for @absorbKeep.
  ///
  /// In fr, this message translates to:
  /// **'Garder sur ce téléphone'**
  String get absorbKeep;

  /// No description provided for @deleteAccountDefault.
  ///
  /// In fr, this message translates to:
  /// **'Compte sans mot de passe : la suppression se confirme sans mot de passe.'**
  String get deleteAccountDefault;

  /// No description provided for @limitEmails.
  ///
  /// In fr, this message translates to:
  /// **'Limite de {n} e-mails par jour atteinte : vos amis ne reçoivent plus d\'e-mail de NautiLink pour vous aujourd\'hui.'**
  String limitEmails(int n);

  /// No description provided for @limitEmailsSms.
  ///
  /// In fr, this message translates to:
  /// **'Les SMS partent toujours.'**
  String get limitEmailsSms;

  /// No description provided for @frequencySeconds.
  ///
  /// In fr, this message translates to:
  /// **'{count, plural, =1{1 seconde} other{{count} secondes}}'**
  String frequencySeconds(int count);

  /// No description provided for @positionFrequency.
  ///
  /// In fr, this message translates to:
  /// **'Fréquence des positions'**
  String get positionFrequency;

  /// No description provided for @positionFrequencyHelp.
  ///
  /// In fr, this message translates to:
  /// **'Plus les positions sont rapprochées, plus la polaire des vitesses est précise, mais plus la batterie du téléphone s\'use.'**
  String get positionFrequencyHelp;

  /// No description provided for @engine.
  ///
  /// In fr, this message translates to:
  /// **'Moteur'**
  String get engine;

  /// No description provided for @engineState.
  ///
  /// In fr, this message translates to:
  /// **'Moteur : {state}'**
  String engineState(String state);

  /// No description provided for @engineOn.
  ///
  /// In fr, this message translates to:
  /// **'marche'**
  String get engineOn;

  /// No description provided for @engineOff.
  ///
  /// In fr, this message translates to:
  /// **'arrêt'**
  String get engineOff;

  /// No description provided for @sails.
  ///
  /// In fr, this message translates to:
  /// **'Voilure'**
  String get sails;

  /// No description provided for @sailsState.
  ///
  /// In fr, this message translates to:
  /// **'Voilure : {sails}'**
  String sailsState(String sails);

  /// No description provided for @noSail.
  ///
  /// In fr, this message translates to:
  /// **'aucune voile'**
  String get noSail;

  /// Voilure par défaut proposée quand le bateau n'a aucune voile, séparée par des virgules (RG-BAT-01, TODO-6.67).
  ///
  /// In fr, this message translates to:
  /// **'Grand-voile,Génois,Spinnaker symétrique,Spinnaker asymétrique,Foc'**
  String get defaultSails;

  /// No description provided for @otherSail.
  ///
  /// In fr, this message translates to:
  /// **'Autre voile'**
  String get otherSail;

  /// No description provided for @noSailsInSheet.
  ///
  /// In fr, this message translates to:
  /// **'Ajoutez les voiles du bateau à sa fiche pour les cocher ici.'**
  String get noSailsInSheet;

  /// No description provided for @saveSails.
  ///
  /// In fr, this message translates to:
  /// **'Enregistrer la voilure'**
  String get saveSails;

  /// No description provided for @gust.
  ///
  /// In fr, this message translates to:
  /// **'Rafale'**
  String get gust;

  /// No description provided for @wind.
  ///
  /// In fr, this message translates to:
  /// **'Vent'**
  String get wind;

  /// No description provided for @windState.
  ///
  /// In fr, this message translates to:
  /// **'Vent : {wind}'**
  String windState(String wind);

  /// No description provided for @windValue.
  ///
  /// In fr, this message translates to:
  /// **'{speed} nœuds du {direction}°'**
  String windValue(String speed, String direction);

  /// No description provided for @windForecast.
  ///
  /// In fr, this message translates to:
  /// **'Météo-France'**
  String get windForecast;

  /// No description provided for @windHelp.
  ///
  /// In fr, this message translates to:
  /// **'Vent réel observé à bord. Il remplace celui de Météo-France pour la polaire pendant une heure.'**
  String get windHelp;

  /// No description provided for @windSpeedKnots.
  ///
  /// In fr, this message translates to:
  /// **'Force (nœuds)'**
  String get windSpeedKnots;

  /// No description provided for @windFrom.
  ///
  /// In fr, this message translates to:
  /// **'Vient du (degrés)'**
  String get windFrom;

  /// No description provided for @saveWind.
  ///
  /// In fr, this message translates to:
  /// **'Enregistrer le vent'**
  String get saveWind;

  /// No description provided for @windInvalid.
  ///
  /// In fr, this message translates to:
  /// **'Vent invalide : force de 0 à 100 nœuds, direction de 0 à 359 degrés.'**
  String get windInvalid;

  /// No description provided for @boatSails.
  ///
  /// In fr, this message translates to:
  /// **'Voiles (une par ligne)'**
  String get boatSails;

  /// No description provided for @boatSailsHelp.
  ///
  /// In fr, this message translates to:
  /// **'Elles servent au bouton « Voilure » pendant la navigation et à la polaire des vitesses.'**
  String get boatSailsHelp;

  /// No description provided for @boatPolar.
  ///
  /// In fr, this message translates to:
  /// **'Polaire du bateau'**
  String get boatPolar;

  /// No description provided for @voyagePolar.
  ///
  /// In fr, this message translates to:
  /// **'Polaire de la navigation'**
  String get voyagePolar;

  /// No description provided for @polarKnots.
  ///
  /// In fr, this message translates to:
  /// **'Nœuds'**
  String get polarKnots;

  /// No description provided for @polarPercent.
  ///
  /// In fr, this message translates to:
  /// **'% du vent'**
  String get polarPercent;

  /// No description provided for @polarClassicForces.
  ///
  /// In fr, this message translates to:
  /// **'Forces classiques'**
  String get polarClassicForces;

  /// No description provided for @polarVoyageForces.
  ///
  /// In fr, this message translates to:
  /// **'Forces de la navigation'**
  String get polarVoyageForces;

  /// No description provided for @polarAllSails.
  ///
  /// In fr, this message translates to:
  /// **'Toutes les voilures'**
  String get polarAllSails;

  /// No description provided for @polarNote.
  ///
  /// In fr, this message translates to:
  /// **'Polaire faite avec le vent prévu par Météo-France, sauf vent saisi avec « Vent » ou fichier météo importé, et avec la vitesse sur le fond : le courant compte ; les moments au moteur sont écartés. {count} points.'**
  String polarNote(int count);

  /// No description provided for @polarEmpty.
  ///
  /// In fr, this message translates to:
  /// **'Pas encore assez de points pour la polaire.'**
  String get polarEmpty;

  /// No description provided for @livePolar.
  ///
  /// In fr, this message translates to:
  /// **'Polaire en direct'**
  String get livePolar;

  /// No description provided for @polarInfo.
  ///
  /// In fr, this message translates to:
  /// **'Info'**
  String get polarInfo;

  /// No description provided for @polarAllures.
  ///
  /// In fr, this message translates to:
  /// **'Allures du bateau, d\'après sa polaire : la courbe en pointillé donne la vitesse optimale selon l\'allure, pour la force du vent du moment ; les droites vertes, le meilleur angle de remontée au vent, à bâbord et à tribord ; les droites orange, le meilleur angle de descente : vers la destination quand elle est connue (meilleur VMG vers elle, à bâbord et à tribord), sinon au vent arrière. Ces angles donnent le meilleur VMG (Velocity Made Good), c\'est-à-dire la vitesse de progression réelle vers le vent ou vers la destination. Les performances attendues dépendent de la force du vent : chaque courbe de la polaire correspond à une force. Évitez les angles où la courbe est proche du centre, surtout face au vent : le bateau y avance peu.'**
  String get polarAllures;

  /// No description provided for @replay.
  ///
  /// In fr, this message translates to:
  /// **'Rejouer'**
  String get replay;

  /// No description provided for @replayPolar.
  ///
  /// In fr, this message translates to:
  /// **'Rejouer la polaire'**
  String get replayPolar;

  /// No description provided for @livePolarHelp.
  ///
  /// In fr, this message translates to:
  /// **'La polaire se met à jour toutes les 5 secondes avec le GPS du téléphone, même sans réseau. Les points des 10 dernières minutes pâlissent avec le temps ; le point rouge est le moment présent.'**
  String get livePolarHelp;

  /// No description provided for @replayPolarHelp.
  ///
  /// In fr, this message translates to:
  /// **'« Rejouer » montre comment la polaire s\'est construite.'**
  String get replayPolarHelp;

  /// No description provided for @polarPoints.
  ///
  /// In fr, this message translates to:
  /// **'{count} points.'**
  String polarPoints(int count);

  /// No description provided for @polarUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'Polaire indisponible pour l\'instant : vérifiez la connexion.'**
  String get polarUnavailable;

  /// No description provided for @polarTrueWind.
  ///
  /// In fr, this message translates to:
  /// **'Vent réel'**
  String get polarTrueWind;

  /// No description provided for @polarStarboard.
  ///
  /// In fr, this message translates to:
  /// **'Tribord amures'**
  String get polarStarboard;

  /// No description provided for @polarPort.
  ///
  /// In fr, this message translates to:
  /// **'Bâbord amures'**
  String get polarPort;

  /// No description provided for @polarKnotsShort.
  ///
  /// In fr, this message translates to:
  /// **'nds'**
  String get polarKnotsShort;

  /// No description provided for @pointCloseHauledTight.
  ///
  /// In fr, this message translates to:
  /// **'Près serré'**
  String get pointCloseHauledTight;

  /// No description provided for @pointCloseHauled.
  ///
  /// In fr, this message translates to:
  /// **'Près'**
  String get pointCloseHauled;

  /// No description provided for @pointCloseReach.
  ///
  /// In fr, this message translates to:
  /// **'Bon plein'**
  String get pointCloseReach;

  /// No description provided for @pointBeamReachOpen.
  ///
  /// In fr, this message translates to:
  /// **'Petit largue'**
  String get pointBeamReachOpen;

  /// No description provided for @pointBeam.
  ///
  /// In fr, this message translates to:
  /// **'Vent de travers'**
  String get pointBeam;

  /// No description provided for @pointBroadReach.
  ///
  /// In fr, this message translates to:
  /// **'Grand largue'**
  String get pointBroadReach;

  /// No description provided for @pointRunning.
  ///
  /// In fr, this message translates to:
  /// **'Vent arrière'**
  String get pointRunning;

  /// No description provided for @exportPolar.
  ///
  /// In fr, this message translates to:
  /// **'Polaire'**
  String get exportPolar;

  /// No description provided for @seaStateLine.
  ///
  /// In fr, this message translates to:
  /// **'Mer {state} {height} m'**
  String seaStateLine(String state, String height);

  /// No description provided for @latestWind.
  ///
  /// In fr, this message translates to:
  /// **'{wind} ({cardinal})\n{source} {time}'**
  String latestWind(String wind, String cardinal, String time, String source);

  /// No description provided for @forecastWindLegend.
  ///
  /// In fr, this message translates to:
  /// **'Vent prévu'**
  String get forecastWindLegend;

  /// Rose des vents à 16 directions, de N dans le sens des aiguilles d'une montre, séparées par des virgules (RG-NAV-56).
  ///
  /// In fr, this message translates to:
  /// **'N,NNE,NE,ENE,E,ESE,SE,SSE,S,SSO,SO,OSO,O,ONO,NO,NNO'**
  String get compassPoints;

  /// No description provided for @compassPointsFull.
  ///
  /// In fr, this message translates to:
  /// **'nord,nord-nord-est,nord-est,est-nord-est,est,est-sud-est,sud-est,sud-sud-est,sud,sud-sud-ouest,sud-ouest,ouest-sud-ouest,ouest,ouest-nord-ouest,nord-ouest,nord-nord-ouest'**
  String get compassPointsFull;

  /// No description provided for @latestWindShort.
  ///
  /// In fr, this message translates to:
  /// **'Vent {force} nd, rafales {gusts} nd, {direction}°'**
  String latestWindShort(String force, String gusts, String direction);

  /// No description provided for @latestWindShortNoGusts.
  ///
  /// In fr, this message translates to:
  /// **'Vent {force} nd, {direction}°'**
  String latestWindShortNoGusts(String force, String direction);

  /// Mois abrégés, de janvier à décembre, séparés par des virgules, pour « 17 déc 21:40 » (D-401).
  ///
  /// In fr, this message translates to:
  /// **'janv,févr,mars,avr,mai,juin,juil,août,sept,oct,nov,déc'**
  String get monthsShort;

  /// No description provided for @phoneNetwork.
  ///
  /// In fr, this message translates to:
  /// **'Réseau de mon téléphone'**
  String get phoneNetwork;

  /// No description provided for @phoneNetworkChoose.
  ///
  /// In fr, this message translates to:
  /// **'Choisir mon opérateur'**
  String get phoneNetworkChoose;

  /// No description provided for @phoneNetworkHelpAndroid.
  ///
  /// In fr, this message translates to:
  /// **'Proposé d\'après la carte SIM des SMS. Gardé pour ce téléphone seulement : il sert à la couverture du réseau mobile dans les alertes et sur les cartes.'**
  String get phoneNetworkHelpAndroid;

  /// No description provided for @phoneNetworkHelpIphone.
  ///
  /// In fr, this message translates to:
  /// **'L\'iPhone ne donne pas l\'opérateur aux applications : choisissez-le. Gardé pour ce téléphone seulement : il sert à la couverture du réseau mobile dans les alertes et sur les cartes.'**
  String get phoneNetworkHelpIphone;

  /// No description provided for @networkUnknown.
  ///
  /// In fr, this message translates to:
  /// **'Je ne sais pas'**
  String get networkUnknown;

  /// No description provided for @coverageButton.
  ///
  /// In fr, this message translates to:
  /// **'Couverture'**
  String get coverageButton;

  /// No description provided for @coveragePointNone.
  ///
  /// In fr, this message translates to:
  /// **'Aucune carte de couverture pour ce point.'**
  String get coveragePointNone;

  /// No description provided for @coverageLevelNone.
  ///
  /// In fr, this message translates to:
  /// **'aucune'**
  String get coverageLevelNone;

  /// No description provided for @coverageUseInternet.
  ///
  /// In fr, this message translates to:
  /// **'Internet'**
  String get coverageUseInternet;

  /// No description provided for @coverageUseSms.
  ///
  /// In fr, this message translates to:
  /// **'Appels et SMS'**
  String get coverageUseSms;

  /// No description provided for @mapMyPosition.
  ///
  /// In fr, this message translates to:
  /// **'Ma position'**
  String get mapMyPosition;

  /// No description provided for @mapPositionDenied.
  ///
  /// In fr, this message translates to:
  /// **'Position indisponible : autorisez la localisation.'**
  String get mapPositionDenied;

  /// No description provided for @mapHeadingUnknown.
  ///
  /// In fr, this message translates to:
  /// **'Cap inconnu : il apparaît quand le bateau avance.'**
  String get mapHeadingUnknown;

  /// No description provided for @coverageHide.
  ///
  /// In fr, this message translates to:
  /// **'Masquer la couverture'**
  String get coverageHide;

  /// No description provided for @coverageVeryGood.
  ///
  /// In fr, this message translates to:
  /// **'très bonne couverture'**
  String get coverageVeryGood;

  /// No description provided for @coverageGood.
  ///
  /// In fr, this message translates to:
  /// **'bonne couverture'**
  String get coverageGood;

  /// No description provided for @coverageLimited.
  ///
  /// In fr, this message translates to:
  /// **'couverture limitée'**
  String get coverageLimited;

  /// No description provided for @coverageNone.
  ///
  /// In fr, this message translates to:
  /// **'transparent : zone inconnue de l\'Arcep'**
  String get coverageNone;

  /// No description provided for @coverageHatching.
  ///
  /// In fr, this message translates to:
  /// **'Hachures \\ : Internet · hachures / : appels et SMS · croisées : les deux'**
  String get coverageHatching;

  /// No description provided for @coverageSource.
  ///
  /// In fr, this message translates to:
  /// **'Source : Arcep, Mon réseau mobile, {quarter}'**
  String coverageSource(String quarter);

  /// No description provided for @coverageSourceNoQuarter.
  ///
  /// In fr, this message translates to:
  /// **'Source : Arcep, Mon réseau mobile'**
  String get coverageSourceNoQuarter;

  /// No description provided for @coverageDisclaimer.
  ///
  /// In fr, this message translates to:
  /// **'Carte théorique de l\'Arcep, qui ne garantit rien.'**
  String get coverageDisclaimer;

  /// No description provided for @coverageNoOperator.
  ///
  /// In fr, this message translates to:
  /// **'Réseau de votre téléphone inconnu : couverture d\'Orange affichée. Choisissez le vôtre dans « Paramètres ».'**
  String get coverageNoOperator;

  /// No description provided for @lateSegments.
  ///
  /// In fr, this message translates to:
  /// **'Positions arrivées en retard (pas de réseau ?)'**
  String get lateSegments;

  /// No description provided for @contributeGaps.
  ///
  /// In fr, this message translates to:
  /// **'Contribuer à la carte des trous de réseau'**
  String get contributeGaps;

  /// No description provided for @contributeGapsHelp.
  ///
  /// In fr, this message translates to:
  /// **'Quand c\'est coché, les positions de vos navigations arrivées en retard (pas de réseau) servent à la carte des trous de réseau, sans votre nom : le serveur ne garde que des comptes par case de 100 m. Décoché, elles ne comptent plus.'**
  String get contributeGapsHelp;

  /// No description provided for @networkGapsLegend.
  ///
  /// In fr, this message translates to:
  /// **'Réseau souvent absent (positions des utilisateurs)'**
  String get networkGapsLegend;

  /// No description provided for @sosPositionSms.
  ///
  /// In fr, this message translates to:
  /// **'SOS {boat} : position GPS {position} à {time}'**
  String sosPositionSms(String boat, String position, String time);

  /// No description provided for @sosPositionChosenSms.
  ///
  /// In fr, this message translates to:
  /// **'SOS {boat} : position {position} à {time} (choisie sur la carte)'**
  String sosPositionChosenSms(String boat, String position, String time);

  /// No description provided for @sosPositionChooseOnMap.
  ///
  /// In fr, this message translates to:
  /// **'Choisir la position du SOS sur la carte'**
  String get sosPositionChooseOnMap;

  /// No description provided for @sosPositionSent.
  ///
  /// In fr, this message translates to:
  /// **'Position du SOS envoyée : {position} à {time}.'**
  String sosPositionSent(String position, String time);

  /// No description provided for @positionCauseDenied.
  ///
  /// In fr, this message translates to:
  /// **'Position non envoyée : localisation refusée pour NautiLink.'**
  String get positionCauseDenied;

  /// No description provided for @positionCauseOff.
  ///
  /// In fr, this message translates to:
  /// **'Position non envoyée : localisation du téléphone coupée.'**
  String get positionCauseOff;

  /// No description provided for @positionCauseTimeout.
  ///
  /// In fr, this message translates to:
  /// **'Position non envoyée : délai dépassé, le GPS n\'a pas répondu.'**
  String get positionCauseTimeout;

  /// No description provided for @positionMapTitle.
  ///
  /// In fr, this message translates to:
  /// **'Position sur la carte'**
  String get positionMapTitle;

  /// No description provided for @positionMapHint.
  ///
  /// In fr, this message translates to:
  /// **'Touchez la carte pour placer la position.'**
  String get positionMapHint;

  /// No description provided for @positionChosenOnMap.
  ///
  /// In fr, this message translates to:
  /// **'choisie sur la carte'**
  String get positionChosenOnMap;

  /// No description provided for @myDataTitle.
  ///
  /// In fr, this message translates to:
  /// **'Mes données'**
  String get myDataTitle;

  /// No description provided for @myDataExportJson.
  ///
  /// In fr, this message translates to:
  /// **'Exporter mes données (JSON)'**
  String get myDataExportJson;

  /// No description provided for @myDataExportGpx.
  ///
  /// In fr, this message translates to:
  /// **'Exporter mes traces (GPX)'**
  String get myDataExportGpx;

  /// No description provided for @trashTitle.
  ///
  /// In fr, this message translates to:
  /// **'Corbeille'**
  String get trashTitle;

  /// No description provided for @trashHint.
  ///
  /// In fr, this message translates to:
  /// **'Une navigation supprimée reste ici 30 jours, puis elle est supprimée définitivement. Vos amis n\'y ont plus accès tant qu\'elle est dans la corbeille.'**
  String get trashHint;

  /// No description provided for @trashEmpty.
  ///
  /// In fr, this message translates to:
  /// **'La corbeille est vide.'**
  String get trashEmpty;

  /// No description provided for @trashRestore.
  ///
  /// In fr, this message translates to:
  /// **'Restaurer'**
  String get trashRestore;

  /// No description provided for @trashDeletedOn.
  ///
  /// In fr, this message translates to:
  /// **'Suppression définitive le {date}'**
  String trashDeletedOn(String date);

  /// No description provided for @trashRestored.
  ///
  /// In fr, this message translates to:
  /// **'Navigation restaurée.'**
  String get trashRestored;

  /// No description provided for @forumMenu.
  ///
  /// In fr, this message translates to:
  /// **'Forum'**
  String get forumMenu;

  /// No description provided for @rateMenu.
  ///
  /// In fr, this message translates to:
  /// **'Notez NautiLink'**
  String get rateMenu;

  /// No description provided for @smsServerTitle.
  ///
  /// In fr, this message translates to:
  /// **'SMS envoyés par NautiLink'**
  String get smsServerTitle;

  /// No description provided for @smsServerHint.
  ///
  /// In fr, this message translates to:
  /// **'SMS que votre téléphone n\'a pas envoyés : NautiLink les envoie à sa place, avec l\'abonnement.'**
  String get smsServerHint;

  /// No description provided for @smsServerTypeOverdue.
  ///
  /// In fr, this message translates to:
  /// **'Alerte de retard'**
  String get smsServerTypeOverdue;

  /// No description provided for @smsServerTypeStart.
  ///
  /// In fr, this message translates to:
  /// **'Début'**
  String get smsServerTypeStart;

  /// No description provided for @smsServerTypeEnd.
  ///
  /// In fr, this message translates to:
  /// **'Fin'**
  String get smsServerTypeEnd;

  /// No description provided for @smsServerTypePosition.
  ///
  /// In fr, this message translates to:
  /// **'Position'**
  String get smsServerTypePosition;

  /// No description provided for @smsServerTypeNote.
  ///
  /// In fr, this message translates to:
  /// **'Note'**
  String get smsServerTypeNote;

  /// No description provided for @smsServerTypePhoto.
  ///
  /// In fr, this message translates to:
  /// **'Photo'**
  String get smsServerTypePhoto;

  /// No description provided for @smsServerTypeVoice.
  ///
  /// In fr, this message translates to:
  /// **'Note vocale'**
  String get smsServerTypeVoice;

  /// No description provided for @smsServerTypeIncident.
  ///
  /// In fr, this message translates to:
  /// **'Incident - avarie'**
  String get smsServerTypeIncident;

  /// No description provided for @smsServerDelivered.
  ///
  /// In fr, this message translates to:
  /// **'Reçu'**
  String get smsServerDelivered;

  /// No description provided for @smsServerNotDelivered.
  ///
  /// In fr, this message translates to:
  /// **'Non reçu'**
  String get smsServerNotDelivered;

  /// No description provided for @smsServerPending.
  ///
  /// In fr, this message translates to:
  /// **'À envoyer'**
  String get smsServerPending;

  /// No description provided for @smsServerSent.
  ///
  /// In fr, this message translates to:
  /// **'Envoyé'**
  String get smsServerSent;

  /// No description provided for @smsServerFailed.
  ///
  /// In fr, this message translates to:
  /// **'Échec'**
  String get smsServerFailed;

  /// No description provided for @smsServerLimit.
  ///
  /// In fr, this message translates to:
  /// **'Non envoyé : plafond atteint'**
  String get smsServerLimit;

  /// No description provided for @smsServerNoSubscription.
  ///
  /// In fr, this message translates to:
  /// **'Non envoyé : réservé à l\'abonnement'**
  String get smsServerNoSubscription;

  /// No description provided for @smsServerNotSetUp.
  ///
  /// In fr, this message translates to:
  /// **'Non envoyé : SMS du serveur non réglés'**
  String get smsServerNotSetUp;

  /// No description provided for @accountUnsubscribed.
  ///
  /// In fr, this message translates to:
  /// **'Vous vous êtes désabonné : NautiLink n\'envoie plus d\'e-mails à cette adresse, sauf les alertes SOS, la confirmation d\'adresse et le mot de passe oublié.'**
  String get accountUnsubscribed;

  /// No description provided for @accountResubscribe.
  ///
  /// In fr, this message translates to:
  /// **'Recevoir de nouveau les e-mails de NautiLink'**
  String get accountResubscribe;

  /// No description provided for @distanceNmOne.
  ///
  /// In fr, this message translates to:
  /// **'{distance} mille'**
  String distanceNmOne(String distance);

  /// No description provided for @mapRecenter.
  ///
  /// In fr, this message translates to:
  /// **'Recentrer'**
  String get mapRecenter;

  /// No description provided for @mapCoverage.
  ///
  /// In fr, this message translates to:
  /// **'Couverture du réseau'**
  String get mapCoverage;

  /// No description provided for @allureHeadToWind.
  ///
  /// In fr, this message translates to:
  /// **'Bout au vent'**
  String get allureHeadToWind;

  /// No description provided for @allureCloseHauled.
  ///
  /// In fr, this message translates to:
  /// **'Près'**
  String get allureCloseHauled;

  /// No description provided for @allureCloseReach.
  ///
  /// In fr, this message translates to:
  /// **'Bon plein'**
  String get allureCloseReach;

  /// No description provided for @allureBeamReach.
  ///
  /// In fr, this message translates to:
  /// **'Travers'**
  String get allureBeamReach;

  /// No description provided for @allureBroadReach.
  ///
  /// In fr, this message translates to:
  /// **'Largue'**
  String get allureBroadReach;

  /// No description provided for @allureDeepReach.
  ///
  /// In fr, this message translates to:
  /// **'Grand largue'**
  String get allureDeepReach;

  /// No description provided for @allureRunning.
  ///
  /// In fr, this message translates to:
  /// **'Vent arrière'**
  String get allureRunning;

  /// No description provided for @allureHeadToWindHelp.
  ///
  /// In fr, this message translates to:
  /// **'Le voilier ne peut pas avancer face au vent'**
  String get allureHeadToWindHelp;

  /// No description provided for @allureCloseHauledHelp.
  ///
  /// In fr, this message translates to:
  /// **'Vent venant de l\'avant, voiles bordées'**
  String get allureCloseHauledHelp;

  /// No description provided for @allureCloseReachHelp.
  ///
  /// In fr, this message translates to:
  /// **'Vent légèrement plus ouvert que le près'**
  String get allureCloseReachHelp;

  /// No description provided for @allureBeamReachHelp.
  ///
  /// In fr, this message translates to:
  /// **'Vent venant perpendiculairement au bateau'**
  String get allureBeamReachHelp;

  /// No description provided for @allureBroadReachHelp.
  ///
  /// In fr, this message translates to:
  /// **'Vent venant de l\'arrière sur le côté'**
  String get allureBroadReachHelp;

  /// No description provided for @allureDeepReachHelp.
  ///
  /// In fr, this message translates to:
  /// **'Vent venant largement de l\'arrière'**
  String get allureDeepReachHelp;

  /// No description provided for @allureRunningHelp.
  ///
  /// In fr, this message translates to:
  /// **'Vent venant directement de l\'arrière'**
  String get allureRunningHelp;

  /// No description provided for @allureColumn.
  ///
  /// In fr, this message translates to:
  /// **'Allure'**
  String get allureColumn;

  /// No description provided for @allureAngleColumn.
  ///
  /// In fr, this message translates to:
  /// **'Angle du vent'**
  String get allureAngleColumn;

  /// No description provided for @allureDescriptionColumn.
  ///
  /// In fr, this message translates to:
  /// **'Description'**
  String get allureDescriptionColumn;

  /// No description provided for @instrumentsButton.
  ///
  /// In fr, this message translates to:
  /// **'Instruments'**
  String get instrumentsButton;

  /// No description provided for @instrumentRose.
  ///
  /// In fr, this message translates to:
  /// **'Rose & courbes'**
  String get instrumentRose;

  /// No description provided for @instrumentPrevious.
  ///
  /// In fr, this message translates to:
  /// **'Instrument précédent'**
  String get instrumentPrevious;

  /// No description provided for @instrumentNext.
  ///
  /// In fr, this message translates to:
  /// **'Instrument suivant'**
  String get instrumentNext;

  /// No description provided for @instrumentTangage.
  ///
  /// In fr, this message translates to:
  /// **'Tangage & roulis'**
  String get instrumentTangage;

  /// No description provided for @tangageRoll.
  ///
  /// In fr, this message translates to:
  /// **'Roulis (gîte)'**
  String get tangageRoll;

  /// No description provided for @tangagePitch.
  ///
  /// In fr, this message translates to:
  /// **'Tangage'**
  String get tangagePitch;

  /// No description provided for @tangagePort.
  ///
  /// In fr, this message translates to:
  /// **'bâbord'**
  String get tangagePort;

  /// No description provided for @tangageStarboard.
  ///
  /// In fr, this message translates to:
  /// **'tribord'**
  String get tangageStarboard;

  /// No description provided for @tangageBowUp.
  ///
  /// In fr, this message translates to:
  /// **'avant haut'**
  String get tangageBowUp;

  /// No description provided for @tangageBowDown.
  ///
  /// In fr, this message translates to:
  /// **'avant bas'**
  String get tangageBowDown;

  /// No description provided for @tangageLevel.
  ///
  /// In fr, this message translates to:
  /// **'à plat'**
  String get tangageLevel;

  /// No description provided for @tangageUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'Capteur de mouvement indisponible sur cet appareil.'**
  String get tangageUnavailable;

  /// No description provided for @tangageMax.
  ///
  /// In fr, this message translates to:
  /// **'Gîte maximale récente'**
  String get tangageMax;

  /// No description provided for @tangageLegend.
  ///
  /// In fr, this message translates to:
  /// **'roulis (bleu) et tangage (turquoise) · 2 dernières minutes'**
  String get tangageLegend;

  /// No description provided for @curvesHeading.
  ///
  /// In fr, this message translates to:
  /// **'Cap'**
  String get curvesHeading;

  /// No description provided for @curvesLive.
  ///
  /// In fr, this message translates to:
  /// **'Direct'**
  String get curvesLive;

  /// No description provided for @curvesDegrees.
  ///
  /// In fr, this message translates to:
  /// **'degrés'**
  String get curvesDegrees;

  /// No description provided for @curvesShown.
  ///
  /// In fr, this message translates to:
  /// **'{duree} affichées'**
  String curvesShown(String duree);

  /// No description provided for @curvesShownBefore.
  ///
  /// In fr, this message translates to:
  /// **'{duree} affichées, avant {heure}'**
  String curvesShownBefore(String duree, String heure);

  /// No description provided for @mignonSetting.
  ///
  /// In fr, this message translates to:
  /// **'Mignon'**
  String get mignonSetting;

  /// No description provided for @mignonHint.
  ///
  /// In fr, this message translates to:
  /// **'Un petit personnage se balade sur les écrans ; touchez-le pour voir le suivant.'**
  String get mignonHint;

  /// No description provided for @routeComputing.
  ///
  /// In fr, this message translates to:
  /// **'Calcul de la route à la voile…'**
  String get routeComputing;

  /// No description provided for @routeTitle.
  ///
  /// In fr, this message translates to:
  /// **'Route à la voile'**
  String get routeTitle;

  /// No description provided for @routeTacks.
  ///
  /// In fr, this message translates to:
  /// **'Virements'**
  String get routeTacks;

  /// No description provided for @routePolarBoat.
  ///
  /// In fr, this message translates to:
  /// **'Polaire de ce bateau.'**
  String get routePolarBoat;

  /// No description provided for @routePolarGeneric.
  ///
  /// In fr, this message translates to:
  /// **'Polaire type : pas assez de mesures de ce bateau.'**
  String get routePolarGeneric;

  /// No description provided for @routeWind.
  ///
  /// In fr, this message translates to:
  /// **'Vent prévu'**
  String get routeWind;

  /// No description provided for @routeDepthsWarning.
  ///
  /// In fr, this message translates to:
  /// **'Fonds et dangers non pris en compte.'**
  String get routeDepthsWarning;

  /// No description provided for @routeNoWind.
  ///
  /// In fr, this message translates to:
  /// **'Pas de vent connu : pas de route proposée.'**
  String get routeNoWind;

  /// No description provided for @routeLightWind.
  ///
  /// In fr, this message translates to:
  /// **'Vent trop faible : pas de route proposée.'**
  String get routeLightWind;

  /// No description provided for @routeNoCoast.
  ///
  /// In fr, this message translates to:
  /// **'Côtes inconnues ici : pas de route proposée.'**
  String get routeNoCoast;

  /// No description provided for @routeTooFar.
  ///
  /// In fr, this message translates to:
  /// **'Destination à plus de 30 milles : pas de route proposée.'**
  String get routeTooFar;

  /// No description provided for @routeStartOnLand.
  ///
  /// In fr, this message translates to:
  /// **'Position à terre d\'après la carte : pas de route proposée.'**
  String get routeStartOnLand;

  /// No description provided for @routeEndOnLand.
  ///
  /// In fr, this message translates to:
  /// **'Destination à terre : pas de route proposée.'**
  String get routeEndOnLand;

  /// No description provided for @routeUnreachable.
  ///
  /// In fr, this message translates to:
  /// **'Destination inatteignable sans toucher la côte : pas de route proposée.'**
  String get routeUnreachable;

  /// No description provided for @routeError.
  ///
  /// In fr, this message translates to:
  /// **'Route à la voile indisponible : pas de réseau ou serveur injoignable.'**
  String get routeError;

  /// No description provided for @routeOffline.
  ///
  /// In fr, this message translates to:
  /// **'Hors ligne : route moins sûre, tracée d\'après les images de carte du téléphone.'**
  String get routeOffline;

  /// No description provided for @mapPointAdd.
  ///
  /// In fr, this message translates to:
  /// **'Poser un point au centre de la carte'**
  String get mapPointAdd;

  /// No description provided for @mapPointRemove.
  ///
  /// In fr, this message translates to:
  /// **'Retirer le point'**
  String get mapPointRemove;

  /// No description provided for @instrumentMeteo.
  ///
  /// In fr, this message translates to:
  /// **'Météo'**
  String get instrumentMeteo;

  /// No description provided for @meteoAir.
  ///
  /// In fr, this message translates to:
  /// **'Air'**
  String get meteoAir;

  /// No description provided for @meteoWater.
  ///
  /// In fr, this message translates to:
  /// **'Eau'**
  String get meteoWater;

  /// No description provided for @meteoUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'indisponible'**
  String get meteoUnavailable;

  /// No description provided for @meteoStorm.
  ///
  /// In fr, this message translates to:
  /// **'Tempête'**
  String get meteoStorm;

  /// No description provided for @meteoFair.
  ///
  /// In fr, this message translates to:
  /// **'Beau'**
  String get meteoFair;

  /// No description provided for @meteoStable.
  ///
  /// In fr, this message translates to:
  /// **'Stable'**
  String get meteoStable;

  /// No description provided for @meteoRiseSlow.
  ///
  /// In fr, this message translates to:
  /// **'Hausse lente'**
  String get meteoRiseSlow;

  /// No description provided for @meteoRiseFast.
  ///
  /// In fr, this message translates to:
  /// **'Hausse rapide'**
  String get meteoRiseFast;

  /// No description provided for @meteoFallSlow.
  ///
  /// In fr, this message translates to:
  /// **'Baisse lente'**
  String get meteoFallSlow;

  /// No description provided for @meteoFallFast.
  ///
  /// In fr, this message translates to:
  /// **'Baisse rapide — coup de vent possible'**
  String get meteoFallFast;

  /// No description provided for @meteoPressureUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'Pression indisponible'**
  String get meteoPressureUnavailable;

  /// No description provided for @meteoTrendUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'Tendance indisponible'**
  String get meteoTrendUnavailable;

  /// No description provided for @meteoCurve.
  ///
  /// In fr, this message translates to:
  /// **'Pression sur les 3 dernières heures'**
  String get meteoCurve;

  /// No description provided for @meteoSourceSensor.
  ///
  /// In fr, this message translates to:
  /// **'capteur du téléphone'**
  String get meteoSourceSensor;

  /// No description provided for @meteoSourceWeather.
  ///
  /// In fr, this message translates to:
  /// **'météo'**
  String get meteoSourceWeather;

  /// No description provided for @meteoPer3h.
  ///
  /// In fr, this message translates to:
  /// **'hPa / 3 h'**
  String get meteoPer3h;

  /// No description provided for @meteoWind.
  ///
  /// In fr, this message translates to:
  /// **'Vent'**
  String get meteoWind;

  /// No description provided for @meteoWaves.
  ///
  /// In fr, this message translates to:
  /// **'Vagues'**
  String get meteoWaves;

  /// No description provided for @meteoKnots.
  ///
  /// In fr, this message translates to:
  /// **'nœuds'**
  String get meteoKnots;

  /// No description provided for @meteoGusts.
  ///
  /// In fr, this message translates to:
  /// **'Rafales {speed} nœuds'**
  String meteoGusts(String speed);

  /// No description provided for @meteoGustsUnavailable.
  ///
  /// In fr, this message translates to:
  /// **'Rafales indisponibles'**
  String get meteoGustsUnavailable;

  /// No description provided for @meteoSeaState.
  ///
  /// In fr, this message translates to:
  /// **'Mer {state}'**
  String meteoSeaState(String state);

  /// No description provided for @meteoWindModel.
  ///
  /// In fr, this message translates to:
  /// **'Vent : {model}'**
  String meteoWindModel(String model);

  /// No description provided for @meteoWaveModel.
  ///
  /// In fr, this message translates to:
  /// **'Vagues : {model}'**
  String meteoWaveModel(String model);

  /// No description provided for @meteoForecast.
  ///
  /// In fr, this message translates to:
  /// **'prévision du {time}'**
  String meteoForecast(String time);

  /// No description provided for @meteoReadAgo.
  ///
  /// In fr, this message translates to:
  /// **'Météo relevée il y a {minutes} min.'**
  String meteoReadAgo(int minutes);

  /// No description provided for @meteoWaterNone.
  ///
  /// In fr, this message translates to:
  /// **'Température de l\'eau : aucune source.'**
  String get meteoWaterNone;

  /// No description provided for @meteoAltitude.
  ///
  /// In fr, this message translates to:
  /// **'Altitude GPS'**
  String get meteoAltitude;

  /// No description provided for @meteoSeaLevel.
  ///
  /// In fr, this message translates to:
  /// **'Au niveau de la mer · mesurée : {pression} hPa'**
  String meteoSeaLevel(String pression);

  /// No description provided for @meteoNotCorrected.
  ///
  /// In fr, this message translates to:
  /// **'Pression non corrigée de l\'altitude'**
  String get meteoNotCorrected;

  /// No description provided for @meteoLoading.
  ///
  /// In fr, this message translates to:
  /// **'Chargement de la météo…'**
  String get meteoLoading;

  /// No description provided for @meteoOffline.
  ///
  /// In fr, this message translates to:
  /// **'La météo n\'a pas pu être relevée.'**
  String get meteoOffline;

  /// No description provided for @curvesDiagnostic.
  ///
  /// In fr, this message translates to:
  /// **'Incertitude : position ± {position} m, vitesse ± {vitesse} m/s · Source : {source}'**
  String curvesDiagnostic(String position, String vitesse, String source);

  /// No description provided for @curvesSourcePositions.
  ///
  /// In fr, this message translates to:
  /// **'positions'**
  String get curvesSourcePositions;

  /// No description provided for @compassMention.
  ///
  /// In fr, this message translates to:
  /// **'Compas'**
  String get compassMention;

  /// No description provided for @compassNotAligned.
  ///
  /// In fr, this message translates to:
  /// **'Compas non recalé'**
  String get compassNotAligned;

  /// No description provided for @compassSetting.
  ///
  /// In fr, this message translates to:
  /// **'Cap à la boussole'**
  String get compassSetting;

  /// No description provided for @compassHint.
  ///
  /// In fr, this message translates to:
  /// **'En attendant le GPS, ou à très faible vitesse, le cap vient de la boussole du téléphone. Réglage gardé sur cet appareil.'**
  String get compassHint;

  /// No description provided for @gpsDelayTitle.
  ///
  /// In fr, this message translates to:
  /// **'Positions GPS'**
  String get gpsDelayTitle;

  /// No description provided for @gpsDelayHint.
  ///
  /// In fr, this message translates to:
  /// **'Délai entre deux positions envoyées pendant une navigation. Vaut pour les navigations démarrées ensuite.'**
  String get gpsDelayHint;

  /// No description provided for @gpsCruise.
  ///
  /// In fr, this message translates to:
  /// **'Croisière'**
  String get gpsCruise;

  /// No description provided for @gpsCruiseHint.
  ///
  /// In fr, this message translates to:
  /// **'Économise la batterie'**
  String get gpsCruiseHint;

  /// No description provided for @gpsNormal.
  ///
  /// In fr, this message translates to:
  /// **'Normal'**
  String get gpsNormal;

  /// No description provided for @gpsNormalHint.
  ///
  /// In fr, this message translates to:
  /// **'Réglage habituel'**
  String get gpsNormalHint;

  /// No description provided for @gpsRace.
  ///
  /// In fr, this message translates to:
  /// **'Régate'**
  String get gpsRace;

  /// No description provided for @gpsRaceHint.
  ///
  /// In fr, this message translates to:
  /// **'Trace précise, batterie sollicitée'**
  String get gpsRaceHint;

  /// No description provided for @gpsCustom.
  ///
  /// In fr, this message translates to:
  /// **'Personnalisé'**
  String get gpsCustom;

  /// No description provided for @gpsCustomHint.
  ///
  /// In fr, this message translates to:
  /// **'Votre choix'**
  String get gpsCustomHint;

  /// No description provided for @gpsBatteryWarning.
  ///
  /// In fr, this message translates to:
  /// **'Sous 1 minute, la batterie se vide beaucoup plus vite et l\'envoi consomme plus de données mobiles.'**
  String get gpsBatteryWarning;
}

class _AppLocalizationsDelegate
    extends LocalizationsDelegate<AppLocalizations> {
  const _AppLocalizationsDelegate();

  @override
  Future<AppLocalizations> load(Locale locale) {
    return SynchronousFuture<AppLocalizations>(lookupAppLocalizations(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['de', 'en', 'es', 'fr', 'it'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppLocalizationsDelegate old) => false;
}

AppLocalizations lookupAppLocalizations(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'de':
      return AppLocalizationsDe();
    case 'en':
      return AppLocalizationsEn();
    case 'es':
      return AppLocalizationsEs();
    case 'fr':
      return AppLocalizationsFr();
    case 'it':
      return AppLocalizationsIt();
  }

  throw FlutterError(
    'AppLocalizations.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
