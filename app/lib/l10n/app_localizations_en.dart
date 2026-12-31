// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

  @override
  String get appTitle => 'NautiLink';

  @override
  String get demoBanner => 'Beta version · Demo: nothing is actually sent';

  @override
  String get sponsorText => 'Sponsored by the SRT';

  @override
  String get sponsorLogoLabel => 'SRT burgee';

  @override
  String get rightsReserved => 'All rights reserved';

  @override
  String buildInfo(String version, String build, String commit) {
    return 'V$version · build $build · commit $commit';
  }

  @override
  String get buildLocal => 'local build';

  @override
  String buildCommit(String commit) {
    return 'Commit $commit';
  }

  @override
  String get footerSiteLink => 'NautiLink website';

  @override
  String get sosButton => 'SOS - Mayday';

  @override
  String get panButton => 'PAN - Incident';

  @override
  String get cancel => 'Cancel';

  @override
  String get close => 'Close';

  @override
  String get ok => 'OK';

  @override
  String get continueLabel => 'Continue';

  @override
  String get save => 'Save';

  @override
  String get back => 'Back';

  @override
  String get noVoyageInProgress => 'No voyage in progress.';

  @override
  String get logbook => 'Logbook';

  @override
  String get voyageParams => 'Voyage settings';

  @override
  String get voyageParamsSaved =>
      'Voyage settings saved and recorded in the logbook.';

  @override
  String get voyageParamsPending =>
      'Voyage settings kept on the phone, sent when the connection returns.';

  @override
  String distanceNm(String distance) {
    return '$distance nautical miles';
  }

  @override
  String get chooseTitle => 'NautiLink · demo';

  @override
  String get chooseQuestion => 'What would you like to try?';

  @override
  String get chooseNavigatorTitle => 'The skipper on board';

  @override
  String get chooseNavigatorText =>
      'The mobile app: start a voyage, send your position, take notes, trigger an SOS.';

  @override
  String get chooseFollowerTitle => 'The friend, in the web app';

  @override
  String get chooseFollowerText =>
      'The dashboard: current and past voyages, track map, logbook.';

  @override
  String get warningTitle => 'Warning';

  @override
  String get warningHeading => 'Beta version and liability';

  @override
  String get warningSection1Title => '1. Beta version';

  @override
  String get warningSection1Body =>
      'NautiLink is currently offered as a beta version, that is, in a testing phase. Its features (position tracking, sending text messages and e-mails, SOS alerts, logbook) may suffer errors, delays or interruptions, due in particular to mobile network coverage, Internet access, GPS reception, or the state or settings of the phone. Continuity and accuracy of the service are not guaranteed during this phase.';

  @override
  String get warningSection2Title => '2. NautiLink is not safety equipment';

  @override
  String get warningSection2Body =>
      'NautiLink is not safety equipment within the meaning of maritime regulations. It replaces neither the mandatory safety equipment (VHF radio, signalling devices, distress beacon, etc.) nor the official alert procedures. In distress, first alert the rescue services on VHF channel 16, 196 or 112. An alert sent by NautiLink, or its failure to be sent, cannot be considered an alert to the rescue services.';

  @override
  String get warningSection3Title => '3. Skipper\'s responsibility';

  @override
  String get warningSection3Body =>
      'The skipper remains solely responsible for handling the vessel, the safety of the people on board, preparing the trip and complying with the regulations in force.';

  @override
  String get warningSection4Title => '4. Limitation of liability';

  @override
  String get warningSection4Body =>
      'To the fullest extent permitted by law, the publisher of NautiLink cannot be held liable for indirect damage resulting from a malfunction, interruption or unavailability of the service, or from use of the app that does not comply with its purpose or with this warning.\n\nThis limitation does not apply to personal injury, nor in the event of gross negligence or wilful misconduct by the publisher. It does not deprive users who are consumers of the rights granted to them by law, in particular the French Consumer Code, which cannot be waived.';

  @override
  String get warningAccept => 'I have read and accept this warning';

  @override
  String get menuContacts => 'My friends';

  @override
  String get menuSettings => 'Settings';

  @override
  String get menuQuota => 'Plan and subscription';

  @override
  String get menuDashboard => 'Dashboard (Web)';

  @override
  String get homeFreeVersion => 'Free version';

  @override
  String get homeSubscriberVersion => 'Subscriber version';

  @override
  String get startVoyage => 'Start voyage';

  @override
  String get resumeVoyage => 'Resume last voyage';

  @override
  String get savedVoyages => 'Saved voyages';

  @override
  String get relaunchVoyage => 'Resume';

  @override
  String get logNav => 'Log';

  @override
  String get homeDistressHint =>
      'In distress, first call on VHF channel 16 or 196.';

  @override
  String get homeSecurityMemo => 'Safety at sea memo';

  @override
  String get firstVoyageTitle => 'Before your first voyage';

  @override
  String get firstVoyageText =>
      'NautiLink is a beta version and is not safety equipment. In distress, first alert the rescue services on VHF channel 16 or 196.';

  @override
  String get understood => 'I understand';

  @override
  String get defaultFrequency => 'Default frequency';

  @override
  String get sosAlwaysSent =>
      'SOS text messages are always sent, whatever these settings.';

  @override
  String get smsEnabled => 'Text messages on';

  @override
  String get quotaHeading => 'Free sailing, with no time limit';

  @override
  String get subscriptionTitle => 'Subscription';

  @override
  String get subscriptionText =>
      '€15 for 10 years, no automatic renewal: photos and voice notes kept with no time limit, and text messages sent by NautiLink when your phone did not send them (SOS, overdue alert, start, end).';

  @override
  String get freeOfferText =>
      'Photos and voice notes: kept for at least 7 days, then the oldest may be erased from the server if space runs out. NautiLink sends no text message from its server, even for an SOS: it goes by e-mail, by notification and by your phone\'s text messages.';

  @override
  String get mediaErased =>
      'File erased from the server: more than 7 days old, free version.';

  @override
  String get subscriptionMore => 'Learn more about the subscription';

  @override
  String get menuSosHistory => 'SOS alerts';

  @override
  String get menuAssistance => 'Help';

  @override
  String get menuCoverage => 'Network coverage';

  @override
  String get contactAdd => 'Add a contact';

  @override
  String get contactName => 'Name';

  @override
  String get contactPhone => 'Phone';

  @override
  String get contactEmail => 'E-mail';

  @override
  String get contactPhoneOrEmail =>
      'Enter a phone number or an e-mail address.';

  @override
  String get contactSave => 'Save';

  @override
  String get contactDelete => 'Delete contact';

  @override
  String contactDeleteConfirm(String name) {
    return 'Delete $name from your contacts? Their access to your voyages is removed.';
  }

  @override
  String get contactPending =>
      'Change kept on the phone, sent when back online';

  @override
  String get contactsOffline =>
      'Offline: list kept on the phone, usable for SOS; your changes will be sent when back online.';

  @override
  String contactRefused(String message) {
    return 'Change refused by the server: $message';
  }

  @override
  String get followerNeedsVerifiedEmail =>
      'Confirm your e-mail address to invite your friends to follow your voyages.';

  @override
  String get scopeTitle => 'What the friend sees';

  @override
  String get scopeNavigator =>
      'All my voyages (present and future, history included)';

  @override
  String get scopeVoyage => 'A single voyage';

  @override
  String get scopeChooseVoyage => 'Voyage';

  @override
  String get scopeNoVoyage => 'No voyage to share yet.';

  @override
  String get scopeChange => 'Change scope';

  @override
  String get invitationNone => 'Not invited yet';

  @override
  String get invitationSent => 'Invitation sent, not accepted yet';

  @override
  String get invitationNotSent => 'Invitation not sent';

  @override
  String get invitationAccepted => 'Invitation accepted';

  @override
  String get invitationCancelled => 'Invitation cancelled';

  @override
  String get invitationExpired =>
      'Invitation expired: valid for one month, it was not accepted';

  @override
  String get invitationResend => 'Resend invitation';

  @override
  String get invitationResendOffline =>
      'The invitation cannot be resent while offline.';

  @override
  String get inviteByEmail => 'Invite by e-mail';

  @override
  String get inviteByPhone => 'Invite by phone';

  @override
  String invitationEmailSent(String email) {
    return 'Invitation e-mailed to $email, with a copy to your address.';
  }

  @override
  String get invitationLink => 'Invitation link to pass on';

  @override
  String get invitationLinkHint =>
      'This link leads to signing in or creating a NautiLink account; it is never public access.';

  @override
  String get invitationSendSms => 'Send by SMS';

  @override
  String get invitationCopyLink => 'Copy link';

  @override
  String get linkCopied => 'Link copied.';

  @override
  String get invitationCancel => 'Cancel invitation';

  @override
  String get followerRemove => 'Remove friend from all my voyages';

  @override
  String followerRemoveConfirm(String name) {
    return 'Remove $name from all your voyages, present and future? This takes effect immediately.';
  }

  @override
  String get smsInviteOffline =>
      'SMS invitation not possible offline: the link comes from the server.';

  @override
  String get settingsSynced =>
      'Settings synced with the Web; offline, the change is sent when back online.';

  @override
  String get settingsIphone =>
      'On iPhone, text messages open prefilled and you tap “Send”.';

  @override
  String get sosHistoryEmpty => 'No SOS alert.';

  @override
  String sosHistoryOffline(String date) {
    return 'Offline: alerts from this phone and last history received on $date.';
  }

  @override
  String sosAlertTitle(String date) {
    return 'SOS · $date';
  }

  @override
  String get sosAlertPending =>
      'Alert still on the phone, sent when back online';

  @override
  String get sosPositionLast => 'Last known position';

  @override
  String get sosPositionNone => 'No position';

  @override
  String get sosSmsPending => 'pending';

  @override
  String get sosHistorySmsAccepted => 'accepted for sending';

  @override
  String get sosSmsDelivered => 'delivery confirmed';

  @override
  String get sosSmsFailed => 'failed';

  @override
  String sosEmailsSent(String count) {
    return 'E-mail sent to $count address(es)';
  }

  @override
  String sosHistoryProblem(String text) {
    return 'Problem: $text';
  }

  @override
  String get assistanceWrite => 'Write to the NautiLink team';

  @override
  String get assistanceWriteHint => 'By e-mail: contact@nautilink.org';

  @override
  String get assistanceOffline =>
      'Contacting the team is not possible without Internet.';

  @override
  String get assistanceWarning => 'Beta warning';

  @override
  String get assistanceMemoHint => 'VHF channel 16, 196';

  @override
  String get subscribe => 'Subscribe';

  @override
  String get subscribeNotYet =>
      'Buying the subscription through Google Play or the App Store is not open in the app yet.';

  @override
  String get subscribeOffline =>
      'Subscribing is not possible without Internet.';

  @override
  String get boat => 'Boat';

  @override
  String get destinationOptional => 'Destination (optional)';

  @override
  String get destinationHint => 'Address or place';

  @override
  String get personsOnBoard => 'People on board';

  @override
  String get onePersonLess => 'One person fewer';

  @override
  String get onePersonMore => 'One more person';

  @override
  String get autoFrequency => 'Automatic sending frequency';

  @override
  String get alertedPersons => 'People alerted';

  @override
  String get addPerson => 'Add a person';

  @override
  String get voyageSettings => 'Settings for this voyage';

  @override
  String get noSosChecked =>
      'No friend checked: nobody will receive your SOS text messages.';

  @override
  String get sendStart => 'Start of voyage';

  @override
  String get addPersonText =>
      'The person joins your friends and will be alerted during this voyage.';

  @override
  String get name => 'Name';

  @override
  String get phone => 'Phone';

  @override
  String get email => 'E-mail';

  @override
  String get emailOrName => 'E-mail or name';

  @override
  String get phoneNeededForSos =>
      'A phone number is needed to receive SOS text messages.';

  @override
  String get add => 'Add';

  @override
  String get smsPrefilled => 'Text message prefilled for your friends';

  @override
  String get smsDisabled => 'Text messages off';

  @override
  String get serverSent => 'Server: sent';

  @override
  String get nothingReallySent => '(demo: nothing is actually sent)';

  @override
  String get voyageEnded => 'Voyage over?';

  @override
  String get stationaryText =>
      'You have not moved more than 10 metres in 2 hours.';

  @override
  String get endVoyage => 'End voyage';

  @override
  String get realEndQuestion => 'When did the voyage really end?';

  @override
  String get changeTime => 'Change the time';

  @override
  String get alwaysTitle => 'Warn you if the app is closed';

  @override
  String get alwaysExplain =>
      'To warn you if NautiLink is closed during a voyage, the iPhone will ask you to allow location \"Always\".';

  @override
  String get resumeNotifTitle => 'NautiLink';

  @override
  String get resumeNotifText =>
      'Voyage in progress: reopen NautiLink to keep sending your positions.';

  @override
  String get alwaysRefused =>
      'Location \"Always\" not allowed: NautiLink cannot warn you if it is closed during a voyage.';

  @override
  String get openPhoneSettings => 'Open settings';

  @override
  String batteryAlarmTitle(int n) {
    return 'Battery at $n%';
  }

  @override
  String get batteryAlarmText =>
      'This mode reads the GPS very often and uses a lot of battery. Leave it and stay on the voyage screen.';

  @override
  String get batteryAlarmLeave => 'Leave this screen';

  @override
  String get batteryAlarmStay => 'Stay';

  @override
  String get endVoyageQuestion => 'End the voyage?';

  @override
  String get end => 'End';

  @override
  String get validateSend => 'Send';

  @override
  String get demoMenu => 'Demo';

  @override
  String get demoStationary => 'Demo: simulate 2 h without moving';

  @override
  String get sinceStart => 'Since start';

  @override
  String get sendPosition => 'Send position';

  @override
  String get positionButton => 'Position';

  @override
  String get mapButton => 'Map';

  @override
  String get mapWaitingPosition => 'Waiting for position…';

  @override
  String get speedCourseButton => 'Speed & course';

  @override
  String get speedLabel => 'Speed';

  @override
  String get courseLabel => 'Course';

  @override
  String get rawGpsLabel => 'Raw GPS';

  @override
  String get knotsUnit => 'knots';

  @override
  String get speedUnitSetting => 'Speed unit';

  @override
  String get speedUnitHint =>
      'For the “Speed & course” screen; kept on this phone.';

  @override
  String get mapCacheSetting => 'Map cache';

  @override
  String get mapCacheHint =>
      'Map backgrounds kept on this phone, even without network; at startup, those within 15 nautical miles of you are downloaded or updated. Maximum size applied at the next start.';

  @override
  String mapCacheSize(int n) {
    return '$n MB';
  }

  @override
  String get courseLastMinutes => 'Course over the last 10 minutes';

  @override
  String get fullScreenOpen => 'Show full screen';

  @override
  String get fullScreenClose => 'Back to speed and course';

  @override
  String get nightMode => 'Night mode';

  @override
  String get dayMode => 'Day mode';

  @override
  String get backToMessages => 'Back';

  @override
  String get positionSent => 'Position sent';

  @override
  String get noteButton => 'Note';

  @override
  String get noteTitle => 'Note';

  @override
  String get noteHint => 'Your note';

  @override
  String get noteSent => 'Note sent';

  @override
  String get incidentHint => 'Describe the incident or damage (optional)';

  @override
  String get incidentAttachment => 'Attachment (optional)';

  @override
  String get attachmentNone => 'None';

  @override
  String get attachmentPhoto => 'Photo';

  @override
  String get attachmentVoice => 'Voice note';

  @override
  String get incidentSent => 'Incident or damage sent';

  @override
  String get photoButton => 'Photo';

  @override
  String get photoTake => 'Take a photo';

  @override
  String get photoChoose => 'Choose from my photos';

  @override
  String get photoSent => 'Photo sent';

  @override
  String get voiceButton => 'Voice';

  @override
  String get voiceSent => 'Voice note sent';

  @override
  String get recording => 'Recording';

  @override
  String get recordingHint =>
      '1 minute at most. Your voice is sent as is, without transcription.';

  @override
  String get stopAndSend => 'Stop and send';

  @override
  String get photo => 'Photo';

  @override
  String samplePhoto(String time) {
    return '$time · sample photo';
  }

  @override
  String get listenVoice => 'Voice note playback';

  @override
  String get recordingDefault => 'Recording';

  @override
  String noSoundRecorded(String recording) {
    return '$recording\nDemo: no sound is recorded.';
  }

  @override
  String get sosQuestion => 'Send an SOS - Mayday?';

  @override
  String get sosConfirmText =>
      'Your friends will receive your position and the boat\'s details. Also alert the rescue services: VHF channel 16 or 196.';

  @override
  String get sosProblem => 'Problem encountered (optional)';

  @override
  String get sosProblemHint => 'Leak, engine failure, injury…';

  @override
  String sosProblemTemplate(String boat) {
    return 'Distress on $boat: ';
  }

  @override
  String incidentTemplate(String boat) {
    return 'Damage on $boat: ';
  }

  @override
  String sosSmsProcedure(String name, String phone) {
    return 'First call $name on $phone, then, if there is no answer, alert the rescue services: VHF channel 16 or 196 (CROSS).';
  }

  @override
  String sosSmsProcedureNoPhone(String name) {
    return 'First call $name, then, if there is no answer, alert the rescue services: VHF channel 16 or 196 (CROSS).';
  }

  @override
  String get sosConfirm => 'Confirm SOS';

  @override
  String get sosAfterTitle => 'What to do now';

  @override
  String get sosAfterIntro =>
      'Your SOS has been sent to your friends. It does not replace the rescue services.';

  @override
  String get sosAfterStep1 =>
      'Alert the rescue services now: VHF channel 16 (or the DSC distress button of the VHF), or phone 196 (CROSS), 112 if 196 does not answer.';

  @override
  String sosAfterStep2(String boat) {
    return 'On the VHF: \"MAYDAY MAYDAY MAYDAY\", this is $boat (3 times), your position, what is happening, number of people on board, help requested. Repeat if there is no answer.';
  }

  @override
  String get sosAfterStep3 =>
      'Activate the distress beacon (EPIRB or PLB) if you have one.';

  @override
  String get sosAfterStep4 =>
      'Life jackets for everyone; stay with the boat as long as it floats; get the life raft and flares ready (orange smoke by day, red hand flare at night).';

  @override
  String get sosAfterStep5 =>
      'Keep the phone switched on and the VHF on watch on channel 16.';

  @override
  String get sosAfterUnknownBoat => 'the name of your boat';

  @override
  String get sosAlert => 'SOS alert';

  @override
  String get sosNoSmsSent => 'Demo: no text message was actually sent.';

  @override
  String sosSmsAccepted(String phone) {
    return 'SOS text message accepted for sending · $phone';
  }

  @override
  String get sosCopyNavigator => 'Copy to the skipper';

  @override
  String get sosCopyNavigatorDetail =>
      'Text message and e-mail in copy (RG-SMS-08, RG-NOT-03)';

  @override
  String get sosServer => 'Server';

  @override
  String get sosServerDetail => 'Alert received · e-mail to friends';

  @override
  String get dashboard => 'Dashboard';

  @override
  String get filterAll => 'All';

  @override
  String get filterNavigator => 'As skipper';

  @override
  String get filterFollower => 'My friends at sea';

  @override
  String get inProgress => 'In progress';

  @override
  String get history => 'History';

  @override
  String get live => 'Live';

  @override
  String voyageCardFollowed(String navigator) {
    return ' · followed ($navigator)';
  }

  @override
  String get infoDeparture => 'Departure';

  @override
  String get infoDeparturePlace => 'Departure place';

  @override
  String get infoWeatherStart => 'Weather at departure';

  @override
  String get infoArrival => 'Arrival';

  @override
  String get infoArrivalPlace => 'Arrival place';

  @override
  String get infoWeatherEnd => 'Weather at arrival';

  @override
  String get infoDestination => 'Destination';

  @override
  String get infoDuration => 'Duration';

  @override
  String get infoDistance => 'Distance';

  @override
  String get infoNavigator => 'Skipper';

  @override
  String get rename => 'Rename';

  @override
  String get renameVoyage => 'Rename voyage';

  @override
  String get exportPdf => 'Export to PDF';

  @override
  String get exportPdfSoon => 'PDF export: available in the real version.';

  @override
  String get me => 'Me';

  @override
  String get eventStart => 'Voyage start';

  @override
  String get eventWeather => 'Weather';

  @override
  String weatherLogWind(String force, String gusts, String direction) {
    return 'Wind $force knots, gusts $gusts knots, $direction°';
  }

  @override
  String weatherLogWindNoGusts(String force, String direction) {
    return 'Wind $force knots, $direction°';
  }

  @override
  String get eventAutoPosition => 'Automatic position';

  @override
  String get eventManualPosition => 'Position sent';

  @override
  String get eventNote => 'Note';

  @override
  String get eventPhoto => 'Photo';

  @override
  String get eventVoice => 'Voice note';

  @override
  String get eventIncident => 'Incident or damage';

  @override
  String get eventSos => 'SOS alert';

  @override
  String get eventEnd => 'Voyage end';

  @override
  String eventFrequency(String frequency) {
    return 'Frequency: $frequency';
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
      other: '$count hours',
      one: '1 hour',
    );
    return '$_temp0';
  }

  @override
  String frequencyDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days',
      one: '1 day',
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
    return '$distance nm from $place';
  }

  @override
  String get smsTypeStart => 'Voyage start';

  @override
  String get smsTypeAutoPosition => 'Automatic positions';

  @override
  String get smsTypeManualPosition => 'Manual positions';

  @override
  String get smsTypeNote => 'Written notes';

  @override
  String get smsTypePhoto => 'Photos';

  @override
  String get smsTypeVoice => 'Voice notes';

  @override
  String get smsTypeIncident => 'Incidents and damage';

  @override
  String get smsTypeEnd => 'Voyage end';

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
    return 'SOS $name, $type, length $length, beam $width, $registration.';
  }

  @override
  String get unitFeet => 'ft';

  @override
  String sosSmsPersons(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count people on board.',
      one: '1 person on board.',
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
    return 'Position $position at $time.';
  }

  @override
  String get betaBanner => 'Beta version';

  @override
  String offlineSince(String date) {
    return 'Offline · data from $date';
  }

  @override
  String get loginTitle => 'Sign in';

  @override
  String get loginButton => 'Sign in';

  @override
  String get password => 'Password';

  @override
  String get passwordMin => 'At least 8 characters';

  @override
  String get forgotPassword => 'Forgot your password?';

  @override
  String get forgotGoogleReminder =>
      'Account created with Google or Apple? It has no password until you choose one with “Forgot your password?”.';

  @override
  String get createAccount => 'Create an account';

  @override
  String get createAccountTitle => 'New account';

  @override
  String get createAccountButton => 'Create my account';

  @override
  String get continueGoogle => 'Continue with Google';

  @override
  String get continueApple => 'Continue with Apple';

  @override
  String get providerUnavailable =>
      'Google or Apple sign-in: not available yet.';

  @override
  String loginProviderFailed(String fournisseur, String raison) {
    return 'Signing in with $fournisseur failed ($raison).';
  }

  @override
  String get loginOffline => 'Cannot sign in without Internet.';

  @override
  String serverBusy(String duree) {
    return 'Server very busy, trying again in $duree.';
  }

  @override
  String get sessionExpired =>
      'Your session has expired: please sign in again.';

  @override
  String get errorGeneric => 'The server could not process the request.';

  @override
  String get fieldRequired => 'Required field';

  @override
  String get forgotTitle => 'Forgotten password';

  @override
  String get forgotText =>
      'Enter your account\'s e-mail address: you will receive a link, valid for 1 hour, to choose a new password.';

  @override
  String get forgotSend => 'Send me the link';

  @override
  String get forgotSent =>
      'If an account exists for this address, an e-mail has just been sent. The link is valid for 1 hour.';

  @override
  String get warningNewVersion =>
      'The warning has changed: read and accept it to continue.';

  @override
  String emailNotVerified(String email) {
    return 'Confirm your e-mail address ($email) with the link you received: until then, you can neither start a voyage nor invite anyone.';
  }

  @override
  String get resendLink => 'Send a new link';

  @override
  String get emailConfirmed => 'E-mail address confirmed.';

  @override
  String get linkSent => 'Link sent.';

  @override
  String get logout => 'Sign out';

  @override
  String quotaAsOf(String date) {
    return 'As of $date';
  }

  @override
  String quotaClosurePlanned(String date) {
    return 'Free sailing quota used up: the voyage goes on, then will be closed automatically on $date. A subscription cancels the closure. The SOS stays available.';
  }

  @override
  String quotaClosureSoon(String time) {
    return 'Automatic closure at $time: free sailing quota used up. A subscription cancels the closure. The SOS stays available.';
  }

  @override
  String get longVoyageQuestion => 'Is this a long voyage?';

  @override
  String get longVoyageContinueQuestion => 'Continue the voyage?';

  @override
  String get longVoyageText =>
      'A long voyage goes on for up to a week before the next question.';

  @override
  String get longVoyageContinueText =>
      'If you continue, the question will come back in a week.';

  @override
  String longVoyageStop(String time) {
    return 'Without an answer from you, the voyage will be stopped at $time.';
  }

  @override
  String get longVoyage => 'Long voyage';

  @override
  String get eventLongVoyage => 'Long voyage confirmed';

  @override
  String voyageStoppedNoAnswer(String name, String date) {
    return 'Voyage “$name” stopped automatically on $date, without an answer from you. Your friends do not know whether you have arrived.';
  }

  @override
  String get iHaveArrived => 'I have arrived';

  @override
  String voyageClosed(String name, String date) {
    return 'Voyage “$name” closed automatically on $date: free sailing quota used up for 24 hours.';
  }

  @override
  String voyageInProgress(String name) {
    return 'Voyage in progress: $name';
  }

  @override
  String get notYetAvailable => 'Not yet available in this version of the app.';

  @override
  String savedOffline(String date) {
    return 'Offline: last list received on $date';
  }

  @override
  String get noSavedVoyages => 'No saved voyages.';

  @override
  String get pageOffline =>
      'The voyage page will be available when the connection is back.';

  @override
  String get exportLabel => 'Export:';

  @override
  String get exportOffline => 'No network: nothing was exported.';

  @override
  String get serverQueued =>
      'Server: waiting, sent when the connection is back';

  @override
  String get voyageStarted => 'Voyage started';

  @override
  String get startRefused => 'Start refused';

  @override
  String startQuotaExhausted(String date) {
    return 'Free voyage quota used up: the voyage cannot start. Minutes will be available again on $date. You can also subscribe.';
  }

  @override
  String get startQuotaExhaustedNoDate =>
      'Free voyage quota used up: the voyage cannot start. Wait for minutes to become available again, or subscribe.';

  @override
  String get locationTitle => 'Your position';

  @override
  String get locationExplain =>
      'NautiLink will ask for the phone\'s precise location. It is used for the voyage\'s automatic and manual positions and for the SOS, even without Internet. Without it, the voyage has no positions.';

  @override
  String get gpsUnavailable => 'GPS unavailable';

  @override
  String get noAlertablePerson =>
      'No friend in your list: nobody will receive your SOS alert. Add a friend below.';

  @override
  String voyageRefused(String message) {
    return 'Refused by the server: $message';
  }

  @override
  String lastAndNextPosition(String last, String next) {
    return 'Position sent $last ok, next $next';
  }

  @override
  String get sendRefused => 'Sending refused';

  @override
  String get micRefused =>
      'Microphone access refused: the voice note cannot be recorded.';

  @override
  String get recordingHintReal =>
      'Your voice is sent as is, without transcription.';

  @override
  String get sosReelNoBoat =>
      'No boat in your account: NautiLink cannot send the alert. Alert the rescue services: VHF channel 16 or 196.';

  @override
  String get sosReelChooseBoat => 'Boat in distress';

  @override
  String get sosReelSearching => 'Looking for the position…';

  @override
  String get sosReelSending => 'Sending the alert to the server…';

  @override
  String get sosReelServerReceived =>
      'Server: alert received, e-mails sent to your friends';

  @override
  String get sosReelServerQueued =>
      'Server: alert kept on the phone, sent first when the connection is back';

  @override
  String get sosReelSmsOpened =>
      'Pre-filled SOS text message opened in the messaging app: tap \"Send\".';

  @override
  String get sosReelSmsFailed =>
      'The messaging app could not open: no SOS text message was sent.';

  @override
  String get sosReelSmsNoContact =>
      'No friend with a number: no SOS text message.';

  @override
  String sosReelSmsLastKnown(String position, String date) {
    return 'Last known position, not necessarily the current one: $position on $date.';
  }

  @override
  String get sosReelSmsNoPosition => 'GPS unavailable: no known position.';

  @override
  String get sosReelSailboat => 'sailboat';

  @override
  String get sosReelMotorboat => 'motorboat';

  @override
  String get voyageFinished => 'Voyage ended';

  @override
  String smsHeader(String boat, String kind, String time) {
    return 'NautiLink $boat — $kind at $time.';
  }

  @override
  String get smsKindStart => 'voyage start';

  @override
  String get smsKindPosition => 'position';

  @override
  String get smsKindNote => 'note';

  @override
  String get smsKindPhoto => 'photo';

  @override
  String get smsKindVoice => 'voice note';

  @override
  String get smsKindIncident => 'incident or damage';

  @override
  String get smsKindEnd => 'voyage end';

  @override
  String smsDestination(String destination) {
    return 'Destination: $destination.';
  }

  @override
  String smsPositionLine(String position, String link) {
    return 'Position $position: $link';
  }

  @override
  String get smsGpsUnavailable => 'GPS UNAVAILABLE';

  @override
  String smsNoteLine(String text) {
    return 'Note: $text';
  }

  @override
  String smsPhotoLine(String link) {
    return 'Photo: $link';
  }

  @override
  String smsVoiceLine(String link) {
    return 'Voice note: $link';
  }

  @override
  String smsIncidentLine(String link) {
    return 'Details: $link';
  }

  @override
  String smsFollowLine(String link) {
    return 'Follow the voyage: $link';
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
    return 'SOS $name (continued). Home port: $port. Engine: $engine. Range: $range. Fuel: $fuel. Speed: $speed. Beam: $width. Draught: $draft.';
  }

  @override
  String smsResultAuto(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count recipients',
      one: '1 recipient',
    );
    return 'SMS: sent automatically to $_temp0';
  }

  @override
  String get smsResultServer =>
      'SMS: NautiLink sends it to your friends in about ten minutes';

  @override
  String get smsResultPrefilled =>
      'SMS: prefilled in the messaging app, tap “Send”';

  @override
  String get smsResultOff => 'SMS: turned off for this kind of message';

  @override
  String get smsResultNoRecipient =>
      'SMS: no ticked friend with a phone number';

  @override
  String get smsResultNoPermission =>
      'SMS: not allowed to send, position sent to the server only';

  @override
  String get smsResultFailed => 'SMS: the messaging app could not be opened';

  @override
  String get smsPermissionTitle => 'Sending text messages';

  @override
  String get smsPermissionExplain =>
      'NautiLink itself sends SOS and trip text messages to your friends, even with the screen off. In Android settings, open \"Permissions\", then \"SMS\", and choose \"Allow\". If SMS is greyed out, first tap ⋮ at the top right, then \"Allow restricted settings\". Without this permission, the SOS message will open prefilled and automatic positions will go to the server only.';

  @override
  String get smsPermissionOpen => 'Open settings';

  @override
  String smsAutoFailed(String phone) {
    return 'Text message not sent to $phone';
  }

  @override
  String get retry => 'Retry';

  @override
  String sosSmsAutoSent(int count) {
    return 'SOS text messages sent automatically: $count';
  }

  @override
  String get sosSmsRetrying =>
      'SOS text messages failed: retrying every minute';

  @override
  String get sosSmsStopRetry => 'Stop retrying the text messages';

  @override
  String get batteryTitle => 'Positions with the screen off';

  @override
  String get batteryExplain =>
      'To keep automatic positions going with the screen off, allow NautiLink to ignore battery optimisation on the next screen, and keep NautiLink notifications on.';

  @override
  String get batterySamsung =>
      'On Samsung: Settings > Battery > Background usage limits, put NautiLink in the “Never sleeping apps”.';

  @override
  String get batteryXiaomi =>
      'On Xiaomi: turn on “Autostart” for NautiLink, set its battery saver to “No restrictions” and lock it in recent apps.';

  @override
  String get batteryOther =>
      'If your phone has its own battery saving settings, allow NautiLink to run in the background.';

  @override
  String get batteryOpen => 'Open the setting';

  @override
  String get later => 'Later';

  @override
  String get iosStartWarning =>
      'On iPhone, text messages are not sent on their own: the message opens prefilled and you tap “Send”, including for an SOS. Automatic positions are not sent by SMS.';

  @override
  String iosStartNoEmail(String names) {
    return 'Friends without an email, who will not be alerted: $names';
  }

  @override
  String get iosSosOffline =>
      'Without Internet, the alert to the server cannot leave the iPhone. It will be sent automatically as soon as the connection returns. Send the prefilled text message and alert the rescue services now: VHF channel 16 or 196.';

  @override
  String get followFollowers => 'Friends';

  @override
  String get followBoatSheet => 'Boat sheet';

  @override
  String get followSosAlerts => 'SOS alerts of the voyage';

  @override
  String get followNoPosition => 'No position received.';

  @override
  String get followLoadError =>
      'Voyage unavailable: check the connection, or access was removed.';

  @override
  String get followListen => 'Listen';

  @override
  String get followStop => 'Stop';

  @override
  String get followFileMissing => 'File not yet received by the server.';

  @override
  String get photoOpen => 'Open the photo full screen';

  @override
  String get photoClose => 'Close';

  @override
  String get photoShare => 'Share';

  @override
  String get photoShareFailed => 'The photo could not be shared.';

  @override
  String get boatHomePort => 'Home port';

  @override
  String get boatLength => 'Length';

  @override
  String get boatWidth => 'Beam';

  @override
  String get boatRegistration => 'Registration';

  @override
  String get boatEngine => 'Engine';

  @override
  String get boatDraft => 'Draught';

  @override
  String get scopeThisVoyage => 'This voyage only';

  @override
  String get addPersonPending => 'New contact, saved at start';

  @override
  String get settingsLanguage => 'Language';

  @override
  String get languageFrench => 'Français (French)';

  @override
  String get languageEnglish => 'English';

  @override
  String get destinationOnMap => 'Choose on the map';

  @override
  String get destinationMapHint => 'Tap the map where you are heading.';

  @override
  String get destinationSearching => 'Looking up the place name…';

  @override
  String get destinationNoName =>
      'No place name for this point: tap closer to the coast or to a harbour.';

  @override
  String get destinationNameError =>
      'Place name unavailable: check the Internet connection.';

  @override
  String get validate => 'Confirm';

  @override
  String get eventEdit => 'Edit';

  @override
  String get eventDelete => 'Delete';

  @override
  String get eventDeleteConfirm => 'Delete this logbook entry?';

  @override
  String get eventChangeOffline =>
      'Cannot change without Internet: try again when the connection is back.';

  @override
  String get eventFullLog => 'View in the full logbook';

  @override
  String get subscribeDone => 'Subscription open for 10 years: thank you!';

  @override
  String get subscribeRefused =>
      'Payment not confirmed: the subscription is not open.';

  @override
  String get subscribeCanceled => 'Purchase cancelled.';

  @override
  String get subscribePending =>
      'Payment received by the store: the subscription will open when the connection is back.';

  @override
  String subscribePrice(String price) {
    return 'Subscribe — $price';
  }

  @override
  String get pushTitle => 'Notifications from my friends at sea';

  @override
  String get pushStart => 'Voyage start';

  @override
  String get pushEnd => 'Voyage end';

  @override
  String get pushPhoto => 'New photo';

  @override
  String get pushSosAlways => 'SOS alerts are always notified.';

  @override
  String get inviteSmsSent =>
      'Invitation sent by text message, with a copy to your number.';

  @override
  String timeWithUtc(String local, String utc) {
    return '$local ($utc UTC)';
  }

  @override
  String get alertedFriends => 'Friends alerted';

  @override
  String get alertByEmail => 'E-mail';

  @override
  String get alertBySms => 'SMS';

  @override
  String get weatherButton => 'Weather';

  @override
  String get weatherSettingHint =>
      'Choose the site opened by the “Weather” button';

  @override
  String get weatherSitesHelp =>
      'The chosen site opens with the “Weather” button of the trip screen. List shared by all skippers, most chosen sites first.';

  @override
  String get weatherSitesError =>
      'The server does not respond: check your Internet connection.';

  @override
  String get weatherAddSite => 'Add a weather site';

  @override
  String get weatherSiteName => 'Site name';

  @override
  String get weatherSiteUrl => 'Address (URL)';

  @override
  String get weatherSiteMissing => 'Enter a name and an address.';

  @override
  String get weatherSiteToReview =>
      'Site checked and added: you can choose it; it will be offered to others once accepted by an administrator.';

  @override
  String get weatherCheckAndAdd => 'Check and add';

  @override
  String get weatherChecking => 'Checking the site…';

  @override
  String weatherSiteUrlHelp(String latitude, String longitude, String town) {
    return 'The address is checked before it is saved: the site must respond. To open it at the boat\'s location, put $latitude, $longitude or $town (town) in the address.';
  }

  @override
  String weatherChosenBy(int count) {
    return 'Chosen by $count skippers';
  }

  @override
  String get weatherMeteoFrance => 'Météo-France';

  @override
  String get weatherWindy => 'Windy';

  @override
  String get voyageEndingSending => 'Voyage ended, sending';

  @override
  String get homeSecurityRules => 'Safety rules at sea';

  @override
  String get loginSubtitle => 'Access your NautiLink account';

  @override
  String get showPassword => 'Show password';

  @override
  String get hidePassword => 'Hide password';

  @override
  String get mapAttribution =>
      'Map data © OpenStreetMap contributors · seamarks © OpenSeaMap';

  @override
  String get contactsFriends =>
      'Each contact is a friend: they can follow your voyages and receive their messages through the channels checked at the start (“E-mail”, “SMS”). Your SOS alerts always reach them, through every known channel, checked or not.';

  @override
  String get filterFriend => 'My friends at sea';

  @override
  String get joinedInfo =>
      'Joined voyage: you add positions, notes, photos, voice notes and SOS, and this phone also sends automatic positions; the end stays on the phone that started it.';

  @override
  String get recapBackHome => 'Back to home';

  @override
  String get recapSkipper => 'Skipper in charge';

  @override
  String get recapOffline =>
      'Summary made with the phone\'s data: the end will be sent to the server when the connection is back.';

  @override
  String weatherWind(String speed) {
    return 'wind $speed knots';
  }

  @override
  String weatherSea(String state) {
    return 'sea $state';
  }

  @override
  String get weatherUnavailable => 'Weather unavailable';

  @override
  String get deleteAccount => 'Delete my account';

  @override
  String get deleteAccountHint => 'Immediate and permanent';

  @override
  String get deleteAccountText =>
      'Your account is deleted right away and permanently, with your boats, voyages, logbooks, photos, voice notes, friends and the access you gave and received. Your friends no longer see your voyages. Nothing can be recovered.';

  @override
  String get deleteAccountSubscription =>
      'Your subscription is lost, with no refund. The server backups are cleared of it within 30 days.';

  @override
  String get deleteAccountConfirm =>
      'I want to delete my account and all its data';

  @override
  String get deleteAccountPassword => 'Password';

  @override
  String get deleteAccountNoPassword =>
      'Account created with Google or Apple: deletion is confirmed without signing in again.';

  @override
  String get deleteAccountDone => 'Your account and all its data are deleted.';

  @override
  String get footerPrivacy => 'Privacy';

  @override
  String footerNavigator(String name) {
    return 'Navigator: $name';
  }

  @override
  String logOfBoat(String boat) {
    return 'Log of $boat';
  }

  @override
  String logOfSkipperBoat(String skipper, String boat) {
    return 'Log of $skipper on $boat';
  }

  @override
  String logNumber(int number) {
    return 'No. $number · ';
  }

  @override
  String get logMonths => 'Jan,Feb,Mar,Apr,May,Jun,Jul,Aug,Sep,Oct,Nov,Dec';

  @override
  String get logUnderWay => 'under way';

  @override
  String logMile(String miles) {
    return '$miles mile';
  }

  @override
  String logMiles(String miles) {
    return '$miles miles';
  }

  @override
  String logTowards(String place) {
    return 'to $place';
  }

  @override
  String get detailNumber => 'Number';

  @override
  String get detailInfoTitle => 'Information';

  @override
  String get detailMapTitle => 'Map';

  @override
  String get backgroundTitle => 'Background';

  @override
  String get backgroundDefault =>
      'Default image: the sailboat at sea. You can replace it with your own image, in the app and on the Web.';

  @override
  String get backgroundCustom =>
      'Your image is the background of the app and of the Web app, for this account.';

  @override
  String get backgroundFormat =>
      'Format: JPEG or PNG photo, 5 MB at most, at least 600 pixels wide (1000 or more recommended), preferably portrait like the default image (1000 × 2787 pixels). It is always shown across the full width of the screen, from its top: the top of the image shows behind the banner. Below the image, when the screen is longer than it, the background is light blue.';

  @override
  String get backgroundChoose => 'Choose an image';

  @override
  String get backgroundReplace => 'Replace the image';

  @override
  String get backgroundReset => 'Back to the default image';

  @override
  String get backgroundOffline =>
      'No connection: the background can be changed when the Internet is available.';

  @override
  String get detailNext => 'Next';

  @override
  String get detailPrevious => 'Previous';

  @override
  String get detailEdit => 'Edit';

  @override
  String get detailEditTitle => 'Edit the trip';

  @override
  String get detailSkipperHint => 'Left empty: yourself.';

  @override
  String get detailStart => 'Start';

  @override
  String get detailEnd => 'End';

  @override
  String get detailHoursHint =>
      'Phone time. Changing the times does not change your quota; positions outside the new times are kept but no longer shown on the track.';

  @override
  String get detailLaterFields =>
      'Destination, boat and times can be changed once the trip has ended.';

  @override
  String get detailEndBeforeStart => 'The end cannot be before the start.';

  @override
  String get detailSaved => 'Changes saved.';

  @override
  String get detailAddTitle => 'Add to the logbook';

  @override
  String get detailAddText => 'Text or information';

  @override
  String get detailAddPhoto => 'Add a photo';

  @override
  String get detailAddVoice => 'Add a voice note';

  @override
  String get detailAddHint =>
      'The addition takes the time at which you make it and goes at the end of the logbook.';

  @override
  String get detailAdd => 'Add';

  @override
  String get detailAdded => 'Addition saved in the logbook.';

  @override
  String get detailAddPending =>
      'Entry kept on the phone, sent when the connection returns.';

  @override
  String get detailDelete => 'Delete the trip';

  @override
  String get detailDeleteConfirm =>
      'Delete this trip? It goes to the trash of the web app, where it can be restored for 30 days; your friends no longer have access to it.';

  @override
  String get detailDeleted => 'Trip moved to the trash.';

  @override
  String distanceTravelled(String distance) {
    return 'Distance travelled: $distance nautical miles';
  }

  @override
  String get publicLinkTitle => 'Public link';

  @override
  String get publicLinkHelp =>
      'Anyone with this link sees this page without an account, read-only, without the list of friends.';

  @override
  String get publicLinkSetting => 'Public link for my new trips';

  @override
  String get publicLinkSettingHelp =>
      'Each trip gets its own link: anyone who has it sees the trip page without an account, until three months after it ends. You can turn it off trip by trip.';

  @override
  String get menuAccount => 'My account';

  @override
  String get accountEmail => 'E-mail address:';

  @override
  String get accountEmailNotVerified => '(not confirmed yet)';

  @override
  String get accountPhoneHint =>
      'In international format, for example +33 6 12 34 56 78. It receives a copy of the text messages sent to your friends.';

  @override
  String get accountReceiveSms =>
      'Receive the text messages of the trips I follow';

  @override
  String get accountFollowTitle => 'When I follow a trip';

  @override
  String get accountFollowHelp =>
      'These settings apply to all the skippers you follow. SOS alerts and overdue alerts always arrive.';

  @override
  String get accountEmailsStart => 'E-mail at the start of a trip';

  @override
  String get settingsBoats => 'Boats';

  @override
  String get settingsVoyageSms => 'Voyages and SMS';

  @override
  String get boatsNone => 'You don\'t have a boat yet.';

  @override
  String get boatAdd => 'Add a boat';

  @override
  String get boatNew => 'New boat';

  @override
  String get boatType => 'Type';

  @override
  String get boatSailboat => 'Sailboat';

  @override
  String get boatMotorboat => 'Motorboat';

  @override
  String get boatLengthFeet => 'Length (ft)';

  @override
  String get boatWidthMeters => 'Beam (m)';

  @override
  String get boatAutonomy => 'Range';

  @override
  String get boatFuel => 'Fuel capacity (L)';

  @override
  String get boatSpeed => 'Speed (knots)';

  @override
  String get boatDraftMeters => 'Draft (m)';

  @override
  String get boatNumberInvalid => 'Invalid number';

  @override
  String get boatSaved => 'Boat saved.';

  @override
  String get boatPhoto => 'Boat photo';

  @override
  String get boatPhotoChoose => 'Choose a photo';

  @override
  String get boatPhotoHint => 'JPEG photo, 5 MB at most.';

  @override
  String get boatDelete => 'Delete the boat';

  @override
  String get boatDeleteTitle => 'Delete this boat?';

  @override
  String boatDeleteBody(String nom) {
    return 'The boat “$nom” will be permanently deleted.';
  }

  @override
  String get boatDeleteTripsTitle => 'Delete its trips too?';

  @override
  String get boatDeleteConfirm => 'Delete';

  @override
  String get boatDeleted => 'Boat deleted.';

  @override
  String get sosYourName => 'Your name (optional)';

  @override
  String get continueWithoutPassword => 'Continue without an account';

  @override
  String get continueWithoutPasswordText =>
      'Beta warning, then an account kept on this phone, without e-mail or password.';

  @override
  String get defaultAccountBanner =>
      'Account without a password: lost if you change phones.';

  @override
  String get protectAccount => 'Protect my account';

  @override
  String get signInLink => 'Sign in';

  @override
  String get firstLaunchTitle => 'Welcome to NautiLink';

  @override
  String get protectText =>
      'Add an e-mail and a password, or your Google or Apple account: it stays the same account, your data stays.';

  @override
  String get protectDone =>
      'Account protected. Confirm your address with the link sent by e-mail.';

  @override
  String get protectDoneProvider => 'Account protected.';

  @override
  String get protectEmailTaken =>
      'This address already has an account: a link was sent to it to choose whether to merge both accounts.';

  @override
  String get defaultAccountLabel => 'Identifier (to quote to support)';

  @override
  String get nameRequiredTitle => 'Your name';

  @override
  String get nameRequiredText =>
      'Your friends will see this name in the messages sent for you.';

  @override
  String get phoneOptional => 'Phone (optional)';

  @override
  String get limitFriends =>
      'An account without a password has at most 2 friends. Protect your account to add more.';

  @override
  String get subscribeProtect => 'Protect your account first to subscribe.';

  @override
  String get addFriendOffline =>
      'Adding a friend will be possible once back online.';

  @override
  String get absorbTitle => 'Account without a password on this phone';

  @override
  String get absorbText =>
      'This phone had an account without a password, with friends or trips. Add them to the account you just signed in to? Otherwise, it stays on this phone and you will find it again when you sign out.';

  @override
  String get absorbMerge => 'Merge';

  @override
  String get absorbKeep => 'Keep on this phone';

  @override
  String get deleteAccountDefault =>
      'Account without a password: deletion is confirmed without a password.';

  @override
  String limitEmails(int n) {
    return 'Limit of $n e-mails per day reached: your friends get no more NautiLink e-mails for you today.';
  }

  @override
  String get limitEmailsSms => 'Text messages still go out.';

  @override
  String frequencySeconds(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count seconds',
      one: '1 second',
    );
    return '$_temp0';
  }

  @override
  String get positionFrequency => 'Position frequency';

  @override
  String get positionFrequencyHelp =>
      'The closer the positions, the more precise the speed polar, but the more the phone battery is used.';

  @override
  String get engine => 'Engine';

  @override
  String engineState(String state) {
    return 'Engine: $state';
  }

  @override
  String get engineOn => 'on';

  @override
  String get engineOff => 'off';

  @override
  String get sails => 'Sails';

  @override
  String sailsState(String sails) {
    return 'Sails: $sails';
  }

  @override
  String get noSail => 'no sail';

  @override
  String get defaultSails =>
      'Mainsail,Genoa,Symmetric spinnaker,Asymmetric spinnaker,Jib';

  @override
  String get otherSail => 'Other sail';

  @override
  String get noSailsInSheet =>
      'Add the boat\'s sails to its details to tick them here.';

  @override
  String get saveSails => 'Save the sails';

  @override
  String get gust => 'Gust';

  @override
  String get wind => 'Wind';

  @override
  String windState(String wind) {
    return 'Wind: $wind';
  }

  @override
  String windValue(String speed, String direction) {
    return '$speed knots from $direction°';
  }

  @override
  String get windForecast => 'Météo-France';

  @override
  String get windHelp =>
      'True wind seen on board. It replaces the Météo-France wind for the polar for one hour.';

  @override
  String get windSpeedKnots => 'Strength (knots)';

  @override
  String get windFrom => 'From (degrees)';

  @override
  String get saveWind => 'Save the wind';

  @override
  String get windInvalid =>
      'Invalid wind: strength from 0 to 100 knots, direction from 0 to 359 degrees.';

  @override
  String get boatSails => 'Sails (one per line)';

  @override
  String get boatSailsHelp =>
      'They are used by the “Sails” button during the trip and by the speed polar.';

  @override
  String get boatPolar => 'Boat polar';

  @override
  String get voyagePolar => 'Polar of the trip';

  @override
  String get polarKnots => 'Knots';

  @override
  String get polarPercent => '% of wind';

  @override
  String get polarClassicForces => 'Usual strengths';

  @override
  String get polarVoyageForces => 'Strengths of the trip';

  @override
  String get polarAllSails => 'All sails';

  @override
  String polarNote(int count) {
    return 'Polar made with the wind forecast by Météo-France, except wind entered with “Wind” or an imported weather file, and with the speed over ground: the current counts; times under engine are left out. $count points.';
  }

  @override
  String get polarEmpty => 'Not enough points yet for the polar.';

  @override
  String get livePolar => 'Live polar';

  @override
  String get polarInfo => 'Info';

  @override
  String get polarAllures =>
      'Boat\'s points of sail, from its polar: the dotted curve gives the optimal speed for each point of sail, for the current wind strength; the green lines, the best upwind angle, to port and starboard; the orange lines, the best downwind angle: towards the destination when it is known (best VMG towards it, to port and starboard), otherwise dead downwind. These angles give the best VMG (Velocity Made Good), that is the real speed of progress towards the wind or towards the destination. Expected performance depends on the wind strength: each curve of the polar is one wind strength. Avoid the angles where the curve is close to the centre, especially head to wind: the boat makes little headway there.';

  @override
  String get replay => 'Replay';

  @override
  String get replayPolar => 'Replay the polar';

  @override
  String get livePolarHelp =>
      'The polar updates every 5 seconds with the phone\'s GPS, even without network. Points from the last 10 minutes fade over time; the red dot is the present moment.';

  @override
  String get replayPolarHelp => '\"Replay\" shows how the polar was built.';

  @override
  String polarPoints(int count) {
    return '$count points.';
  }

  @override
  String get polarUnavailable =>
      'Polar unavailable for now: check the connection.';

  @override
  String get polarTrueWind => 'True wind';

  @override
  String get polarStarboard => 'Starboard tack';

  @override
  String get polarPort => 'Port tack';

  @override
  String get polarKnotsShort => 'kn';

  @override
  String get pointCloseHauledTight => 'Close-hauled';

  @override
  String get pointCloseHauled => 'Close-hauled';

  @override
  String get pointCloseReach => 'Close reach';

  @override
  String get pointBeamReachOpen => 'Beam reach';

  @override
  String get pointBeam => 'Beam';

  @override
  String get pointBroadReach => 'Broad reach';

  @override
  String get pointRunning => 'Running';

  @override
  String get exportPolar => 'Polar';

  @override
  String seaStateLine(String state, String height) {
    return 'Sea $state $height m';
  }

  @override
  String latestWind(String wind, String cardinal, String time, String source) {
    return '$wind ($cardinal)\n$source $time';
  }

  @override
  String get forecastWindLegend => 'Forecast wind';

  @override
  String get compassPoints =>
      'N,NNE,NE,ENE,E,ESE,SE,SSE,S,SSW,SW,WSW,W,WNW,NW,NNW';

  @override
  String get compassPointsFull =>
      'north,north-northeast,northeast,east-northeast,east,east-southeast,southeast,south-southeast,south,south-southwest,southwest,west-southwest,west,west-northwest,northwest,north-northwest';

  @override
  String latestWindShort(String force, String gusts, String direction) {
    return 'Wind $force kn, gusts $gusts kn, $direction°';
  }

  @override
  String latestWindShortNoGusts(String force, String direction) {
    return 'Wind $force kn, $direction°';
  }

  @override
  String get monthsShort => 'jan,feb,mar,apr,may,jun,jul,aug,sep,oct,nov,dec';

  @override
  String get phoneNetwork => 'My phone\'s network';

  @override
  String get phoneNetworkChoose => 'Choose my operator';

  @override
  String get phoneNetworkHelpAndroid =>
      'Suggested from the SIM card used for text messages. Kept for this phone only: it is used for the mobile network coverage in alerts and on maps.';

  @override
  String get phoneNetworkHelpIphone =>
      'The iPhone does not give apps its operator: choose it yourself. Kept for this phone only: it is used for the mobile network coverage in alerts and on maps.';

  @override
  String get networkUnknown => 'I don\'t know';

  @override
  String get coverageButton => 'Coverage';

  @override
  String get coveragePointNone => 'No coverage map for this point.';

  @override
  String get coverageLevelNone => 'none';

  @override
  String get coverageUseInternet => 'Internet';

  @override
  String get coverageUseSms => 'Calls and SMS';

  @override
  String get mapMyPosition => 'My position';

  @override
  String get mapPositionDenied =>
      'Position unavailable: allow location access.';

  @override
  String get mapHeadingUnknown =>
      'Heading unknown: it appears when the boat is moving.';

  @override
  String get coverageHide => 'Hide coverage';

  @override
  String get coverageVeryGood => 'very good coverage';

  @override
  String get coverageGood => 'good coverage';

  @override
  String get coverageLimited => 'limited coverage';

  @override
  String get coverageNone => 'transparent: area unknown to Arcep';

  @override
  String get coverageHatching =>
      'Hatching \\: Internet · hatching /: calls and SMS · crossed: both';

  @override
  String coverageSource(String quarter) {
    return 'Source: Arcep, Mon réseau mobile, $quarter';
  }

  @override
  String get coverageSourceNoQuarter => 'Source: Arcep, Mon réseau mobile';

  @override
  String get coverageDisclaimer =>
      'Theoretical Arcep map, which guarantees nothing.';

  @override
  String get coverageNoOperator =>
      'Your phone\'s network is not known: Orange coverage is shown. Choose yours in “Settings”.';

  @override
  String get lateSegments => 'Positions that arrived late (no network?)';

  @override
  String get contributeGaps => 'Contribute to the network gaps map';

  @override
  String get contributeGapsHelp =>
      'When ticked, the positions of your navigations that arrived late (no network) feed the network gaps map, without your name: the server only keeps counts per 100 m square. Unticked, they no longer count.';

  @override
  String get networkGapsLegend => 'Network often missing (users\' positions)';

  @override
  String sosPositionSms(String boat, String position, String time) {
    return 'SOS $boat: GPS position $position at $time';
  }

  @override
  String sosPositionChosenSms(String boat, String position, String time) {
    return 'SOS $boat: position $position at $time (chosen on the map)';
  }

  @override
  String get sosPositionChooseOnMap => 'Choose the SOS position on the map';

  @override
  String sosPositionSent(String position, String time) {
    return 'SOS position sent: $position at $time.';
  }

  @override
  String get positionCauseDenied =>
      'Position not sent: location denied for NautiLink.';

  @override
  String get positionCauseOff =>
      'Position not sent: the phone\'s location is turned off.';

  @override
  String get positionCauseTimeout =>
      'Position not sent: timed out, the GPS did not respond.';

  @override
  String get positionMapTitle => 'Position on the map';

  @override
  String get positionMapHint => 'Tap the map to place the position.';

  @override
  String get positionChosenOnMap => 'chosen on the map';

  @override
  String get myDataTitle => 'My data';

  @override
  String get myDataExportJson => 'Export my data (JSON)';

  @override
  String get myDataExportGpx => 'Export my tracks (GPX)';

  @override
  String get trashTitle => 'Trash';

  @override
  String get trashHint =>
      'A deleted trip stays here for 30 days, then it is permanently deleted. Your friends no longer have access to it while it is in the trash.';

  @override
  String get trashEmpty => 'The trash is empty.';

  @override
  String get trashRestore => 'Restore';

  @override
  String trashDeletedOn(String date) {
    return 'Permanent deletion on $date';
  }

  @override
  String get trashRestored => 'Trip restored.';

  @override
  String get forumMenu => 'Forum';

  @override
  String get rateMenu => 'Rate NautiLink';

  @override
  String get smsServerTitle => 'Text messages sent by NautiLink';

  @override
  String get smsServerHint =>
      'Text messages your phone did not send: NautiLink sends them instead, with the subscription.';

  @override
  String get smsServerTypeOverdue => 'Overdue alert';

  @override
  String get smsServerTypeStart => 'Start';

  @override
  String get smsServerTypeEnd => 'End';

  @override
  String get smsServerTypePosition => 'Position';

  @override
  String get smsServerTypeNote => 'Note';

  @override
  String get smsServerTypePhoto => 'Photo';

  @override
  String get smsServerTypeVoice => 'Voice note';

  @override
  String get smsServerTypeIncident => 'Incident - damage';

  @override
  String get smsServerDelivered => 'Delivered';

  @override
  String get smsServerNotDelivered => 'Not delivered';

  @override
  String get smsServerPending => 'Pending';

  @override
  String get smsServerSent => 'Sent';

  @override
  String get smsServerFailed => 'Failed';

  @override
  String get smsServerLimit => 'Not sent: limit reached';

  @override
  String get smsServerNoSubscription => 'Not sent: subscription only';

  @override
  String get smsServerNotSetUp => 'Not sent: server text messages not set up';

  @override
  String get accountUnsubscribed =>
      'You have unsubscribed: NautiLink no longer sends e-mails to this address, except SOS alerts, address confirmation and forgotten password.';

  @override
  String get accountResubscribe => 'Receive NautiLink e-mails again';

  @override
  String distanceNmOne(String distance) {
    return '$distance nautical mile';
  }

  @override
  String get mapRecenter => 'Recenter';

  @override
  String get mapCoverage => 'Network coverage';

  @override
  String get allureHeadToWind => 'Head to wind';

  @override
  String get allureCloseHauled => 'Close-hauled';

  @override
  String get allureCloseReach => 'Close reach';

  @override
  String get allureBeamReach => 'Beam reach';

  @override
  String get allureBroadReach => 'Broad reach';

  @override
  String get allureDeepReach => 'Deep broad reach';

  @override
  String get allureRunning => 'Running';

  @override
  String get allureHeadToWindHelp =>
      'The sailing boat cannot move forward head to wind';

  @override
  String get allureCloseHauledHelp => 'Wind from ahead, sails sheeted in';

  @override
  String get allureCloseReachHelp => 'Wind slightly freer than close-hauled';

  @override
  String get allureBeamReachHelp => 'Wind at right angles to the boat';

  @override
  String get allureBroadReachHelp => 'Wind from aft, on the side';

  @override
  String get allureDeepReachHelp => 'Wind well aft';

  @override
  String get allureRunningHelp => 'Wind directly from astern';

  @override
  String get allureColumn => 'Point of sail';

  @override
  String get allureAngleColumn => 'Wind angle';

  @override
  String get allureDescriptionColumn => 'Description';

  @override
  String get instrumentsButton => 'Instruments';

  @override
  String get instrumentRose => 'Compass & graphs';

  @override
  String get instrumentPrevious => 'Previous instrument';

  @override
  String get instrumentNext => 'Next instrument';

  @override
  String get instrumentTangage => 'Pitch & roll';

  @override
  String get tangageRoll => 'Roll (heel)';

  @override
  String get tangagePitch => 'Pitch';

  @override
  String get tangagePort => 'port';

  @override
  String get tangageStarboard => 'starboard';

  @override
  String get tangageBowUp => 'bow up';

  @override
  String get tangageBowDown => 'bow down';

  @override
  String get tangageLevel => 'level';

  @override
  String get tangageUnavailable => 'Motion sensor unavailable on this device.';

  @override
  String get tangageMax => 'Recent maximum heel';

  @override
  String get tangageLegend =>
      'roll (blue) and pitch (turquoise) · last 2 minutes';

  @override
  String get curvesHeading => 'Heading';

  @override
  String get curvesLive => 'Live';

  @override
  String get curvesDegrees => 'degrees';

  @override
  String curvesShown(String duree) {
    return '$duree shown';
  }

  @override
  String curvesShownBefore(String duree, String heure) {
    return '$duree shown, before $heure';
  }

  @override
  String get mignonSetting => 'Mascot';

  @override
  String get mignonHint =>
      'A tiny character wanders across the screens; tap it to see the next one.';

  @override
  String get routeComputing => 'Computing the sailing route…';

  @override
  String get routeTitle => 'Sailing route';

  @override
  String get routeTacks => 'Tacks';

  @override
  String get routePolarBoat => 'This boat\'s polar.';

  @override
  String get routePolarGeneric =>
      'Generic polar: not enough measurements for this boat.';

  @override
  String get routeWind => 'Forecast wind';

  @override
  String get routeDepthsWarning =>
      'Depths and hazards are not taken into account.';

  @override
  String get routeNoWind => 'No wind known: no route suggested.';

  @override
  String get routeLightWind => 'Wind too light: no route suggested.';

  @override
  String get routeNoCoast => 'Coastline unknown here: no route suggested.';

  @override
  String get routeTooFar =>
      'Destination more than 30 miles away: no route suggested.';

  @override
  String get routeStartOnLand =>
      'Position on land according to the map: no route suggested.';

  @override
  String get routeEndOnLand => 'Destination on land: no route suggested.';

  @override
  String get routeUnreachable =>
      'Destination cannot be reached without touching the coast: no route suggested.';

  @override
  String get routeError =>
      'Sailing route unavailable: no network or server unreachable.';

  @override
  String get routeOffline =>
      'Offline: less reliable route, drawn from the map images on the phone.';

  @override
  String get mapPointAdd => 'Set a point at the map centre';

  @override
  String get mapPointRemove => 'Remove the point';

  @override
  String get instrumentMeteo => 'Weather';

  @override
  String get meteoAir => 'Air';

  @override
  String get meteoWater => 'Water';

  @override
  String get meteoUnavailable => 'unavailable';

  @override
  String get meteoStorm => 'Storm';

  @override
  String get meteoFair => 'Fair';

  @override
  String get meteoStable => 'Steady';

  @override
  String get meteoRiseSlow => 'Rising slowly';

  @override
  String get meteoRiseFast => 'Rising fast';

  @override
  String get meteoFallSlow => 'Falling slowly';

  @override
  String get meteoFallFast => 'Falling fast — gale possible';

  @override
  String get meteoPressureUnavailable => 'Pressure unavailable';

  @override
  String get meteoTrendUnavailable => 'Trend unavailable';

  @override
  String get meteoCurve => 'Pressure over the last 3 hours';

  @override
  String get meteoSourceSensor => 'phone sensor';

  @override
  String get meteoSourceWeather => 'weather service';

  @override
  String get meteoPer3h => 'hPa / 3 h';

  @override
  String get meteoWind => 'Wind';

  @override
  String get meteoWaves => 'Waves';

  @override
  String get meteoKnots => 'knots';

  @override
  String meteoGusts(String speed) {
    return 'Gusts $speed knots';
  }

  @override
  String get meteoGustsUnavailable => 'Gusts unavailable';

  @override
  String meteoSeaState(String state) {
    return 'Sea $state';
  }

  @override
  String meteoWindModel(String model) {
    return 'Wind: $model';
  }

  @override
  String meteoWaveModel(String model) {
    return 'Waves: $model';
  }

  @override
  String meteoForecast(String time) {
    return 'forecast of $time';
  }

  @override
  String meteoReadAgo(int minutes) {
    return 'Weather read $minutes min ago.';
  }

  @override
  String get meteoWaterNone => 'Water temperature: no source.';

  @override
  String get meteoAltitude => 'GPS altitude';

  @override
  String meteoSeaLevel(String pression) {
    return 'At sea level · measured: $pression hPa';
  }

  @override
  String get meteoNotCorrected => 'Pressure not corrected for altitude';

  @override
  String get meteoLoading => 'Loading the weather…';

  @override
  String get meteoOffline => 'The weather could not be read.';

  @override
  String curvesDiagnostic(String position, String vitesse, String source) {
    return 'Uncertainty: position ± $position m, speed ± $vitesse m/s · Source: $source';
  }

  @override
  String get curvesSourcePositions => 'positions';

  @override
  String get compassMention => 'Compass';

  @override
  String get compassNotAligned => 'Compass not aligned';

  @override
  String get compassSetting => 'Compass heading';

  @override
  String get compassHint =>
      'While waiting for GPS, or at very low speed, the heading comes from the phone\'s compass. This setting is kept on this device.';

  @override
  String get gpsDelayTitle => 'GPS positions';

  @override
  String get gpsDelayHint =>
      'Time between two positions sent during a trip. Applies to trips started afterwards.';

  @override
  String get gpsCruise => 'Cruising';

  @override
  String get gpsCruiseHint => 'Saves battery';

  @override
  String get gpsNormal => 'Normal';

  @override
  String get gpsNormalHint => 'Usual setting';

  @override
  String get gpsRace => 'Racing';

  @override
  String get gpsRaceHint => 'Precise track, more battery used';

  @override
  String get gpsCustom => 'Custom';

  @override
  String get gpsCustomHint => 'Your choice';

  @override
  String get gpsBatteryWarning =>
      'Below 1 minute, the battery drains much faster and sending uses more mobile data.';
}
