// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for French (`fr`).
class AppLocalizationsFr extends AppLocalizations {
  AppLocalizationsFr([String locale = 'fr']) : super(locale);

  @override
  String get appTitle => 'NautiLink';

  @override
  String get demoBanner =>
      'Version bêta · Démonstration : rien n\'est réellement envoyé';

  @override
  String get sponsorText => 'Sponsorisée par la SRT';

  @override
  String get sponsorLogoLabel => 'Guidon de la SRT';

  @override
  String get rightsReserved => 'Tous droits réservés';

  @override
  String buildInfo(String version, String build, String commit) {
    return 'V$version · build $build · commit $commit';
  }

  @override
  String get buildLocal => 'version locale';

  @override
  String buildCommit(String commit) {
    return 'Commit $commit';
  }

  @override
  String get footerSiteLink => 'Site de NautiLink';

  @override
  String get sosButton => 'SOS - Mayday';

  @override
  String get panButton => 'PAN - Incident';

  @override
  String get cancel => 'Annuler';

  @override
  String get close => 'Fermer';

  @override
  String get ok => 'OK';

  @override
  String get continueLabel => 'Continuer';

  @override
  String get save => 'Enregistrer';

  @override
  String get back => 'Retour';

  @override
  String get noVoyageInProgress => 'Aucune navigation en cours.';

  @override
  String get logbook => 'Journal de bord';

  @override
  String get voyageParams => 'Paramètres navigation';

  @override
  String get voyageParamsSaved =>
      'Paramètres de la navigation enregistrés et inscrits au journal de bord.';

  @override
  String get voyageParamsPending =>
      'Paramètres de la navigation gardés sur le téléphone, envoyés au retour de la connexion.';

  @override
  String distanceNm(String distance) {
    return '$distance milles';
  }

  @override
  String get chooseTitle => 'NautiLink · démonstration';

  @override
  String get chooseQuestion => 'Que voulez-vous essayer ?';

  @override
  String get chooseNavigatorTitle => 'Le navigateur à bord';

  @override
  String get chooseNavigatorText =>
      'L\'application mobile : démarrer une navigation, envoyer sa position, noter, déclencher un SOS.';

  @override
  String get chooseFollowerTitle => 'L\'ami, sur l\'Application web';

  @override
  String get chooseFollowerText =>
      'Le tableau de bord : navigations en cours et passées, carte du tracé, journal de bord.';

  @override
  String get warningTitle => 'Avertissement';

  @override
  String get warningHeading => 'Version bêta et responsabilité';

  @override
  String get warningSection1Title => '1. Version bêta';

  @override
  String get warningSection1Body =>
      'NautiLink est actuellement proposé en version bêta, c\'est-à-dire en phase de test. Ses fonctions (suivi de position, envoi de SMS et d\'e-mails, alertes SOS, journal de bord) peuvent présenter des erreurs, des retards ou des interruptions, liés notamment à la couverture du réseau mobile, à l\'accès à Internet, à la réception GPS, à l\'état ou aux réglages du téléphone. La continuité et l\'exactitude du service ne sont pas garanties pendant cette phase.';

  @override
  String get warningSection2Title =>
      '2. NautiLink n\'est pas un équipement de sécurité';

  @override
  String get warningSection2Body =>
      'NautiLink n\'est pas un équipement de sécurité au sens de la réglementation maritime. Il ne remplace ni le matériel d\'armement et de sécurité obligatoire (radio VHF, moyens de signalisation, balise de détresse, etc.), ni les procédures officielles d\'alerte. En cas de détresse, alertez d\'abord les secours par le canal 16 de la VHF, le 196 ou le 112. Une alerte transmise par NautiLink, ou son absence de transmission, ne peut pas être considérée comme une alerte des secours.';

  @override
  String get warningSection3Title => '3. Responsabilité du chef de bord';

  @override
  String get warningSection3Body =>
      'Le chef de bord reste seul responsable de la conduite du navire, de la sécurité des personnes embarquées, de la préparation de la sortie et du respect de la réglementation en vigueur.';

  @override
  String get warningSection4Title => '4. Limitation de responsabilité';

  @override
  String get warningSection4Body =>
      'Dans toute la mesure permise par la loi, l\'éditeur de NautiLink ne saurait être tenu responsable des dommages indirects résultant d\'un dysfonctionnement, d\'une interruption ou d\'une indisponibilité du service, ni d\'une utilisation de l\'application non conforme à sa destination ou au présent avertissement.\n\nCette limitation ne s\'applique pas aux dommages corporels, ni en cas de faute lourde ou intentionnelle de l\'éditeur. Elle ne prive pas l\'utilisateur ayant la qualité de consommateur des droits que lui reconnaît la loi, notamment le Code de la consommation, auquel il ne peut être dérogé.';

  @override
  String get warningAccept => 'J\'ai lu et j\'accepte cet avertissement';

  @override
  String get menuContacts => 'Mes amis';

  @override
  String get menuSettings => 'Paramètres';

  @override
  String get menuQuota => 'Offre et abonnement';

  @override
  String get menuDashboard => 'Tableau de bord (Web)';

  @override
  String get homeFreeVersion => 'Version gratuite';

  @override
  String get homeSubscriberVersion => 'Version abonné';

  @override
  String get startVoyage => 'Démarrer navigation';

  @override
  String get resumeVoyage => 'Reprendre la dernière navigation';

  @override
  String get savedVoyages => 'Navigations enregistrées';

  @override
  String get relaunchVoyage => 'Reprendre';

  @override
  String get logNav => 'Log de nav';

  @override
  String get homeDistressHint =>
      'En cas de détresse, alertez d\'abord par le canal 16 de la VHF ou le 196.';

  @override
  String get homeSecurityMemo => 'Mémo sécurité en mer';

  @override
  String get firstVoyageTitle => 'Avant votre première navigation';

  @override
  String get firstVoyageText =>
      'NautiLink est en version bêta et n\'est pas un équipement de sécurité. En cas de détresse, alertez d\'abord les secours par le canal 16 de la VHF ou le 196.';

  @override
  String get understood => 'J\'ai compris';

  @override
  String get defaultFrequency => 'Fréquence par défaut';

  @override
  String get sosAlwaysSent =>
      'Les SMS SOS partent toujours, quels que soient ces réglages.';

  @override
  String get smsEnabled => 'SMS activés';

  @override
  String get quotaHeading => 'Navigation gratuite, sans limite de temps';

  @override
  String get subscriptionTitle => 'Abonnement';

  @override
  String get subscriptionText =>
      '15 € pour 10 ans, sans renouvellement automatique : photos et notes vocales gardées sans limite, et SMS envoyés par NautiLink quand votre téléphone ne l\'a pas fait (SOS, alerte de retard, début, fin).';

  @override
  String get freeOfferText =>
      'Photos et notes vocales : gardées au moins 7 jours, puis les plus anciennes peuvent être effacées du serveur si la place manque. NautiLink n\'envoie aucun SMS depuis son serveur, même pour un SOS : il part par e-mail, par notification et par les SMS de votre téléphone.';

  @override
  String get mediaErased =>
      'Fichier effacé du serveur : plus de 7 jours, version gratuite.';

  @override
  String get subscriptionMore => 'En savoir plus sur l\'abonnement';

  @override
  String get menuSosHistory => 'Alertes SOS';

  @override
  String get menuAssistance => 'Assistance';

  @override
  String get menuCoverage => 'Couverture réseau';

  @override
  String get contactAdd => 'Ajouter un contact';

  @override
  String get contactName => 'Nom';

  @override
  String get contactPhone => 'Téléphone';

  @override
  String get contactEmail => 'E-mail';

  @override
  String get contactPhoneOrEmail =>
      'Indiquez un numéro de téléphone ou une adresse e-mail.';

  @override
  String get contactSave => 'Enregistrer';

  @override
  String get contactDelete => 'Supprimer le contact';

  @override
  String contactDeleteConfirm(String name) {
    return 'Supprimer $name de vos contacts ? Ses accès à vos navigations sont retirés.';
  }

  @override
  String get contactPending =>
      'Modification gardée sur le téléphone, envoyée au retour de la connexion';

  @override
  String get contactsOffline =>
      'Hors connexion : liste gardée sur le téléphone, utilisable pour le SOS ; vos modifications partiront au retour de la connexion.';

  @override
  String contactRefused(String message) {
    return 'Modification refusée par le serveur : $message';
  }

  @override
  String get followerNeedsVerifiedEmail =>
      'Confirmez votre adresse e-mail pour inviter vos amis à suivre vos navigations.';

  @override
  String get scopeTitle => 'Ce que l\'ami voit';

  @override
  String get scopeNavigator =>
      'Toutes mes navigations (présentes et futures, historique compris)';

  @override
  String get scopeVoyage => 'Une seule navigation';

  @override
  String get scopeChooseVoyage => 'Navigation';

  @override
  String get scopeNoVoyage => 'Aucune navigation à partager pour l\'instant.';

  @override
  String get scopeChange => 'Changer le périmètre';

  @override
  String get invitationNone => 'Pas encore invité';

  @override
  String get invitationSent => 'Invitation envoyée, pas encore acceptée';

  @override
  String get invitationNotSent => 'Invitation non envoyée';

  @override
  String get invitationAccepted => 'Invitation acceptée';

  @override
  String get invitationCancelled => 'Invitation annulée';

  @override
  String get invitationExpired =>
      'Invitation expirée : valable un mois, elle n\'a pas été acceptée';

  @override
  String get invitationResend => 'Renvoyer l\'invitation';

  @override
  String get invitationResendOffline =>
      'Renvoi de l\'invitation impossible hors connexion.';

  @override
  String get inviteByEmail => 'Inviter par e-mail';

  @override
  String get inviteByPhone => 'Inviter par téléphone';

  @override
  String invitationEmailSent(String email) {
    return 'Invitation envoyée par e-mail à $email, avec copie à votre adresse.';
  }

  @override
  String get invitationLink => 'Lien d\'invitation à transmettre';

  @override
  String get invitationLinkHint =>
      'Ce lien mène à la connexion ou à la création d\'un compte NautiLink ; ce n\'est jamais un accès public.';

  @override
  String get invitationSendSms => 'Envoyer par SMS';

  @override
  String get invitationCopyLink => 'Copier le lien';

  @override
  String get linkCopied => 'Lien copié.';

  @override
  String get invitationCancel => 'Annuler l\'invitation';

  @override
  String get followerRemove => 'Retirer l\'ami de toutes mes navigations';

  @override
  String followerRemoveConfirm(String name) {
    return 'Retirer $name de toutes vos navigations, présentes et futures ? L\'effet est immédiat.';
  }

  @override
  String get smsInviteOffline =>
      'Invitation par SMS impossible hors connexion : le lien vient du serveur.';

  @override
  String get settingsSynced =>
      'Réglages synchronisés avec le Web ; hors connexion, la modification part au retour.';

  @override
  String get settingsIphone =>
      'Sur iPhone, les SMS s\'ouvrent préremplis et vous appuyez sur « Envoyer ».';

  @override
  String get sosHistoryEmpty => 'Aucune alerte SOS.';

  @override
  String sosHistoryOffline(String date) {
    return 'Hors connexion : alertes de ce téléphone et dernier historique reçu le $date.';
  }

  @override
  String sosAlertTitle(String date) {
    return 'SOS · $date';
  }

  @override
  String get sosAlertPending =>
      'Alerte encore sur le téléphone, envoyée au retour de la connexion';

  @override
  String get sosPositionLast => 'Dernière position connue';

  @override
  String get sosPositionNone => 'Aucune position';

  @override
  String get sosSmsPending => 'en attente';

  @override
  String get sosHistorySmsAccepted => 'accepté pour envoi';

  @override
  String get sosSmsDelivered => 'livraison confirmée';

  @override
  String get sosSmsFailed => 'échec';

  @override
  String sosEmailsSent(String count) {
    return 'E-mail envoyé à $count adresse(s)';
  }

  @override
  String sosHistoryProblem(String text) {
    return 'Problème : $text';
  }

  @override
  String get assistanceWrite => 'Écrire à l\'équipe NautiLink';

  @override
  String get assistanceWriteHint => 'Par e-mail : contact@nautilink.org';

  @override
  String get assistanceOffline =>
      'Contact de l\'équipe impossible sans Internet.';

  @override
  String get assistanceWarning => 'Avertissement bêta';

  @override
  String get assistanceMemoHint => 'Canal 16 de la VHF, 196';

  @override
  String get subscribe => 'Souscrire l\'abonnement';

  @override
  String get subscribeNotYet =>
      'L\'achat de l\'abonnement par Google Play ou par l\'App Store n\'est pas encore ouvert dans l\'application.';

  @override
  String get subscribeOffline => 'Souscription impossible sans Internet.';

  @override
  String get boat => 'Bateau';

  @override
  String get destinationOptional => 'Destination (facultative)';

  @override
  String get destinationHint => 'Adresse ou lieu';

  @override
  String get personsOnBoard => 'Personnes à bord';

  @override
  String get onePersonLess => 'Une personne de moins';

  @override
  String get onePersonMore => 'Une personne de plus';

  @override
  String get autoFrequency => 'Fréquence d\'envoi automatique';

  @override
  String get alertedPersons => 'Personnes alertées';

  @override
  String get addPerson => 'Ajouter une personne';

  @override
  String get voyageSettings => 'Paramètres de cette navigation';

  @override
  String get noSosChecked =>
      'Aucun ami coché : personne ne recevra vos SMS SOS.';

  @override
  String get sendStart => 'Début de navigation';

  @override
  String get addPersonText =>
      'La personne rejoint vos amis et sera alertée pendant cette navigation.';

  @override
  String get name => 'Nom';

  @override
  String get phone => 'Téléphone';

  @override
  String get email => 'E-mail';

  @override
  String get emailOrName => 'E-mail ou nom';

  @override
  String get phoneNeededForSos =>
      'Un numéro de téléphone est nécessaire pour recevoir les SMS SOS.';

  @override
  String get add => 'Ajouter';

  @override
  String get smsPrefilled => 'SMS prérempli pour vos amis';

  @override
  String get smsDisabled => 'SMS désactivés';

  @override
  String get serverSent => 'Serveur : envoyé';

  @override
  String get nothingReallySent =>
      '(démonstration : rien n\'est réellement envoyé)';

  @override
  String get voyageEnded => 'Navigation terminée ?';

  @override
  String get stationaryText =>
      'Vous ne vous êtes pas éloigné de plus de 10 mètres depuis 2 heures.';

  @override
  String get endVoyage => 'Terminer la navigation';

  @override
  String get realEndQuestion =>
      'À quelle heure la navigation s\'est-elle réellement terminée ?';

  @override
  String get changeTime => 'Modifier l\'heure';

  @override
  String get alwaysTitle => 'Prévenir si l\'application est fermée';

  @override
  String get alwaysExplain =>
      'Pour vous prévenir si NautiLink est fermée pendant une navigation, l\'iPhone va vous demander d\'autoriser la localisation « Toujours ».';

  @override
  String get resumeNotifTitle => 'NautiLink';

  @override
  String get resumeNotifText =>
      'Navigation en cours : rouvrez NautiLink pour continuer à envoyer vos positions.';

  @override
  String get alwaysRefused =>
      'Localisation « Toujours » non autorisée : NautiLink ne pourra pas vous prévenir si elle est fermée pendant une navigation.';

  @override
  String get openPhoneSettings => 'Ouvrir les réglages';

  @override
  String batteryAlarmTitle(int n) {
    return 'Batterie à $n %';
  }

  @override
  String get batteryAlarmText =>
      'Ce mode lit le GPS très souvent et consomme beaucoup de batterie. Quittez-le et restez sur l\'écran de navigation.';

  @override
  String get batteryAlarmLeave => 'Quitter cet écran';

  @override
  String get batteryAlarmStay => 'Rester';

  @override
  String get endVoyageQuestion => 'Terminer la navigation ?';

  @override
  String get end => 'Terminer';

  @override
  String get validateSend => 'Valider l\'envoi';

  @override
  String get demoMenu => 'Démonstration';

  @override
  String get demoStationary => 'Démo : simuler 2 h sans bouger';

  @override
  String get sinceStart => 'Depuis le début';

  @override
  String get sendPosition => 'Envoyer position';

  @override
  String get positionButton => 'Position';

  @override
  String get mapButton => 'Carte';

  @override
  String get mapWaitingPosition => 'En attente de la position…';

  @override
  String get speedCourseButton => 'Vitesse & cap';

  @override
  String get speedLabel => 'Vitesse';

  @override
  String get courseLabel => 'Route';

  @override
  String get rawGpsLabel => 'GPS brut';

  @override
  String get knotsUnit => 'nœuds';

  @override
  String get speedUnitSetting => 'Unité de vitesse';

  @override
  String get speedUnitHint =>
      'Pour l’écran « Vitesse & cap » ; gardée sur ce téléphone.';

  @override
  String get mapCacheSetting => 'Cache des cartes';

  @override
  String get mapCacheHint =>
      'Fonds de carte gardés sur ce téléphone, même sans réseau ; au démarrage, ceux à 15 milles autour de vous sont téléchargés ou mis à jour. Taille maximale appliquée au prochain démarrage.';

  @override
  String mapCacheSize(int n) {
    return '$n Mo';
  }

  @override
  String get courseLastMinutes => 'Cap des 10 dernières minutes';

  @override
  String get fullScreenOpen => 'Afficher en pleine page';

  @override
  String get fullScreenClose => 'Revenir à la vitesse et à la route';

  @override
  String get nightMode => 'Mode nuit';

  @override
  String get dayMode => 'Mode jour';

  @override
  String get backToMessages => 'Retour';

  @override
  String get positionSent => 'Position envoyée';

  @override
  String get noteButton => 'Note';

  @override
  String get noteTitle => 'Note';

  @override
  String get noteHint => 'Votre note';

  @override
  String get noteSent => 'Note envoyée';

  @override
  String get incidentHint => 'Décrivez l\'incident ou l\'avarie (facultatif)';

  @override
  String get incidentAttachment => 'Pièce jointe (facultative)';

  @override
  String get attachmentNone => 'Aucune';

  @override
  String get attachmentPhoto => 'Photo';

  @override
  String get attachmentVoice => 'Note vocale';

  @override
  String get incidentSent => 'Incident - avarie envoyé';

  @override
  String get photoButton => 'Photo';

  @override
  String get photoTake => 'Prendre une photo';

  @override
  String get photoChoose => 'Choisir dans mes photos';

  @override
  String get photoSent => 'Photo envoyée';

  @override
  String get voiceButton => 'Vocal';

  @override
  String get voiceSent => 'Note vocale envoyée';

  @override
  String get recording => 'Enregistrement en cours';

  @override
  String get recordingHint =>
      '1 minute au plus. Votre voix est envoyée telle quelle, sans transcription.';

  @override
  String get stopAndSend => 'Arrêter et envoyer';

  @override
  String get photo => 'Photo';

  @override
  String samplePhoto(String time) {
    return '$time · photo d\'exemple';
  }

  @override
  String get listenVoice => 'Écoute de la note vocale';

  @override
  String get recordingDefault => 'Enregistrement';

  @override
  String noSoundRecorded(String recording) {
    return '$recording\nDémonstration : aucun son n\'est enregistré.';
  }

  @override
  String get sosQuestion => 'Envoyer un SOS - Mayday ?';

  @override
  String get sosConfirmText =>
      'Vos amis recevront votre position et la fiche du bateau. Alertez aussi les secours : canal 16 de la VHF ou 196.';

  @override
  String get sosProblem => 'Problème rencontré (facultatif)';

  @override
  String get sosProblemHint => 'Voie d\'eau, avarie moteur, blessé…';

  @override
  String sosProblemTemplate(String boat) {
    return 'Détresse sur $boat : ';
  }

  @override
  String incidentTemplate(String boat) {
    return 'Avarie sur $boat : ';
  }

  @override
  String sosSmsProcedure(String name, String phone) {
    return 'Appelez d\'abord $name au $phone, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS).';
  }

  @override
  String sosSmsProcedureNoPhone(String name) {
    return 'Appelez d\'abord $name, puis, sans réponse, prévenez les secours : canal 16 de la VHF ou 196 (CROSS).';
  }

  @override
  String get sosConfirm => 'Confirmer le SOS';

  @override
  String get sosAfterTitle => 'Que faire maintenant';

  @override
  String get sosAfterIntro =>
      'Votre SOS est parti vers vos amis. Il ne remplace pas les secours.';

  @override
  String get sosAfterStep1 =>
      'Alertez les secours maintenant : VHF canal 16 (ou bouton de détresse ASN de la VHF), ou téléphone 196 (CROSS), 112 si le 196 ne répond pas.';

  @override
  String sosAfterStep2(String boat) {
    return 'À la VHF : « MAYDAY MAYDAY MAYDAY », ici $boat (3 fois), votre position, ce qui se passe, nombre de personnes à bord, aide demandée. Répétez sans réponse.';
  }

  @override
  String get sosAfterStep3 =>
      'Déclenchez la balise de détresse (EPIRB ou PLB) si vous en avez une.';

  @override
  String get sosAfterStep4 =>
      'Gilets pour tous ; restez avec le bateau tant qu\'il flotte ; préparez radeau et feux (fumigène orange de jour, feu rouge à main la nuit).';

  @override
  String get sosAfterStep5 =>
      'Gardez le téléphone allumé et la VHF en veille sur le canal 16.';

  @override
  String get sosAfterUnknownBoat => 'le nom de votre bateau';

  @override
  String get sosAlert => 'Alerte SOS';

  @override
  String get sosNoSmsSent =>
      'Démonstration : aucun SMS n\'est réellement parti.';

  @override
  String sosSmsAccepted(String phone) {
    return 'SMS SOS accepté pour envoi · $phone';
  }

  @override
  String get sosCopyNavigator => 'Copie au navigateur';

  @override
  String get sosCopyNavigatorDetail =>
      'SMS et e-mail en copie (RG-SMS-08, RG-NOT-03)';

  @override
  String get sosServer => 'Serveur';

  @override
  String get sosServerDetail => 'Alerte reçue · e-mail aux amis';

  @override
  String get dashboard => 'Tableau de bord';

  @override
  String get filterAll => 'Toutes';

  @override
  String get filterNavigator => 'Comme navigateur';

  @override
  String get filterFollower => 'Mes amis en mer';

  @override
  String get inProgress => 'En cours';

  @override
  String get history => 'Historique';

  @override
  String get live => 'En direct';

  @override
  String voyageCardFollowed(String navigator) {
    return ' · suivie ($navigator)';
  }

  @override
  String get infoDeparture => 'Départ';

  @override
  String get infoDeparturePlace => 'Lieu de départ';

  @override
  String get infoWeatherStart => 'Météo au départ';

  @override
  String get infoArrival => 'Arrivée';

  @override
  String get infoArrivalPlace => 'Lieu d\'arrivée';

  @override
  String get infoWeatherEnd => 'Météo à l\'arrivée';

  @override
  String get infoDestination => 'Destination';

  @override
  String get infoDuration => 'Durée';

  @override
  String get infoDistance => 'Distance';

  @override
  String get infoNavigator => 'Navigateur';

  @override
  String get rename => 'Renommer';

  @override
  String get renameVoyage => 'Renommer la navigation';

  @override
  String get exportPdf => 'Exporter en PDF';

  @override
  String get exportPdfSoon => 'Export PDF : disponible dans la version réelle.';

  @override
  String get me => 'Moi';

  @override
  String get eventStart => 'Début de navigation';

  @override
  String get eventWeather => 'Météo';

  @override
  String weatherLogWind(String force, String gusts, String direction) {
    return 'Vent $force nœuds, rafales $gusts nœuds, $direction°';
  }

  @override
  String weatherLogWindNoGusts(String force, String direction) {
    return 'Vent $force nœuds, $direction°';
  }

  @override
  String get eventAutoPosition => 'Position automatique';

  @override
  String get eventManualPosition => 'Position envoyée';

  @override
  String get eventNote => 'Note';

  @override
  String get eventPhoto => 'Photo';

  @override
  String get eventVoice => 'Note vocale';

  @override
  String get eventIncident => 'Incident - avarie';

  @override
  String get eventSos => 'Alerte SOS';

  @override
  String get eventEnd => 'Fin de navigation';

  @override
  String eventFrequency(String frequency) {
    return 'Fréquence : $frequency';
  }

  @override
  String frequencyMinutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count minutes',
      one: '1 minute',
    );
    return '$_temp0';
  }

  @override
  String frequencyHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count heures',
      one: '1 heure',
    );
    return '$_temp0';
  }

  @override
  String frequencyDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count jours',
      one: '1 jour',
    );
    return '$_temp0';
  }

  @override
  String durationHoursMinutes(int hours, String minutes) {
    return '$hours h $minutes min';
  }

  @override
  String dateTime(String date, String time) {
    return '$date, $time';
  }

  @override
  String nearPlace(String distance, String place) {
    return 'à $distance milles de $place';
  }

  @override
  String get smsTypeStart => 'Début de navigation';

  @override
  String get smsTypeAutoPosition => 'Positions automatiques';

  @override
  String get smsTypeManualPosition => 'Positions manuelles';

  @override
  String get smsTypeNote => 'Notes écrites';

  @override
  String get smsTypePhoto => 'Photos';

  @override
  String get smsTypeVoice => 'Notes vocales';

  @override
  String get smsTypeIncident => 'Incidents - avaries';

  @override
  String get smsTypeEnd => 'Fin de navigation';

  @override
  String sosSmsBoat(
    String name,
    String type,
    String length,
    String registration,
  ) {
    return 'SOS $name, $type, $length, $registration.';
  }

  @override
  String sosSmsBoatSize(
    String name,
    String type,
    String length,
    String width,
    String registration,
  ) {
    return 'SOS $name, $type, longueur $length, largeur $width, $registration.';
  }

  @override
  String get unitFeet => 'pieds';

  @override
  String sosSmsPersons(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count personnes à bord.',
      one: '1 personne à bord.',
    );
    return '$_temp0';
  }

  @override
  String sosSmsProblem(String problem) {
    return 'Problème : $problem.';
  }

  @override
  String sosSmsChief(String name) {
    return 'Chef de bord : $name.';
  }

  @override
  String sosSmsPosition(String position, String time) {
    return 'Position $position à $time.';
  }

  @override
  String get betaBanner => 'Version bêta';

  @override
  String offlineSince(String date) {
    return 'Hors connexion · données du $date';
  }

  @override
  String get loginTitle => 'Connexion';

  @override
  String get loginButton => 'Se connecter';

  @override
  String get password => 'Mot de passe';

  @override
  String get passwordMin => '8 caractères au moins';

  @override
  String get forgotPassword => 'Mot de passe oublié ?';

  @override
  String get forgotGoogleReminder =>
      'Compte créé avec Google ou Apple ? Il n\'a pas de mot de passe tant que vous n\'en avez pas choisi un avec « Mot de passe oublié ? ».';

  @override
  String get createAccount => 'Créer un compte';

  @override
  String get createAccountTitle => 'Création du compte';

  @override
  String get createAccountButton => 'Créer mon compte';

  @override
  String get continueGoogle => 'Continuer avec Google';

  @override
  String get continueApple => 'Continuer avec Apple';

  @override
  String get providerUnavailable =>
      'Connexion par Google ou Apple : pas encore disponible.';

  @override
  String loginProviderFailed(String fournisseur, String raison) {
    return 'La connexion par $fournisseur n\'a pas abouti ($raison).';
  }

  @override
  String get loginOffline => 'Connexion impossible sans Internet.';

  @override
  String serverBusy(String duree) {
    return 'Serveur très chargé, nouvel essai dans $duree.';
  }

  @override
  String get sessionExpired => 'Votre session a expiré : reconnectez-vous.';

  @override
  String get errorGeneric => 'Le serveur n\'a pas pu traiter la demande.';

  @override
  String get fieldRequired => 'Champ obligatoire';

  @override
  String get forgotTitle => 'Mot de passe oublié';

  @override
  String get forgotText =>
      'Indiquez l\'adresse e-mail de votre compte : vous recevrez un lien, valable 1 heure, pour choisir un nouveau mot de passe.';

  @override
  String get forgotSend => 'Recevoir le lien';

  @override
  String get forgotSent =>
      'Si un compte existe pour cette adresse, un e-mail vient de partir. Le lien est valable 1 heure.';

  @override
  String get warningNewVersion =>
      'L\'avertissement a changé : lisez-le et acceptez-le pour continuer.';

  @override
  String emailNotVerified(String email) {
    return 'Confirmez votre adresse e-mail ($email) avec le lien reçu : sans confirmation, vous ne pouvez ni démarrer une navigation ni inviter.';
  }

  @override
  String get resendLink => 'Recevoir un nouveau lien';

  @override
  String get emailConfirmed => 'Adresse e-mail confirmée.';

  @override
  String get linkSent => 'Lien envoyé.';

  @override
  String get logout => 'Se déconnecter';

  @override
  String quotaAsOf(String date) {
    return 'État du $date';
  }

  @override
  String quotaClosurePlanned(String date) {
    return 'Quota de navigation gratuite épuisé : la navigation continue, puis sera clôturée automatiquement le $date. Un abonnement annule la clôture. Le SOS reste disponible.';
  }

  @override
  String quotaClosureSoon(String time) {
    return 'Clôture automatique à $time : quota de navigation gratuite épuisé. Un abonnement annule la clôture. Le SOS reste disponible.';
  }

  @override
  String get longVoyageQuestion => 'Est-ce une navigation longue ?';

  @override
  String get longVoyageContinueQuestion => 'Faut-il continuer la navigation ?';

  @override
  String get longVoyageText =>
      'Une navigation longue continue une semaine au plus avant une nouvelle question.';

  @override
  String get longVoyageContinueText =>
      'Si vous continuez, la question reviendra dans une semaine.';

  @override
  String longVoyageStop(String time) {
    return 'Sans réponse de votre part, la navigation sera arrêtée à $time.';
  }

  @override
  String get longVoyage => 'Navigation longue';

  @override
  String get eventLongVoyage => 'Navigation longue confirmée';

  @override
  String voyageStoppedNoAnswer(String name, String date) {
    return 'Navigation « $name » arrêtée automatiquement le $date, sans réponse de votre part. Vos amis ne savent pas si vous êtes arrivé.';
  }

  @override
  String get iHaveArrived => 'Je suis arrivé';

  @override
  String voyageClosed(String name, String date) {
    return 'Navigation « $name » clôturée automatiquement le $date : quota de navigation gratuite épuisé depuis 24 heures.';
  }

  @override
  String voyageInProgress(String name) {
    return 'Navigation en cours : $name';
  }

  @override
  String get notYetAvailable =>
      'Pas encore disponible dans cette version de l\'application.';

  @override
  String savedOffline(String date) {
    return 'Hors connexion : dernière liste reçue le $date';
  }

  @override
  String get noSavedVoyages => 'Aucune navigation enregistrée.';

  @override
  String get pageOffline =>
      'La page de la navigation sera disponible au retour de la connexion.';

  @override
  String get exportLabel => 'Export :';

  @override
  String get exportOffline => 'Pas de réseau : rien n\'a été exporté.';

  @override
  String get serverQueued =>
      'Serveur : en attente, envoi au retour de la connexion';

  @override
  String get voyageStarted => 'Navigation démarrée';

  @override
  String get startRefused => 'Démarrage refusé';

  @override
  String startQuotaExhausted(String date) {
    return 'Quota de navigation gratuite épuisé : la navigation ne peut pas démarrer. Des minutes redeviendront disponibles le $date. Vous pouvez aussi vous abonner.';
  }

  @override
  String get startQuotaExhaustedNoDate =>
      'Quota de navigation gratuite épuisé : la navigation ne peut pas démarrer. Attendez que des minutes redeviennent disponibles, ou abonnez-vous.';

  @override
  String get locationTitle => 'Votre position';

  @override
  String get locationExplain =>
      'NautiLink va demander l\'accès à la position précise du téléphone. Elle sert aux positions automatiques et manuelles de la navigation et au SOS, même sans Internet. Sans elle, la navigation se déroule sans positions.';

  @override
  String get gpsUnavailable => 'GPS non disponible';

  @override
  String get noAlertablePerson =>
      'Aucun ami dans votre liste : personne ne recevra votre alerte SOS. Ajoutez un ami ci-dessous.';

  @override
  String voyageRefused(String message) {
    return 'Refusé par le serveur : $message';
  }

  @override
  String lastAndNextPosition(String last, String next) {
    return 'Envois position $last ok, prochain $next';
  }

  @override
  String get sendRefused => 'Envoi refusé';

  @override
  String get micRefused =>
      'Accès au micro refusé : la note vocale ne peut pas être enregistrée.';

  @override
  String get recordingHintReal =>
      'Votre voix est envoyée telle quelle, sans transcription.';

  @override
  String get sosReelNoBoat =>
      'Aucun bateau dans votre compte : NautiLink ne peut pas envoyer l\'alerte. Alertez les secours : canal 16 de la VHF ou 196.';

  @override
  String get sosReelChooseBoat => 'Bateau en détresse';

  @override
  String get sosReelSearching => 'Recherche de la position…';

  @override
  String get sosReelSending => 'Envoi de l\'alerte au serveur…';

  @override
  String get sosReelServerReceived =>
      'Serveur : alerte reçue, e-mails envoyés à vos amis';

  @override
  String get sosReelServerQueued =>
      'Serveur : alerte gardée sur le téléphone, envoyée en priorité au retour de la connexion';

  @override
  String get sosReelSmsOpened =>
      'SMS SOS prérempli ouvert dans l\'application SMS : appuyez sur « Envoyer ».';

  @override
  String get sosReelSmsFailed =>
      'L\'application SMS n\'a pas pu s\'ouvrir : aucun SMS SOS n\'est parti.';

  @override
  String get sosReelSmsNoContact =>
      'Aucun ami avec un numéro : pas de SMS SOS.';

  @override
  String sosReelSmsLastKnown(String position, String date) {
    return 'Dernière position connue, pas nécessairement la position actuelle : $position le $date.';
  }

  @override
  String get sosReelSmsNoPosition =>
      'GPS indisponible : aucune position connue.';

  @override
  String get sosReelSailboat => 'voilier';

  @override
  String get sosReelMotorboat => 'bateau à moteur';

  @override
  String get voyageFinished => 'Navigation terminée';

  @override
  String smsHeader(String boat, String kind, String time) {
    return 'NautiLink $boat — $kind à $time.';
  }

  @override
  String get smsKindStart => 'début de navigation';

  @override
  String get smsKindPosition => 'position';

  @override
  String get smsKindNote => 'note';

  @override
  String get smsKindPhoto => 'photo';

  @override
  String get smsKindVoice => 'note vocale';

  @override
  String get smsKindIncident => 'incident - avarie';

  @override
  String get smsKindEnd => 'fin de navigation';

  @override
  String smsDestination(String destination) {
    return 'Destination : $destination.';
  }

  @override
  String smsPositionLine(String position, String link) {
    return 'Position $position : $link';
  }

  @override
  String get smsGpsUnavailable => 'GPS NON DISPONIBLE';

  @override
  String smsNoteLine(String text) {
    return 'Note : $text';
  }

  @override
  String smsPhotoLine(String link) {
    return 'Photo : $link';
  }

  @override
  String smsVoiceLine(String link) {
    return 'Note vocale : $link';
  }

  @override
  String smsIncidentLine(String link) {
    return 'Détails : $link';
  }

  @override
  String smsFollowLine(String link) {
    return 'Suivre la navigation : $link';
  }

  @override
  String sosSmsSecond(
    String name,
    String port,
    String engine,
    String range,
    String fuel,
    String speed,
    String width,
    String draft,
  ) {
    return 'SOS $name (suite). Port d\'attache : $port. Moteur : $engine. Autonomie : $range. Carburant : $fuel. Vitesse : $speed. Largeur : $width. Tirant d\'eau : $draft.';
  }

  @override
  String smsResultAuto(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count destinataires',
      one: '1 destinataire',
    );
    return 'SMS : envoyé automatiquement à $_temp0';
  }

  @override
  String get smsResultServer =>
      'SMS : NautiLink l\'envoie à vos amis dans une dizaine de minutes';

  @override
  String get smsResultPrefilled =>
      'SMS : prérempli dans l\'application SMS, appuyez sur « Envoyer »';

  @override
  String get smsResultOff => 'SMS : désactivés pour ce type d\'envoi';

  @override
  String get smsResultNoRecipient =>
      'SMS : aucun ami coché avec un numéro de téléphone';

  @override
  String get smsResultNoPermission =>
      'SMS : pas d\'autorisation d\'envoi, position envoyée au serveur seulement';

  @override
  String get smsResultFailed =>
      'SMS : l\'application SMS n\'a pas pu s\'ouvrir';

  @override
  String get smsPermissionTitle => 'Envoi de SMS';

  @override
  String get smsPermissionExplain =>
      'NautiLink envoie lui-même les SMS SOS et les SMS de la navigation à vos amis, même écran éteint. Dans les paramètres d\'Android, ouvrez « Autorisations », puis « SMS », et choisissez « Autoriser ». Si SMS est grisé, touchez d\'abord ⋮ en haut à droite, puis « Autoriser les paramètres restreints ». Sans cette autorisation, le SMS SOS s\'ouvrira prérempli et les positions automatiques partiront au serveur seulement.';

  @override
  String get smsPermissionOpen => 'Ouvrir les paramètres';

  @override
  String smsAutoFailed(String phone) {
    return 'SMS non envoyé à $phone';
  }

  @override
  String get retry => 'Réessayer';

  @override
  String sosSmsAutoSent(int count) {
    return 'SMS SOS envoyés automatiquement : $count';
  }

  @override
  String get sosSmsRetrying => 'SMS SOS en échec : nouvel essai chaque minute';

  @override
  String get sosSmsStopRetry => 'Arrêter les nouveaux essais des SMS';

  @override
  String get batteryTitle => 'Positions écran éteint';

  @override
  String get batteryExplain =>
      'Pour que les positions automatiques continuent écran éteint, autorisez NautiLink à ignorer l\'optimisation de la batterie à l\'écran suivant, et laissez les notifications de NautiLink activées.';

  @override
  String get batterySamsung =>
      'Sur Samsung : Paramètres > Batterie > Limites d\'utilisation en arrière-plan, mettez NautiLink dans les applications « jamais en veille ».';

  @override
  String get batteryXiaomi =>
      'Sur Xiaomi : activez le « Démarrage automatique » de NautiLink, réglez son économiseur de batterie sur « Aucune restriction » et verrouillez-la dans les applications récentes.';

  @override
  String get batteryOther =>
      'Si votre téléphone a ses propres réglages d\'économie de batterie, autorisez NautiLink à fonctionner en arrière-plan.';

  @override
  String get batteryOpen => 'Ouvrir le réglage';

  @override
  String get later => 'Plus tard';

  @override
  String get iosStartWarning =>
      'Sur iPhone, les SMS ne partent pas tout seuls : le message s\'ouvre prérempli et vous appuyez sur « Envoyer », y compris pour un SOS. Les positions automatiques ne partent pas par SMS.';

  @override
  String iosStartNoEmail(String names) {
    return 'Amis sans e-mail, qui ne seront pas prévenus : $names';
  }

  @override
  String get iosSosOffline =>
      'Sans Internet, l\'alerte au serveur ne peut pas partir de l\'iPhone. Elle partira automatiquement dès le retour de la connexion. Envoyez le SMS prérempli et alertez les secours maintenant : canal 16 de la VHF ou 196.';

  @override
  String get followFollowers => 'Amis';

  @override
  String get followBoatSheet => 'Fiche du bateau';

  @override
  String get followSosAlerts => 'Alertes SOS de la navigation';

  @override
  String get followNoPosition => 'Aucune position reçue.';

  @override
  String get followLoadError =>
      'Navigation inaccessible : vérifiez la connexion, ou l\'accès a été retiré.';

  @override
  String get followListen => 'Écouter';

  @override
  String get followStop => 'Arrêter';

  @override
  String get followFileMissing => 'Fichier pas encore reçu par le serveur.';

  @override
  String get photoOpen => 'Ouvrir la photo en grand';

  @override
  String get photoClose => 'Fermer';

  @override
  String get photoShare => 'Partager';

  @override
  String get photoShareFailed => 'Impossible de partager la photo.';

  @override
  String get boatHomePort => 'Port d\'attache';

  @override
  String get boatLength => 'Longueur';

  @override
  String get boatWidth => 'Largeur';

  @override
  String get boatRegistration => 'Immatriculation';

  @override
  String get boatEngine => 'Moteur';

  @override
  String get boatDraft => 'Tirant d\'eau';

  @override
  String get scopeThisVoyage => 'Cette navigation seulement';

  @override
  String get addPersonPending => 'Nouveau contact, enregistré au démarrage';

  @override
  String get settingsLanguage => 'Langue';

  @override
  String get languageFrench => 'Français';

  @override
  String get languageEnglish => 'English (anglais)';

  @override
  String get destinationOnMap => 'Choisir sur la carte';

  @override
  String get destinationMapHint =>
      'Touchez la carte à l\'endroit de la destination.';

  @override
  String get destinationSearching => 'Recherche du nom du lieu…';

  @override
  String get destinationNoName =>
      'Aucun nom de lieu pour ce point : touchez plus près de la côte ou d\'un port.';

  @override
  String get destinationNameError =>
      'Nom du lieu indisponible : vérifiez la connexion à Internet.';

  @override
  String get validate => 'Valider';

  @override
  String get eventEdit => 'Modifier';

  @override
  String get eventDelete => 'Supprimer';

  @override
  String get eventDeleteConfirm => 'Supprimer cet élément du journal ?';

  @override
  String get eventChangeOffline =>
      'Modification impossible sans Internet : réessayez au retour de la connexion.';

  @override
  String get eventFullLog => 'Voir dans le journal complet';

  @override
  String get subscribeDone => 'Abonnement ouvert pour 10 ans : merci !';

  @override
  String get subscribeRefused =>
      'Paiement non confirmé : l\'abonnement n\'est pas ouvert.';

  @override
  String get subscribeCanceled => 'Achat abandonné.';

  @override
  String get subscribePending =>
      'Paiement reçu par le magasin : l\'abonnement sera ouvert au retour de la connexion.';

  @override
  String subscribePrice(String price) {
    return 'Souscrire l\'abonnement — $price';
  }

  @override
  String get pushTitle => 'Notifications de mes amis en mer';

  @override
  String get pushStart => 'Début de navigation';

  @override
  String get pushEnd => 'Fin de navigation';

  @override
  String get pushPhoto => 'Nouvelle photo';

  @override
  String get pushSosAlways => 'Les alertes SOS sont toujours notifiées.';

  @override
  String get inviteSmsSent =>
      'Invitation envoyée par SMS, avec la copie à votre numéro.';

  @override
  String timeWithUtc(String local, String utc) {
    return '$local ($utc UTC)';
  }

  @override
  String get alertedFriends => 'Amis alertés';

  @override
  String get alertByEmail => 'E-mail';

  @override
  String get alertBySms => 'SMS';

  @override
  String get weatherButton => 'Météo';

  @override
  String get weatherSettingHint =>
      'Choisir le site ouvert par le bouton « Météo »';

  @override
  String get weatherSitesHelp =>
      'Le site choisi s\'ouvre avec le bouton « Météo » de l\'écran de navigation. Liste commune à tous les navigateurs, les sites les plus choisis en premier.';

  @override
  String get weatherSitesError =>
      'Le serveur ne répond pas : vérifiez votre connexion à Internet.';

  @override
  String get weatherAddSite => 'Ajouter un site météo';

  @override
  String get weatherSiteName => 'Nom du site';

  @override
  String get weatherSiteUrl => 'Adresse (URL)';

  @override
  String get weatherSiteMissing => 'Donnez un nom et une adresse.';

  @override
  String get weatherSiteToReview =>
      'Site vérifié et ajouté : vous pouvez le choisir ; il sera proposé aux autres une fois accepté par un administrateur.';

  @override
  String get weatherCheckAndAdd => 'Vérifier et ajouter';

  @override
  String get weatherChecking => 'Vérification du site…';

  @override
  String weatherSiteUrlHelp(String latitude, String longitude, String town) {
    return 'L\'adresse est vérifiée avant l\'enregistrement : le site doit répondre. Pour l\'ouvrir à l\'endroit du bateau, mettez $latitude, $longitude ou $town dans l\'adresse.';
  }

  @override
  String weatherChosenBy(int count) {
    return 'Choisi par $count navigateurs';
  }

  @override
  String get weatherMeteoFrance => 'Météo-France';

  @override
  String get weatherWindy => 'Windy';

  @override
  String get voyageEndingSending => 'Navigation terminée, en cours d\'envoi';

  @override
  String get homeSecurityRules => 'Règles de sécurité en mer';

  @override
  String get loginSubtitle => 'Accédez à votre compte NautiLink';

  @override
  String get showPassword => 'Afficher le mot de passe';

  @override
  String get hidePassword => 'Masquer le mot de passe';

  @override
  String get mapAttribution =>
      'Fond de carte © les contributeurs d\'OpenStreetMap · balisage © OpenSeaMap';

  @override
  String get contactsFriends =>
      'Chaque contact est un ami : il peut suivre vos navigations et reçoit leurs messages par les canaux cochés au démarrage (« E-mail », « SMS »). Vos alertes SOS lui parviennent toujours, par tous les canaux connus, cochés ou non.';

  @override
  String get filterFriend => 'Mes amis en mer';

  @override
  String get joinedInfo =>
      'Navigation rejointe : vous ajoutez positions, notes, photos, notes vocales et SOS, et ce téléphone envoie aussi les positions automatiques ; la fin reste sur le téléphone qui l\'a démarrée.';

  @override
  String get recapBackHome => 'Retour à l\'accueil';

  @override
  String get recapSkipper => 'Chef de bord';

  @override
  String get recapOffline =>
      'Récapitulatif fait avec les données du téléphone : la fin sera envoyée au serveur au retour de la connexion.';

  @override
  String weatherWind(String speed) {
    return 'vent $speed nœuds';
  }

  @override
  String weatherSea(String state) {
    return 'mer $state';
  }

  @override
  String get weatherUnavailable => 'Météo indisponible';

  @override
  String get deleteAccount => 'Supprimer mon compte';

  @override
  String get deleteAccountHint => 'Suppression immédiate et définitive';

  @override
  String get deleteAccountText =>
      'Votre compte est supprimé tout de suite et définitivement, avec vos bateaux, vos navigations, vos journaux de bord, vos photos, vos notes vocales, vos amis et les accès donnés et reçus. Vos amis ne voient plus vos navigations. Rien ne peut être récupéré.';

  @override
  String get deleteAccountSubscription =>
      'Votre abonnement est perdu, sans remboursement. Les sauvegardes du serveur s\'en vident sous 30 jours.';

  @override
  String get deleteAccountConfirm =>
      'Je veux supprimer mon compte et toutes ses données';

  @override
  String get deleteAccountPassword => 'Mot de passe';

  @override
  String get deleteAccountNoPassword =>
      'Compte créé avec Google ou Apple : la suppression se confirme sans nouvelle connexion.';

  @override
  String get deleteAccountDone =>
      'Votre compte et toutes ses données sont supprimés.';

  @override
  String get footerPrivacy => 'Confidentialité';

  @override
  String footerNavigator(String name) {
    return 'Navigateur : $name';
  }

  @override
  String logOfBoat(String boat) {
    return 'Log de nav de $boat';
  }

  @override
  String logOfSkipperBoat(String skipper, String boat) {
    return 'Log de nav de $skipper sur $boat';
  }

  @override
  String logNumber(int number) {
    return 'n° $number · ';
  }

  @override
  String get logMonths => 'jan,fév,mar,avr,mai,jun,jul,aoû,sep,oct,nov,déc';

  @override
  String get logUnderWay => 'en cours';

  @override
  String logMile(String miles) {
    return '$miles mille';
  }

  @override
  String logMiles(String miles) {
    return '$miles milles';
  }

  @override
  String logTowards(String place) {
    return 'vers $place';
  }

  @override
  String get detailNumber => 'Numéro';

  @override
  String get detailInfoTitle => 'Informations';

  @override
  String get detailMapTitle => 'Carte';

  @override
  String get backgroundTitle => 'Fond d\'écran';

  @override
  String get backgroundDefault =>
      'Image par défaut : le voilier sur la mer. Vous pouvez la remplacer par votre propre image, dans l\'application et sur le Web.';

  @override
  String get backgroundCustom =>
      'Votre image est le fond de l\'application et de l\'Application web, sur ce compte.';

  @override
  String get backgroundFormat =>
      'Format : photo JPEG ou PNG, 5 Mo au plus, au moins 600 pixels de large (1000 ou plus conseillés), de préférence en hauteur comme l\'image par défaut (1000 × 2787 pixels). Elle est toujours affichée sur toute la largeur de l\'écran, depuis son haut : le haut de l\'image se voit derrière le bandeau. Sous l\'image, quand l\'écran est plus long qu\'elle, le fond est bleu clair.';

  @override
  String get backgroundChoose => 'Choisir une image';

  @override
  String get backgroundReplace => 'Remplacer l\'image';

  @override
  String get backgroundReset => 'Revenir à l\'image par défaut';

  @override
  String get backgroundOffline =>
      'Pas de connexion : le fond d\'écran se change quand Internet est disponible.';

  @override
  String get detailNext => 'Suivante';

  @override
  String get detailPrevious => 'Précédente';

  @override
  String get detailEdit => 'Modification';

  @override
  String get detailEditTitle => 'Modification de la navigation';

  @override
  String get detailSkipperHint => 'Laissé vide : vous-même.';

  @override
  String get detailStart => 'Début';

  @override
  String get detailEnd => 'Fin';

  @override
  String get detailHoursHint =>
      'Heures du téléphone. Changer les heures ne change pas votre quota ; les positions en dehors des nouvelles heures sont gardées mais n\'apparaissent plus sur le tracé.';

  @override
  String get detailLaterFields =>
      'La destination, le bateau et les heures se modifient une fois la navigation terminée.';

  @override
  String get detailEndBeforeStart => 'La fin ne peut pas précéder le début.';

  @override
  String get detailSaved => 'Modifications enregistrées.';

  @override
  String get detailAddTitle => 'Ajouter au journal';

  @override
  String get detailAddText => 'Texte ou information';

  @override
  String get detailAddPhoto => 'Ajouter une photo';

  @override
  String get detailAddVoice => 'Ajouter une note vocale';

  @override
  String get detailAddHint =>
      'L\'ajout prend l\'heure à laquelle vous le faites et se place à la fin du journal.';

  @override
  String get detailAdd => 'Ajouter';

  @override
  String get detailAdded => 'Ajout enregistré dans le journal.';

  @override
  String get detailAddPending =>
      'Ajout gardé sur le téléphone, envoyé au retour de la connexion.';

  @override
  String get detailDelete => 'Supprimer la navigation';

  @override
  String get detailDeleteConfirm =>
      'Supprimer cette navigation ? Elle passe dans la corbeille de l\'Application web, d\'où elle se restaure pendant 30 jours ; vos amis n\'y ont plus accès.';

  @override
  String get detailDeleted => 'Navigation mise dans la corbeille.';

  @override
  String distanceTravelled(String distance) {
    return 'Distance parcourue : $distance milles';
  }

  @override
  String get publicLinkTitle => 'Lien public';

  @override
  String get publicLinkHelp =>
      'Toute personne qui a ce lien voit cette page sans compte, en lecture seule, sans la liste des amis.';

  @override
  String get publicLinkSetting => 'Lien public pour mes nouvelles navigations';

  @override
  String get publicLinkSettingHelp =>
      'Chaque navigation reçoit son propre lien : toute personne qui l\'a voit la page de la navigation sans compte, jusqu\'à trois mois après sa fin. Vous pouvez le désactiver navigation par navigation.';

  @override
  String get menuAccount => 'Mon compte';

  @override
  String get accountEmail => 'Adresse e-mail :';

  @override
  String get accountEmailNotVerified => '(pas encore confirmée)';

  @override
  String get accountPhoneHint =>
      'Au format international, par exemple +33 6 12 34 56 78. Il reçoit la copie des SMS envoyés à vos amis.';

  @override
  String get accountReceiveSms =>
      'Recevoir les SMS des navigations que je suis';

  @override
  String get accountFollowTitle => 'Quand je suis une navigation';

  @override
  String get accountFollowHelp =>
      'Ces réglages valent pour tous les navigateurs que vous suivez. Les alertes SOS et les alertes de retard arrivent toujours.';

  @override
  String get accountEmailsStart => 'E-mail au début d\'une navigation';

  @override
  String get settingsBoats => 'Bateaux';

  @override
  String get settingsVoyageSms => 'Navigation et SMS';

  @override
  String get boatsNone => 'Vous n\'avez pas encore de bateau.';

  @override
  String get boatAdd => 'Ajouter un bateau';

  @override
  String get boatNew => 'Nouveau bateau';

  @override
  String get boatType => 'Type';

  @override
  String get boatSailboat => 'Voilier';

  @override
  String get boatMotorboat => 'Bateau à moteur';

  @override
  String get boatLengthFeet => 'Longueur (pieds)';

  @override
  String get boatWidthMeters => 'Largeur (m)';

  @override
  String get boatAutonomy => 'Autonomie';

  @override
  String get boatFuel => 'Capacité en carburant (L)';

  @override
  String get boatSpeed => 'Vitesse (nœuds)';

  @override
  String get boatDraftMeters => 'Tirant d\'eau (m)';

  @override
  String get boatNumberInvalid => 'Nombre invalide';

  @override
  String get boatSaved => 'Fiche enregistrée.';

  @override
  String get boatPhoto => 'Photo du bateau';

  @override
  String get boatPhotoChoose => 'Choisir une photo';

  @override
  String get boatPhotoHint => 'Photo au format JPEG, 5 Mo au plus.';

  @override
  String get boatDelete => 'Supprimer le bateau';

  @override
  String get boatDeleteTitle => 'Supprimer ce bateau ?';

  @override
  String boatDeleteBody(String nom) {
    return 'Le bateau « $nom » sera supprimé définitivement.';
  }

  @override
  String get boatDeleteTripsTitle => 'Supprimer aussi ses navigations ?';

  @override
  String get boatDeleteConfirm => 'Supprimer';

  @override
  String get boatDeleted => 'Bateau supprimé.';

  @override
  String get sosYourName => 'Votre nom (facultatif)';

  @override
  String get continueWithoutPassword => 'Continuer sans compte';

  @override
  String get continueWithoutPasswordText =>
      'Avertissement bêta, puis compte gardé sur ce téléphone, sans e-mail ni mot de passe.';

  @override
  String get defaultAccountBanner =>
      'Compte sans mot de passe : perdu si vous changez de téléphone.';

  @override
  String get protectAccount => 'Protéger mon compte';

  @override
  String get signInLink => 'Se connecter';

  @override
  String get firstLaunchTitle => 'Bienvenue sur NautiLink';

  @override
  String get protectText =>
      'Ajoutez un e-mail et un mot de passe, ou votre compte Google ou Apple : c\'est le même compte, vos données restent.';

  @override
  String get protectDone =>
      'Compte protégé. Confirmez votre adresse avec le lien reçu par e-mail.';

  @override
  String get protectDoneProvider => 'Compte protégé.';

  @override
  String get protectEmailTaken =>
      'Cette adresse a déjà un compte : un lien lui a été envoyé pour choisir de fusionner les deux comptes.';

  @override
  String get defaultAccountLabel => 'Identifiant (à citer à l\'assistance)';

  @override
  String get nameRequiredTitle => 'Votre nom';

  @override
  String get nameRequiredText =>
      'Vos amis verront ce nom dans les messages envoyés pour vous.';

  @override
  String get phoneOptional => 'Téléphone (facultatif)';

  @override
  String get limitFriends =>
      'Un compte sans mot de passe a au plus 2 amis. Protégez votre compte pour en ajouter d\'autres.';

  @override
  String get subscribeProtect =>
      'Protégez d\'abord votre compte pour vous abonner.';

  @override
  String get addFriendOffline =>
      'Ajout d\'un ami possible au retour de la connexion.';

  @override
  String get absorbTitle => 'Compte sans mot de passe de ce téléphone';

  @override
  String get absorbText =>
      'Ce téléphone portait un compte sans mot de passe, avec des amis ou des navigations. Les ajouter au compte auquel vous venez de vous connecter ? Sinon, il reste sur ce téléphone et vous le retrouverez en vous déconnectant.';

  @override
  String get absorbMerge => 'Fusionner';

  @override
  String get absorbKeep => 'Garder sur ce téléphone';

  @override
  String get deleteAccountDefault =>
      'Compte sans mot de passe : la suppression se confirme sans mot de passe.';

  @override
  String limitEmails(int n) {
    return 'Limite de $n e-mails par jour atteinte : vos amis ne reçoivent plus d\'e-mail de NautiLink pour vous aujourd\'hui.';
  }

  @override
  String get limitEmailsSms => 'Les SMS partent toujours.';

  @override
  String frequencySeconds(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count secondes',
      one: '1 seconde',
    );
    return '$_temp0';
  }

  @override
  String get positionFrequency => 'Fréquence des positions';

  @override
  String get positionFrequencyHelp =>
      'Plus les positions sont rapprochées, plus la polaire des vitesses est précise, mais plus la batterie du téléphone s\'use.';

  @override
  String get engine => 'Moteur';

  @override
  String engineState(String state) {
    return 'Moteur : $state';
  }

  @override
  String get engineOn => 'marche';

  @override
  String get engineOff => 'arrêt';

  @override
  String get sails => 'Voilure';

  @override
  String sailsState(String sails) {
    return 'Voilure : $sails';
  }

  @override
  String get noSail => 'aucune voile';

  @override
  String get defaultSails =>
      'Grand-voile,Génois,Spinnaker symétrique,Spinnaker asymétrique,Foc';

  @override
  String get otherSail => 'Autre voile';

  @override
  String get noSailsInSheet =>
      'Ajoutez les voiles du bateau à sa fiche pour les cocher ici.';

  @override
  String get saveSails => 'Enregistrer la voilure';

  @override
  String get gust => 'Rafale';

  @override
  String get wind => 'Vent';

  @override
  String windState(String wind) {
    return 'Vent : $wind';
  }

  @override
  String windValue(String speed, String direction) {
    return '$speed nœuds du $direction°';
  }

  @override
  String get windForecast => 'Météo-France';

  @override
  String get windHelp =>
      'Vent réel observé à bord. Il remplace celui de Météo-France pour la polaire pendant une heure.';

  @override
  String get windSpeedKnots => 'Force (nœuds)';

  @override
  String get windFrom => 'Vient du (degrés)';

  @override
  String get saveWind => 'Enregistrer le vent';

  @override
  String get windInvalid =>
      'Vent invalide : force de 0 à 100 nœuds, direction de 0 à 359 degrés.';

  @override
  String get boatSails => 'Voiles (une par ligne)';

  @override
  String get boatSailsHelp =>
      'Elles servent au bouton « Voilure » pendant la navigation et à la polaire des vitesses.';

  @override
  String get boatPolar => 'Polaire du bateau';

  @override
  String get voyagePolar => 'Polaire de la navigation';

  @override
  String get polarKnots => 'Nœuds';

  @override
  String get polarPercent => '% du vent';

  @override
  String get polarClassicForces => 'Forces classiques';

  @override
  String get polarVoyageForces => 'Forces de la navigation';

  @override
  String get polarAllSails => 'Toutes les voilures';

  @override
  String polarNote(int count) {
    return 'Polaire faite avec le vent prévu par Météo-France, sauf vent saisi avec « Vent » ou fichier météo importé, et avec la vitesse sur le fond : le courant compte ; les moments au moteur sont écartés. $count points.';
  }

  @override
  String get polarEmpty => 'Pas encore assez de points pour la polaire.';

  @override
  String get livePolar => 'Polaire en direct';

  @override
  String get polarInfo => 'Info';

  @override
  String get polarAllures =>
      'Allures du bateau, d\'après sa polaire : la courbe en pointillé donne la vitesse optimale selon l\'allure, pour la force du vent du moment ; les droites vertes, le meilleur angle de remontée au vent, à bâbord et à tribord ; les droites orange, le meilleur angle de descente : vers la destination quand elle est connue (meilleur VMG vers elle, à bâbord et à tribord), sinon au vent arrière. Ces angles donnent le meilleur VMG (Velocity Made Good), c\'est-à-dire la vitesse de progression réelle vers le vent ou vers la destination. Les performances attendues dépendent de la force du vent : chaque courbe de la polaire correspond à une force. Évitez les angles où la courbe est proche du centre, surtout face au vent : le bateau y avance peu.';

  @override
  String get replay => 'Rejouer';

  @override
  String get replayPolar => 'Rejouer la polaire';

  @override
  String get livePolarHelp =>
      'La polaire se met à jour toutes les 5 secondes avec le GPS du téléphone, même sans réseau. Les points des 10 dernières minutes pâlissent avec le temps ; le point rouge est le moment présent.';

  @override
  String get replayPolarHelp =>
      '« Rejouer » montre comment la polaire s\'est construite.';

  @override
  String polarPoints(int count) {
    return '$count points.';
  }

  @override
  String get polarUnavailable =>
      'Polaire indisponible pour l\'instant : vérifiez la connexion.';

  @override
  String get polarTrueWind => 'Vent réel';

  @override
  String get polarStarboard => 'Tribord amures';

  @override
  String get polarPort => 'Bâbord amures';

  @override
  String get polarKnotsShort => 'nds';

  @override
  String get pointCloseHauledTight => 'Près serré';

  @override
  String get pointCloseHauled => 'Près';

  @override
  String get pointCloseReach => 'Bon plein';

  @override
  String get pointBeamReachOpen => 'Petit largue';

  @override
  String get pointBeam => 'Vent de travers';

  @override
  String get pointBroadReach => 'Grand largue';

  @override
  String get pointRunning => 'Vent arrière';

  @override
  String get exportPolar => 'Polaire';

  @override
  String seaStateLine(String state, String height) {
    return 'Mer $state $height m';
  }

  @override
  String latestWind(String wind, String cardinal, String time, String source) {
    return '$wind ($cardinal)\n$source $time';
  }

  @override
  String get forecastWindLegend => 'Vent prévu';

  @override
  String get compassPoints =>
      'N,NNE,NE,ENE,E,ESE,SE,SSE,S,SSO,SO,OSO,O,ONO,NO,NNO';

  @override
  String get compassPointsFull =>
      'nord,nord-nord-est,nord-est,est-nord-est,est,est-sud-est,sud-est,sud-sud-est,sud,sud-sud-ouest,sud-ouest,ouest-sud-ouest,ouest,ouest-nord-ouest,nord-ouest,nord-nord-ouest';

  @override
  String latestWindShort(String force, String gusts, String direction) {
    return 'Vent $force nd, rafales $gusts nd, $direction°';
  }

  @override
  String latestWindShortNoGusts(String force, String direction) {
    return 'Vent $force nd, $direction°';
  }

  @override
  String get monthsShort =>
      'janv,févr,mars,avr,mai,juin,juil,août,sept,oct,nov,déc';

  @override
  String get phoneNetwork => 'Réseau de mon téléphone';

  @override
  String get phoneNetworkChoose => 'Choisir mon opérateur';

  @override
  String get phoneNetworkHelpAndroid =>
      'Proposé d\'après la carte SIM des SMS. Gardé pour ce téléphone seulement : il sert à la couverture du réseau mobile dans les alertes et sur les cartes.';

  @override
  String get phoneNetworkHelpIphone =>
      'L\'iPhone ne donne pas l\'opérateur aux applications : choisissez-le. Gardé pour ce téléphone seulement : il sert à la couverture du réseau mobile dans les alertes et sur les cartes.';

  @override
  String get networkUnknown => 'Je ne sais pas';

  @override
  String get coverageButton => 'Couverture';

  @override
  String get coveragePointNone => 'Aucune carte de couverture pour ce point.';

  @override
  String get coverageLevelNone => 'aucune';

  @override
  String get coverageUseInternet => 'Internet';

  @override
  String get coverageUseSms => 'Appels et SMS';

  @override
  String get mapMyPosition => 'Ma position';

  @override
  String get mapPositionDenied =>
      'Position indisponible : autorisez la localisation.';

  @override
  String get mapHeadingUnknown =>
      'Cap inconnu : il apparaît quand le bateau avance.';

  @override
  String get coverageHide => 'Masquer la couverture';

  @override
  String get coverageVeryGood => 'très bonne couverture';

  @override
  String get coverageGood => 'bonne couverture';

  @override
  String get coverageLimited => 'couverture limitée';

  @override
  String get coverageNone => 'transparent : zone inconnue de l\'Arcep';

  @override
  String get coverageHatching =>
      'Hachures \\ : Internet · hachures / : appels et SMS · croisées : les deux';

  @override
  String coverageSource(String quarter) {
    return 'Source : Arcep, Mon réseau mobile, $quarter';
  }

  @override
  String get coverageSourceNoQuarter => 'Source : Arcep, Mon réseau mobile';

  @override
  String get coverageDisclaimer =>
      'Carte théorique de l\'Arcep, qui ne garantit rien.';

  @override
  String get coverageNoOperator =>
      'Réseau de votre téléphone inconnu : couverture d\'Orange affichée. Choisissez le vôtre dans « Paramètres ».';

  @override
  String get lateSegments => 'Positions arrivées en retard (pas de réseau ?)';

  @override
  String get contributeGaps => 'Contribuer à la carte des trous de réseau';

  @override
  String get contributeGapsHelp =>
      'Quand c\'est coché, les positions de vos navigations arrivées en retard (pas de réseau) servent à la carte des trous de réseau, sans votre nom : le serveur ne garde que des comptes par case de 100 m. Décoché, elles ne comptent plus.';

  @override
  String get networkGapsLegend =>
      'Réseau souvent absent (positions des utilisateurs)';

  @override
  String sosPositionSms(String boat, String position, String time) {
    return 'SOS $boat : position GPS $position à $time';
  }

  @override
  String sosPositionChosenSms(String boat, String position, String time) {
    return 'SOS $boat : position $position à $time (choisie sur la carte)';
  }

  @override
  String get sosPositionChooseOnMap =>
      'Choisir la position du SOS sur la carte';

  @override
  String sosPositionSent(String position, String time) {
    return 'Position du SOS envoyée : $position à $time.';
  }

  @override
  String get positionCauseDenied =>
      'Position non envoyée : localisation refusée pour NautiLink.';

  @override
  String get positionCauseOff =>
      'Position non envoyée : localisation du téléphone coupée.';

  @override
  String get positionCauseTimeout =>
      'Position non envoyée : délai dépassé, le GPS n\'a pas répondu.';

  @override
  String get positionMapTitle => 'Position sur la carte';

  @override
  String get positionMapHint => 'Touchez la carte pour placer la position.';

  @override
  String get positionChosenOnMap => 'choisie sur la carte';

  @override
  String get myDataTitle => 'Mes données';

  @override
  String get myDataExportJson => 'Exporter mes données (JSON)';

  @override
  String get myDataExportGpx => 'Exporter mes traces (GPX)';

  @override
  String get trashTitle => 'Corbeille';

  @override
  String get trashHint =>
      'Une navigation supprimée reste ici 30 jours, puis elle est supprimée définitivement. Vos amis n\'y ont plus accès tant qu\'elle est dans la corbeille.';

  @override
  String get trashEmpty => 'La corbeille est vide.';

  @override
  String get trashRestore => 'Restaurer';

  @override
  String trashDeletedOn(String date) {
    return 'Suppression définitive le $date';
  }

  @override
  String get trashRestored => 'Navigation restaurée.';

  @override
  String get forumMenu => 'Forum';

  @override
  String get rateMenu => 'Notez NautiLink';

  @override
  String get smsServerTitle => 'SMS envoyés par NautiLink';

  @override
  String get smsServerHint =>
      'SMS que votre téléphone n\'a pas envoyés : NautiLink les envoie à sa place, avec l\'abonnement.';

  @override
  String get smsServerTypeOverdue => 'Alerte de retard';

  @override
  String get smsServerTypeStart => 'Début';

  @override
  String get smsServerTypeEnd => 'Fin';

  @override
  String get smsServerTypePosition => 'Position';

  @override
  String get smsServerTypeNote => 'Note';

  @override
  String get smsServerTypePhoto => 'Photo';

  @override
  String get smsServerTypeVoice => 'Note vocale';

  @override
  String get smsServerTypeIncident => 'Incident - avarie';

  @override
  String get smsServerDelivered => 'Reçu';

  @override
  String get smsServerNotDelivered => 'Non reçu';

  @override
  String get smsServerPending => 'À envoyer';

  @override
  String get smsServerSent => 'Envoyé';

  @override
  String get smsServerFailed => 'Échec';

  @override
  String get smsServerLimit => 'Non envoyé : plafond atteint';

  @override
  String get smsServerNoSubscription => 'Non envoyé : réservé à l\'abonnement';

  @override
  String get smsServerNotSetUp => 'Non envoyé : SMS du serveur non réglés';

  @override
  String get accountUnsubscribed =>
      'Vous vous êtes désabonné : NautiLink n\'envoie plus d\'e-mails à cette adresse, sauf les alertes SOS, la confirmation d\'adresse et le mot de passe oublié.';

  @override
  String get accountResubscribe =>
      'Recevoir de nouveau les e-mails de NautiLink';

  @override
  String distanceNmOne(String distance) {
    return '$distance mille';
  }

  @override
  String get mapRecenter => 'Recentrer';

  @override
  String get mapCoverage => 'Couverture du réseau';

  @override
  String get allureHeadToWind => 'Bout au vent';

  @override
  String get allureCloseHauled => 'Près';

  @override
  String get allureCloseReach => 'Bon plein';

  @override
  String get allureBeamReach => 'Travers';

  @override
  String get allureBroadReach => 'Largue';

  @override
  String get allureDeepReach => 'Grand largue';

  @override
  String get allureRunning => 'Vent arrière';

  @override
  String get allureHeadToWindHelp =>
      'Le voilier ne peut pas avancer face au vent';

  @override
  String get allureCloseHauledHelp => 'Vent venant de l\'avant, voiles bordées';

  @override
  String get allureCloseReachHelp => 'Vent légèrement plus ouvert que le près';

  @override
  String get allureBeamReachHelp => 'Vent venant perpendiculairement au bateau';

  @override
  String get allureBroadReachHelp => 'Vent venant de l\'arrière sur le côté';

  @override
  String get allureDeepReachHelp => 'Vent venant largement de l\'arrière';

  @override
  String get allureRunningHelp => 'Vent venant directement de l\'arrière';

  @override
  String get allureColumn => 'Allure';

  @override
  String get allureAngleColumn => 'Angle du vent';

  @override
  String get allureDescriptionColumn => 'Description';

  @override
  String get instrumentsButton => 'Instruments';

  @override
  String get instrumentRose => 'Rose & courbes';

  @override
  String get instrumentPrevious => 'Instrument précédent';

  @override
  String get instrumentNext => 'Instrument suivant';

  @override
  String get instrumentTangage => 'Tangage & roulis';

  @override
  String get tangageRoll => 'Roulis (gîte)';

  @override
  String get tangagePitch => 'Tangage';

  @override
  String get tangagePort => 'bâbord';

  @override
  String get tangageStarboard => 'tribord';

  @override
  String get tangageBowUp => 'avant haut';

  @override
  String get tangageBowDown => 'avant bas';

  @override
  String get tangageLevel => 'à plat';

  @override
  String get tangageUnavailable =>
      'Capteur de mouvement indisponible sur cet appareil.';

  @override
  String get tangageMax => 'Gîte maximale récente';

  @override
  String get tangageLegend =>
      'roulis (bleu) et tangage (turquoise) · 2 dernières minutes';

  @override
  String get curvesHeading => 'Cap';

  @override
  String get curvesLive => 'Direct';

  @override
  String get curvesDegrees => 'degrés';

  @override
  String curvesShown(String duree) {
    return '$duree affichées';
  }

  @override
  String curvesShownBefore(String duree, String heure) {
    return '$duree affichées, avant $heure';
  }

  @override
  String get mignonSetting => 'Mignon';

  @override
  String get mignonHint =>
      'Un petit personnage se balade sur les écrans ; touchez-le pour voir le suivant.';

  @override
  String get routeComputing => 'Calcul de la route à la voile…';

  @override
  String get routeTitle => 'Route à la voile';

  @override
  String get routeTacks => 'Virements';

  @override
  String get routePolarBoat => 'Polaire de ce bateau.';

  @override
  String get routePolarGeneric =>
      'Polaire type : pas assez de mesures de ce bateau.';

  @override
  String get routeWind => 'Vent prévu';

  @override
  String get routeDepthsWarning => 'Fonds et dangers non pris en compte.';

  @override
  String get routeNoWind => 'Pas de vent connu : pas de route proposée.';

  @override
  String get routeLightWind => 'Vent trop faible : pas de route proposée.';

  @override
  String get routeNoCoast => 'Côtes inconnues ici : pas de route proposée.';

  @override
  String get routeTooFar =>
      'Destination à plus de 30 milles : pas de route proposée.';

  @override
  String get routeStartOnLand =>
      'Position à terre d\'après la carte : pas de route proposée.';

  @override
  String get routeEndOnLand => 'Destination à terre : pas de route proposée.';

  @override
  String get routeUnreachable =>
      'Destination inatteignable sans toucher la côte : pas de route proposée.';

  @override
  String get routeError =>
      'Route à la voile indisponible : pas de réseau ou serveur injoignable.';

  @override
  String get routeOffline =>
      'Hors ligne : route moins sûre, tracée d\'après les images de carte du téléphone.';

  @override
  String get mapPointAdd => 'Poser un point au centre de la carte';

  @override
  String get mapPointRemove => 'Retirer le point';

  @override
  String get instrumentMeteo => 'Météo';

  @override
  String get meteoAir => 'Air';

  @override
  String get meteoWater => 'Eau';

  @override
  String get meteoUnavailable => 'indisponible';

  @override
  String get meteoStorm => 'Tempête';

  @override
  String get meteoFair => 'Beau';

  @override
  String get meteoStable => 'Stable';

  @override
  String get meteoRiseSlow => 'Hausse lente';

  @override
  String get meteoRiseFast => 'Hausse rapide';

  @override
  String get meteoFallSlow => 'Baisse lente';

  @override
  String get meteoFallFast => 'Baisse rapide — coup de vent possible';

  @override
  String get meteoPressureUnavailable => 'Pression indisponible';

  @override
  String get meteoTrendUnavailable => 'Tendance indisponible';

  @override
  String get meteoCurve => 'Pression sur les 3 dernières heures';

  @override
  String get meteoSourceSensor => 'capteur du téléphone';

  @override
  String get meteoSourceWeather => 'météo';

  @override
  String get meteoPer3h => 'hPa / 3 h';

  @override
  String get meteoWind => 'Vent';

  @override
  String get meteoWaves => 'Vagues';

  @override
  String get meteoKnots => 'nœuds';

  @override
  String meteoGusts(String speed) {
    return 'Rafales $speed nœuds';
  }

  @override
  String get meteoGustsUnavailable => 'Rafales indisponibles';

  @override
  String meteoSeaState(String state) {
    return 'Mer $state';
  }

  @override
  String meteoWindModel(String model) {
    return 'Vent : $model';
  }

  @override
  String meteoWaveModel(String model) {
    return 'Vagues : $model';
  }

  @override
  String meteoForecast(String time) {
    return 'prévision du $time';
  }

  @override
  String meteoReadAgo(int minutes) {
    return 'Météo relevée il y a $minutes min.';
  }

  @override
  String get meteoWaterNone => 'Température de l\'eau : aucune source.';

  @override
  String get meteoAltitude => 'Altitude GPS';

  @override
  String meteoSeaLevel(String pression) {
    return 'Au niveau de la mer · mesurée : $pression hPa';
  }

  @override
  String get meteoNotCorrected => 'Pression non corrigée de l\'altitude';

  @override
  String get meteoLoading => 'Chargement de la météo…';

  @override
  String get meteoOffline => 'La météo n\'a pas pu être relevée.';

  @override
  String curvesDiagnostic(String position, String vitesse, String source) {
    return 'Incertitude : position ± $position m, vitesse ± $vitesse m/s · Source : $source';
  }

  @override
  String get curvesSourcePositions => 'positions';

  @override
  String get compassMention => 'Compas';

  @override
  String get compassNotAligned => 'Compas non recalé';

  @override
  String get compassSetting => 'Cap à la boussole';

  @override
  String get compassHint =>
      'En attendant le GPS, ou à très faible vitesse, le cap vient de la boussole du téléphone. Réglage gardé sur cet appareil.';

  @override
  String get gpsDelayTitle => 'Positions GPS';

  @override
  String get gpsDelayHint =>
      'Délai entre deux positions envoyées pendant une navigation. Vaut pour les navigations démarrées ensuite.';

  @override
  String get gpsCruise => 'Croisière';

  @override
  String get gpsCruiseHint => 'Économise la batterie';

  @override
  String get gpsNormal => 'Normal';

  @override
  String get gpsNormalHint => 'Réglage habituel';

  @override
  String get gpsRace => 'Régate';

  @override
  String get gpsRaceHint => 'Trace précise, batterie sollicitée';

  @override
  String get gpsCustom => 'Personnalisé';

  @override
  String get gpsCustomHint => 'Votre choix';

  @override
  String get gpsBatteryWarning =>
      'Sous 1 minute, la batterie se vide beaucoup plus vite et l\'envoi consomme plus de données mobiles.';
}
