// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Italian (`it`).
class AppLocalizationsIt extends AppLocalizations {
  AppLocalizationsIt([String locale = 'it']) : super(locale);

  @override
  String get appTitle => 'NautiLink';

  @override
  String get demoBanner =>
      'Versione beta · Dimostrazione: nulla viene inviato davvero';

  @override
  String get sponsorText => 'Sponsorizzato dalla SRT';

  @override
  String get sponsorLogoLabel => 'Guidone della SRT';

  @override
  String get rightsReserved => 'Tutti i diritti riservati';

  @override
  String buildInfo(String version, String build, String commit) {
    return 'V$version · build $build · commit $commit';
  }

  @override
  String get buildLocal => 'build locale';

  @override
  String buildCommit(String commit) {
    return 'Commit $commit';
  }

  @override
  String get footerSiteLink => 'Sito di NautiLink';

  @override
  String get sosButton => 'SOS - Mayday';

  @override
  String get panButton => 'PAN - Incidente';

  @override
  String get cancel => 'Annulla';

  @override
  String get close => 'Chiudi';

  @override
  String get ok => 'OK';

  @override
  String get continueLabel => 'Continua';

  @override
  String get save => 'Salva';

  @override
  String get back => 'Indietro';

  @override
  String get noVoyageInProgress => 'Nessuna navigazione in corso.';

  @override
  String get logbook => 'Giornale di bordo';

  @override
  String get voyageParams => 'Impostazioni della navigazione';

  @override
  String get voyageParamsSaved =>
      'Impostazioni della navigazione salvate e annotate nel giornale di bordo.';

  @override
  String get voyageParamsPending =>
      'Impostazioni della navigazione conservate sul telefono, inviate al ritorno della connessione.';

  @override
  String distanceNm(String distance) {
    return '$distance miglia nautiche';
  }

  @override
  String get chooseTitle => 'NautiLink · dimostrazione';

  @override
  String get chooseQuestion => 'Che cosa vuole provare?';

  @override
  String get chooseNavigatorTitle => 'Lo skipper a bordo';

  @override
  String get chooseNavigatorText =>
      'L\'app mobile: avviare una navigazione, inviare la propria posizione, prendere note, lanciare un SOS.';

  @override
  String get chooseFollowerTitle => 'L\'amico, sulla piattaforma web';

  @override
  String get chooseFollowerText =>
      'Il pannello: navigazioni in corso e passate, mappa della rotta, giornale di bordo.';

  @override
  String get warningTitle => 'Avvertenza';

  @override
  String get warningHeading => 'Versione beta e responsabilità';

  @override
  String get warningSection1Title => '1. Versione beta';

  @override
  String get warningSection1Body =>
      'NautiLink è attualmente proposto in versione beta, cioè in fase di prova. Le sue funzioni (rilevamento della posizione, invio di SMS ed e-mail, allerte SOS, giornale di bordo) possono subire errori, ritardi o interruzioni, dovuti in particolare alla copertura della rete mobile, all\'accesso a Internet, alla ricezione GPS o allo stato o alle impostazioni del telefono. Durante questa fase la continuità e l\'esattezza del servizio non sono garantite.';

  @override
  String get warningSection2Title =>
      '2. NautiLink non è una dotazione di sicurezza';

  @override
  String get warningSection2Body =>
      'NautiLink non è una dotazione di sicurezza ai sensi della normativa marittima. Non sostituisce né le dotazioni di sicurezza obbligatorie (radio VHF, mezzi di segnalazione, radioboa di soccorso, ecc.) né le procedure ufficiali di allerta. In caso di pericolo, allerti prima di tutto i soccorsi sul canale 16 VHF, al 196 o al 112. Un\'allerta inviata da NautiLink, o il suo mancato invio, non può essere considerata un\'allerta ai soccorsi.';

  @override
  String get warningSection3Title => '3. Responsabilità dello skipper';

  @override
  String get warningSection3Body =>
      'Lo skipper resta l\'unico responsabile della conduzione dell\'unità, della sicurezza delle persone a bordo, della preparazione dell\'uscita e del rispetto della normativa vigente.';

  @override
  String get warningSection4Title => '4. Limitazione di responsabilità';

  @override
  String get warningSection4Body =>
      'Nella misura massima consentita dalla legge, l\'editore di NautiLink non può essere ritenuto responsabile dei danni indiretti derivanti da un malfunzionamento, un\'interruzione o un\'indisponibilità del servizio, né da un uso dell\'app non conforme al suo scopo o a questa avvertenza.\n\nQuesta limitazione non si applica ai danni alla persona, né in caso di colpa grave o dolo dell\'editore. Non priva gli utenti consumatori dei diritti loro riconosciuti dalla legge, in particolare dal Codice del consumo francese, ai quali non si può rinunciare.';

  @override
  String get warningAccept => 'Ho letto e accetto questa avvertenza';

  @override
  String get menuContacts => 'I miei amici';

  @override
  String get menuSettings => 'Impostazioni';

  @override
  String get menuQuota => 'Offerta e abbonamento';

  @override
  String get menuDashboard => 'Pannello (Web)';

  @override
  String get homeFreeVersion => 'Versione gratuita';

  @override
  String get homeSubscriberVersion => 'Versione abbonato';

  @override
  String get startVoyage => 'Avvia navigazione';

  @override
  String get resumeVoyage => 'Riprendi l\'ultima navigazione';

  @override
  String get savedVoyages => 'Navigazioni salvate';

  @override
  String get relaunchVoyage => 'Riprendi';

  @override
  String get logNav => 'Registro';

  @override
  String get homeDistressHint =>
      'In caso di pericolo, chiami prima sul canale 16 VHF o al 196.';

  @override
  String get homeSecurityMemo => 'Promemoria di sicurezza in mare';

  @override
  String get firstVoyageTitle => 'Prima della sua prima navigazione';

  @override
  String get firstVoyageText =>
      'NautiLink è una versione beta e non è una dotazione di sicurezza. In caso di pericolo, allerti prima di tutto i soccorsi sul canale 16 VHF o al 196.';

  @override
  String get understood => 'Ho capito';

  @override
  String get defaultFrequency => 'Frequenza predefinita';

  @override
  String get sosAlwaysSent =>
      'Gli SMS di SOS vengono sempre inviati, qualunque siano queste impostazioni.';

  @override
  String get smsEnabled => 'SMS attivati';

  @override
  String get quotaHeading => 'Navigazione gratuita, senza limiti di tempo';

  @override
  String get subscriptionTitle => 'Abbonamento';

  @override
  String get subscriptionText =>
      '15 € per 10 anni, senza rinnovo automatico: foto e note vocali conservate senza limiti, e SMS inviati da NautiLink quando il suo telefono non l\'ha fatto (SOS, allerta di ritardo, inizio, fine).';

  @override
  String get freeOfferText =>
      'Foto e note vocali: conservate almeno 7 giorni; poi le più vecchie possono essere cancellate dal server se manca spazio. NautiLink non invia alcun SMS dal suo server, nemmeno per un SOS: parte per e-mail, per notifica e con gli SMS del suo telefono.';

  @override
  String get mediaErased =>
      'File cancellato dal server: più di 7 giorni, versione gratuita.';

  @override
  String get subscriptionMore => 'Maggiori informazioni sull\'abbonamento';

  @override
  String get menuSosHistory => 'Allerte SOS';

  @override
  String get menuAssistance => 'Assistenza';

  @override
  String get menuCoverage => 'Copertura di rete';

  @override
  String get contactAdd => 'Aggiungi un contatto';

  @override
  String get contactName => 'Nome';

  @override
  String get contactPhone => 'Telefono';

  @override
  String get contactEmail => 'E-mail';

  @override
  String get contactPhoneOrEmail =>
      'Indichi un numero di telefono o un indirizzo e-mail.';

  @override
  String get contactSave => 'Salva';

  @override
  String get contactDelete => 'Elimina il contatto';

  @override
  String contactDeleteConfirm(String name) {
    return 'Eliminare $name dai suoi contatti? Il suo accesso alle sue navigazioni viene revocato.';
  }

  @override
  String get contactPending =>
      'Modifica conservata sul telefono, inviata al ritorno della connessione';

  @override
  String get contactsOffline =>
      'Offline: elenco conservato sul telefono, utilizzabile per il SOS; le sue modifiche saranno inviate al ritorno della connessione.';

  @override
  String contactRefused(String message) {
    return 'Modifica rifiutata dal server: $message';
  }

  @override
  String get followerNeedsVerifiedEmail =>
      'Confermi il suo indirizzo e-mail per invitare i suoi amici a seguire le sue navigazioni.';

  @override
  String get scopeTitle => 'Che cosa vede l\'amico';

  @override
  String get scopeNavigator =>
      'Tutte le mie navigazioni (presenti e future, storico compreso)';

  @override
  String get scopeVoyage => 'Una sola navigazione';

  @override
  String get scopeChooseVoyage => 'Navigazione';

  @override
  String get scopeNoVoyage => 'Ancora nessuna navigazione da condividere.';

  @override
  String get scopeChange => 'Cambia l\'ambito';

  @override
  String get invitationNone => 'Non ancora invitato';

  @override
  String get invitationSent => 'Invito inviato, non ancora accettato';

  @override
  String get invitationNotSent => 'Invito non inviato';

  @override
  String get invitationAccepted => 'Invito accettato';

  @override
  String get invitationCancelled => 'Invito annullato';

  @override
  String get invitationExpired =>
      'Invito scaduto: valido un mese, non è stato accettato';

  @override
  String get invitationResend => 'Invia di nuovo l\'invito';

  @override
  String get invitationResendOffline =>
      'L\'invito non può essere inviato di nuovo offline.';

  @override
  String get inviteByEmail => 'Invita per e-mail';

  @override
  String get inviteByPhone => 'Invita per telefono';

  @override
  String invitationEmailSent(String email) {
    return 'Invito inviato per e-mail a $email, con copia al suo indirizzo.';
  }

  @override
  String get invitationLink => 'Link di invito da trasmettere';

  @override
  String get invitationLinkHint =>
      'Questo link porta all\'accesso o alla creazione di un account NautiLink; non è mai un accesso pubblico.';

  @override
  String get invitationSendSms => 'Invia per SMS';

  @override
  String get invitationCopyLink => 'Copia il link';

  @override
  String get linkCopied => 'Link copiato.';

  @override
  String get invitationCancel => 'Annulla l\'invito';

  @override
  String get followerRemove => 'Togli l\'amico da tutte le mie navigazioni';

  @override
  String followerRemoveConfirm(String name) {
    return 'Togliere $name da tutte le sue navigazioni, presenti e future? L\'effetto è immediato.';
  }

  @override
  String get smsInviteOffline =>
      'Invito per SMS impossibile offline: il link viene dal server.';

  @override
  String get settingsSynced =>
      'Impostazioni sincronizzate con il Web; offline, la modifica viene inviata al ritorno della connessione.';

  @override
  String get settingsIphone =>
      'Su iPhone, gli SMS si aprono precompilati e lei tocca «Invia».';

  @override
  String get sosHistoryEmpty => 'Nessuna allerta SOS.';

  @override
  String sosHistoryOffline(String date) {
    return 'Offline: allerte di questo telefono e ultimo storico ricevuto il $date.';
  }

  @override
  String sosAlertTitle(String date) {
    return 'SOS · $date';
  }

  @override
  String get sosAlertPending =>
      'Allerta ancora sul telefono, inviata al ritorno della connessione';

  @override
  String get sosPositionLast => 'Ultima posizione nota';

  @override
  String get sosPositionNone => 'Nessuna posizione';

  @override
  String get sosSmsPending => 'in attesa';

  @override
  String get sosHistorySmsAccepted => 'accettato per l\'invio';

  @override
  String get sosSmsDelivered => 'consegna confermata';

  @override
  String get sosSmsFailed => 'non riuscito';

  @override
  String sosEmailsSent(String count) {
    return 'E-mail inviata a $count indirizzo/i';
  }

  @override
  String sosHistoryProblem(String text) {
    return 'Problema: $text';
  }

  @override
  String get assistanceWrite => 'Scrivere al team NautiLink';

  @override
  String get assistanceWriteHint => 'Per e-mail: contact@nautilink.org';

  @override
  String get assistanceOffline =>
      'Non è possibile contattare il team senza Internet.';

  @override
  String get assistanceWarning => 'Avvertenza beta';

  @override
  String get assistanceMemoHint => 'Canale 16 VHF, 196';

  @override
  String get subscribe => 'Abbonarsi';

  @override
  String get subscribeNotYet =>
      'L\'acquisto dell\'abbonamento tramite Google Play o l\'App Store non è ancora aperto nell\'app.';

  @override
  String get subscribeOffline => 'Non è possibile abbonarsi senza Internet.';

  @override
  String get boat => 'Barca';

  @override
  String get destinationOptional => 'Destinazione (facoltativa)';

  @override
  String get destinationHint => 'Indirizzo o luogo';

  @override
  String get personsOnBoard => 'Persone a bordo';

  @override
  String get onePersonLess => 'Una persona in meno';

  @override
  String get onePersonMore => 'Una persona in più';

  @override
  String get autoFrequency => 'Frequenza di invio automatico';

  @override
  String get alertedPersons => 'Persone avvisate';

  @override
  String get addPerson => 'Aggiungi una persona';

  @override
  String get voyageSettings => 'Impostazioni di questa navigazione';

  @override
  String get noSosChecked =>
      'Nessun amico selezionato: nessuno riceverà i suoi SMS di SOS.';

  @override
  String get sendStart => 'Inizio della navigazione';

  @override
  String get addPersonText =>
      'La persona si unisce ai suoi amici e sarà avvisata durante questa navigazione.';

  @override
  String get name => 'Nome';

  @override
  String get phone => 'Telefono';

  @override
  String get email => 'E-mail';

  @override
  String get emailOrName => 'E-mail o nome';

  @override
  String get phoneNeededForSos =>
      'Serve un numero di telefono per ricevere gli SMS di SOS.';

  @override
  String get add => 'Aggiungi';

  @override
  String get smsPrefilled => 'SMS precompilato per i suoi amici';

  @override
  String get smsDisabled => 'SMS disattivati';

  @override
  String get serverSent => 'Server: inviato';

  @override
  String get nothingReallySent =>
      '(dimostrazione: nulla viene inviato davvero)';

  @override
  String get voyageEnded => 'Navigazione finita?';

  @override
  String get stationaryText => 'Non si è spostato di più di 10 metri in 2 ore.';

  @override
  String get endVoyage => 'Termina la navigazione';

  @override
  String get realEndQuestion => 'A che ora è finita davvero la navigazione?';

  @override
  String get changeTime => 'Modifica l\'ora';

  @override
  String get alwaysTitle => 'Avvisare se l\'app viene chiusa';

  @override
  String get alwaysExplain =>
      'Per avvisarti se NautiLink viene chiusa durante una navigazione, l\'iPhone ti chiederà di consentire la posizione «Sempre».';

  @override
  String get resumeNotifTitle => 'NautiLink';

  @override
  String get resumeNotifText =>
      'Navigazione in corso: riapri NautiLink per continuare a inviare le tue posizioni.';

  @override
  String get alwaysRefused =>
      'Posizione «Sempre» non consentita: NautiLink non potrà avvisarti se viene chiusa durante una navigazione.';

  @override
  String get openPhoneSettings => 'Apri le impostazioni';

  @override
  String batteryAlarmTitle(int n) {
    return 'Batteria al $n%';
  }

  @override
  String get batteryAlarmText =>
      'Questa modalità legge il GPS molto spesso e consuma molta batteria. Esci e resta sulla schermata di navigazione.';

  @override
  String get batteryAlarmLeave => 'Esci da questa schermata';

  @override
  String get batteryAlarmStay => 'Resta';

  @override
  String get endVoyageQuestion => 'Terminare la navigazione?';

  @override
  String get end => 'Termina';

  @override
  String get validateSend => 'Invia';

  @override
  String get demoMenu => 'Dimostrazione';

  @override
  String get demoStationary => 'Dimostrazione: simulare 2 h senza movimento';

  @override
  String get sinceStart => 'Dalla partenza';

  @override
  String get sendPosition => 'Invia la posizione';

  @override
  String get positionButton => 'Posizione';

  @override
  String get mapButton => 'Mappa';

  @override
  String get mapWaitingPosition => 'In attesa della posizione…';

  @override
  String get speedCourseButton => 'Velocità e rotta';

  @override
  String get speedLabel => 'Velocità';

  @override
  String get courseLabel => 'Rotta';

  @override
  String get rawGpsLabel => 'GPS grezzo';

  @override
  String get knotsUnit => 'nodi';

  @override
  String get speedUnitSetting => 'Unità di velocità';

  @override
  String get speedUnitHint =>
      'Per la schermata di velocità e rotta; conservata su questo telefono.';

  @override
  String get mapCacheSetting => 'Cache delle mappe';

  @override
  String get mapCacheHint =>
      'Gli sfondi delle mappe restano su questo telefono, anche senza rete; all\'avvio vengono scaricati o aggiornati quelli entro 15 miglia intorno a te. La dimensione massima si applica al prossimo avvio.';

  @override
  String mapCacheSize(int n) {
    return '$n MB';
  }

  @override
  String get courseLastMinutes => 'Rotta degli ultimi 10 minuti';

  @override
  String get fullScreenOpen => 'Mostrare a schermo intero';

  @override
  String get fullScreenClose => 'Tornare a velocità e rotta';

  @override
  String get nightMode => 'Modalità notte';

  @override
  String get dayMode => 'Modalità giorno';

  @override
  String get backToMessages => 'Indietro';

  @override
  String get positionSent => 'Posizione inviata';

  @override
  String get noteButton => 'Nota';

  @override
  String get noteTitle => 'Nota';

  @override
  String get noteHint => 'La sua nota';

  @override
  String get noteSent => 'Nota inviata';

  @override
  String get incidentHint => 'Descriva l\'incidente o l\'avaria (facoltativo)';

  @override
  String get incidentAttachment => 'Allegato (facoltativo)';

  @override
  String get attachmentNone => 'Nessuno';

  @override
  String get attachmentPhoto => 'Foto';

  @override
  String get attachmentVoice => 'Nota vocale';

  @override
  String get incidentSent => 'Incidente o avaria inviato';

  @override
  String get photoButton => 'Foto';

  @override
  String get photoTake => 'Scatta una foto';

  @override
  String get photoChoose => 'Scegli dalle mie foto';

  @override
  String get photoSent => 'Foto inviata';

  @override
  String get voiceButton => 'Voce';

  @override
  String get voiceSent => 'Nota vocale inviata';

  @override
  String get recording => 'Registrazione';

  @override
  String get recordingHint =>
      '1 minuto al massimo. La sua voce viene inviata così com\'è, senza trascrizione.';

  @override
  String get stopAndSend => 'Ferma e invia';

  @override
  String get photo => 'Foto';

  @override
  String samplePhoto(String time) {
    return '$time · foto di esempio';
  }

  @override
  String get listenVoice => 'Ascolto della nota vocale';

  @override
  String get recordingDefault => 'Registrazione';

  @override
  String noSoundRecorded(String recording) {
    return '$recording\nDimostrazione: nessun suono viene registrato.';
  }

  @override
  String get sosQuestion => 'Inviare un SOS - Mayday?';

  @override
  String get sosConfirmText =>
      'I suoi amici riceveranno la sua posizione e i dati della barca. Allerti anche i soccorsi: canale 16 VHF o 196.';

  @override
  String get sosProblem => 'Problema riscontrato (facoltativo)';

  @override
  String get sosProblemHint => 'Via d\'acqua, avaria al motore, ferito…';

  @override
  String sosProblemTemplate(String boat) {
    return 'Pericolo a bordo di $boat: ';
  }

  @override
  String incidentTemplate(String boat) {
    return 'Avaria a bordo di $boat: ';
  }

  @override
  String sosSmsProcedure(String name, String phone) {
    return 'Chiami prima $name al $phone; se non risponde, allerti i soccorsi: canale 16 VHF o 196 (CROSS).';
  }

  @override
  String sosSmsProcedureNoPhone(String name) {
    return 'Chiami prima $name; se non risponde, allerti i soccorsi: canale 16 VHF o 196 (CROSS).';
  }

  @override
  String get sosConfirm => 'Conferma il SOS';

  @override
  String get sosAfterTitle => 'Che cosa fare ora';

  @override
  String get sosAfterIntro =>
      'Il suo SOS è stato inviato ai suoi amici. Non sostituisce i soccorsi.';

  @override
  String get sosAfterStep1 =>
      'Allerti subito i soccorsi: canale 16 VHF (o il pulsante di soccorso DSC della VHF), oppure chiami il 196 (CROSS, Francia), il 112 se il 196 non risponde. In Italia: Guardia Costiera, 1530.';

  @override
  String sosAfterStep2(String boat) {
    return 'Alla VHF: «MAYDAY MAYDAY MAYDAY», qui $boat (3 volte), la sua posizione, che cosa succede, numero di persone a bordo, aiuto richiesto. Ripeta se non c\'è risposta.';
  }

  @override
  String get sosAfterStep3 =>
      'Attivi la radioboa di soccorso (EPIRB o PLB) se ne ha una.';

  @override
  String get sosAfterStep4 =>
      'Giubbotti di salvataggio per tutti; resti con la barca finché galleggia; prepari la zattera di salvataggio e i segnali pirotecnici (fumo arancione di giorno, fuoco a mano rosso di notte).';

  @override
  String get sosAfterStep5 =>
      'Tenga il telefono acceso e la VHF in ascolto sul canale 16.';

  @override
  String get sosAfterUnknownBoat => 'il nome della sua barca';

  @override
  String get sosAlert => 'Allerta SOS';

  @override
  String get sosNoSmsSent =>
      'Dimostrazione: nessun SMS è stato inviato davvero.';

  @override
  String sosSmsAccepted(String phone) {
    return 'SMS di SOS accettato per l\'invio · $phone';
  }

  @override
  String get sosCopyNavigator => 'Copia allo skipper';

  @override
  String get sosCopyNavigatorDetail =>
      'SMS ed e-mail in copia (RG-SMS-08, RG-NOT-03)';

  @override
  String get sosServer => 'Server';

  @override
  String get sosServerDetail => 'Allerta ricevuta · e-mail agli amici';

  @override
  String get dashboard => 'Pannello';

  @override
  String get filterAll => 'Tutte';

  @override
  String get filterNavigator => 'Come skipper';

  @override
  String get filterFollower => 'I miei amici in mare';

  @override
  String get inProgress => 'In corso';

  @override
  String get history => 'Storico';

  @override
  String get live => 'In diretta';

  @override
  String voyageCardFollowed(String navigator) {
    return ' · seguita ($navigator)';
  }

  @override
  String get infoDeparture => 'Partenza';

  @override
  String get infoDeparturePlace => 'Luogo di partenza';

  @override
  String get infoWeatherStart => 'Meteo alla partenza';

  @override
  String get infoArrival => 'Arrivo';

  @override
  String get infoArrivalPlace => 'Luogo di arrivo';

  @override
  String get infoWeatherEnd => 'Meteo all\'arrivo';

  @override
  String get infoDestination => 'Destinazione';

  @override
  String get infoDuration => 'Durata';

  @override
  String get infoDistance => 'Distanza';

  @override
  String get infoNavigator => 'Skipper';

  @override
  String get rename => 'Rinomina';

  @override
  String get renameVoyage => 'Rinomina la navigazione';

  @override
  String get exportPdf => 'Esporta in PDF';

  @override
  String get exportPdfSoon =>
      'Esportazione PDF: disponibile nella versione reale.';

  @override
  String get me => 'Io';

  @override
  String get eventStart => 'Inizio della navigazione';

  @override
  String get eventWeather => 'Meteo';

  @override
  String weatherLogWind(String force, String gusts, String direction) {
    return 'Vento $force nodi, raffiche $gusts nodi, $direction°';
  }

  @override
  String weatherLogWindNoGusts(String force, String direction) {
    return 'Vento $force nodi, $direction°';
  }

  @override
  String get eventAutoPosition => 'Posizione automatica';

  @override
  String get eventManualPosition => 'Posizione inviata';

  @override
  String get eventNote => 'Nota';

  @override
  String get eventPhoto => 'Foto';

  @override
  String get eventVoice => 'Nota vocale';

  @override
  String get eventIncident => 'Incidente o avaria';

  @override
  String get eventSos => 'Allerta SOS';

  @override
  String get eventEnd => 'Fine della navigazione';

  @override
  String eventFrequency(String frequency) {
    return 'Frequenza: $frequency';
  }

  @override
  String frequencyMinutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count minuti',
      one: '1 minuto',
    );
    return '$_temp0';
  }

  @override
  String frequencyHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count ore',
      one: '1 ora',
    );
    return '$_temp0';
  }

  @override
  String frequencyDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count giorni',
      one: '1 giorno',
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
    return 'a $distance NM da $place';
  }

  @override
  String get smsTypeStart => 'Inizio della navigazione';

  @override
  String get smsTypeAutoPosition => 'Posizioni automatiche';

  @override
  String get smsTypeManualPosition => 'Posizioni manuali';

  @override
  String get smsTypeNote => 'Note scritte';

  @override
  String get smsTypePhoto => 'Foto';

  @override
  String get smsTypeVoice => 'Note vocali';

  @override
  String get smsTypeIncident => 'Incidenti e avarie';

  @override
  String get smsTypeEnd => 'Fine della navigazione';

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
    return 'SOS $name, $type, lunghezza $length, larghezza $width, $registration.';
  }

  @override
  String get unitFeet => 'piedi';

  @override
  String sosSmsPersons(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count persone a bordo.',
      one: '1 persona a bordo.',
    );
    return '$_temp0';
  }

  @override
  String sosSmsProblem(String problem) {
    return 'Problema: $problem.';
  }

  @override
  String sosSmsChief(String name) {
    return 'Skipper: $name.';
  }

  @override
  String sosSmsPosition(String position, String time) {
    return 'Posizione $position alle $time.';
  }

  @override
  String get betaBanner => 'Versione beta';

  @override
  String offlineSince(String date) {
    return 'Offline · dati del $date';
  }

  @override
  String get loginTitle => 'Accesso';

  @override
  String get loginButton => 'Accedi';

  @override
  String get password => 'Password';

  @override
  String get passwordMin => 'Almeno 8 caratteri';

  @override
  String get forgotPassword => 'Password dimenticata?';

  @override
  String get forgotGoogleReminder =>
      'Account creato con Google o Apple? Non ha una password finché non ne scegli una con «Password dimenticata?».';

  @override
  String get createAccount => 'Crea un account';

  @override
  String get createAccountTitle => 'Nuovo account';

  @override
  String get createAccountButton => 'Crea il mio account';

  @override
  String get continueGoogle => 'Continua con Google';

  @override
  String get continueApple => 'Continua con Apple';

  @override
  String get providerUnavailable =>
      'Accesso con Google o Apple: non ancora disponibile.';

  @override
  String loginProviderFailed(String fournisseur, String raison) {
    return 'L\'accesso con $fournisseur non è riuscito ($raison).';
  }

  @override
  String get loginOffline => 'Impossibile accedere senza Internet.';

  @override
  String serverBusy(String duree) {
    return 'Server molto carico, nuovo tentativo tra $duree.';
  }

  @override
  String get sessionExpired => 'La sua sessione è scaduta: acceda di nuovo.';

  @override
  String get errorGeneric => 'Il server non ha potuto elaborare la richiesta.';

  @override
  String get fieldRequired => 'Campo obbligatorio';

  @override
  String get forgotTitle => 'Password dimenticata';

  @override
  String get forgotText =>
      'Indichi l\'indirizzo e-mail del suo account: riceverà un link, valido 1 ora, per scegliere una nuova password.';

  @override
  String get forgotSend => 'Inviami il link';

  @override
  String get forgotSent =>
      'Se esiste un account per questo indirizzo, è appena stata inviata un\'e-mail. Il link è valido 1 ora.';

  @override
  String get warningNewVersion =>
      'L\'avvertenza è cambiata: la legga e la accetti per continuare.';

  @override
  String emailNotVerified(String email) {
    return 'Confermi il suo indirizzo e-mail ($email) con il link ricevuto: fino ad allora non può avviare una navigazione né invitare nessuno.';
  }

  @override
  String get resendLink => 'Invia un nuovo link';

  @override
  String get emailConfirmed => 'Indirizzo e-mail confermato.';

  @override
  String get linkSent => 'Link inviato.';

  @override
  String get logout => 'Esci';

  @override
  String quotaAsOf(String date) {
    return 'Al $date';
  }

  @override
  String quotaClosurePlanned(String date) {
    return 'Quota di navigazione gratuita esaurita: la navigazione continua, poi sarà chiusa automaticamente il $date. Un abbonamento annulla la chiusura. Il SOS resta disponibile.';
  }

  @override
  String quotaClosureSoon(String time) {
    return 'Chiusura automatica alle $time: quota di navigazione gratuita esaurita. Un abbonamento annulla la chiusura. Il SOS resta disponibile.';
  }

  @override
  String get longVoyageQuestion => 'È una navigazione lunga?';

  @override
  String get longVoyageContinueQuestion => 'Continuare la navigazione?';

  @override
  String get longVoyageText =>
      'Una navigazione lunga continua al massimo una settimana prima di una nuova domanda.';

  @override
  String get longVoyageContinueText =>
      'Se continua, la domanda tornerà tra una settimana.';

  @override
  String longVoyageStop(String time) {
    return 'Senza una sua risposta, la navigazione sarà interrotta alle $time.';
  }

  @override
  String get longVoyage => 'Navigazione lunga';

  @override
  String get eventLongVoyage => 'Navigazione lunga confermata';

  @override
  String voyageStoppedNoAnswer(String name, String date) {
    return 'Navigazione «$name» interrotta automaticamente il $date, senza una sua risposta. I suoi amici non sanno se è arrivato.';
  }

  @override
  String get iHaveArrived => 'Sono arrivato';

  @override
  String voyageClosed(String name, String date) {
    return 'Navigazione «$name» chiusa automaticamente il $date: quota di navigazione gratuita esaurita per 24 ore.';
  }

  @override
  String voyageInProgress(String name) {
    return 'Navigazione in corso: $name';
  }

  @override
  String get notYetAvailable =>
      'Non ancora disponibile in questa versione dell\'app.';

  @override
  String savedOffline(String date) {
    return 'Offline: ultimo elenco ricevuto il $date';
  }

  @override
  String get noSavedVoyages => 'Nessuna navigazione salvata.';

  @override
  String get pageOffline =>
      'La pagina della navigazione sarà disponibile al ritorno della connessione.';

  @override
  String get exportLabel => 'Esporta:';

  @override
  String get exportOffline => 'Nessuna rete: non è stato esportato nulla.';

  @override
  String get serverQueued =>
      'Server: in attesa, inviato al ritorno della connessione';

  @override
  String get voyageStarted => 'Navigazione avviata';

  @override
  String get startRefused => 'Avvio rifiutato';

  @override
  String startQuotaExhausted(String date) {
    return 'Quota di navigazione gratuita esaurita: la navigazione non può iniziare. Ci saranno di nuovo minuti disponibili il $date. Può anche abbonarsi.';
  }

  @override
  String get startQuotaExhaustedNoDate =>
      'Quota di navigazione gratuita esaurita: la navigazione non può iniziare. Aspetti che ci siano di nuovo minuti disponibili, oppure si abboni.';

  @override
  String get locationTitle => 'La sua posizione';

  @override
  String get locationExplain =>
      'NautiLink chiederà la posizione precisa del telefono. Serve per le posizioni automatiche e manuali della navigazione e per il SOS, anche senza Internet. Senza di essa, la navigazione non ha posizioni.';

  @override
  String get gpsUnavailable => 'GPS non disponibile';

  @override
  String get noAlertablePerson =>
      'Nessun amico nel suo elenco: nessuno riceverà la sua allerta SOS. Aggiunga un amico qui sotto.';

  @override
  String voyageRefused(String message) {
    return 'Rifiutato dal server: $message';
  }

  @override
  String lastAndNextPosition(String last, String next) {
    return 'Posizione inviata $last ok, prossima $next';
  }

  @override
  String get sendRefused => 'Invio rifiutato';

  @override
  String get micRefused =>
      'Accesso al microfono negato: la nota vocale non può essere registrata.';

  @override
  String get recordingHintReal =>
      'La sua voce viene inviata così com\'è, senza trascrizione.';

  @override
  String get sosReelNoBoat =>
      'Nessuna barca nel suo account: NautiLink non può inviare l\'allerta. Allerti i soccorsi: canale 16 VHF o 196.';

  @override
  String get sosReelChooseBoat => 'Barca in pericolo';

  @override
  String get sosReelSearching => 'Ricerca della posizione…';

  @override
  String get sosReelSending => 'Invio dell\'allerta al server…';

  @override
  String get sosReelServerReceived =>
      'Server: allerta ricevuta, e-mail inviate ai suoi amici';

  @override
  String get sosReelServerQueued =>
      'Server: allerta conservata sul telefono, inviata per prima al ritorno della connessione';

  @override
  String get sosReelSmsOpened =>
      'SMS di SOS precompilato aperto nella messaggistica: tocchi «Invia».';

  @override
  String get sosReelSmsFailed =>
      'Impossibile aprire la messaggistica: nessun SMS di SOS è stato inviato.';

  @override
  String get sosReelSmsNoContact =>
      'Nessun amico con un numero: nessun SMS di SOS.';

  @override
  String sosReelSmsLastKnown(String position, String date) {
    return 'Ultima posizione nota, non necessariamente quella attuale: $position il $date.';
  }

  @override
  String get sosReelSmsNoPosition =>
      'GPS non disponibile: nessuna posizione nota.';

  @override
  String get sosReelSailboat => 'barca a vela';

  @override
  String get sosReelMotorboat => 'barca a motore';

  @override
  String get voyageFinished => 'Navigazione terminata';

  @override
  String smsHeader(String boat, String kind, String time) {
    return 'NautiLink $boat — $kind alle $time.';
  }

  @override
  String get smsKindStart => 'inizio della navigazione';

  @override
  String get smsKindPosition => 'posizione';

  @override
  String get smsKindNote => 'nota';

  @override
  String get smsKindPhoto => 'foto';

  @override
  String get smsKindVoice => 'nota vocale';

  @override
  String get smsKindIncident => 'incidente o avaria';

  @override
  String get smsKindEnd => 'fine della navigazione';

  @override
  String smsDestination(String destination) {
    return 'Destinazione: $destination.';
  }

  @override
  String smsPositionLine(String position, String link) {
    return 'Posizione $position: $link';
  }

  @override
  String get smsGpsUnavailable => 'GPS NON DISPONIBILE';

  @override
  String smsNoteLine(String text) {
    return 'Nota: $text';
  }

  @override
  String smsPhotoLine(String link) {
    return 'Foto: $link';
  }

  @override
  String smsVoiceLine(String link) {
    return 'Nota vocale: $link';
  }

  @override
  String smsIncidentLine(String link) {
    return 'Dettagli: $link';
  }

  @override
  String smsFollowLine(String link) {
    return 'Seguire la navigazione: $link';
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
    return 'SOS $name (seguito). Porto di armamento: $port. Motore: $engine. Autonomia: $range. Carburante: $fuel. Velocità: $speed. Larghezza: $width. Pescaggio: $draft.';
  }

  @override
  String smsResultAuto(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count destinatari',
      one: '1 destinatario',
    );
    return 'SMS: inviato automaticamente a $_temp0';
  }

  @override
  String get smsResultServer =>
      'SMS: NautiLink lo invia ai suoi amici tra una decina di minuti';

  @override
  String get smsResultPrefilled =>
      'SMS: precompilato nella messaggistica, tocchi «Invia»';

  @override
  String get smsResultOff => 'SMS: disattivato per questo tipo di messaggio';

  @override
  String get smsResultNoRecipient =>
      'SMS: nessun amico selezionato con un numero di telefono';

  @override
  String get smsResultNoPermission =>
      'SMS: invio non autorizzato, posizione inviata solo al server';

  @override
  String get smsResultFailed => 'SMS: impossibile aprire la messaggistica';

  @override
  String get smsPermissionTitle => 'Invio di SMS';

  @override
  String get smsPermissionExplain =>
      'NautiLink invia da sé ai suoi amici gli SMS di SOS e di navigazione, anche a schermo spento. Nelle impostazioni di Android, apra «Autorizzazioni», poi «SMS», e scelga «Consenti». Se SMS è in grigio, tocchi prima ⋮ in alto a destra, poi «Consenti impostazioni con restrizioni». Senza questa autorizzazione, l\'SMS di SOS si aprirà precompilato e le posizioni automatiche andranno solo al server.';

  @override
  String get smsPermissionOpen => 'Apri le impostazioni';

  @override
  String smsAutoFailed(String phone) {
    return 'SMS non inviato a $phone';
  }

  @override
  String get retry => 'Riprova';

  @override
  String sosSmsAutoSent(int count) {
    return 'SMS di SOS inviati automaticamente: $count';
  }

  @override
  String get sosSmsRetrying =>
      'SMS di SOS non riusciti: nuovo tentativo ogni minuto';

  @override
  String get sosSmsStopRetry => 'Smetti di riprovare gli SMS';

  @override
  String get batteryTitle => 'Posizioni a schermo spento';

  @override
  String get batteryExplain =>
      'Perché le posizioni automatiche continuino a schermo spento, consenta nella schermata seguente a NautiLink di ignorare l\'ottimizzazione della batteria, e lasci attive le notifiche di NautiLink.';

  @override
  String get batterySamsung =>
      'Su Samsung: Impostazioni > Batteria > Limiti utilizzo in background, metta NautiLink tra le «App mai in sospensione».';

  @override
  String get batteryXiaomi =>
      'Su Xiaomi: attivi l\'«Avvio automatico» di NautiLink, imposti il suo risparmio batteria su «Nessuna restrizione» e la blocchi tra le app recenti.';

  @override
  String get batteryOther =>
      'Se il suo telefono ha impostazioni proprie di risparmio della batteria, consenta a NautiLink di funzionare in background.';

  @override
  String get batteryOpen => 'Apri l\'impostazione';

  @override
  String get later => 'Più tardi';

  @override
  String get iosStartWarning =>
      'Su iPhone, gli SMS non partono da soli: il messaggio si apre precompilato e lei tocca «Invia», anche per un SOS. Le posizioni automatiche non vengono inviate per SMS.';

  @override
  String iosStartNoEmail(String names) {
    return 'Amici senza e-mail, che non saranno avvisati: $names';
  }

  @override
  String get iosSosOffline =>
      'Senza Internet, l\'allerta al server non può partire dall\'iPhone. Sarà inviata automaticamente non appena torna la connessione. Invii l\'SMS precompilato e allerti subito i soccorsi: canale 16 VHF o 196.';

  @override
  String get followFollowers => 'Amici';

  @override
  String get followBoatSheet => 'Scheda della barca';

  @override
  String get followSosAlerts => 'Allerte SOS della navigazione';

  @override
  String get followNoPosition => 'Nessuna posizione ricevuta.';

  @override
  String get followLoadError =>
      'Navigazione non disponibile: verifichi la connessione, oppure l\'accesso è stato revocato.';

  @override
  String get followListen => 'Ascolta';

  @override
  String get followStop => 'Ferma';

  @override
  String get followFileMissing => 'File non ancora ricevuto dal server.';

  @override
  String get photoOpen => 'Apri la foto a schermo intero';

  @override
  String get photoClose => 'Chiudi';

  @override
  String get photoShare => 'Condividi';

  @override
  String get photoShareFailed => 'Impossibile condividere la foto.';

  @override
  String get boatHomePort => 'Porto di armamento';

  @override
  String get boatLength => 'Lunghezza';

  @override
  String get boatWidth => 'Larghezza';

  @override
  String get boatRegistration => 'Immatricolazione';

  @override
  String get boatEngine => 'Motore';

  @override
  String get boatDraft => 'Pescaggio';

  @override
  String get scopeThisVoyage => 'Solo questa navigazione';

  @override
  String get addPersonPending => 'Nuovo contatto, salvato all\'avvio';

  @override
  String get settingsLanguage => 'Lingua';

  @override
  String get languageFrench => 'Français (francese)';

  @override
  String get languageEnglish => 'English (inglese)';

  @override
  String get destinationOnMap => 'Scegli sulla mappa';

  @override
  String get destinationMapHint =>
      'Tocchi la mappa nel punto in cui si dirige.';

  @override
  String get destinationSearching => 'Ricerca del nome del luogo…';

  @override
  String get destinationNoName =>
      'Nessun nome di luogo per questo punto: tocchi più vicino alla costa o a un porto.';

  @override
  String get destinationNameError =>
      'Nome del luogo non disponibile: verifichi la connessione a Internet.';

  @override
  String get validate => 'Conferma';

  @override
  String get eventEdit => 'Modifica';

  @override
  String get eventDelete => 'Elimina';

  @override
  String get eventDeleteConfirm =>
      'Eliminare questa voce del giornale di bordo?';

  @override
  String get eventChangeOffline =>
      'Impossibile modificare senza Internet: riprovi al ritorno della connessione.';

  @override
  String get eventFullLog => 'Vedi nel giornale di bordo completo';

  @override
  String get subscribeDone => 'Abbonamento aperto per 10 anni: grazie!';

  @override
  String get subscribeRefused =>
      'Pagamento non confermato: l\'abbonamento non è aperto.';

  @override
  String get subscribeCanceled => 'Acquisto annullato.';

  @override
  String get subscribePending =>
      'Pagamento ricevuto dallo store: l\'abbonamento si aprirà al ritorno della connessione.';

  @override
  String subscribePrice(String price) {
    return 'Abbonarsi — $price';
  }

  @override
  String get pushTitle => 'Notifiche dei miei amici in mare';

  @override
  String get pushStart => 'Inizio di navigazione';

  @override
  String get pushEnd => 'Fine di navigazione';

  @override
  String get pushPhoto => 'Nuova foto';

  @override
  String get pushSosAlways => 'Le allerte SOS vengono sempre notificate.';

  @override
  String get inviteSmsSent =>
      'Invito inviato per SMS, con copia al suo numero.';

  @override
  String timeWithUtc(String local, String utc) {
    return '$local ($utc UTC)';
  }

  @override
  String get alertedFriends => 'Amici avvisati';

  @override
  String get alertByEmail => 'E-mail';

  @override
  String get alertBySms => 'SMS';

  @override
  String get weatherButton => 'Meteo';

  @override
  String get weatherSettingHint => 'Scelga il sito aperto dal pulsante «Meteo»';

  @override
  String get weatherSitesHelp =>
      'Il sito scelto si apre con il pulsante «Meteo» della schermata di navigazione. Elenco comune a tutti gli skipper, i siti più scelti per primi.';

  @override
  String get weatherSitesError =>
      'Il server non risponde: verifichi la sua connessione a Internet.';

  @override
  String get weatherAddSite => 'Aggiungi un sito meteo';

  @override
  String get weatherSiteName => 'Nome del sito';

  @override
  String get weatherSiteUrl => 'Indirizzo (URL)';

  @override
  String get weatherSiteMissing => 'Indichi un nome e un indirizzo.';

  @override
  String get weatherSiteToReview =>
      'Sito verificato e aggiunto: puoi sceglierlo; sarà proposto agli altri una volta accettato da un amministratore.';

  @override
  String get weatherCheckAndAdd => 'Verifica e aggiungi';

  @override
  String get weatherChecking => 'Verifica del sito…';

  @override
  String weatherSiteUrlHelp(String latitude, String longitude, String town) {
    return 'L\'indirizzo viene verificato prima di essere salvato: il sito deve rispondere. Per aprirlo nel luogo della barca, metta $latitude, $longitude o $town (comune) nell\'indirizzo.';
  }

  @override
  String weatherChosenBy(int count) {
    return 'Scelto da $count skipper';
  }

  @override
  String get weatherMeteoFrance => 'Météo-France';

  @override
  String get weatherWindy => 'Windy';

  @override
  String get voyageEndingSending => 'Navigazione terminata, invio in corso';

  @override
  String get homeSecurityRules => 'Regole di sicurezza in mare';

  @override
  String get loginSubtitle => 'Acceda al suo account NautiLink';

  @override
  String get showPassword => 'Mostra la password';

  @override
  String get hidePassword => 'Nascondi la password';

  @override
  String get mapAttribution =>
      'Dati della mappa © contributori di OpenStreetMap · segnalamenti © OpenSeaMap';

  @override
  String get contactsFriends =>
      'Ogni contatto è un amico: può seguire le sue navigazioni e riceverne i messaggi tramite i canali selezionati all\'avvio («E-mail», «SMS»). Le sue allerte SOS gli arrivano sempre, tramite tutti i canali noti, selezionati o no.';

  @override
  String get filterFriend => 'I miei amici in mare';

  @override
  String get joinedInfo =>
      'Navigazione condivisa: lei aggiunge posizioni, note, foto, note vocali e SOS, e questo telefono invia anche le posizioni automatiche; la fine resta sul telefono che l\'ha avviata.';

  @override
  String get recapBackHome => 'Torna alla home';

  @override
  String get recapSkipper => 'Skipper responsabile';

  @override
  String get recapOffline =>
      'Riepilogo fatto con i dati del telefono: la fine sarà inviata al server al ritorno della connessione.';

  @override
  String weatherWind(String speed) {
    return 'vento $speed nodi';
  }

  @override
  String weatherSea(String state) {
    return 'mare $state';
  }

  @override
  String get weatherUnavailable => 'Meteo non disponibile';

  @override
  String get deleteAccount => 'Elimina il mio account';

  @override
  String get deleteAccountHint => 'Immediato e definitivo';

  @override
  String get deleteAccountText =>
      'Il suo account viene eliminato subito e per sempre, con le sue barche, navigazioni, giornali di bordo, foto, note vocali, amici e gli accessi dati e ricevuti. I suoi amici non vedono più le sue navigazioni. Nulla può essere recuperato.';

  @override
  String get deleteAccountSubscription =>
      'Il suo abbonamento è perso, senza rimborso. I backup del server ne vengono ripuliti entro 30 giorni.';

  @override
  String get deleteAccountConfirm =>
      'Voglio eliminare il mio account e tutti i suoi dati';

  @override
  String get deleteAccountPassword => 'Password';

  @override
  String get deleteAccountNoPassword =>
      'Account creato con Google o Apple: l\'eliminazione si conferma senza un nuovo accesso.';

  @override
  String get deleteAccountDone =>
      'Il suo account e tutti i suoi dati sono stati eliminati.';

  @override
  String get footerPrivacy => 'Privacy';

  @override
  String footerNavigator(String name) {
    return 'Navigatore: $name';
  }

  @override
  String logOfBoat(String boat) {
    return 'Registro di $boat';
  }

  @override
  String logOfSkipperBoat(String skipper, String boat) {
    return 'Registro di $skipper su $boat';
  }

  @override
  String logNumber(int number) {
    return 'N. $number · ';
  }

  @override
  String get logMonths => 'gen,feb,mar,apr,mag,giu,lug,ago,set,ott,nov,dic';

  @override
  String get logUnderWay => 'in corso';

  @override
  String logMile(String miles) {
    return '$miles miglio';
  }

  @override
  String logMiles(String miles) {
    return '$miles miglia';
  }

  @override
  String logTowards(String place) {
    return 'verso $place';
  }

  @override
  String get detailNumber => 'Numero';

  @override
  String get detailInfoTitle => 'Informazioni';

  @override
  String get detailMapTitle => 'Mappa';

  @override
  String get backgroundTitle => 'Sfondo';

  @override
  String get backgroundDefault =>
      'Immagine predefinita: la barca a vela sul mare. Può sostituirla con una sua immagine, nell\'app e sul Web.';

  @override
  String get backgroundCustom =>
      'La sua immagine è lo sfondo dell\'app e dell\'Applicazione web, per questo account.';

  @override
  String get backgroundFormat =>
      'Formato: foto JPEG o PNG, 5 MB al massimo, almeno 600 pixel di larghezza (1000 o più consigliati), preferibilmente verticale come l\'immagine predefinita (1000 × 2787 pixel). È sempre mostrata su tutta la larghezza dello schermo, dall\'alto: la parte superiore dell\'immagine si vede dietro la barra. Sotto l\'immagine, quando lo schermo è più lungo, lo sfondo è azzurro.';

  @override
  String get backgroundChoose => 'Scegli un\'immagine';

  @override
  String get backgroundReplace => 'Sostituisci l\'immagine';

  @override
  String get backgroundReset => 'Torna all\'immagine predefinita';

  @override
  String get backgroundOffline =>
      'Nessuna connessione: lo sfondo potrà essere cambiato quando Internet sarà disponibile.';

  @override
  String get detailNext => 'Successiva';

  @override
  String get detailPrevious => 'Precedente';

  @override
  String get detailEdit => 'Modifica';

  @override
  String get detailEditTitle => 'Modifica la navigazione';

  @override
  String get detailSkipperHint => 'Vuoto: lei stesso.';

  @override
  String get detailStart => 'Inizio';

  @override
  String get detailEnd => 'Fine';

  @override
  String get detailHoursHint =>
      'Ora del telefono. Cambiare gli orari non cambia la sua quota; le posizioni fuori dai nuovi orari sono conservate ma non più mostrate sulla rotta.';

  @override
  String get detailLaterFields =>
      'Destinazione, barca e orari si possono modificare una volta terminata la navigazione.';

  @override
  String get detailEndBeforeStart =>
      'La fine non può essere prima dell\'inizio.';

  @override
  String get detailSaved => 'Modifiche salvate.';

  @override
  String get detailAddTitle => 'Aggiungi al giornale di bordo';

  @override
  String get detailAddText => 'Testo o informazione';

  @override
  String get detailAddPhoto => 'Aggiungi una foto';

  @override
  String get detailAddVoice => 'Aggiungi una nota vocale';

  @override
  String get detailAddHint =>
      'L\'aggiunta prende l\'ora in cui la fa e va alla fine del giornale di bordo.';

  @override
  String get detailAdd => 'Aggiungi';

  @override
  String get detailAdded => 'Aggiunta salvata nel giornale di bordo.';

  @override
  String get detailAddPending =>
      'Aggiunta salvata sul telefono, inviata al ritorno della connessione.';

  @override
  String get detailDelete => 'Elimina la navigazione';

  @override
  String get detailDeleteConfirm =>
      'Eliminare questa navigazione? Va nel cestino dell\'Applicazione web, dove può essere ripristinata per 30 giorni; i suoi amici non vi hanno più accesso.';

  @override
  String get detailDeleted => 'Navigazione spostata nel cestino.';

  @override
  String distanceTravelled(String distance) {
    return 'Distanza percorsa: $distance miglia nautiche';
  }

  @override
  String get publicLinkTitle => 'Link pubblico';

  @override
  String get publicLinkHelp =>
      'Chi ha questo link vede questa pagina senza account, in sola lettura, senza l\'elenco degli amici.';

  @override
  String get publicLinkSetting => 'Link pubblico per le mie nuove navigazioni';

  @override
  String get publicLinkSettingHelp =>
      'Ogni navigazione ha il proprio link: chi lo ha vede la pagina della navigazione senza account, fino a tre mesi dopo la fine. Può disattivarlo navigazione per navigazione.';

  @override
  String get menuAccount => 'Il mio account';

  @override
  String get accountEmail => 'Indirizzo e-mail:';

  @override
  String get accountEmailNotVerified => '(non ancora confermato)';

  @override
  String get accountPhoneHint =>
      'In formato internazionale, per esempio +39 312 345 6789. Riceve una copia degli SMS inviati ai suoi amici.';

  @override
  String get accountReceiveSms =>
      'Ricevere gli SMS delle navigazioni che seguo';

  @override
  String get accountFollowTitle => 'Quando seguo una navigazione';

  @override
  String get accountFollowHelp =>
      'Queste impostazioni valgono per tutti gli skipper che segue. Le allerte SOS e le allerte di ritardo arrivano sempre.';

  @override
  String get accountEmailsStart => 'E-mail all\'inizio di una navigazione';

  @override
  String get settingsBoats => 'Barche';

  @override
  String get settingsVoyageSms => 'Navigazioni e SMS';

  @override
  String get boatsNone => 'Non ha ancora nessuna barca.';

  @override
  String get boatAdd => 'Aggiungi una barca';

  @override
  String get boatNew => 'Nuova barca';

  @override
  String get boatType => 'Tipo';

  @override
  String get boatSailboat => 'Barca a vela';

  @override
  String get boatMotorboat => 'Barca a motore';

  @override
  String get boatLengthFeet => 'Lunghezza (piedi)';

  @override
  String get boatWidthMeters => 'Larghezza (m)';

  @override
  String get boatAutonomy => 'Autonomia';

  @override
  String get boatFuel => 'Capacità carburante (L)';

  @override
  String get boatSpeed => 'Velocità (nodi)';

  @override
  String get boatDraftMeters => 'Pescaggio (m)';

  @override
  String get boatNumberInvalid => 'Numero non valido';

  @override
  String get boatSaved => 'Barca salvata.';

  @override
  String get boatPhoto => 'Foto della barca';

  @override
  String get boatPhotoChoose => 'Scegli una foto';

  @override
  String get boatPhotoHint => 'Foto JPEG, 5 MB al massimo.';

  @override
  String get boatDelete => 'Elimina la barca';

  @override
  String get boatDeleteTitle => 'Eliminare questa barca?';

  @override
  String boatDeleteBody(String nom) {
    return 'La barca «$nom» sarà eliminata definitivamente.';
  }

  @override
  String get boatDeleteTripsTitle => 'Eliminare anche le sue navigazioni?';

  @override
  String get boatDeleteConfirm => 'Elimina';

  @override
  String get boatDeleted => 'Barca eliminata.';

  @override
  String get sosYourName => 'Il suo nome (facoltativo)';

  @override
  String get continueWithoutPassword => 'Continua senza account';

  @override
  String get continueWithoutPasswordText =>
      'Avvertenza beta, poi un account conservato su questo telefono, senza e-mail né password.';

  @override
  String get defaultAccountBanner =>
      'Account senza password: perso se cambia telefono.';

  @override
  String get protectAccount => 'Proteggi il mio account';

  @override
  String get signInLink => 'Accedi';

  @override
  String get firstLaunchTitle => 'Benvenuto in NautiLink';

  @override
  String get protectText =>
      'Aggiunga un\'e-mail e una password, oppure il suo account Google o Apple: resta lo stesso account, i suoi dati restano.';

  @override
  String get protectDone =>
      'Account protetto. Confermi il suo indirizzo con il link inviato per e-mail.';

  @override
  String get protectDoneProvider => 'Account protetto.';

  @override
  String get protectEmailTaken =>
      'Questo indirizzo ha già un account: gli è stato inviato un link per scegliere se unire i due account.';

  @override
  String get defaultAccountLabel =>
      'Identificativo (da comunicare all\'assistenza)';

  @override
  String get nameRequiredTitle => 'Il suo nome';

  @override
  String get nameRequiredText =>
      'I suoi amici vedranno questo nome nei messaggi inviati per lei.';

  @override
  String get phoneOptional => 'Telefono (facoltativo)';

  @override
  String get limitFriends =>
      'Un account senza password ha al massimo 2 amici. Protegga il suo account per aggiungerne altri.';

  @override
  String get subscribeProtect => 'Protegga prima il suo account per abbonarsi.';

  @override
  String get addFriendOffline =>
      'Potrà aggiungere un amico al ritorno della connessione.';

  @override
  String get absorbTitle => 'Account senza password su questo telefono';

  @override
  String get absorbText =>
      'Questo telefono aveva un account senza password, con amici o navigazioni. Aggiungerli all\'account a cui ha appena acceduto? Altrimenti resta su questo telefono e lo ritroverà quando esce.';

  @override
  String get absorbMerge => 'Unisci';

  @override
  String get absorbKeep => 'Tieni su questo telefono';

  @override
  String get deleteAccountDefault =>
      'Account senza password: l\'eliminazione si conferma senza password.';

  @override
  String limitEmails(int n) {
    return 'Limite di $n e-mail al giorno raggiunto: oggi i suoi amici non ricevono più e-mail NautiLink per lei.';
  }

  @override
  String get limitEmailsSms => 'Gli SMS partono comunque.';

  @override
  String frequencySeconds(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count secondi',
      one: '1 secondo',
    );
    return '$_temp0';
  }

  @override
  String get positionFrequency => 'Frequenza delle posizioni';

  @override
  String get positionFrequencyHelp =>
      'Più le posizioni sono ravvicinate, più la polare delle velocità è precisa, ma più si consuma la batteria del telefono.';

  @override
  String get engine => 'Motore';

  @override
  String engineState(String state) {
    return 'Motore: $state';
  }

  @override
  String get engineOn => 'acceso';

  @override
  String get engineOff => 'spento';

  @override
  String get sails => 'Velatura';

  @override
  String sailsState(String sails) {
    return 'Velatura: $sails';
  }

  @override
  String get noSail => 'nessuna vela';

  @override
  String get defaultSails =>
      'Randa,Genoa,Spinnaker simmetrico,Spinnaker asimmetrico,Fiocco';

  @override
  String get otherSail => 'Altra vela';

  @override
  String get noSailsInSheet =>
      'Aggiungi le vele della barca alla sua scheda per spuntarle qui.';

  @override
  String get saveSails => 'Salva la velatura';

  @override
  String get gust => 'Raffica';

  @override
  String get wind => 'Vento';

  @override
  String windState(String wind) {
    return 'Vento: $wind';
  }

  @override
  String windValue(String speed, String direction) {
    return '$speed nodi da $direction°';
  }

  @override
  String get windForecast => 'Météo-France';

  @override
  String get windHelp =>
      'Vento reale osservato a bordo. Sostituisce quello di Météo-France per la polare per un\'ora.';

  @override
  String get windSpeedKnots => 'Forza (nodi)';

  @override
  String get windFrom => 'Viene da (gradi)';

  @override
  String get saveWind => 'Salva il vento';

  @override
  String get windInvalid =>
      'Vento non valido: forza da 0 a 100 nodi, direzione da 0 a 359 gradi.';

  @override
  String get boatSails => 'Vele (una per riga)';

  @override
  String get boatSailsHelp =>
      'Servono al pulsante «Velatura» durante la navigazione e alla polare delle velocità.';

  @override
  String get boatPolar => 'Polare della barca';

  @override
  String get voyagePolar => 'Polare della navigazione';

  @override
  String get polarKnots => 'Nodi';

  @override
  String get polarPercent => '% del vento';

  @override
  String get polarClassicForces => 'Forze abituali';

  @override
  String get polarVoyageForces => 'Forze della navigazione';

  @override
  String get polarAllSails => 'Tutte le velature';

  @override
  String polarNote(int count) {
    return 'Polare fatta con il vento previsto da Météo-France, salvo il vento inserito con «Vento» o un file meteo importato, e con la velocità sul fondo: la corrente conta; i momenti a motore sono esclusi. $count punti.';
  }

  @override
  String get polarEmpty => 'Non ci sono ancora abbastanza punti per la polare.';

  @override
  String get livePolar => 'Polare in diretta';

  @override
  String get polarInfo => 'Info';

  @override
  String get polarAllures =>
      'Andature della barca, secondo la sua polare: la curva tratteggiata dà la velocità ottimale per ogni andatura, per la forza del vento del momento; le rette verdi, il miglior angolo di bolina, a sinistra e a dritta; le rette arancioni, il miglior angolo di discesa: verso la destinazione quando è nota (miglior VMG verso di essa, a sinistra e a dritta), altrimenti in poppa. Questi angoli danno il miglior VMG (Velocity Made Good), cioè la velocità reale di avanzamento verso il vento o verso la destinazione. Le prestazioni attese dipendono dalla forza del vento: ogni curva della polare corrisponde a una forza. Evitate gli angoli in cui la curva è vicina al centro, soprattutto controvento: la barca avanza poco.';

  @override
  String get replay => 'Riproduci';

  @override
  String get replayPolar => 'Riproduci la polare';

  @override
  String get livePolarHelp =>
      'La polare si aggiorna ogni 5 secondi con il GPS del telefono, anche senza rete. I punti degli ultimi 10 minuti sbiadiscono col tempo; il punto rosso è il momento presente.';

  @override
  String get replayPolarHelp =>
      '«Riproduci» mostra come si è costruita la polare.';

  @override
  String polarPoints(int count) {
    return '$count punti.';
  }

  @override
  String get polarUnavailable =>
      'Polare non disponibile per ora: controlla la connessione.';

  @override
  String get polarTrueWind => 'Vento reale';

  @override
  String get polarStarboard => 'Mure a dritta';

  @override
  String get polarPort => 'Mure a sinistra';

  @override
  String get polarKnotsShort => 'nd';

  @override
  String get pointCloseHauledTight => 'Bolina stretta';

  @override
  String get pointCloseHauled => 'Bolina';

  @override
  String get pointCloseReach => 'Bolina larga';

  @override
  String get pointBeamReachOpen => 'Lasco';

  @override
  String get pointBeam => 'Traverso';

  @override
  String get pointBroadReach => 'Gran lasco';

  @override
  String get pointRunning => 'Poppa';

  @override
  String get exportPolar => 'Polare';

  @override
  String seaStateLine(String state, String height) {
    return 'Mare $state $height m';
  }

  @override
  String latestWind(String wind, String cardinal, String time, String source) {
    return '$wind ($cardinal)\n$source $time';
  }

  @override
  String get forecastWindLegend => 'Vento previsto';

  @override
  String get compassPoints =>
      'N,NNE,NE,ENE,E,ESE,SE,SSE,S,SSO,SO,OSO,O,ONO,NO,NNO';

  @override
  String get compassPointsFull =>
      'nord,nord-nord-est,nord-est,est-nord-est,est,est-sud-est,sud-est,sud-sud-est,sud,sud-sud-ovest,sud-ovest,ovest-sud-ovest,ovest,ovest-nord-ovest,nord-ovest,nord-nord-ovest';

  @override
  String latestWindShort(String force, String gusts, String direction) {
    return 'Vento $force nd, raffiche $gusts nd, $direction°';
  }

  @override
  String latestWindShortNoGusts(String force, String direction) {
    return 'Vento $force nd, $direction°';
  }

  @override
  String get monthsShort => 'gen,feb,mar,apr,mag,giu,lug,ago,set,ott,nov,dic';

  @override
  String get phoneNetwork => 'Rete del mio telefono';

  @override
  String get phoneNetworkChoose => 'Scegliere il mio operatore';

  @override
  String get phoneNetworkHelpAndroid =>
      'Proposto in base alla SIM degli SMS. Valido solo per questo telefono: serve alla copertura della rete mobile negli avvisi e sulle mappe.';

  @override
  String get phoneNetworkHelpIphone =>
      'L\'iPhone non comunica l\'operatore alle applicazioni: lo scelga lei. Valido solo per questo telefono: serve alla copertura della rete mobile negli avvisi e sulle mappe.';

  @override
  String get networkUnknown => 'Non lo so';

  @override
  String get coverageButton => 'Copertura';

  @override
  String get coveragePointNone =>
      'Nessuna mappa di copertura per questo punto.';

  @override
  String get coverageLevelNone => 'nessuna';

  @override
  String get coverageUseInternet => 'Internet';

  @override
  String get coverageUseSms => 'Chiamate e SMS';

  @override
  String get mapMyPosition => 'La mia posizione';

  @override
  String get mapPositionDenied =>
      'Posizione non disponibile: consenti la localizzazione.';

  @override
  String get mapHeadingUnknown =>
      'Rotta sconosciuta: appare quando la barca avanza.';

  @override
  String get coverageHide => 'Nascondere la copertura';

  @override
  String get coverageVeryGood => 'copertura ottima';

  @override
  String get coverageGood => 'buona copertura';

  @override
  String get coverageLimited => 'copertura limitata';

  @override
  String get coverageNone => 'trasparente: zona sconosciuta all\'Arcep';

  @override
  String get coverageHatching =>
      'Tratteggio \\: Internet · tratteggio /: chiamate e SMS · incrociato: entrambi';

  @override
  String coverageSource(String quarter) {
    return 'Fonte: Arcep, Mon réseau mobile, $quarter';
  }

  @override
  String get coverageSourceNoQuarter => 'Fonte: Arcep, Mon réseau mobile';

  @override
  String get coverageDisclaimer =>
      'Mappa teorica dell\'Arcep, che non garantisce nulla.';

  @override
  String get coverageNoOperator =>
      'La rete del suo telefono è sconosciuta: è mostrata la copertura di Orange. Scelga la sua in «Impostazioni».';

  @override
  String get lateSegments => 'Posizioni arrivate in ritardo (nessuna rete?)';

  @override
  String get contributeGaps => 'Contribuire alla mappa dei buchi di rete';

  @override
  String get contributeGapsHelp =>
      'Se selezionato, le posizioni delle sue navigazioni arrivate in ritardo (nessuna rete) alimentano la mappa dei buchi di rete, senza il suo nome: il server conserva solo conteggi per cella di 100 m. Se deselezionato, non contano più.';

  @override
  String get networkGapsLegend =>
      'Rete spesso assente (posizioni degli utenti)';

  @override
  String sosPositionSms(String boat, String position, String time) {
    return 'SOS $boat: posizione GPS $position alle $time';
  }

  @override
  String sosPositionChosenSms(String boat, String position, String time) {
    return 'SOS $boat: posizione $position alle $time (scelta sulla mappa)';
  }

  @override
  String get sosPositionChooseOnMap =>
      'Scegliere la posizione del SOS sulla mappa';

  @override
  String sosPositionSent(String position, String time) {
    return 'Posizione del SOS inviata: $position alle $time.';
  }

  @override
  String get positionCauseDenied =>
      'Posizione non inviata: localizzazione negata per NautiLink.';

  @override
  String get positionCauseOff =>
      'Posizione non inviata: localizzazione del telefono disattivata.';

  @override
  String get positionCauseTimeout =>
      'Posizione non inviata: tempo scaduto, il GPS non ha risposto.';

  @override
  String get positionMapTitle => 'Posizione sulla mappa';

  @override
  String get positionMapHint => 'Tocchi la mappa per collocare la posizione.';

  @override
  String get positionChosenOnMap => 'scelta sulla mappa';

  @override
  String get myDataTitle => 'I miei dati';

  @override
  String get myDataExportJson => 'Esporta i miei dati (JSON)';

  @override
  String get myDataExportGpx => 'Esporta le mie tracce (GPX)';

  @override
  String get trashTitle => 'Cestino';

  @override
  String get trashHint =>
      'Una navigazione eliminata resta qui 30 giorni, poi viene eliminata definitivamente. I suoi amici non vi hanno accesso finché è nel cestino.';

  @override
  String get trashEmpty => 'Il cestino è vuoto.';

  @override
  String get trashRestore => 'Ripristina';

  @override
  String trashDeletedOn(String date) {
    return 'Eliminazione definitiva il $date';
  }

  @override
  String get trashRestored => 'Navigazione ripristinata.';

  @override
  String get forumMenu => 'Forum';

  @override
  String get rateMenu => 'Valuti NautiLink';

  @override
  String get smsServerTitle => 'SMS inviati da NautiLink';

  @override
  String get smsServerHint =>
      'SMS che il suo telefono non ha inviato: NautiLink li invia al suo posto, con l\'abbonamento.';

  @override
  String get smsServerTypeOverdue => 'Allerta di ritardo';

  @override
  String get smsServerTypeStart => 'Inizio';

  @override
  String get smsServerTypeEnd => 'Fine';

  @override
  String get smsServerTypePosition => 'Posizione';

  @override
  String get smsServerTypeNote => 'Nota';

  @override
  String get smsServerTypePhoto => 'Foto';

  @override
  String get smsServerTypeVoice => 'Nota vocale';

  @override
  String get smsServerTypeIncident => 'Incidente - avaria';

  @override
  String get smsServerDelivered => 'Ricevuto';

  @override
  String get smsServerNotDelivered => 'Non ricevuto';

  @override
  String get smsServerPending => 'Da inviare';

  @override
  String get smsServerSent => 'Inviato';

  @override
  String get smsServerFailed => 'Errore';

  @override
  String get smsServerLimit => 'Non inviato: limite raggiunto';

  @override
  String get smsServerNoSubscription =>
      'Non inviato: riservato all\'abbonamento';

  @override
  String get smsServerNotSetUp => 'Non inviato: SMS del server non configurati';

  @override
  String get accountUnsubscribed =>
      'Ha annullato l\'iscrizione: NautiLink non invia più e-mail a questo indirizzo, tranne le allerte SOS, la conferma dell\'indirizzo e la password dimenticata.';

  @override
  String get accountResubscribe => 'Ricevere di nuovo le e-mail di NautiLink';

  @override
  String distanceNmOne(String distance) {
    return '$distance miglio nautico';
  }

  @override
  String get mapRecenter => 'Ricentra';

  @override
  String get mapCoverage => 'Copertura della rete';

  @override
  String get allureHeadToWind => 'Prua al vento';

  @override
  String get allureCloseHauled => 'Bolina';

  @override
  String get allureCloseReach => 'Bolina larga';

  @override
  String get allureBeamReach => 'Traverso';

  @override
  String get allureBroadReach => 'Lasco';

  @override
  String get allureDeepReach => 'Gran lasco';

  @override
  String get allureRunning => 'Poppa';

  @override
  String get allureHeadToWindHelp =>
      'La barca a vela non può avanzare controvento';

  @override
  String get allureCloseHauledHelp => 'Vento da prua, vele cazzate';

  @override
  String get allureCloseReachHelp => 'Vento un po\' più aperto che di bolina';

  @override
  String get allureBeamReachHelp => 'Vento perpendicolare alla barca';

  @override
  String get allureBroadReachHelp => 'Vento da poppa, sul fianco';

  @override
  String get allureDeepReachHelp => 'Vento molto da poppa';

  @override
  String get allureRunningHelp => 'Vento direttamente da poppa';

  @override
  String get allureColumn => 'Andatura';

  @override
  String get allureAngleColumn => 'Angolo del vento';

  @override
  String get allureDescriptionColumn => 'Descrizione';

  @override
  String get instrumentsButton => 'Strumenti';

  @override
  String get instrumentRose => 'Rosa e curve';

  @override
  String get instrumentPrevious => 'Strumento precedente';

  @override
  String get instrumentNext => 'Strumento successivo';

  @override
  String get instrumentTangage => 'Beccheggio e rollio';

  @override
  String get tangageRoll => 'Rollio (sbandamento)';

  @override
  String get tangagePitch => 'Beccheggio';

  @override
  String get tangagePort => 'sinistra';

  @override
  String get tangageStarboard => 'dritta';

  @override
  String get tangageBowUp => 'prua alta';

  @override
  String get tangageBowDown => 'prua bassa';

  @override
  String get tangageLevel => 'in piano';

  @override
  String get tangageUnavailable =>
      'Sensore di movimento non disponibile su questo dispositivo.';

  @override
  String get tangageMax => 'Sbandamento massimo recente';

  @override
  String get tangageLegend =>
      'rollio (blu) e beccheggio (turchese) · ultimi 2 minuti';

  @override
  String get curvesHeading => 'Rotta';

  @override
  String get curvesLive => 'In diretta';

  @override
  String get curvesDegrees => 'gradi';

  @override
  String curvesShown(String duree) {
    return '$duree visibili';
  }

  @override
  String curvesShownBefore(String duree, String heure) {
    return '$duree visibili, prima delle $heure';
  }

  @override
  String get mignonSetting => 'Mascotte';

  @override
  String get mignonHint =>
      'Un piccolo personaggio passeggia sulle schermate; toccalo per vedere il successivo.';

  @override
  String get routeComputing => 'Calcolo della rotta a vela…';

  @override
  String get routeTitle => 'Rotta a vela';

  @override
  String get routeTacks => 'Virate';

  @override
  String get routePolarBoat => 'Polare di questa barca.';

  @override
  String get routePolarGeneric =>
      'Polare tipo: misure insufficienti per questa barca.';

  @override
  String get routeWind => 'Vento previsto';

  @override
  String get routeDepthsWarning => 'Fondali e pericoli non considerati.';

  @override
  String get routeNoWind => 'Vento sconosciuto: nessuna rotta proposta.';

  @override
  String get routeLightWind => 'Vento troppo debole: nessuna rotta proposta.';

  @override
  String get routeNoCoast => 'Costa sconosciuta qui: nessuna rotta proposta.';

  @override
  String get routeTooFar =>
      'Destinazione oltre 30 miglia: nessuna rotta proposta.';

  @override
  String get routeStartOnLand =>
      'Posizione a terra secondo la mappa: nessuna rotta proposta.';

  @override
  String get routeEndOnLand => 'Destinazione a terra: nessuna rotta proposta.';

  @override
  String get routeUnreachable =>
      'Destinazione irraggiungibile senza toccare la costa: nessuna rotta proposta.';

  @override
  String get routeError =>
      'Rotta a vela non disponibile: rete assente o server irraggiungibile.';

  @override
  String get routeOffline =>
      'Offline: rotta meno sicura, tracciata dalle immagini della mappa sul telefono.';

  @override
  String get mapPointAdd => 'Metti un punto al centro della mappa';

  @override
  String get mapPointRemove => 'Rimuovi il punto';

  @override
  String get instrumentMeteo => 'Meteo';

  @override
  String get meteoAir => 'Aria';

  @override
  String get meteoWater => 'Acqua';

  @override
  String get meteoUnavailable => 'non disponibile';

  @override
  String get meteoStorm => 'Tempesta';

  @override
  String get meteoFair => 'Bello';

  @override
  String get meteoStable => 'Stabile';

  @override
  String get meteoRiseSlow => 'In lento aumento';

  @override
  String get meteoRiseFast => 'In rapido aumento';

  @override
  String get meteoFallSlow => 'In lento calo';

  @override
  String get meteoFallFast => 'Calo rapido — possibile burrasca';

  @override
  String get meteoPressureUnavailable => 'Pressione non disponibile';

  @override
  String get meteoTrendUnavailable => 'Tendenza non disponibile';

  @override
  String get meteoCurve => 'Pressione nelle ultime 3 ore';

  @override
  String get meteoSourceSensor => 'sensore del telefono';

  @override
  String get meteoSourceWeather => 'meteo';

  @override
  String get meteoPer3h => 'hPa / 3 h';

  @override
  String get meteoWind => 'Vento';

  @override
  String get meteoWaves => 'Onde';

  @override
  String get meteoKnots => 'nodi';

  @override
  String meteoGusts(String speed) {
    return 'Raffiche $speed nodi';
  }

  @override
  String get meteoGustsUnavailable => 'Raffiche non disponibili';

  @override
  String meteoSeaState(String state) {
    return 'Mare $state';
  }

  @override
  String meteoWindModel(String model) {
    return 'Vento: $model';
  }

  @override
  String meteoWaveModel(String model) {
    return 'Onde: $model';
  }

  @override
  String meteoForecast(String time) {
    return 'previsione del $time';
  }

  @override
  String meteoReadAgo(int minutes) {
    return 'Meteo rilevato $minutes min fa.';
  }

  @override
  String get meteoWaterNone => 'Temperatura dell\'acqua: nessuna fonte.';

  @override
  String get meteoAltitude => 'Altitudine GPS';

  @override
  String meteoSeaLevel(String pression) {
    return 'Al livello del mare · misurata: $pression hPa';
  }

  @override
  String get meteoNotCorrected => 'Pressione non corretta per l\'altitudine';

  @override
  String get meteoLoading => 'Caricamento del meteo…';

  @override
  String get meteoOffline => 'Non è stato possibile rilevare il meteo.';

  @override
  String curvesDiagnostic(String position, String vitesse, String source) {
    return 'Incertezza: posizione ± $position m, velocità ± $vitesse m/s · Fonte: $source';
  }

  @override
  String get curvesSourcePositions => 'posizioni';

  @override
  String get compassMention => 'Bussola';

  @override
  String get compassNotAligned => 'Bussola non allineata';

  @override
  String get compassSetting => 'Prua dalla bussola';

  @override
  String get compassHint =>
      'In attesa del GPS, o a velocità molto bassa, la prua viene dalla bussola del telefono. Impostazione salvata su questo apparecchio.';

  @override
  String get gpsDelayTitle => 'Posizioni GPS';

  @override
  String get gpsDelayHint =>
      'Intervallo tra due posizioni inviate durante una navigazione. Vale per le navigazioni avviate dopo.';

  @override
  String get gpsCruise => 'Crociera';

  @override
  String get gpsCruiseHint => 'Risparmia batteria';

  @override
  String get gpsNormal => 'Normale';

  @override
  String get gpsNormalHint => 'Impostazione abituale';

  @override
  String get gpsRace => 'Regata';

  @override
  String get gpsRaceHint => 'Traccia precisa, più consumo di batteria';

  @override
  String get gpsCustom => 'Personalizzato';

  @override
  String get gpsCustomHint => 'A tua scelta';

  @override
  String get gpsBatteryWarning =>
      'Sotto 1 minuto, la batteria si scarica molto più in fretta e l\'invio consuma più dati mobili.';
}
