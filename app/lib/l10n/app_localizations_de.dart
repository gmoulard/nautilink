// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for German (`de`).
class AppLocalizationsDe extends AppLocalizations {
  AppLocalizationsDe([String locale = 'de']) : super(locale);

  @override
  String get appTitle => 'NautiLink';

  @override
  String get demoBanner =>
      'Betaversion · Demo: Es wird nichts wirklich gesendet';

  @override
  String get sponsorText => 'Gesponsert von der SRT';

  @override
  String get sponsorLogoLabel => 'Stander der SRT';

  @override
  String get rightsReserved => 'Alle Rechte vorbehalten';

  @override
  String buildInfo(String version, String build, String commit) {
    return 'V$version · Build $build · Commit $commit';
  }

  @override
  String get buildLocal => 'lokaler Build';

  @override
  String buildCommit(String commit) {
    return 'Commit $commit';
  }

  @override
  String get footerSiteLink => 'Website von NautiLink';

  @override
  String get sosButton => 'SOS - Mayday';

  @override
  String get panButton => 'PAN - Zwischenfall';

  @override
  String get cancel => 'Abbrechen';

  @override
  String get close => 'Schließen';

  @override
  String get ok => 'OK';

  @override
  String get continueLabel => 'Weiter';

  @override
  String get save => 'Speichern';

  @override
  String get back => 'Zurück';

  @override
  String get noVoyageInProgress => 'Kein Törn unterwegs.';

  @override
  String get logbook => 'Logbuch';

  @override
  String get voyageParams => 'Einstellungen des Törns';

  @override
  String get voyageParamsSaved =>
      'Einstellungen des Törns gespeichert und im Logbuch vermerkt.';

  @override
  String get voyageParamsPending =>
      'Einstellungen des Törns auf dem Telefon behalten, gesendet, sobald die Verbindung zurück ist.';

  @override
  String distanceNm(String distance) {
    return '$distance Seemeilen';
  }

  @override
  String get chooseTitle => 'NautiLink · Demo';

  @override
  String get chooseQuestion => 'Was möchten Sie ausprobieren?';

  @override
  String get chooseNavigatorTitle => 'Der Skipper an Bord';

  @override
  String get chooseNavigatorText =>
      'Die mobile App: einen Törn starten, die Position senden, Notizen machen, ein SOS auslösen.';

  @override
  String get chooseFollowerTitle => 'Der Freund, auf der Webplattform';

  @override
  String get chooseFollowerText =>
      'Die Übersicht: laufende und vergangene Törns, Karte des Kurses, Logbuch.';

  @override
  String get warningTitle => 'Warnhinweis';

  @override
  String get warningHeading => 'Betaversion und Haftung';

  @override
  String get warningSection1Title => '1. Betaversion';

  @override
  String get warningSection1Body =>
      'NautiLink wird derzeit als Betaversion angeboten, also in einer Testphase. Seine Funktionen (Positionsverfolgung, Versand von SMS und E-Mails, SOS-Alarme, Logbuch) können Fehler, Verzögerungen oder Unterbrechungen aufweisen, insbesondere wegen der Mobilfunkabdeckung, des Internetzugangs, des GPS-Empfangs oder des Zustands oder der Einstellungen des Telefons. Kontinuität und Genauigkeit des Dienstes sind in dieser Phase nicht garantiert.';

  @override
  String get warningSection2Title =>
      '2. NautiLink ist keine Sicherheitsausrüstung';

  @override
  String get warningSection2Body =>
      'NautiLink ist keine Sicherheitsausrüstung im Sinne der Seeschifffahrtsvorschriften. Es ersetzt weder die vorgeschriebene Sicherheitsausrüstung (UKW-Funkgerät, Signalmittel, Seenotfunkbake usw.) noch die offiziellen Alarmierungsverfahren. In Seenot alarmieren Sie zuerst die Rettungsdienste über UKW-Kanal 16, die 196 oder die 112. Ein von NautiLink gesendeter Alarm, oder dessen Ausbleiben, gilt nicht als Alarmierung der Rettungsdienste.';

  @override
  String get warningSection3Title => '3. Verantwortung des Skippers';

  @override
  String get warningSection3Body =>
      'Der Skipper bleibt allein verantwortlich für die Führung des Fahrzeugs, die Sicherheit der Personen an Bord, die Vorbereitung der Fahrt und die Einhaltung der geltenden Vorschriften.';

  @override
  String get warningSection4Title => '4. Haftungsbeschränkung';

  @override
  String get warningSection4Body =>
      'Soweit gesetzlich zulässig, haftet der Herausgeber von NautiLink nicht für mittelbare Schäden infolge einer Störung, Unterbrechung oder Nichtverfügbarkeit des Dienstes oder einer Nutzung der App, die nicht ihrem Zweck oder diesem Warnhinweis entspricht.\n\nDiese Beschränkung gilt nicht für Personenschäden und nicht bei grober Fahrlässigkeit oder Vorsatz des Herausgebers. Sie nimmt Nutzern, die Verbraucher sind, nicht die Rechte, die ihnen das Gesetz gewährt, insbesondere das französische Verbrauchergesetzbuch, auf die nicht verzichtet werden kann.';

  @override
  String get warningAccept =>
      'Ich habe diesen Warnhinweis gelesen und akzeptiere ihn';

  @override
  String get menuContacts => 'Meine Freunde';

  @override
  String get menuSettings => 'Einstellungen';

  @override
  String get menuQuota => 'Angebot und Abonnement';

  @override
  String get menuDashboard => 'Übersicht (Web)';

  @override
  String get homeFreeVersion => 'Kostenlose Version';

  @override
  String get homeSubscriberVersion => 'Abonnentenversion';

  @override
  String get startVoyage => 'Törn starten';

  @override
  String get resumeVoyage => 'Letzten Törn fortsetzen';

  @override
  String get savedVoyages => 'Gespeicherte Törns';

  @override
  String get relaunchVoyage => 'Fortsetzen';

  @override
  String get logNav => 'Log';

  @override
  String get homeDistressHint =>
      'In Seenot zuerst über UKW-Kanal 16 oder die 196 rufen.';

  @override
  String get homeSecurityMemo => 'Merkblatt Sicherheit auf See';

  @override
  String get firstVoyageTitle => 'Vor Ihrem ersten Törn';

  @override
  String get firstVoyageText =>
      'NautiLink ist eine Betaversion und keine Sicherheitsausrüstung. In Seenot alarmieren Sie zuerst die Rettungsdienste über UKW-Kanal 16 oder die 196.';

  @override
  String get understood => 'Verstanden';

  @override
  String get defaultFrequency => 'Standardintervall';

  @override
  String get sosAlwaysSent =>
      'SOS-SMS werden immer gesendet, unabhängig von diesen Einstellungen.';

  @override
  String get smsEnabled => 'SMS aktiviert';

  @override
  String get quotaHeading => 'Kostenlos segeln, ohne Zeitlimit';

  @override
  String get subscriptionTitle => 'Abonnement';

  @override
  String get subscriptionText =>
      '15 € für 10 Jahre, ohne automatische Verlängerung: Fotos und Sprachnotizen unbegrenzt gespeichert, und SMS von NautiLink, wenn Ihr Telefon sie nicht gesendet hat (SOS, Verspätungsalarm, Beginn, Ende).';

  @override
  String get freeOfferText =>
      'Fotos und Sprachnotizen: mindestens 7 Tage gespeichert; danach können die ältesten vom Server gelöscht werden, wenn der Platz knapp wird. NautiLink sendet keine SMS von seinem Server, auch nicht bei einem SOS: Er geht per E-Mail, per Benachrichtigung und per SMS Ihres Telefons raus.';

  @override
  String get mediaErased =>
      'Datei vom Server gelöscht: älter als 7 Tage, kostenlose Version.';

  @override
  String get subscriptionMore => 'Mehr über das Abonnement';

  @override
  String get menuSosHistory => 'SOS-Alarme';

  @override
  String get menuAssistance => 'Hilfe';

  @override
  String get menuCoverage => 'Netzabdeckung';

  @override
  String get contactAdd => 'Kontakt hinzufügen';

  @override
  String get contactName => 'Name';

  @override
  String get contactPhone => 'Telefon';

  @override
  String get contactEmail => 'E-Mail';

  @override
  String get contactPhoneOrEmail =>
      'Geben Sie eine Telefonnummer oder eine E-Mail-Adresse ein.';

  @override
  String get contactSave => 'Speichern';

  @override
  String get contactDelete => 'Kontakt löschen';

  @override
  String contactDeleteConfirm(String name) {
    return '$name aus Ihren Kontakten löschen? Der Zugriff auf Ihre Törns wird entzogen.';
  }

  @override
  String get contactPending =>
      'Änderung auf dem Telefon behalten, gesendet, sobald Sie wieder online sind';

  @override
  String get contactsOffline =>
      'Offline: Liste auf dem Telefon behalten, für das SOS nutzbar; Ihre Änderungen werden gesendet, sobald Sie wieder online sind.';

  @override
  String contactRefused(String message) {
    return 'Änderung vom Server abgelehnt: $message';
  }

  @override
  String get followerNeedsVerifiedEmail =>
      'Bestätigen Sie Ihre E-Mail-Adresse, um Ihre Freunde einzuladen, Ihre Törns mitzuverfolgen.';

  @override
  String get scopeTitle => 'Was der Freund sieht';

  @override
  String get scopeNavigator =>
      'Alle meine Törns (aktuelle und künftige, Verlauf inbegriffen)';

  @override
  String get scopeVoyage => 'Ein einziger Törn';

  @override
  String get scopeChooseVoyage => 'Törn';

  @override
  String get scopeNoVoyage => 'Noch kein Törn zum Teilen.';

  @override
  String get scopeChange => 'Umfang ändern';

  @override
  String get invitationNone => 'Noch nicht eingeladen';

  @override
  String get invitationSent => 'Einladung gesendet, noch nicht angenommen';

  @override
  String get invitationNotSent => 'Einladung nicht gesendet';

  @override
  String get invitationAccepted => 'Einladung angenommen';

  @override
  String get invitationCancelled => 'Einladung zurückgezogen';

  @override
  String get invitationExpired =>
      'Einladung abgelaufen: einen Monat gültig, sie wurde nicht angenommen';

  @override
  String get invitationResend => 'Einladung erneut senden';

  @override
  String get invitationResendOffline =>
      'Die Einladung kann offline nicht erneut gesendet werden.';

  @override
  String get inviteByEmail => 'Per E-Mail einladen';

  @override
  String get inviteByPhone => 'Per Telefon einladen';

  @override
  String invitationEmailSent(String email) {
    return 'Einladung per E-Mail an $email gesendet, mit Kopie an Ihre Adresse.';
  }

  @override
  String get invitationLink => 'Einladungslink zum Weitergeben';

  @override
  String get invitationLinkHint =>
      'Dieser Link führt zur Anmeldung oder zum Anlegen eines NautiLink-Kontos; er ist nie ein öffentlicher Zugang.';

  @override
  String get invitationSendSms => 'Per SMS senden';

  @override
  String get invitationCopyLink => 'Link kopieren';

  @override
  String get linkCopied => 'Link kopiert.';

  @override
  String get invitationCancel => 'Einladung zurückziehen';

  @override
  String get followerRemove => 'Freund aus allen meinen Törns entfernen';

  @override
  String followerRemoveConfirm(String name) {
    return '$name aus allen Ihren Törns entfernen, aktuellen und künftigen? Das gilt sofort.';
  }

  @override
  String get smsInviteOffline =>
      'Einladung per SMS offline nicht möglich: Der Link kommt vom Server.';

  @override
  String get settingsSynced =>
      'Einstellungen mit dem Web abgeglichen; offline wird die Änderung gesendet, sobald Sie wieder online sind.';

  @override
  String get settingsIphone =>
      'Auf dem iPhone öffnen sich SMS vorausgefüllt und Sie tippen auf „Senden“.';

  @override
  String get sosHistoryEmpty => 'Kein SOS-Alarm.';

  @override
  String sosHistoryOffline(String date) {
    return 'Offline: Alarme dieses Telefons und letzter am $date empfangener Verlauf.';
  }

  @override
  String sosAlertTitle(String date) {
    return 'SOS · $date';
  }

  @override
  String get sosAlertPending =>
      'Alarm noch auf dem Telefon, gesendet, sobald Sie wieder online sind';

  @override
  String get sosPositionLast => 'Letzte bekannte Position';

  @override
  String get sosPositionNone => 'Keine Position';

  @override
  String get sosSmsPending => 'ausstehend';

  @override
  String get sosHistorySmsAccepted => 'zum Versand angenommen';

  @override
  String get sosSmsDelivered => 'Zustellung bestätigt';

  @override
  String get sosSmsFailed => 'fehlgeschlagen';

  @override
  String sosEmailsSent(String count) {
    return 'E-Mail an $count Adresse(n) gesendet';
  }

  @override
  String sosHistoryProblem(String text) {
    return 'Problem: $text';
  }

  @override
  String get assistanceWrite => 'Dem NautiLink-Team schreiben';

  @override
  String get assistanceWriteHint => 'Per E-Mail: contact@nautilink.org';

  @override
  String get assistanceOffline =>
      'Ohne Internet ist kein Kontakt mit dem Team möglich.';

  @override
  String get assistanceWarning => 'Beta-Warnhinweis';

  @override
  String get assistanceMemoHint => 'UKW-Kanal 16, 196';

  @override
  String get subscribe => 'Abonnieren';

  @override
  String get subscribeNotYet =>
      'Der Kauf des Abonnements über Google Play oder den App Store ist in der App noch nicht geöffnet.';

  @override
  String get subscribeOffline => 'Ohne Internet ist kein Abonnement möglich.';

  @override
  String get boat => 'Boot';

  @override
  String get destinationOptional => 'Ziel (optional)';

  @override
  String get destinationHint => 'Adresse oder Ort';

  @override
  String get personsOnBoard => 'Personen an Bord';

  @override
  String get onePersonLess => 'Eine Person weniger';

  @override
  String get onePersonMore => 'Eine Person mehr';

  @override
  String get autoFrequency => 'Intervall des automatischen Sendens';

  @override
  String get alertedPersons => 'Benachrichtigte Personen';

  @override
  String get addPerson => 'Person hinzufügen';

  @override
  String get voyageSettings => 'Einstellungen dieses Törns';

  @override
  String get noSosChecked =>
      'Kein Freund angekreuzt: Niemand erhält Ihre SOS-SMS.';

  @override
  String get sendStart => 'Beginn des Törns';

  @override
  String get addPersonText =>
      'Die Person kommt zu Ihren Freunden und wird während dieses Törns benachrichtigt.';

  @override
  String get name => 'Name';

  @override
  String get phone => 'Telefon';

  @override
  String get email => 'E-Mail';

  @override
  String get emailOrName => 'E-Mail oder Name';

  @override
  String get phoneNeededForSos => 'Für SOS-SMS ist eine Telefonnummer nötig.';

  @override
  String get add => 'Hinzufügen';

  @override
  String get smsPrefilled => 'SMS für Ihre Freunde vorausgefüllt';

  @override
  String get smsDisabled => 'SMS deaktiviert';

  @override
  String get serverSent => 'Server: gesendet';

  @override
  String get nothingReallySent => '(Demo: Es wird nichts wirklich gesendet)';

  @override
  String get voyageEnded => 'Törn beendet?';

  @override
  String get stationaryText =>
      'Sie haben sich in 2 Stunden nicht mehr als 10 Meter bewegt.';

  @override
  String get endVoyage => 'Törn beenden';

  @override
  String get realEndQuestion => 'Wann endete der Törn wirklich?';

  @override
  String get changeTime => 'Uhrzeit ändern';

  @override
  String get alwaysTitle => 'Warnen, wenn die App geschlossen wird';

  @override
  String get alwaysExplain =>
      'Damit NautiLink Sie warnen kann, wenn die App während eines Törns geschlossen wird, fragt das iPhone nach dem Standortzugriff „Immer“.';

  @override
  String get resumeNotifTitle => 'NautiLink';

  @override
  String get resumeNotifText =>
      'Törn läuft: Öffnen Sie NautiLink wieder, um weiter Ihre Positionen zu senden.';

  @override
  String get alwaysRefused =>
      'Standortzugriff „Immer“ nicht erlaubt: NautiLink kann Sie nicht warnen, wenn die App während eines Törns geschlossen wird.';

  @override
  String get openPhoneSettings => 'Einstellungen öffnen';

  @override
  String batteryAlarmTitle(int n) {
    return 'Akku bei $n %';
  }

  @override
  String get batteryAlarmText =>
      'Dieser Modus liest das GPS sehr oft und verbraucht viel Akku. Verlassen Sie ihn und bleiben Sie auf dem Törn-Bildschirm.';

  @override
  String get batteryAlarmLeave => 'Bildschirm verlassen';

  @override
  String get batteryAlarmStay => 'Bleiben';

  @override
  String get endVoyageQuestion => 'Den Törn beenden?';

  @override
  String get end => 'Beenden';

  @override
  String get validateSend => 'Senden';

  @override
  String get demoMenu => 'Demo';

  @override
  String get demoStationary => 'Demo: 2 h ohne Bewegung simulieren';

  @override
  String get sinceStart => 'Seit dem Start';

  @override
  String get sendPosition => 'Position senden';

  @override
  String get positionButton => 'Position';

  @override
  String get mapButton => 'Karte';

  @override
  String get mapWaitingPosition => 'Warte auf Position…';

  @override
  String get speedCourseButton => 'Fahrt & Kurs';

  @override
  String get speedLabel => 'Fahrt';

  @override
  String get courseLabel => 'Kurs';

  @override
  String get rawGpsLabel => 'GPS roh';

  @override
  String get knotsUnit => 'Knoten';

  @override
  String get speedUnitSetting => 'Geschwindigkeitseinheit';

  @override
  String get speedUnitHint =>
      'Für die Anzeige von Fahrt und Kurs; auf diesem Telefon gespeichert.';

  @override
  String get mapCacheSetting => 'Kartenspeicher';

  @override
  String get mapCacheHint =>
      'Kartenhintergründe bleiben auf diesem Telefon, auch ohne Netz; beim Start werden die im Umkreis von 15 Seemeilen heruntergeladen oder aktualisiert. Die Höchstgröße gilt ab dem nächsten Start.';

  @override
  String mapCacheSize(int n) {
    return '$n MB';
  }

  @override
  String get courseLastMinutes => 'Kurs der letzten 10 Minuten';

  @override
  String get fullScreenOpen => 'Im Vollbild anzeigen';

  @override
  String get fullScreenClose => 'Zurück zu Fahrt und Kurs';

  @override
  String get nightMode => 'Nachtmodus';

  @override
  String get dayMode => 'Tagmodus';

  @override
  String get backToMessages => 'Zurück';

  @override
  String get positionSent => 'Position gesendet';

  @override
  String get noteButton => 'Notiz';

  @override
  String get noteTitle => 'Notiz';

  @override
  String get noteHint => 'Ihre Notiz';

  @override
  String get noteSent => 'Notiz gesendet';

  @override
  String get incidentHint =>
      'Beschreiben Sie den Zwischenfall oder Schaden (optional)';

  @override
  String get incidentAttachment => 'Anhang (optional)';

  @override
  String get attachmentNone => 'Keiner';

  @override
  String get attachmentPhoto => 'Foto';

  @override
  String get attachmentVoice => 'Sprachnotiz';

  @override
  String get incidentSent => 'Zwischenfall oder Schaden gesendet';

  @override
  String get photoButton => 'Foto';

  @override
  String get photoTake => 'Foto aufnehmen';

  @override
  String get photoChoose => 'Aus meinen Fotos wählen';

  @override
  String get photoSent => 'Foto gesendet';

  @override
  String get voiceButton => 'Sprache';

  @override
  String get voiceSent => 'Sprachnotiz gesendet';

  @override
  String get recording => 'Aufnahme';

  @override
  String get recordingHint =>
      'Höchstens 1 Minute. Ihre Stimme wird unverändert gesendet, ohne Abschrift.';

  @override
  String get stopAndSend => 'Stoppen und senden';

  @override
  String get photo => 'Foto';

  @override
  String samplePhoto(String time) {
    return '$time · Beispielfoto';
  }

  @override
  String get listenVoice => 'Wiedergabe der Sprachnotiz';

  @override
  String get recordingDefault => 'Aufnahme';

  @override
  String noSoundRecorded(String recording) {
    return '$recording\nDemo: Es wird kein Ton aufgenommen.';
  }

  @override
  String get sosQuestion => 'Ein SOS - Mayday senden?';

  @override
  String get sosConfirmText =>
      'Ihre Freunde erhalten Ihre Position und die Daten des Boots. Alarmieren Sie auch die Rettungsdienste: UKW-Kanal 16 oder 196.';

  @override
  String get sosProblem => 'Aufgetretenes Problem (optional)';

  @override
  String get sosProblemHint => 'Wassereinbruch, Motorschaden, Verletzung…';

  @override
  String sosProblemTemplate(String boat) {
    return 'Seenot an Bord von $boat: ';
  }

  @override
  String incidentTemplate(String boat) {
    return 'Schaden an Bord von $boat: ';
  }

  @override
  String sosSmsProcedure(String name, String phone) {
    return 'Rufen Sie zuerst $name unter $phone an; wenn niemand antwortet, alarmieren Sie die Rettungsdienste: UKW-Kanal 16 oder 196 (CROSS).';
  }

  @override
  String sosSmsProcedureNoPhone(String name) {
    return 'Rufen Sie zuerst $name an; wenn niemand antwortet, alarmieren Sie die Rettungsdienste: UKW-Kanal 16 oder 196 (CROSS).';
  }

  @override
  String get sosConfirm => 'SOS bestätigen';

  @override
  String get sosAfterTitle => 'Was jetzt zu tun ist';

  @override
  String get sosAfterIntro =>
      'Ihr SOS wurde an Ihre Freunde gesendet. Es ersetzt nicht die Rettungsdienste.';

  @override
  String get sosAfterStep1 =>
      'Alarmieren Sie jetzt die Rettungsdienste: UKW-Kanal 16 (oder die DSC-Notruftaste des UKW-Geräts), oder rufen Sie die 196 (CROSS, Frankreich) an, die 112, wenn die 196 nicht antwortet. In Deutschland: Seenotleitung Bremen (MRCC, DGzRS), 124 124 vom Handy.';

  @override
  String sosAfterStep2(String boat) {
    return 'Über UKW: „MAYDAY MAYDAY MAYDAY“, hier ist $boat (3-mal), Ihre Position, was passiert, Anzahl der Personen an Bord, erbetene Hilfe. Wiederholen, wenn keine Antwort kommt.';
  }

  @override
  String get sosAfterStep3 =>
      'Lösen Sie die Seenotfunkbake (EPIRB oder PLB) aus, wenn Sie eine haben.';

  @override
  String get sosAfterStep4 =>
      'Rettungswesten für alle; bleiben Sie beim Boot, solange es schwimmt; machen Sie die Rettungsinsel und die Signalmittel bereit (orangefarbener Rauch bei Tag, rote Handfackel bei Nacht).';

  @override
  String get sosAfterStep5 =>
      'Lassen Sie das Telefon eingeschaltet und das UKW-Gerät auf Kanal 16 auf Empfang.';

  @override
  String get sosAfterUnknownBoat => 'der Name Ihres Boots';

  @override
  String get sosAlert => 'SOS-Alarm';

  @override
  String get sosNoSmsSent => 'Demo: Es wurde keine SMS wirklich gesendet.';

  @override
  String sosSmsAccepted(String phone) {
    return 'SOS-SMS zum Versand angenommen · $phone';
  }

  @override
  String get sosCopyNavigator => 'Kopie an den Skipper';

  @override
  String get sosCopyNavigatorDetail =>
      'SMS und E-Mail in Kopie (RG-SMS-08, RG-NOT-03)';

  @override
  String get sosServer => 'Server';

  @override
  String get sosServerDetail => 'Alarm empfangen · E-Mail an die Freunde';

  @override
  String get dashboard => 'Übersicht';

  @override
  String get filterAll => 'Alle';

  @override
  String get filterNavigator => 'Als Skipper';

  @override
  String get filterFollower => 'Meine Freunde auf See';

  @override
  String get inProgress => 'Unterwegs';

  @override
  String get history => 'Verlauf';

  @override
  String get live => 'Live';

  @override
  String voyageCardFollowed(String navigator) {
    return ' · mitverfolgt ($navigator)';
  }

  @override
  String get infoDeparture => 'Abfahrt';

  @override
  String get infoDeparturePlace => 'Abfahrtsort';

  @override
  String get infoWeatherStart => 'Wetter bei der Abfahrt';

  @override
  String get infoArrival => 'Ankunft';

  @override
  String get infoArrivalPlace => 'Ankunftsort';

  @override
  String get infoWeatherEnd => 'Wetter bei der Ankunft';

  @override
  String get infoDestination => 'Ziel';

  @override
  String get infoDuration => 'Dauer';

  @override
  String get infoDistance => 'Strecke';

  @override
  String get infoNavigator => 'Skipper';

  @override
  String get rename => 'Umbenennen';

  @override
  String get renameVoyage => 'Törn umbenennen';

  @override
  String get exportPdf => 'Als PDF exportieren';

  @override
  String get exportPdfSoon => 'PDF-Export: in der echten Version verfügbar.';

  @override
  String get me => 'Ich';

  @override
  String get eventStart => 'Beginn des Törns';

  @override
  String get eventWeather => 'Wetter';

  @override
  String weatherLogWind(String force, String gusts, String direction) {
    return 'Wind $force Knoten, Böen $gusts Knoten, $direction°';
  }

  @override
  String weatherLogWindNoGusts(String force, String direction) {
    return 'Wind $force Knoten, $direction°';
  }

  @override
  String get eventAutoPosition => 'Automatische Position';

  @override
  String get eventManualPosition => 'Position gesendet';

  @override
  String get eventNote => 'Notiz';

  @override
  String get eventPhoto => 'Foto';

  @override
  String get eventVoice => 'Sprachnotiz';

  @override
  String get eventIncident => 'Zwischenfall oder Schaden';

  @override
  String get eventSos => 'SOS-Alarm';

  @override
  String get eventEnd => 'Ende des Törns';

  @override
  String eventFrequency(String frequency) {
    return 'Intervall: $frequency';
  }

  @override
  String frequencyMinutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count Minuten',
      one: '1 Minute',
    );
    return '$_temp0';
  }

  @override
  String frequencyHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count Stunden',
      one: '1 Stunde',
    );
    return '$_temp0';
  }

  @override
  String frequencyDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count Tage',
      one: '1 Tag',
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
    return '$distance sm von $place';
  }

  @override
  String get smsTypeStart => 'Beginn des Törns';

  @override
  String get smsTypeAutoPosition => 'Automatische Positionen';

  @override
  String get smsTypeManualPosition => 'Manuelle Positionen';

  @override
  String get smsTypeNote => 'Schriftliche Notizen';

  @override
  String get smsTypePhoto => 'Fotos';

  @override
  String get smsTypeVoice => 'Sprachnotizen';

  @override
  String get smsTypeIncident => 'Zwischenfälle und Schäden';

  @override
  String get smsTypeEnd => 'Ende des Törns';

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
    return 'SOS $name, $type, Länge $length, Breite $width, $registration.';
  }

  @override
  String get unitFeet => 'Fuß';

  @override
  String sosSmsPersons(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count Personen an Bord.',
      one: '1 Person an Bord.',
    );
    return '$_temp0';
  }

  @override
  String sosSmsProblem(String problem) {
    return 'Problem: $problem.';
  }

  @override
  String sosSmsChief(String name) {
    return 'Skipper: $name.';
  }

  @override
  String sosSmsPosition(String position, String time) {
    return 'Position $position um $time.';
  }

  @override
  String get betaBanner => 'Betaversion';

  @override
  String offlineSince(String date) {
    return 'Offline · Daten vom $date';
  }

  @override
  String get loginTitle => 'Anmeldung';

  @override
  String get loginButton => 'Anmelden';

  @override
  String get password => 'Passwort';

  @override
  String get passwordMin => 'Mindestens 8 Zeichen';

  @override
  String get forgotPassword => 'Passwort vergessen?';

  @override
  String get forgotGoogleReminder =>
      'Konto mit Google oder Apple erstellt? Es hat kein Passwort, bis Sie eines mit „Passwort vergessen?“ wählen.';

  @override
  String get createAccount => 'Konto erstellen';

  @override
  String get createAccountTitle => 'Neues Konto';

  @override
  String get createAccountButton => 'Mein Konto erstellen';

  @override
  String get continueGoogle => 'Weiter mit Google';

  @override
  String get continueApple => 'Weiter mit Apple';

  @override
  String get providerUnavailable =>
      'Anmeldung mit Google oder Apple: noch nicht verfügbar.';

  @override
  String loginProviderFailed(String fournisseur, String raison) {
    return 'Die Anmeldung mit $fournisseur ist fehlgeschlagen ($raison).';
  }

  @override
  String get loginOffline => 'Anmeldung ohne Internet nicht möglich.';

  @override
  String serverBusy(String duree) {
    return 'Server stark ausgelastet, neuer Versuch in $duree.';
  }

  @override
  String get sessionExpired =>
      'Ihre Sitzung ist abgelaufen: Bitte melden Sie sich erneut an.';

  @override
  String get errorGeneric => 'Der Server konnte die Anfrage nicht bearbeiten.';

  @override
  String get fieldRequired => 'Pflichtfeld';

  @override
  String get forgotTitle => 'Passwort vergessen';

  @override
  String get forgotText =>
      'Geben Sie die E-Mail-Adresse Ihres Kontos ein: Sie erhalten einen 1 Stunde gültigen Link, um ein neues Passwort zu wählen.';

  @override
  String get forgotSend => 'Link senden';

  @override
  String get forgotSent =>
      'Wenn es für diese Adresse ein Konto gibt, wurde gerade eine E-Mail gesendet. Der Link ist 1 Stunde gültig.';

  @override
  String get warningNewVersion =>
      'Der Warnhinweis hat sich geändert: Lesen und akzeptieren Sie ihn, um fortzufahren.';

  @override
  String emailNotVerified(String email) {
    return 'Bestätigen Sie Ihre E-Mail-Adresse ($email) mit dem erhaltenen Link: Bis dahin können Sie weder einen Törn starten noch jemanden einladen.';
  }

  @override
  String get resendLink => 'Neuen Link senden';

  @override
  String get emailConfirmed => 'E-Mail-Adresse bestätigt.';

  @override
  String get linkSent => 'Link gesendet.';

  @override
  String get logout => 'Abmelden';

  @override
  String quotaAsOf(String date) {
    return 'Stand $date';
  }

  @override
  String quotaClosurePlanned(String date) {
    return 'Kostenloses Segelkontingent aufgebraucht: Der Törn läuft weiter und wird dann am $date automatisch geschlossen. Ein Abonnement hebt das Schließen auf. Das SOS bleibt verfügbar.';
  }

  @override
  String quotaClosureSoon(String time) {
    return 'Automatisches Schließen um $time: kostenloses Segelkontingent aufgebraucht. Ein Abonnement hebt das Schließen auf. Das SOS bleibt verfügbar.';
  }

  @override
  String get longVoyageQuestion => 'Ist das ein langer Törn?';

  @override
  String get longVoyageContinueQuestion => 'Törn fortsetzen?';

  @override
  String get longVoyageText =>
      'Ein langer Törn läuft höchstens eine Woche bis zur nächsten Frage weiter.';

  @override
  String get longVoyageContinueText =>
      'Wenn Sie fortfahren, kommt die Frage in einer Woche wieder.';

  @override
  String longVoyageStop(String time) {
    return 'Ohne Ihre Antwort wird der Törn um $time gestoppt.';
  }

  @override
  String get longVoyage => 'Langer Törn';

  @override
  String get eventLongVoyage => 'Langer Törn bestätigt';

  @override
  String voyageStoppedNoAnswer(String name, String date) {
    return 'Törn „$name“ am $date ohne Ihre Antwort automatisch gestoppt. Ihre Freunde wissen nicht, ob Sie angekommen sind.';
  }

  @override
  String get iHaveArrived => 'Ich bin angekommen';

  @override
  String voyageClosed(String name, String date) {
    return 'Törn „$name“ am $date automatisch geschlossen: kostenloses Segelkontingent für 24 Stunden aufgebraucht.';
  }

  @override
  String voyageInProgress(String name) {
    return 'Törn unterwegs: $name';
  }

  @override
  String get notYetAvailable =>
      'In dieser Version der App noch nicht verfügbar.';

  @override
  String savedOffline(String date) {
    return 'Offline: letzte am $date empfangene Liste';
  }

  @override
  String get noSavedVoyages => 'Keine gespeicherten Törns.';

  @override
  String get pageOffline =>
      'Die Seite des Törns ist verfügbar, sobald die Verbindung zurück ist.';

  @override
  String get exportLabel => 'Export:';

  @override
  String get exportOffline => 'Kein Netz: Es wurde nichts exportiert.';

  @override
  String get serverQueued =>
      'Server: wartet, gesendet, sobald die Verbindung zurück ist';

  @override
  String get voyageStarted => 'Törn gestartet';

  @override
  String get startRefused => 'Start abgelehnt';

  @override
  String startQuotaExhausted(String date) {
    return 'Kostenloses Segelkontingent aufgebraucht: Der Törn kann nicht starten. Am $date sind wieder Minuten verfügbar. Sie können auch ein Abonnement abschließen.';
  }

  @override
  String get startQuotaExhaustedNoDate =>
      'Kostenloses Segelkontingent aufgebraucht: Der Törn kann nicht starten. Warten Sie, bis wieder Minuten verfügbar sind, oder schließen Sie ein Abonnement ab.';

  @override
  String get locationTitle => 'Ihre Position';

  @override
  String get locationExplain =>
      'NautiLink fragt nach dem genauen Standort des Telefons. Er dient den automatischen und manuellen Positionen des Törns und dem SOS, auch ohne Internet. Ohne ihn hat der Törn keine Positionen.';

  @override
  String get gpsUnavailable => 'GPS nicht verfügbar';

  @override
  String get noAlertablePerson =>
      'Kein Freund in Ihrer Liste: Niemand erhält Ihren SOS-Alarm. Fügen Sie unten einen Freund hinzu.';

  @override
  String voyageRefused(String message) {
    return 'Vom Server abgelehnt: $message';
  }

  @override
  String lastAndNextPosition(String last, String next) {
    return 'Position gesendet $last ok, nächste $next';
  }

  @override
  String get sendRefused => 'Senden abgelehnt';

  @override
  String get micRefused =>
      'Mikrofonzugriff verweigert: Die Sprachnotiz kann nicht aufgenommen werden.';

  @override
  String get recordingHintReal =>
      'Ihre Stimme wird unverändert gesendet, ohne Abschrift.';

  @override
  String get sosReelNoBoat =>
      'Kein Boot in Ihrem Konto: NautiLink kann den Alarm nicht senden. Alarmieren Sie die Rettungsdienste: UKW-Kanal 16 oder 196.';

  @override
  String get sosReelChooseBoat => 'Boot in Seenot';

  @override
  String get sosReelSearching => 'Position wird gesucht…';

  @override
  String get sosReelSending => 'Alarm wird an den Server gesendet…';

  @override
  String get sosReelServerReceived =>
      'Server: Alarm empfangen, E-Mails an Ihre Freunde gesendet';

  @override
  String get sosReelServerQueued =>
      'Server: Alarm auf dem Telefon behalten, als Erstes gesendet, sobald die Verbindung zurück ist';

  @override
  String get sosReelSmsOpened =>
      'Vorausgefüllte SOS-SMS in der Nachrichten-App geöffnet: Tippen Sie auf „Senden“.';

  @override
  String get sosReelSmsFailed =>
      'Die Nachrichten-App konnte nicht geöffnet werden: Es wurde keine SOS-SMS gesendet.';

  @override
  String get sosReelSmsNoContact =>
      'Kein Freund mit einer Nummer: keine SOS-SMS.';

  @override
  String sosReelSmsLastKnown(String position, String date) {
    return 'Letzte bekannte Position, nicht unbedingt die aktuelle: $position am $date.';
  }

  @override
  String get sosReelSmsNoPosition =>
      'GPS nicht verfügbar: keine bekannte Position.';

  @override
  String get sosReelSailboat => 'Segelboot';

  @override
  String get sosReelMotorboat => 'Motorboot';

  @override
  String get voyageFinished => 'Törn beendet';

  @override
  String smsHeader(String boat, String kind, String time) {
    return 'NautiLink $boat — $kind um $time.';
  }

  @override
  String get smsKindStart => 'Beginn des Törns';

  @override
  String get smsKindPosition => 'Position';

  @override
  String get smsKindNote => 'Notiz';

  @override
  String get smsKindPhoto => 'Foto';

  @override
  String get smsKindVoice => 'Sprachnotiz';

  @override
  String get smsKindIncident => 'Zwischenfall oder Schaden';

  @override
  String get smsKindEnd => 'Ende des Törns';

  @override
  String smsDestination(String destination) {
    return 'Ziel: $destination.';
  }

  @override
  String smsPositionLine(String position, String link) {
    return 'Position $position: $link';
  }

  @override
  String get smsGpsUnavailable => 'GPS NICHT VERFÜGBAR';

  @override
  String smsNoteLine(String text) {
    return 'Notiz: $text';
  }

  @override
  String smsPhotoLine(String link) {
    return 'Foto: $link';
  }

  @override
  String smsVoiceLine(String link) {
    return 'Sprachnotiz: $link';
  }

  @override
  String smsIncidentLine(String link) {
    return 'Details: $link';
  }

  @override
  String smsFollowLine(String link) {
    return 'Törn mitverfolgen: $link';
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
    return 'SOS $name (Fortsetzung). Heimathafen: $port. Motor: $engine. Reichweite: $range. Kraftstoff: $fuel. Fahrt: $speed. Breite: $width. Tiefgang: $draft.';
  }

  @override
  String smsResultAuto(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count Empfänger',
      one: '1 Empfänger',
    );
    return 'SMS: automatisch an $_temp0 gesendet';
  }

  @override
  String get smsResultServer =>
      'SMS: NautiLink sendet sie in etwa zehn Minuten an Ihre Freunde';

  @override
  String get smsResultPrefilled =>
      'SMS: in der Nachrichten-App vorausgefüllt, tippen Sie auf „Senden“';

  @override
  String get smsResultOff => 'SMS: für diese Art von Nachricht deaktiviert';

  @override
  String get smsResultNoRecipient =>
      'SMS: kein angekreuzter Freund mit Telefonnummer';

  @override
  String get smsResultNoPermission =>
      'SMS: Senden nicht erlaubt, Position nur an den Server gesendet';

  @override
  String get smsResultFailed =>
      'SMS: Die Nachrichten-App konnte nicht geöffnet werden';

  @override
  String get smsPermissionTitle => 'Senden von SMS';

  @override
  String get smsPermissionExplain =>
      'NautiLink sendet SOS- und Törn-SMS selbst an Ihre Freunde, auch bei ausgeschaltetem Bildschirm. Öffnen Sie in den Android-Einstellungen „Berechtigungen“, dann „SMS“, und wählen Sie „Zulassen“. Wenn SMS ausgegraut ist, tippen Sie zuerst oben rechts auf ⋮, dann auf „Eingeschränkte Einstellungen zulassen“. Ohne diese Berechtigung öffnet sich die SOS-SMS vorausgefüllt und die automatischen Positionen gehen nur an den Server.';

  @override
  String get smsPermissionOpen => 'Einstellungen öffnen';

  @override
  String smsAutoFailed(String phone) {
    return 'SMS nicht an $phone gesendet';
  }

  @override
  String get retry => 'Erneut versuchen';

  @override
  String sosSmsAutoSent(int count) {
    return 'SOS-SMS automatisch gesendet: $count';
  }

  @override
  String get sosSmsRetrying =>
      'SOS-SMS fehlgeschlagen: neuer Versuch jede Minute';

  @override
  String get sosSmsStopRetry => 'Erneute SMS-Versuche beenden';

  @override
  String get batteryTitle => 'Positionen bei ausgeschaltetem Bildschirm';

  @override
  String get batteryExplain =>
      'Damit die automatischen Positionen bei ausgeschaltetem Bildschirm weiterlaufen, erlauben Sie NautiLink auf dem nächsten Bildschirm, die Akku-Optimierung zu ignorieren, und lassen Sie die Benachrichtigungen von NautiLink eingeschaltet.';

  @override
  String get batterySamsung =>
      'Auf Samsung: Einstellungen > Akku > Hintergrundnutzungslimits, NautiLink unter „Apps, die nie in den Standby-Modus wechseln“ eintragen.';

  @override
  String get batteryXiaomi =>
      'Auf Xiaomi: „Autostart“ für NautiLink einschalten, den Akkusparmodus auf „Keine Einschränkungen“ setzen und die App in den letzten Apps sperren.';

  @override
  String get batteryOther =>
      'Wenn Ihr Telefon eigene Akku-Spareinstellungen hat, erlauben Sie NautiLink, im Hintergrund zu laufen.';

  @override
  String get batteryOpen => 'Einstellung öffnen';

  @override
  String get later => 'Später';

  @override
  String get iosStartWarning =>
      'Auf dem iPhone werden SMS nicht von selbst gesendet: Die Nachricht öffnet sich vorausgefüllt und Sie tippen auf „Senden“, auch bei einem SOS. Automatische Positionen werden nicht per SMS gesendet.';

  @override
  String iosStartNoEmail(String names) {
    return 'Freunde ohne E-Mail, die nicht benachrichtigt werden: $names';
  }

  @override
  String get iosSosOffline =>
      'Ohne Internet kann der Alarm an den Server das iPhone nicht verlassen. Er wird automatisch gesendet, sobald die Verbindung zurück ist. Senden Sie die vorausgefüllte SMS und alarmieren Sie jetzt die Rettungsdienste: UKW-Kanal 16 oder 196.';

  @override
  String get followFollowers => 'Freunde';

  @override
  String get followBoatSheet => 'Bootsdaten';

  @override
  String get followSosAlerts => 'SOS-Alarme des Törns';

  @override
  String get followNoPosition => 'Keine Position empfangen.';

  @override
  String get followLoadError =>
      'Törn nicht verfügbar: Prüfen Sie die Verbindung, oder der Zugriff wurde entzogen.';

  @override
  String get followListen => 'Anhören';

  @override
  String get followStop => 'Stopp';

  @override
  String get followFileMissing => 'Datei noch nicht vom Server empfangen.';

  @override
  String get photoOpen => 'Foto im Vollbild öffnen';

  @override
  String get photoClose => 'Schließen';

  @override
  String get photoShare => 'Teilen';

  @override
  String get photoShareFailed => 'Das Foto konnte nicht geteilt werden.';

  @override
  String get boatHomePort => 'Heimathafen';

  @override
  String get boatLength => 'Länge';

  @override
  String get boatWidth => 'Breite';

  @override
  String get boatRegistration => 'Kennzeichen';

  @override
  String get boatEngine => 'Motor';

  @override
  String get boatDraft => 'Tiefgang';

  @override
  String get scopeThisVoyage => 'Nur dieser Törn';

  @override
  String get addPersonPending => 'Neuer Kontakt, beim Start gespeichert';

  @override
  String get settingsLanguage => 'Sprache';

  @override
  String get languageFrench => 'Français (Französisch)';

  @override
  String get languageEnglish => 'English (Englisch)';

  @override
  String get destinationOnMap => 'Auf der Karte wählen';

  @override
  String get destinationMapHint => 'Tippen Sie auf der Karte auf Ihr Ziel.';

  @override
  String get destinationSearching => 'Ortsname wird gesucht…';

  @override
  String get destinationNoName =>
      'Kein Ortsname für diesen Punkt: Tippen Sie näher an der Küste oder an einem Hafen.';

  @override
  String get destinationNameError =>
      'Ortsname nicht verfügbar: Prüfen Sie die Internetverbindung.';

  @override
  String get validate => 'Bestätigen';

  @override
  String get eventEdit => 'Ändern';

  @override
  String get eventDelete => 'Löschen';

  @override
  String get eventDeleteConfirm => 'Diesen Logbucheintrag löschen?';

  @override
  String get eventChangeOffline =>
      'Ändern ohne Internet nicht möglich: Versuchen Sie es erneut, sobald die Verbindung zurück ist.';

  @override
  String get eventFullLog => 'Im vollständigen Logbuch ansehen';

  @override
  String get subscribeDone => 'Abonnement für 10 Jahre geöffnet: Danke!';

  @override
  String get subscribeRefused =>
      'Zahlung nicht bestätigt: Das Abonnement ist nicht geöffnet.';

  @override
  String get subscribeCanceled => 'Kauf abgebrochen.';

  @override
  String get subscribePending =>
      'Zahlung vom Store erhalten: Das Abonnement wird geöffnet, sobald die Verbindung zurück ist.';

  @override
  String subscribePrice(String price) {
    return 'Abonnieren — $price';
  }

  @override
  String get pushTitle => 'Benachrichtigungen meiner Freunde auf See';

  @override
  String get pushStart => 'Beginn eines Törns';

  @override
  String get pushEnd => 'Ende eines Törns';

  @override
  String get pushPhoto => 'Neues Foto';

  @override
  String get pushSosAlways => 'SOS-Alarme werden immer gemeldet.';

  @override
  String get inviteSmsSent =>
      'Einladung per SMS gesendet, mit Kopie an Ihre Nummer.';

  @override
  String timeWithUtc(String local, String utc) {
    return '$local ($utc UTC)';
  }

  @override
  String get alertedFriends => 'Benachrichtigte Freunde';

  @override
  String get alertByEmail => 'E-Mail';

  @override
  String get alertBySms => 'SMS';

  @override
  String get weatherButton => 'Wetter';

  @override
  String get weatherSettingHint =>
      'Wählen Sie die Website, die die Schaltfläche „Wetter“ öffnet';

  @override
  String get weatherSitesHelp =>
      'Die gewählte Website öffnet sich mit der Schaltfläche „Wetter“ des Törnbildschirms. Gemeinsame Liste aller Skipper, die am häufigsten gewählten Websites zuerst.';

  @override
  String get weatherSitesError =>
      'Der Server antwortet nicht: Prüfen Sie Ihre Internetverbindung.';

  @override
  String get weatherAddSite => 'Wetter-Website hinzufügen';

  @override
  String get weatherSiteName => 'Name der Website';

  @override
  String get weatherSiteUrl => 'Adresse (URL)';

  @override
  String get weatherSiteMissing =>
      'Geben Sie einen Namen und eine Adresse ein.';

  @override
  String get weatherSiteToReview =>
      'Website geprüft und hinzugefügt: Sie können sie wählen; anderen wird sie angeboten, sobald ein Administrator sie annimmt.';

  @override
  String get weatherCheckAndAdd => 'Prüfen und hinzufügen';

  @override
  String get weatherChecking => 'Website wird geprüft…';

  @override
  String weatherSiteUrlHelp(String latitude, String longitude, String town) {
    return 'Die Adresse wird vor dem Speichern geprüft: Die Website muss antworten. Um sie am Ort des Boots zu öffnen, setzen Sie $latitude, $longitude oder $town (Gemeinde) in die Adresse.';
  }

  @override
  String weatherChosenBy(int count) {
    return 'Von $count Skippern gewählt';
  }

  @override
  String get weatherMeteoFrance => 'Météo-France';

  @override
  String get weatherWindy => 'Windy';

  @override
  String get voyageEndingSending => 'Törn beendet, wird gesendet';

  @override
  String get homeSecurityRules => 'Sicherheitsregeln auf See';

  @override
  String get loginSubtitle => 'Zugang zu Ihrem NautiLink-Konto';

  @override
  String get showPassword => 'Passwort anzeigen';

  @override
  String get hidePassword => 'Passwort verbergen';

  @override
  String get mapAttribution =>
      'Kartendaten © OpenStreetMap-Mitwirkende · Seezeichen © OpenSeaMap';

  @override
  String get contactsFriends =>
      'Jeder Kontakt ist ein Freund: Er kann Ihre Törns mitverfolgen und deren Nachrichten über die beim Start angekreuzten Kanäle erhalten („E-Mail“, „SMS“). Ihre SOS-Alarme erreichen ihn immer, über alle bekannten Kanäle, angekreuzt oder nicht.';

  @override
  String get filterFriend => 'Meine Freunde auf See';

  @override
  String get joinedInfo =>
      'Törn beigetreten: Sie fügen Positionen, Notizen, Fotos, Sprachnotizen und SOS hinzu, und dieses Telefon sendet auch automatische Positionen; das Ende bleibt auf dem Telefon, das ihn gestartet hat.';

  @override
  String get recapBackHome => 'Zurück zur Startseite';

  @override
  String get recapSkipper => 'Verantwortlicher Skipper';

  @override
  String get recapOffline =>
      'Zusammenfassung mit den Daten des Telefons erstellt: Das Ende wird an den Server gesendet, sobald die Verbindung zurück ist.';

  @override
  String weatherWind(String speed) {
    return 'Wind $speed Knoten';
  }

  @override
  String weatherSea(String state) {
    return 'See $state';
  }

  @override
  String get weatherUnavailable => 'Wetter nicht verfügbar';

  @override
  String get deleteAccount => 'Mein Konto löschen';

  @override
  String get deleteAccountHint => 'Sofort und endgültig';

  @override
  String get deleteAccountText =>
      'Ihr Konto wird sofort und endgültig gelöscht, mit Ihren Booten, Törns, Logbüchern, Fotos, Sprachnotizen, Freunden und den gegebenen und erhaltenen Zugriffen. Ihre Freunde sehen Ihre Törns nicht mehr. Nichts kann wiederhergestellt werden.';

  @override
  String get deleteAccountSubscription =>
      'Ihr Abonnement geht ohne Erstattung verloren. Die Sicherungskopien des Servers werden innerhalb von 30 Tagen davon bereinigt.';

  @override
  String get deleteAccountConfirm =>
      'Ich möchte mein Konto und alle seine Daten löschen';

  @override
  String get deleteAccountPassword => 'Passwort';

  @override
  String get deleteAccountNoPassword =>
      'Mit Google oder Apple erstelltes Konto: Die Löschung wird ohne erneute Anmeldung bestätigt.';

  @override
  String get deleteAccountDone =>
      'Ihr Konto und alle seine Daten sind gelöscht.';

  @override
  String get footerPrivacy => 'Datenschutz';

  @override
  String footerNavigator(String name) {
    return 'Navigator: $name';
  }

  @override
  String logOfBoat(String boat) {
    return 'Log von $boat';
  }

  @override
  String logOfSkipperBoat(String skipper, String boat) {
    return 'Log von $skipper auf $boat';
  }

  @override
  String logNumber(int number) {
    return 'Nr. $number · ';
  }

  @override
  String get logMonths => 'Jan,Feb,Mär,Apr,Mai,Jun,Jul,Aug,Sep,Okt,Nov,Dez';

  @override
  String get logUnderWay => 'unterwegs';

  @override
  String logMile(String miles) {
    return '$miles Meile';
  }

  @override
  String logMiles(String miles) {
    return '$miles Meilen';
  }

  @override
  String logTowards(String place) {
    return 'nach $place';
  }

  @override
  String get detailNumber => 'Nummer';

  @override
  String get detailInfoTitle => 'Informationen';

  @override
  String get detailMapTitle => 'Karte';

  @override
  String get backgroundTitle => 'Hintergrund';

  @override
  String get backgroundDefault =>
      'Standardbild: das Segelboot auf See. Sie können es durch Ihr eigenes Bild ersetzen, in der App und im Web.';

  @override
  String get backgroundCustom =>
      'Ihr Bild ist der Hintergrund der App und der Web-App, für dieses Konto.';

  @override
  String get backgroundFormat =>
      'Format: JPEG- oder PNG-Foto, höchstens 5 MB, mindestens 600 Pixel breit (1000 oder mehr empfohlen), vorzugsweise im Hochformat wie das Standardbild (1000 × 2787 Pixel). Es wird immer über die ganze Bildschirmbreite gezeigt, von oben: Der obere Teil des Bildes ist hinter der Leiste zu sehen. Unter dem Bild, wenn der Bildschirm länger ist, ist der Hintergrund hellblau.';

  @override
  String get backgroundChoose => 'Bild wählen';

  @override
  String get backgroundReplace => 'Bild ersetzen';

  @override
  String get backgroundReset => 'Zurück zum Standardbild';

  @override
  String get backgroundOffline =>
      'Keine Verbindung: Der Hintergrund kann geändert werden, sobald Internet verfügbar ist.';

  @override
  String get detailNext => 'Nächster';

  @override
  String get detailPrevious => 'Vorheriger';

  @override
  String get detailEdit => 'Ändern';

  @override
  String get detailEditTitle => 'Törn ändern';

  @override
  String get detailSkipperHint => 'Leer: Sie selbst.';

  @override
  String get detailStart => 'Beginn';

  @override
  String get detailEnd => 'Ende';

  @override
  String get detailHoursHint =>
      'Uhrzeit des Telefons. Das Ändern der Zeiten ändert Ihr Kontingent nicht; Positionen außerhalb der neuen Zeiten bleiben erhalten, werden aber nicht mehr auf dem Kurs gezeigt.';

  @override
  String get detailLaterFields =>
      'Ziel, Boot und Zeiten können geändert werden, sobald der Törn beendet ist.';

  @override
  String get detailEndBeforeStart =>
      'Das Ende kann nicht vor dem Beginn liegen.';

  @override
  String get detailSaved => 'Änderungen gespeichert.';

  @override
  String get detailAddTitle => 'Zum Logbuch hinzufügen';

  @override
  String get detailAddText => 'Text oder Information';

  @override
  String get detailAddPhoto => 'Foto hinzufügen';

  @override
  String get detailAddVoice => 'Sprachnotiz hinzufügen';

  @override
  String get detailAddHint =>
      'Der Eintrag erhält die Uhrzeit, zu der Sie ihn machen, und kommt ans Ende des Logbuchs.';

  @override
  String get detailAdd => 'Hinzufügen';

  @override
  String get detailAdded => 'Eintrag im Logbuch gespeichert.';

  @override
  String get detailAddPending =>
      'Eintrag auf dem Telefon gespeichert, wird gesendet, sobald die Verbindung zurück ist.';

  @override
  String get detailDelete => 'Törn löschen';

  @override
  String get detailDeleteConfirm =>
      'Diesen Törn löschen? Er kommt in den Papierkorb der Web-App, wo er 30 Tage lang wiederhergestellt werden kann; Ihre Freunde haben keinen Zugriff mehr darauf.';

  @override
  String get detailDeleted => 'Törn in den Papierkorb verschoben.';

  @override
  String distanceTravelled(String distance) {
    return 'Zurückgelegte Strecke: $distance Seemeilen';
  }

  @override
  String get publicLinkTitle => 'Öffentlicher Link';

  @override
  String get publicLinkHelp =>
      'Wer diesen Link hat, sieht diese Seite ohne Konto, nur lesend, ohne die Liste der Freunde.';

  @override
  String get publicLinkSetting => 'Öffentlicher Link für meine neuen Törns';

  @override
  String get publicLinkSettingHelp =>
      'Jeder Törn hat seinen eigenen Link: Wer ihn hat, sieht die Seite des Törns ohne Konto, bis drei Monate nach dessen Ende. Sie können ihn Törn für Törn ausschalten.';

  @override
  String get menuAccount => 'Mein Konto';

  @override
  String get accountEmail => 'E-Mail-Adresse:';

  @override
  String get accountEmailNotVerified => '(noch nicht bestätigt)';

  @override
  String get accountPhoneHint =>
      'Im internationalen Format, zum Beispiel +49 151 23456789. Es erhält eine Kopie der an Ihre Freunde gesendeten SMS.';

  @override
  String get accountReceiveSms =>
      'Die SMS der Törns erhalten, die ich mitverfolge';

  @override
  String get accountFollowTitle => 'Wenn ich einen Törn mitverfolge';

  @override
  String get accountFollowHelp =>
      'Diese Einstellungen gelten für alle Skipper, die Sie mitverfolgen. SOS-Alarme und Verspätungsalarme kommen immer an.';

  @override
  String get accountEmailsStart => 'E-Mail beim Beginn eines Törns';

  @override
  String get settingsBoats => 'Boote';

  @override
  String get settingsVoyageSms => 'Törns und SMS';

  @override
  String get boatsNone => 'Sie haben noch kein Boot.';

  @override
  String get boatAdd => 'Boot hinzufügen';

  @override
  String get boatNew => 'Neues Boot';

  @override
  String get boatType => 'Typ';

  @override
  String get boatSailboat => 'Segelboot';

  @override
  String get boatMotorboat => 'Motorboot';

  @override
  String get boatLengthFeet => 'Länge (Fuß)';

  @override
  String get boatWidthMeters => 'Breite (m)';

  @override
  String get boatAutonomy => 'Reichweite';

  @override
  String get boatFuel => 'Tankinhalt (L)';

  @override
  String get boatSpeed => 'Fahrt (Knoten)';

  @override
  String get boatDraftMeters => 'Tiefgang (m)';

  @override
  String get boatNumberInvalid => 'Ungültige Zahl';

  @override
  String get boatSaved => 'Boot gespeichert.';

  @override
  String get boatPhoto => 'Foto des Boots';

  @override
  String get boatPhotoChoose => 'Foto wählen';

  @override
  String get boatPhotoHint => 'JPEG-Foto, höchstens 5 MB.';

  @override
  String get boatDelete => 'Boot löschen';

  @override
  String get boatDeleteTitle => 'Dieses Boot löschen?';

  @override
  String boatDeleteBody(String nom) {
    return 'Das Boot „$nom“ wird endgültig gelöscht.';
  }

  @override
  String get boatDeleteTripsTitle => 'Auch seine Törns löschen?';

  @override
  String get boatDeleteConfirm => 'Löschen';

  @override
  String get boatDeleted => 'Boot gelöscht.';

  @override
  String get sosYourName => 'Ihr Name (optional)';

  @override
  String get continueWithoutPassword => 'Ohne Konto fortfahren';

  @override
  String get continueWithoutPasswordText =>
      'Beta-Warnhinweis, dann ein auf diesem Telefon gespeichertes Konto, ohne E-Mail und Passwort.';

  @override
  String get defaultAccountBanner =>
      'Konto ohne Passwort: verloren, wenn Sie das Telefon wechseln.';

  @override
  String get protectAccount => 'Mein Konto schützen';

  @override
  String get signInLink => 'Anmelden';

  @override
  String get firstLaunchTitle => 'Willkommen bei NautiLink';

  @override
  String get protectText =>
      'Fügen Sie eine E-Mail und ein Passwort hinzu, oder Ihr Google- oder Apple-Konto: Es bleibt dasselbe Konto, Ihre Daten bleiben erhalten.';

  @override
  String get protectDone =>
      'Konto geschützt. Bestätigen Sie Ihre Adresse mit dem per E-Mail gesendeten Link.';

  @override
  String get protectDoneProvider => 'Konto geschützt.';

  @override
  String get protectEmailTaken =>
      'Für diese Adresse gibt es bereits ein Konto: Es wurde ein Link an sie gesendet, um zu wählen, ob beide Konten zusammengeführt werden.';

  @override
  String get defaultAccountLabel => 'Kennung (für den Support anzugeben)';

  @override
  String get nameRequiredTitle => 'Ihr Name';

  @override
  String get nameRequiredText =>
      'Ihre Freunde sehen diesen Namen in den für Sie gesendeten Nachrichten.';

  @override
  String get phoneOptional => 'Telefon (optional)';

  @override
  String get limitFriends =>
      'Ein Konto ohne Passwort hat höchstens 2 Freunde. Schützen Sie Ihr Konto, um weitere hinzuzufügen.';

  @override
  String get subscribeProtect =>
      'Schützen Sie zuerst Ihr Konto, um ein Abonnement abzuschließen.';

  @override
  String get addFriendOffline =>
      'Ein Freund kann hinzugefügt werden, sobald Sie wieder online sind.';

  @override
  String get absorbTitle => 'Konto ohne Passwort auf diesem Telefon';

  @override
  String get absorbText =>
      'Dieses Telefon hatte ein Konto ohne Passwort, mit Freunden oder Törns. Diese zum Konto hinzufügen, bei dem Sie sich gerade angemeldet haben? Sonst bleibt es auf diesem Telefon und Sie finden es beim Abmelden wieder.';

  @override
  String get absorbMerge => 'Zusammenführen';

  @override
  String get absorbKeep => 'Auf diesem Telefon behalten';

  @override
  String get deleteAccountDefault =>
      'Konto ohne Passwort: Das Löschen wird ohne Passwort bestätigt.';

  @override
  String limitEmails(int n) {
    return 'Grenze von $n E-Mails pro Tag erreicht: Ihre Freunde erhalten heute keine NautiLink-E-Mails mehr für Sie.';
  }

  @override
  String get limitEmailsSms => 'SMS werden weiterhin gesendet.';

  @override
  String frequencySeconds(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count Sekunden',
      one: '1 Sekunde',
    );
    return '$_temp0';
  }

  @override
  String get positionFrequency => 'Häufigkeit der Positionen';

  @override
  String get positionFrequencyHelp =>
      'Je dichter die Positionen, desto genauer die Polare, aber desto mehr wird der Akku des Telefons verbraucht.';

  @override
  String get engine => 'Motor';

  @override
  String engineState(String state) {
    return 'Motor: $state';
  }

  @override
  String get engineOn => 'an';

  @override
  String get engineOff => 'aus';

  @override
  String get sails => 'Besegelung';

  @override
  String sailsState(String sails) {
    return 'Besegelung: $sails';
  }

  @override
  String get noSail => 'kein Segel';

  @override
  String get defaultSails =>
      'Großsegel,Genua,Symmetrischer Spinnaker,Asymmetrischer Spinnaker,Fock';

  @override
  String get otherSail => 'Anderes Segel';

  @override
  String get noSailsInSheet =>
      'Tragen Sie die Segel des Boots in sein Datenblatt ein, um sie hier anzukreuzen.';

  @override
  String get saveSails => 'Besegelung speichern';

  @override
  String get gust => 'Böe';

  @override
  String get wind => 'Wind';

  @override
  String windState(String wind) {
    return 'Wind: $wind';
  }

  @override
  String windValue(String speed, String direction) {
    return '$speed Knoten aus $direction°';
  }

  @override
  String get windForecast => 'Météo-France';

  @override
  String get windHelp =>
      'An Bord beobachteter wahrer Wind. Er ersetzt den Wind von Météo-France für die Polare eine Stunde lang.';

  @override
  String get windSpeedKnots => 'Stärke (Knoten)';

  @override
  String get windFrom => 'Aus (Grad)';

  @override
  String get saveWind => 'Wind speichern';

  @override
  String get windInvalid =>
      'Ungültiger Wind: Stärke 0 bis 100 Knoten, Richtung 0 bis 359 Grad.';

  @override
  String get boatSails => 'Segel (eins pro Zeile)';

  @override
  String get boatSailsHelp =>
      'Sie dienen der Schaltfläche „Besegelung“ während des Törns und der Polare.';

  @override
  String get boatPolar => 'Polare des Boots';

  @override
  String get voyagePolar => 'Polare des Törns';

  @override
  String get polarKnots => 'Knoten';

  @override
  String get polarPercent => '% des Windes';

  @override
  String get polarClassicForces => 'Übliche Stärken';

  @override
  String get polarVoyageForces => 'Stärken des Törns';

  @override
  String get polarAllSails => 'Alle Besegelungen';

  @override
  String polarNote(int count) {
    return 'Polare mit dem von Météo-France vorhergesagten Wind, außer mit „Wind“ eingegebenem Wind oder importierter Wetterdatei, und mit der Fahrt über Grund: die Strömung zählt; Zeiten unter Motor sind ausgeschlossen. $count Punkte.';
  }

  @override
  String get polarEmpty => 'Noch nicht genug Punkte für die Polare.';

  @override
  String get livePolar => 'Live-Polare';

  @override
  String get polarInfo => 'Info';

  @override
  String get polarAllures =>
      'Kurse des Bootes nach seiner Polare: Die gepunktete Kurve zeigt die optimale Geschwindigkeit je Kurs bei der aktuellen Windstärke; die grünen Linien den besten Am-Wind-Winkel, an Backbord und Steuerbord; die orangen Linien den besten Raumwind-Winkel: zum Ziel, wenn es bekannt ist (beste VMG zum Ziel, an Backbord und Steuerbord), sonst vor dem Wind. Diese Winkel ergeben die beste VMG (Velocity Made Good), also die tatsächliche Geschwindigkeit in Richtung Wind oder Ziel. Die erwartete Leistung hängt von der Windstärke ab: Jede Kurve der Polare entspricht einer Windstärke. Meiden Sie die Winkel, bei denen die Kurve nahe am Mittelpunkt liegt, vor allem gegen den Wind: Dort kommt das Boot kaum voran.';

  @override
  String get replay => 'Abspielen';

  @override
  String get replayPolar => 'Polare abspielen';

  @override
  String get livePolarHelp =>
      'Die Polare wird alle 5 Sekunden mit dem GPS des Telefons aktualisiert, auch ohne Netz. Punkte der letzten 10 Minuten verblassen mit der Zeit; der rote Punkt ist der aktuelle Moment.';

  @override
  String get replayPolarHelp =>
      '„Abspielen“ zeigt, wie die Polare entstanden ist.';

  @override
  String polarPoints(int count) {
    return '$count Punkte.';
  }

  @override
  String get polarUnavailable =>
      'Polare im Moment nicht verfügbar: Verbindung prüfen.';

  @override
  String get polarTrueWind => 'Wahrer Wind';

  @override
  String get polarStarboard => 'Steuerbordbug';

  @override
  String get polarPort => 'Backbordbug';

  @override
  String get polarKnotsShort => 'kn';

  @override
  String get pointCloseHauledTight => 'Hoch am Wind';

  @override
  String get pointCloseHauled => 'Am Wind';

  @override
  String get pointCloseReach => 'Halber Am-Wind';

  @override
  String get pointBeamReachOpen => 'Raumschots';

  @override
  String get pointBeam => 'Halber Wind';

  @override
  String get pointBroadReach => 'Raumer Wind';

  @override
  String get pointRunning => 'Vor dem Wind';

  @override
  String get exportPolar => 'Polare';

  @override
  String seaStateLine(String state, String height) {
    return '$state $height m';
  }

  @override
  String latestWind(String wind, String cardinal, String time, String source) {
    return '$wind ($cardinal)\n$source $time';
  }

  @override
  String get forecastWindLegend => 'Vorhergesagter Wind';

  @override
  String get compassPoints =>
      'N,NNO,NO,ONO,O,OSO,SO,SSO,S,SSW,SW,WSW,W,WNW,NW,NNW';

  @override
  String get compassPointsFull =>
      'Nord,Nordnordost,Nordost,Ostnordost,Ost,Ostsüdost,Südost,Südsüdost,Süd,Südsüdwest,Südwest,Westsüdwest,West,Westnordwest,Nordwest,Nordnordwest';

  @override
  String latestWindShort(String force, String gusts, String direction) {
    return 'Wind $force kn, Böen $gusts kn, $direction°';
  }

  @override
  String latestWindShortNoGusts(String force, String direction) {
    return 'Wind $force kn, $direction°';
  }

  @override
  String get monthsShort => 'Jan,Feb,Mär,Apr,Mai,Jun,Jul,Aug,Sep,Okt,Nov,Dez';

  @override
  String get phoneNetwork => 'Netz meines Telefons';

  @override
  String get phoneNetworkChoose => 'Meinen Anbieter wählen';

  @override
  String get phoneNetworkHelpAndroid =>
      'Vorgeschlagen anhand der SIM-Karte für SMS. Gilt nur für dieses Telefon: Es dient der Mobilfunkabdeckung in Warnmeldungen und auf Karten.';

  @override
  String get phoneNetworkHelpIphone =>
      'Das iPhone gibt Apps den Anbieter nicht bekannt: Wählen Sie ihn selbst. Gilt nur für dieses Telefon: Er dient der Mobilfunkabdeckung in Warnmeldungen und auf Karten.';

  @override
  String get networkUnknown => 'Ich weiß es nicht';

  @override
  String get coverageButton => 'Abdeckung';

  @override
  String get coveragePointNone => 'Keine Abdeckungskarte für diesen Punkt.';

  @override
  String get coverageLevelNone => 'keine';

  @override
  String get coverageUseInternet => 'Internet';

  @override
  String get coverageUseSms => 'Anrufe und SMS';

  @override
  String get mapMyPosition => 'Mein Standort';

  @override
  String get mapPositionDenied => 'Standort nicht verfügbar: Ortung erlauben.';

  @override
  String get mapHeadingUnknown =>
      'Kurs unbekannt: erscheint, wenn das Boot fährt.';

  @override
  String get coverageHide => 'Abdeckung ausblenden';

  @override
  String get coverageVeryGood => 'sehr gute Abdeckung';

  @override
  String get coverageGood => 'gute Abdeckung';

  @override
  String get coverageLimited => 'eingeschränkte Abdeckung';

  @override
  String get coverageNone => 'transparent: der Arcep unbekanntes Gebiet';

  @override
  String get coverageHatching =>
      'Schraffur \\: Internet · Schraffur /: Anrufe und SMS · gekreuzt: beides';

  @override
  String coverageSource(String quarter) {
    return 'Quelle: Arcep, Mon réseau mobile, $quarter';
  }

  @override
  String get coverageSourceNoQuarter => 'Quelle: Arcep, Mon réseau mobile';

  @override
  String get coverageDisclaimer =>
      'Theoretische Karte der Arcep, die nichts garantiert.';

  @override
  String get coverageNoOperator =>
      'Das Netz Ihres Telefons ist unbekannt: Die Abdeckung von Orange wird angezeigt. Wählen Sie Ihres unter „Einstellungen“.';

  @override
  String get lateSegments => 'Verspätet eingetroffene Positionen (kein Netz?)';

  @override
  String get contributeGaps => 'Zur Karte der Funklöcher beitragen';

  @override
  String get contributeGapsHelp =>
      'Wenn aktiviert, fließen die verspätet eingetroffenen Positionen Ihrer Navigationen (kein Netz) ohne Ihren Namen in die Karte der Funklöcher ein: Der Server speichert nur Zählwerte pro 100-m-Feld. Ist die Option deaktiviert, zählen sie nicht mehr.';

  @override
  String get networkGapsLegend =>
      'Netz oft nicht vorhanden (Positionen der Nutzer)';

  @override
  String sosPositionSms(String boat, String position, String time) {
    return 'SOS $boat: GPS-Position $position um $time';
  }

  @override
  String sosPositionChosenSms(String boat, String position, String time) {
    return 'SOS $boat: Position $position um $time (auf der Karte gewählt)';
  }

  @override
  String get sosPositionChooseOnMap => 'SOS-Position auf der Karte wählen';

  @override
  String sosPositionSent(String position, String time) {
    return 'SOS-Position gesendet: $position um $time.';
  }

  @override
  String get positionCauseDenied =>
      'Position nicht gesendet: Standortzugriff für NautiLink verweigert.';

  @override
  String get positionCauseOff =>
      'Position nicht gesendet: Standort des Telefons ausgeschaltet.';

  @override
  String get positionCauseTimeout =>
      'Position nicht gesendet: Zeit überschritten, das GPS hat nicht geantwortet.';

  @override
  String get positionMapTitle => 'Position auf der Karte';

  @override
  String get positionMapHint =>
      'Tippen Sie auf die Karte, um die Position zu setzen.';

  @override
  String get positionChosenOnMap => 'auf der Karte gewählt';

  @override
  String get myDataTitle => 'Meine Daten';

  @override
  String get myDataExportJson => 'Meine Daten exportieren (JSON)';

  @override
  String get myDataExportGpx => 'Meine Tracks exportieren (GPX)';

  @override
  String get trashTitle => 'Papierkorb';

  @override
  String get trashHint =>
      'Ein gelöschter Törn bleibt 30 Tage hier und wird dann endgültig gelöscht. Ihre Freunde haben keinen Zugriff darauf, solange er im Papierkorb ist.';

  @override
  String get trashEmpty => 'Der Papierkorb ist leer.';

  @override
  String get trashRestore => 'Wiederherstellen';

  @override
  String trashDeletedOn(String date) {
    return 'Endgültige Löschung am $date';
  }

  @override
  String get trashRestored => 'Törn wiederhergestellt.';

  @override
  String get forumMenu => 'Forum';

  @override
  String get rateMenu => 'NautiLink bewerten';

  @override
  String get smsServerTitle => 'Von NautiLink gesendete SMS';

  @override
  String get smsServerHint =>
      'SMS, die Ihr Telefon nicht gesendet hat: NautiLink sendet sie an seiner Stelle, mit dem Abonnement.';

  @override
  String get smsServerTypeOverdue => 'Verspätungsalarm';

  @override
  String get smsServerTypeStart => 'Beginn';

  @override
  String get smsServerTypeEnd => 'Ende';

  @override
  String get smsServerTypePosition => 'Position';

  @override
  String get smsServerTypeNote => 'Notiz';

  @override
  String get smsServerTypePhoto => 'Foto';

  @override
  String get smsServerTypeVoice => 'Sprachnotiz';

  @override
  String get smsServerTypeIncident => 'Vorfall - Schaden';

  @override
  String get smsServerDelivered => 'Empfangen';

  @override
  String get smsServerNotDelivered => 'Nicht empfangen';

  @override
  String get smsServerPending => 'Zu senden';

  @override
  String get smsServerSent => 'Gesendet';

  @override
  String get smsServerFailed => 'Fehlgeschlagen';

  @override
  String get smsServerLimit => 'Nicht gesendet: Obergrenze erreicht';

  @override
  String get smsServerNoSubscription => 'Nicht gesendet: nur mit Abonnement';

  @override
  String get smsServerNotSetUp =>
      'Nicht gesendet: Server-SMS nicht eingerichtet';

  @override
  String get accountUnsubscribed =>
      'Sie haben sich abgemeldet: NautiLink sendet keine E-Mails mehr an diese Adresse, außer SOS-Alarmen, Adressbestätigung und vergessenem Passwort.';

  @override
  String get accountResubscribe => 'NautiLink-E-Mails wieder erhalten';

  @override
  String distanceNmOne(String distance) {
    return '$distance Seemeile';
  }

  @override
  String get mapRecenter => 'Zentrieren';

  @override
  String get mapCoverage => 'Netzabdeckung';

  @override
  String get allureHeadToWind => 'Im Wind';

  @override
  String get allureCloseHauled => 'Am Wind';

  @override
  String get allureCloseReach => 'Halber Am-Wind';

  @override
  String get allureBeamReach => 'Halber Wind';

  @override
  String get allureBroadReach => 'Raumschots';

  @override
  String get allureDeepReach => 'Raumer Wind';

  @override
  String get allureRunning => 'Vor dem Wind';

  @override
  String get allureHeadToWindHelp =>
      'Das Segelboot kann nicht gegen den Wind fahren';

  @override
  String get allureCloseHauledHelp => 'Wind von vorn, Segel dicht geholt';

  @override
  String get allureCloseReachHelp => 'Wind etwas raumer als am Wind';

  @override
  String get allureBeamReachHelp => 'Wind quer zum Boot';

  @override
  String get allureBroadReachHelp => 'Wind schräg von achtern';

  @override
  String get allureDeepReachHelp => 'Wind weit von achtern';

  @override
  String get allureRunningHelp => 'Wind genau von achtern';

  @override
  String get allureColumn => 'Kurs';

  @override
  String get allureAngleColumn => 'Windwinkel';

  @override
  String get allureDescriptionColumn => 'Beschreibung';

  @override
  String get instrumentsButton => 'Instrumente';

  @override
  String get instrumentRose => 'Kompass & Kurven';

  @override
  String get instrumentPrevious => 'Vorheriges Instrument';

  @override
  String get instrumentNext => 'Nächstes Instrument';

  @override
  String get instrumentTangage => 'Stampfen & Rollen';

  @override
  String get tangageRoll => 'Rollen (Krängung)';

  @override
  String get tangagePitch => 'Stampfen';

  @override
  String get tangagePort => 'Backbord';

  @override
  String get tangageStarboard => 'Steuerbord';

  @override
  String get tangageBowUp => 'Bug oben';

  @override
  String get tangageBowDown => 'Bug unten';

  @override
  String get tangageLevel => 'eben';

  @override
  String get tangageUnavailable =>
      'Bewegungssensor auf diesem Gerät nicht verfügbar.';

  @override
  String get tangageMax => 'Letzte maximale Krängung';

  @override
  String get tangageLegend =>
      'Rollen (blau) und Stampfen (türkis) · letzte 2 Minuten';

  @override
  String get curvesHeading => 'Kurs';

  @override
  String get curvesLive => 'Live';

  @override
  String get curvesDegrees => 'Grad';

  @override
  String curvesShown(String duree) {
    return '$duree angezeigt';
  }

  @override
  String curvesShownBefore(String duree, String heure) {
    return '$duree angezeigt, vor $heure';
  }

  @override
  String get mignonSetting => 'Maskottchen';

  @override
  String get mignonHint =>
      'Eine kleine Figur spaziert über die Bildschirme; tippe sie an, um die nächste zu sehen.';

  @override
  String get routeComputing => 'Segelroute wird berechnet…';

  @override
  String get routeTitle => 'Segelroute';

  @override
  String get routeTacks => 'Wenden';

  @override
  String get routePolarBoat => 'Polare dieses Bootes.';

  @override
  String get routePolarGeneric =>
      'Standardpolare: nicht genug Messungen dieses Bootes.';

  @override
  String get routeWind => 'Vorhergesagter Wind';

  @override
  String get routeDepthsWarning =>
      'Wassertiefen und Gefahren werden nicht berücksichtigt.';

  @override
  String get routeNoWind => 'Kein Wind bekannt: keine Route vorgeschlagen.';

  @override
  String get routeLightWind => 'Zu wenig Wind: keine Route vorgeschlagen.';

  @override
  String get routeNoCoast => 'Küste hier unbekannt: keine Route vorgeschlagen.';

  @override
  String get routeTooFar =>
      'Ziel mehr als 30 Seemeilen entfernt: keine Route vorgeschlagen.';

  @override
  String get routeStartOnLand =>
      'Position laut Karte an Land: keine Route vorgeschlagen.';

  @override
  String get routeEndOnLand => 'Ziel an Land: keine Route vorgeschlagen.';

  @override
  String get routeUnreachable =>
      'Ziel ohne Küstenberührung nicht erreichbar: keine Route vorgeschlagen.';

  @override
  String get routeError =>
      'Segelroute nicht verfügbar: kein Netz oder Server nicht erreichbar.';

  @override
  String get routeOffline =>
      'Offline: weniger sichere Route, nach den Kartenbildern auf dem Telefon.';

  @override
  String get mapPointAdd => 'Punkt in der Kartenmitte setzen';

  @override
  String get mapPointRemove => 'Punkt entfernen';

  @override
  String get instrumentMeteo => 'Wetter';

  @override
  String get meteoAir => 'Luft';

  @override
  String get meteoWater => 'Wasser';

  @override
  String get meteoUnavailable => 'nicht verfügbar';

  @override
  String get meteoStorm => 'Sturm';

  @override
  String get meteoFair => 'Schön';

  @override
  String get meteoStable => 'Gleichbleibend';

  @override
  String get meteoRiseSlow => 'Langsam steigend';

  @override
  String get meteoRiseFast => 'Schnell steigend';

  @override
  String get meteoFallSlow => 'Langsam fallend';

  @override
  String get meteoFallFast => 'Schnell fallend — Sturm möglich';

  @override
  String get meteoPressureUnavailable => 'Luftdruck nicht verfügbar';

  @override
  String get meteoTrendUnavailable => 'Tendenz nicht verfügbar';

  @override
  String get meteoCurve => 'Luftdruck der letzten 3 Stunden';

  @override
  String get meteoSourceSensor => 'Sensor des Telefons';

  @override
  String get meteoSourceWeather => 'Wetterdienst';

  @override
  String get meteoPer3h => 'hPa / 3 h';

  @override
  String get meteoWind => 'Wind';

  @override
  String get meteoWaves => 'Wellen';

  @override
  String get meteoKnots => 'Knoten';

  @override
  String meteoGusts(String speed) {
    return 'Böen $speed Knoten';
  }

  @override
  String get meteoGustsUnavailable => 'Böen nicht verfügbar';

  @override
  String meteoSeaState(String state) {
    return '$state';
  }

  @override
  String meteoWindModel(String model) {
    return 'Wind: $model';
  }

  @override
  String meteoWaveModel(String model) {
    return 'Wellen: $model';
  }

  @override
  String meteoForecast(String time) {
    return 'Vorhersage vom $time';
  }

  @override
  String meteoReadAgo(int minutes) {
    return 'Wetter vor $minutes Min. abgerufen.';
  }

  @override
  String get meteoWaterNone => 'Wassertemperatur: keine Quelle.';

  @override
  String get meteoAltitude => 'GPS-Höhe';

  @override
  String meteoSeaLevel(String pression) {
    return 'Auf Meereshöhe · gemessen: $pression hPa';
  }

  @override
  String get meteoNotCorrected => 'Luftdruck nicht höhenkorrigiert';

  @override
  String get meteoLoading => 'Wetter wird geladen…';

  @override
  String get meteoOffline => 'Das Wetter konnte nicht abgerufen werden.';

  @override
  String curvesDiagnostic(String position, String vitesse, String source) {
    return 'Unsicherheit: Position ± $position m, Geschwindigkeit ± $vitesse m/s · Quelle: $source';
  }

  @override
  String get curvesSourcePositions => 'Positionen';

  @override
  String get compassMention => 'Kompass';

  @override
  String get compassNotAligned => 'Kompass nicht abgeglichen';

  @override
  String get compassSetting => 'Kurs per Kompass';

  @override
  String get compassHint =>
      'Solange das GPS auf sich warten lässt oder bei sehr geringer Fahrt kommt der Kurs vom Kompass des Telefons. Die Einstellung bleibt auf diesem Gerät.';

  @override
  String get gpsDelayTitle => 'GPS-Positionen';

  @override
  String get gpsDelayHint =>
      'Zeit zwischen zwei während eines Törns gesendeten Positionen. Gilt für danach begonnene Törns.';

  @override
  String get gpsCruise => 'Fahrtensegeln';

  @override
  String get gpsCruiseHint => 'Schont den Akku';

  @override
  String get gpsNormal => 'Normal';

  @override
  String get gpsNormalHint => 'Übliche Einstellung';

  @override
  String get gpsRace => 'Regatta';

  @override
  String get gpsRaceHint => 'Genaue Spur, mehr Akkuverbrauch';

  @override
  String get gpsCustom => 'Benutzerdefiniert';

  @override
  String get gpsCustomHint => 'Ihre Wahl';

  @override
  String get gpsBatteryWarning =>
      'Unter 1 Minute entlädt sich der Akku viel schneller und das Senden verbraucht mehr mobile Daten.';
}
