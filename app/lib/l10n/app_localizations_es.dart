// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Spanish Castilian (`es`).
class AppLocalizationsEs extends AppLocalizations {
  AppLocalizationsEs([String locale = 'es']) : super(locale);

  @override
  String get appTitle => 'NautiLink';

  @override
  String get demoBanner =>
      'Versión beta · Demostración: no se envía nada realmente';

  @override
  String get sponsorText => 'Patrocinado por la SRT';

  @override
  String get sponsorLogoLabel => 'Gallardete de la SRT';

  @override
  String get rightsReserved => 'Todos los derechos reservados';

  @override
  String buildInfo(String version, String build, String commit) {
    return 'V$version · build $build · commit $commit';
  }

  @override
  String get buildLocal => 'build local';

  @override
  String buildCommit(String commit) {
    return 'Commit $commit';
  }

  @override
  String get footerSiteLink => 'Sitio web de NautiLink';

  @override
  String get sosButton => 'SOS - Mayday';

  @override
  String get panButton => 'PAN - Incidente';

  @override
  String get cancel => 'Cancelar';

  @override
  String get close => 'Cerrar';

  @override
  String get ok => 'OK';

  @override
  String get continueLabel => 'Continuar';

  @override
  String get save => 'Guardar';

  @override
  String get back => 'Volver';

  @override
  String get noVoyageInProgress => 'Ninguna navegación en curso.';

  @override
  String get logbook => 'Cuaderno de bitácora';

  @override
  String get voyageParams => 'Ajustes de la navegación';

  @override
  String get voyageParamsSaved =>
      'Ajustes de la navegación guardados y anotados en el cuaderno de bitácora.';

  @override
  String get voyageParamsPending =>
      'Ajustes de la navegación guardados en el teléfono, enviados cuando vuelva la conexión.';

  @override
  String distanceNm(String distance) {
    return '$distance millas náuticas';
  }

  @override
  String get chooseTitle => 'NautiLink · demostración';

  @override
  String get chooseQuestion => '¿Qué quiere probar?';

  @override
  String get chooseNavigatorTitle => 'El patrón a bordo';

  @override
  String get chooseNavigatorText =>
      'La aplicación móvil: iniciar una navegación, enviar su posición, tomar notas, lanzar un SOS.';

  @override
  String get chooseFollowerTitle => 'El amigo, en la plataforma web';

  @override
  String get chooseFollowerText =>
      'El panel: navegaciones en curso y pasadas, mapa del recorrido, cuaderno de bitácora.';

  @override
  String get warningTitle => 'Advertencia';

  @override
  String get warningHeading => 'Versión beta y responsabilidad';

  @override
  String get warningSection1Title => '1. Versión beta';

  @override
  String get warningSection1Body =>
      'NautiLink se ofrece actualmente en versión beta, es decir, en fase de pruebas. Sus funciones (seguimiento de la posición, envío de SMS y correos electrónicos, alertas SOS, cuaderno de bitácora) pueden sufrir errores, retrasos o interrupciones, debidos en particular a la cobertura de la red móvil, al acceso a Internet, a la recepción GPS o al estado o los ajustes del teléfono. Durante esta fase no se garantizan la continuidad ni la exactitud del servicio.';

  @override
  String get warningSection2Title =>
      '2. NautiLink no es un equipo de seguridad';

  @override
  String get warningSection2Body =>
      'NautiLink no es un equipo de seguridad en el sentido de la normativa marítima. No sustituye ni al equipo de seguridad obligatorio (radio VHF, medios de señalización, radiobaliza de socorro, etc.) ni a los procedimientos oficiales de alerta. En caso de peligro, alerte primero a los servicios de salvamento por el canal 16 de VHF, el 196 o el 112. Una alerta enviada por NautiLink, o el hecho de que no se envíe, no puede considerarse una alerta a los servicios de salvamento.';

  @override
  String get warningSection3Title => '3. Responsabilidad del patrón';

  @override
  String get warningSection3Body =>
      'El patrón sigue siendo el único responsable del gobierno de la embarcación, de la seguridad de las personas a bordo, de la preparación de la salida y del cumplimiento de la normativa vigente.';

  @override
  String get warningSection4Title => '4. Limitación de responsabilidad';

  @override
  String get warningSection4Body =>
      'En la máxima medida permitida por la ley, el editor de NautiLink no puede ser considerado responsable de los daños indirectos derivados de un fallo, una interrupción o una falta de disponibilidad del servicio, ni de un uso de la aplicación no conforme con su finalidad o con esta advertencia.\n\nEsta limitación no se aplica a los daños corporales, ni en caso de culpa grave o dolo del editor. No priva a los usuarios consumidores de los derechos que les reconoce la ley, en particular el Código de Consumo francés, a los que no se puede renunciar.';

  @override
  String get warningAccept => 'He leído y acepto esta advertencia';

  @override
  String get menuContacts => 'Mis amigos';

  @override
  String get menuSettings => 'Ajustes';

  @override
  String get menuQuota => 'Oferta y suscripción';

  @override
  String get menuDashboard => 'Panel (Web)';

  @override
  String get homeFreeVersion => 'Versión gratuita';

  @override
  String get homeSubscriberVersion => 'Versión de suscriptor';

  @override
  String get startVoyage => 'Iniciar navegación';

  @override
  String get resumeVoyage => 'Reanudar la última navegación';

  @override
  String get savedVoyages => 'Navegaciones guardadas';

  @override
  String get relaunchVoyage => 'Reanudar';

  @override
  String get logNav => 'Registro';

  @override
  String get homeDistressHint =>
      'En caso de peligro, llame primero por el canal 16 de VHF o al 196.';

  @override
  String get homeSecurityMemo => 'Recordatorio de seguridad en el mar';

  @override
  String get firstVoyageTitle => 'Antes de su primera navegación';

  @override
  String get firstVoyageText =>
      'NautiLink es una versión beta y no es un equipo de seguridad. En caso de peligro, alerte primero a los servicios de salvamento por el canal 16 de VHF o al 196.';

  @override
  String get understood => 'Entendido';

  @override
  String get defaultFrequency => 'Frecuencia por defecto';

  @override
  String get sosAlwaysSent =>
      'Los SMS de SOS se envían siempre, sean cuales sean estos ajustes.';

  @override
  String get smsEnabled => 'SMS activados';

  @override
  String get quotaHeading => 'Navegación gratuita, sin límite de tiempo';

  @override
  String get subscriptionTitle => 'Suscripción';

  @override
  String get subscriptionText =>
      '15 € por 10 años, sin renovación automática: fotos y notas de voz guardadas sin límite, y SMS enviados por NautiLink cuando su teléfono no lo ha hecho (SOS, alerta de retraso, inicio, fin).';

  @override
  String get freeOfferText =>
      'Fotos y notas de voz: guardadas al menos 7 días; después, las más antiguas pueden borrarse del servidor si falta espacio. NautiLink no envía ningún SMS desde su servidor, ni siquiera para un SOS: sale por correo electrónico, por notificación y por los SMS de su teléfono.';

  @override
  String get mediaErased =>
      'Archivo borrado del servidor: más de 7 días, versión gratuita.';

  @override
  String get subscriptionMore => 'Más información sobre la suscripción';

  @override
  String get menuSosHistory => 'Alertas SOS';

  @override
  String get menuAssistance => 'Ayuda';

  @override
  String get menuCoverage => 'Cobertura de red';

  @override
  String get contactAdd => 'Añadir un contacto';

  @override
  String get contactName => 'Nombre';

  @override
  String get contactPhone => 'Teléfono';

  @override
  String get contactEmail => 'Correo electrónico';

  @override
  String get contactPhoneOrEmail =>
      'Indique un número de teléfono o una dirección de correo electrónico.';

  @override
  String get contactSave => 'Guardar';

  @override
  String get contactDelete => 'Eliminar el contacto';

  @override
  String contactDeleteConfirm(String name) {
    return '¿Eliminar a $name de sus contactos? Se retira su acceso a sus navegaciones.';
  }

  @override
  String get contactPending =>
      'Cambio guardado en el teléfono, enviado al recuperar la conexión';

  @override
  String get contactsOffline =>
      'Sin conexión: lista guardada en el teléfono, utilizable para el SOS; sus cambios se enviarán al recuperar la conexión.';

  @override
  String contactRefused(String message) {
    return 'Cambio rechazado por el servidor: $message';
  }

  @override
  String get followerNeedsVerifiedEmail =>
      'Confirme su dirección de correo electrónico para invitar a sus amigos a seguir sus navegaciones.';

  @override
  String get scopeTitle => 'Lo que ve el amigo';

  @override
  String get scopeNavigator =>
      'Todas mis navegaciones (presentes y futuras, historial incluido)';

  @override
  String get scopeVoyage => 'Una sola navegación';

  @override
  String get scopeChooseVoyage => 'Navegación';

  @override
  String get scopeNoVoyage =>
      'Todavía no hay ninguna navegación que compartir.';

  @override
  String get scopeChange => 'Cambiar el alcance';

  @override
  String get invitationNone => 'Todavía no invitado';

  @override
  String get invitationSent => 'Invitación enviada, todavía no aceptada';

  @override
  String get invitationNotSent => 'Invitación no enviada';

  @override
  String get invitationAccepted => 'Invitación aceptada';

  @override
  String get invitationCancelled => 'Invitación anulada';

  @override
  String get invitationExpired =>
      'Invitación caducada: válida un mes, no fue aceptada';

  @override
  String get invitationResend => 'Reenviar la invitación';

  @override
  String get invitationResendOffline =>
      'La invitación no se puede reenviar sin conexión.';

  @override
  String get inviteByEmail => 'Invitar por correo electrónico';

  @override
  String get inviteByPhone => 'Invitar por teléfono';

  @override
  String invitationEmailSent(String email) {
    return 'Invitación enviada por correo electrónico a $email, con copia a su dirección.';
  }

  @override
  String get invitationLink => 'Enlace de invitación para transmitir';

  @override
  String get invitationLinkHint =>
      'Este enlace lleva a iniciar sesión o a crear una cuenta NautiLink; nunca es un acceso público.';

  @override
  String get invitationSendSms => 'Enviar por SMS';

  @override
  String get invitationCopyLink => 'Copiar el enlace';

  @override
  String get linkCopied => 'Enlace copiado.';

  @override
  String get invitationCancel => 'Anular la invitación';

  @override
  String get followerRemove => 'Retirar al amigo de todas mis navegaciones';

  @override
  String followerRemoveConfirm(String name) {
    return '¿Retirar a $name de todas sus navegaciones, presentes y futuras? El cambio es inmediato.';
  }

  @override
  String get smsInviteOffline =>
      'Invitación por SMS imposible sin conexión: el enlace lo da el servidor.';

  @override
  String get settingsSynced =>
      'Ajustes sincronizados con la Web; sin conexión, el cambio se envía al recuperarla.';

  @override
  String get settingsIphone =>
      'En iPhone, los SMS se abren rellenados y usted pulsa «Enviar».';

  @override
  String get sosHistoryEmpty => 'Ninguna alerta SOS.';

  @override
  String sosHistoryOffline(String date) {
    return 'Sin conexión: alertas de este teléfono y último historial recibido el $date.';
  }

  @override
  String sosAlertTitle(String date) {
    return 'SOS · $date';
  }

  @override
  String get sosAlertPending =>
      'Alerta todavía en el teléfono, enviada al recuperar la conexión';

  @override
  String get sosPositionLast => 'Última posición conocida';

  @override
  String get sosPositionNone => 'Sin posición';

  @override
  String get sosSmsPending => 'pendiente';

  @override
  String get sosHistorySmsAccepted => 'aceptado para el envío';

  @override
  String get sosSmsDelivered => 'entrega confirmada';

  @override
  String get sosSmsFailed => 'fallido';

  @override
  String sosEmailsSent(String count) {
    return 'Correo electrónico enviado a $count dirección(es)';
  }

  @override
  String sosHistoryProblem(String text) {
    return 'Problema: $text';
  }

  @override
  String get assistanceWrite => 'Escribir al equipo de NautiLink';

  @override
  String get assistanceWriteHint =>
      'Por correo electrónico: contact@nautilink.org';

  @override
  String get assistanceOffline =>
      'No es posible contactar con el equipo sin Internet.';

  @override
  String get assistanceWarning => 'Advertencia beta';

  @override
  String get assistanceMemoHint => 'Canal 16 de VHF, 196';

  @override
  String get subscribe => 'Suscribirse';

  @override
  String get subscribeNotYet =>
      'La compra de la suscripción por Google Play o el App Store todavía no está abierta en la aplicación.';

  @override
  String get subscribeOffline => 'No es posible suscribirse sin Internet.';

  @override
  String get boat => 'Barco';

  @override
  String get destinationOptional => 'Destino (opcional)';

  @override
  String get destinationHint => 'Dirección o lugar';

  @override
  String get personsOnBoard => 'Personas a bordo';

  @override
  String get onePersonLess => 'Una persona menos';

  @override
  String get onePersonMore => 'Una persona más';

  @override
  String get autoFrequency => 'Frecuencia de envío automático';

  @override
  String get alertedPersons => 'Personas avisadas';

  @override
  String get addPerson => 'Añadir una persona';

  @override
  String get voyageSettings => 'Ajustes de esta navegación';

  @override
  String get noSosChecked =>
      'Ningún amigo marcado: nadie recibirá sus SMS de SOS.';

  @override
  String get sendStart => 'Inicio de la navegación';

  @override
  String get addPersonText =>
      'La persona se une a sus amigos y será avisada durante esta navegación.';

  @override
  String get name => 'Nombre';

  @override
  String get phone => 'Teléfono';

  @override
  String get email => 'Correo electrónico';

  @override
  String get emailOrName => 'Correo electrónico o nombre';

  @override
  String get phoneNeededForSos =>
      'Hace falta un número de teléfono para recibir los SMS de SOS.';

  @override
  String get add => 'Añadir';

  @override
  String get smsPrefilled => 'SMS rellenado para sus amigos';

  @override
  String get smsDisabled => 'SMS desactivados';

  @override
  String get serverSent => 'Servidor: enviado';

  @override
  String get nothingReallySent => '(demostración: no se envía nada realmente)';

  @override
  String get voyageEnded => '¿Navegación terminada?';

  @override
  String get stationaryText =>
      'No se ha desplazado más de 10 metros en 2 horas.';

  @override
  String get endVoyage => 'Terminar la navegación';

  @override
  String get realEndQuestion => '¿A qué hora terminó realmente la navegación?';

  @override
  String get changeTime => 'Cambiar la hora';

  @override
  String get alwaysTitle => 'Avisar si la aplicación se cierra';

  @override
  String get alwaysExplain =>
      'Para avisarle si NautiLink se cierra durante una navegación, el iPhone le pedirá que autorice la ubicación «Siempre».';

  @override
  String get resumeNotifTitle => 'NautiLink';

  @override
  String get resumeNotifText =>
      'Navegación en curso: vuelva a abrir NautiLink para seguir enviando sus posiciones.';

  @override
  String get alwaysRefused =>
      'Ubicación «Siempre» no autorizada: NautiLink no podrá avisarle si se cierra durante una navegación.';

  @override
  String get openPhoneSettings => 'Abrir los ajustes';

  @override
  String batteryAlarmTitle(int n) {
    return 'Batería al $n %';
  }

  @override
  String get batteryAlarmText =>
      'Este modo lee el GPS muy a menudo y consume mucha batería. Salga de él y quédese en la pantalla de navegación.';

  @override
  String get batteryAlarmLeave => 'Salir de esta pantalla';

  @override
  String get batteryAlarmStay => 'Quedarse';

  @override
  String get endVoyageQuestion => '¿Terminar la navegación?';

  @override
  String get end => 'Terminar';

  @override
  String get validateSend => 'Enviar';

  @override
  String get demoMenu => 'Demostración';

  @override
  String get demoStationary => 'Demostración: simular 2 h sin moverse';

  @override
  String get sinceStart => 'Desde la salida';

  @override
  String get sendPosition => 'Enviar la posición';

  @override
  String get positionButton => 'Posición';

  @override
  String get mapButton => 'Mapa';

  @override
  String get mapWaitingPosition => 'Esperando la posición…';

  @override
  String get speedCourseButton => 'Velocidad y rumbo';

  @override
  String get speedLabel => 'Velocidad';

  @override
  String get courseLabel => 'Rumbo';

  @override
  String get rawGpsLabel => 'GPS sin filtrar';

  @override
  String get knotsUnit => 'nudos';

  @override
  String get speedUnitSetting => 'Unidad de velocidad';

  @override
  String get speedUnitHint =>
      'Para la pantalla de velocidad y rumbo; se guarda en este teléfono.';

  @override
  String get mapCacheSetting => 'Caché de mapas';

  @override
  String get mapCacheHint =>
      'Los fondos de mapa se guardan en este teléfono, incluso sin red; al iniciar, se descargan o actualizan los situados a 15 millas a su alrededor. El tamaño máximo se aplica en el próximo inicio.';

  @override
  String mapCacheSize(int n) {
    return '$n MB';
  }

  @override
  String get courseLastMinutes => 'Rumbo de los últimos 10 minutos';

  @override
  String get fullScreenOpen => 'Mostrar en pantalla completa';

  @override
  String get fullScreenClose => 'Volver a velocidad y rumbo';

  @override
  String get nightMode => 'Modo noche';

  @override
  String get dayMode => 'Modo día';

  @override
  String get backToMessages => 'Volver';

  @override
  String get positionSent => 'Posición enviada';

  @override
  String get noteButton => 'Nota';

  @override
  String get noteTitle => 'Nota';

  @override
  String get noteHint => 'Su nota';

  @override
  String get noteSent => 'Nota enviada';

  @override
  String get incidentHint => 'Describa el incidente o la avería (opcional)';

  @override
  String get incidentAttachment => 'Archivo adjunto (opcional)';

  @override
  String get attachmentNone => 'Ninguno';

  @override
  String get attachmentPhoto => 'Foto';

  @override
  String get attachmentVoice => 'Nota de voz';

  @override
  String get incidentSent => 'Incidente o avería enviado';

  @override
  String get photoButton => 'Foto';

  @override
  String get photoTake => 'Hacer una foto';

  @override
  String get photoChoose => 'Elegir entre mis fotos';

  @override
  String get photoSent => 'Foto enviada';

  @override
  String get voiceButton => 'Voz';

  @override
  String get voiceSent => 'Nota de voz enviada';

  @override
  String get recording => 'Grabación';

  @override
  String get recordingHint =>
      '1 minuto como máximo. Su voz se envía tal cual, sin transcripción.';

  @override
  String get stopAndSend => 'Parar y enviar';

  @override
  String get photo => 'Foto';

  @override
  String samplePhoto(String time) {
    return '$time · foto de ejemplo';
  }

  @override
  String get listenVoice => 'Escucha de la nota de voz';

  @override
  String get recordingDefault => 'Grabación';

  @override
  String noSoundRecorded(String recording) {
    return '$recording\nDemostración: no se graba ningún sonido.';
  }

  @override
  String get sosQuestion => '¿Enviar un SOS - Mayday?';

  @override
  String get sosConfirmText =>
      'Sus amigos recibirán su posición y los datos del barco. Alerte también a los servicios de salvamento: canal 16 de VHF o 196.';

  @override
  String get sosProblem => 'Problema encontrado (opcional)';

  @override
  String get sosProblemHint => 'Vía de agua, avería de motor, herido…';

  @override
  String sosProblemTemplate(String boat) {
    return 'Peligro a bordo de $boat: ';
  }

  @override
  String incidentTemplate(String boat) {
    return 'Avería a bordo de $boat: ';
  }

  @override
  String sosSmsProcedure(String name, String phone) {
    return 'Llame primero a $name al $phone; si no contesta, alerte a los servicios de salvamento: canal 16 de VHF o 196 (CROSS).';
  }

  @override
  String sosSmsProcedureNoPhone(String name) {
    return 'Llame primero a $name; si no contesta, alerte a los servicios de salvamento: canal 16 de VHF o 196 (CROSS).';
  }

  @override
  String get sosConfirm => 'Confirmar el SOS';

  @override
  String get sosAfterTitle => 'Qué hacer ahora';

  @override
  String get sosAfterIntro =>
      'Su SOS se ha enviado a sus amigos. No sustituye a los servicios de salvamento.';

  @override
  String get sosAfterStep1 =>
      'Alerte ya a los servicios de salvamento: canal 16 de VHF (o el botón de socorro LSD de la VHF), o llame al 196 (CROSS, Francia), al 112 si el 196 no contesta. En España: Salvamento Marítimo, 900 202 202.';

  @override
  String sosAfterStep2(String boat) {
    return 'En la VHF: «MAYDAY MAYDAY MAYDAY», aquí $boat (3 veces), su posición, lo que ocurre, número de personas a bordo, ayuda solicitada. Repita si no hay respuesta.';
  }

  @override
  String get sosAfterStep3 =>
      'Active la radiobaliza de socorro (EPIRB o PLB) si tiene una.';

  @override
  String get sosAfterStep4 =>
      'Chalecos salvavidas para todos; quédese con el barco mientras flote; prepare la balsa salvavidas y las bengalas (humo naranja de día, bengala de mano roja de noche).';

  @override
  String get sosAfterStep5 =>
      'Mantenga el teléfono encendido y la VHF a la escucha en el canal 16.';

  @override
  String get sosAfterUnknownBoat => 'el nombre de su barco';

  @override
  String get sosAlert => 'Alerta SOS';

  @override
  String get sosNoSmsSent =>
      'Demostración: no se ha enviado realmente ningún SMS.';

  @override
  String sosSmsAccepted(String phone) {
    return 'SMS de SOS aceptado para el envío · $phone';
  }

  @override
  String get sosCopyNavigator => 'Copia al patrón';

  @override
  String get sosCopyNavigatorDetail =>
      'SMS y correo electrónico en copia (RG-SMS-08, RG-NOT-03)';

  @override
  String get sosServer => 'Servidor';

  @override
  String get sosServerDetail =>
      'Alerta recibida · correo electrónico a los amigos';

  @override
  String get dashboard => 'Panel';

  @override
  String get filterAll => 'Todas';

  @override
  String get filterNavigator => 'Como patrón';

  @override
  String get filterFollower => 'Mis amigos en el mar';

  @override
  String get inProgress => 'En curso';

  @override
  String get history => 'Historial';

  @override
  String get live => 'En directo';

  @override
  String voyageCardFollowed(String navigator) {
    return ' · seguida ($navigator)';
  }

  @override
  String get infoDeparture => 'Salida';

  @override
  String get infoDeparturePlace => 'Lugar de salida';

  @override
  String get infoWeatherStart => 'Tiempo a la salida';

  @override
  String get infoArrival => 'Llegada';

  @override
  String get infoArrivalPlace => 'Lugar de llegada';

  @override
  String get infoWeatherEnd => 'Tiempo a la llegada';

  @override
  String get infoDestination => 'Destino';

  @override
  String get infoDuration => 'Duración';

  @override
  String get infoDistance => 'Distancia';

  @override
  String get infoNavigator => 'Patrón';

  @override
  String get rename => 'Renombrar';

  @override
  String get renameVoyage => 'Renombrar la navegación';

  @override
  String get exportPdf => 'Exportar en PDF';

  @override
  String get exportPdfSoon => 'Exportación PDF: disponible en la versión real.';

  @override
  String get me => 'Yo';

  @override
  String get eventStart => 'Inicio de la navegación';

  @override
  String get eventWeather => 'Meteo';

  @override
  String weatherLogWind(String force, String gusts, String direction) {
    return 'Viento $force nudos, rachas $gusts nudos, $direction°';
  }

  @override
  String weatherLogWindNoGusts(String force, String direction) {
    return 'Viento $force nudos, $direction°';
  }

  @override
  String get eventAutoPosition => 'Posición automática';

  @override
  String get eventManualPosition => 'Posición enviada';

  @override
  String get eventNote => 'Nota';

  @override
  String get eventPhoto => 'Foto';

  @override
  String get eventVoice => 'Nota de voz';

  @override
  String get eventIncident => 'Incidente o avería';

  @override
  String get eventSos => 'Alerta SOS';

  @override
  String get eventEnd => 'Fin de la navegación';

  @override
  String eventFrequency(String frequency) {
    return 'Frecuencia: $frequency';
  }

  @override
  String frequencyMinutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count minutos',
      one: '1 minuto',
    );
    return '$_temp0';
  }

  @override
  String frequencyHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count horas',
      one: '1 hora',
    );
    return '$_temp0';
  }

  @override
  String frequencyDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count días',
      one: '1 día',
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
    return 'a $distance mn de $place';
  }

  @override
  String get smsTypeStart => 'Inicio de la navegación';

  @override
  String get smsTypeAutoPosition => 'Posiciones automáticas';

  @override
  String get smsTypeManualPosition => 'Posiciones manuales';

  @override
  String get smsTypeNote => 'Notas escritas';

  @override
  String get smsTypePhoto => 'Fotos';

  @override
  String get smsTypeVoice => 'Notas de voz';

  @override
  String get smsTypeIncident => 'Incidentes y averías';

  @override
  String get smsTypeEnd => 'Fin de la navegación';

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
    return 'SOS $name, $type, eslora $length, manga $width, $registration.';
  }

  @override
  String get unitFeet => 'pies';

  @override
  String sosSmsPersons(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count personas a bordo.',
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
    return 'Patrón: $name.';
  }

  @override
  String sosSmsPosition(String position, String time) {
    return 'Posición $position a las $time.';
  }

  @override
  String get betaBanner => 'Versión beta';

  @override
  String offlineSince(String date) {
    return 'Sin conexión · datos del $date';
  }

  @override
  String get loginTitle => 'Iniciar sesión';

  @override
  String get loginButton => 'Iniciar sesión';

  @override
  String get password => 'Contraseña';

  @override
  String get passwordMin => '8 caracteres como mínimo';

  @override
  String get forgotPassword => '¿Ha olvidado su contraseña?';

  @override
  String get forgotGoogleReminder =>
      '¿Cuenta creada con Google o Apple? No tiene contraseña hasta que elija una con «¿Ha olvidado su contraseña?».';

  @override
  String get createAccount => 'Crear una cuenta';

  @override
  String get createAccountTitle => 'Nueva cuenta';

  @override
  String get createAccountButton => 'Crear mi cuenta';

  @override
  String get continueGoogle => 'Continuar con Google';

  @override
  String get continueApple => 'Continuar con Apple';

  @override
  String get providerUnavailable =>
      'Inicio de sesión con Google o Apple: todavía no disponible.';

  @override
  String loginProviderFailed(String fournisseur, String raison) {
    return 'El inicio de sesión con $fournisseur ha fallado ($raison).';
  }

  @override
  String get loginOffline => 'No es posible iniciar sesión sin Internet.';

  @override
  String serverBusy(String duree) {
    return 'Servidor muy cargado, nuevo intento en $duree.';
  }

  @override
  String get sessionExpired =>
      'Su sesión ha caducado: vuelva a iniciar sesión.';

  @override
  String get errorGeneric => 'El servidor no ha podido tratar la solicitud.';

  @override
  String get fieldRequired => 'Campo obligatorio';

  @override
  String get forgotTitle => 'Contraseña olvidada';

  @override
  String get forgotText =>
      'Indique la dirección de correo electrónico de su cuenta: recibirá un enlace, válido 1 hora, para elegir una nueva contraseña.';

  @override
  String get forgotSend => 'Enviarme el enlace';

  @override
  String get forgotSent =>
      'Si existe una cuenta con esta dirección, se acaba de enviar un correo electrónico. El enlace es válido 1 hora.';

  @override
  String get warningNewVersion =>
      'La advertencia ha cambiado: léala y acéptela para continuar.';

  @override
  String emailNotVerified(String email) {
    return 'Confirme su dirección de correo electrónico ($email) con el enlace recibido: hasta entonces, no puede iniciar una navegación ni invitar a nadie.';
  }

  @override
  String get resendLink => 'Enviar un nuevo enlace';

  @override
  String get emailConfirmed => 'Dirección de correo electrónico confirmada.';

  @override
  String get linkSent => 'Enlace enviado.';

  @override
  String get logout => 'Cerrar sesión';

  @override
  String quotaAsOf(String date) {
    return 'A fecha de $date';
  }

  @override
  String quotaClosurePlanned(String date) {
    return 'Cuota de navegación gratuita agotada: la navegación continúa y luego se cerrará automáticamente el $date. Una suscripción anula el cierre. El SOS sigue disponible.';
  }

  @override
  String quotaClosureSoon(String time) {
    return 'Cierre automático a las $time: cuota de navegación gratuita agotada. Una suscripción anula el cierre. El SOS sigue disponible.';
  }

  @override
  String get longVoyageQuestion => '¿Es una navegación larga?';

  @override
  String get longVoyageContinueQuestion => '¿Continuar la navegación?';

  @override
  String get longVoyageText =>
      'Una navegación larga continúa una semana como máximo antes de una nueva pregunta.';

  @override
  String get longVoyageContinueText =>
      'Si continúa, la pregunta volverá dentro de una semana.';

  @override
  String longVoyageStop(String time) {
    return 'Sin respuesta por su parte, la navegación se detendrá a las $time.';
  }

  @override
  String get longVoyage => 'Navegación larga';

  @override
  String get eventLongVoyage => 'Navegación larga confirmada';

  @override
  String voyageStoppedNoAnswer(String name, String date) {
    return 'Navegación «$name» detenida automáticamente el $date, sin respuesta por su parte. Sus amigos no saben si ha llegado.';
  }

  @override
  String get iHaveArrived => 'He llegado';

  @override
  String voyageClosed(String name, String date) {
    return 'Navegación «$name» cerrada automáticamente el $date: cuota de navegación gratuita agotada durante 24 horas.';
  }

  @override
  String voyageInProgress(String name) {
    return 'Navegación en curso: $name';
  }

  @override
  String get notYetAvailable =>
      'Todavía no disponible en esta versión de la aplicación.';

  @override
  String savedOffline(String date) {
    return 'Sin conexión: última lista recibida el $date';
  }

  @override
  String get noSavedVoyages => 'Ninguna navegación guardada.';

  @override
  String get pageOffline =>
      'La página de la navegación estará disponible cuando vuelva la conexión.';

  @override
  String get exportLabel => 'Exportar:';

  @override
  String get exportOffline => 'Sin red: no se ha exportado nada.';

  @override
  String get serverQueued =>
      'Servidor: en espera, enviado cuando vuelva la conexión';

  @override
  String get voyageStarted => 'Navegación iniciada';

  @override
  String get startRefused => 'Inicio rechazado';

  @override
  String startQuotaExhausted(String date) {
    return 'Cuota de navegación gratuita agotada: la navegación no puede comenzar. Volverá a haber minutos disponibles el $date. También puede suscribirse.';
  }

  @override
  String get startQuotaExhaustedNoDate =>
      'Cuota de navegación gratuita agotada: la navegación no puede comenzar. Espere a que vuelva a haber minutos disponibles, o suscríbase.';

  @override
  String get locationTitle => 'Su posición';

  @override
  String get locationExplain =>
      'NautiLink va a pedir la ubicación precisa del teléfono. Sirve para las posiciones automáticas y manuales de la navegación y para el SOS, incluso sin Internet. Sin ella, la navegación no tiene posiciones.';

  @override
  String get gpsUnavailable => 'GPS no disponible';

  @override
  String get noAlertablePerson =>
      'Ningún amigo en su lista: nadie recibirá su alerta SOS. Añada un amigo abajo.';

  @override
  String voyageRefused(String message) {
    return 'Rechazado por el servidor: $message';
  }

  @override
  String lastAndNextPosition(String last, String next) {
    return 'Posición enviada $last ok, siguiente $next';
  }

  @override
  String get sendRefused => 'Envío rechazado';

  @override
  String get micRefused =>
      'Acceso al micrófono denegado: no se puede grabar la nota de voz.';

  @override
  String get recordingHintReal =>
      'Su voz se envía tal cual, sin transcripción.';

  @override
  String get sosReelNoBoat =>
      'Ningún barco en su cuenta: NautiLink no puede enviar la alerta. Alerte a los servicios de salvamento: canal 16 de VHF o 196.';

  @override
  String get sosReelChooseBoat => 'Barco en peligro';

  @override
  String get sosReelSearching => 'Buscando la posición…';

  @override
  String get sosReelSending => 'Enviando la alerta al servidor…';

  @override
  String get sosReelServerReceived =>
      'Servidor: alerta recibida, correos electrónicos enviados a sus amigos';

  @override
  String get sosReelServerQueued =>
      'Servidor: alerta guardada en el teléfono, enviada la primera cuando vuelva la conexión';

  @override
  String get sosReelSmsOpened =>
      'SMS de SOS rellenado abierto en la mensajería: pulse «Enviar».';

  @override
  String get sosReelSmsFailed =>
      'No se ha podido abrir la mensajería: no se ha enviado ningún SMS de SOS.';

  @override
  String get sosReelSmsNoContact =>
      'Ningún amigo con número: no hay SMS de SOS.';

  @override
  String sosReelSmsLastKnown(String position, String date) {
    return 'Última posición conocida, no necesariamente la actual: $position el $date.';
  }

  @override
  String get sosReelSmsNoPosition =>
      'GPS no disponible: ninguna posición conocida.';

  @override
  String get sosReelSailboat => 'velero';

  @override
  String get sosReelMotorboat => 'barco a motor';

  @override
  String get voyageFinished => 'Navegación terminada';

  @override
  String smsHeader(String boat, String kind, String time) {
    return 'NautiLink $boat — $kind a las $time.';
  }

  @override
  String get smsKindStart => 'inicio de la navegación';

  @override
  String get smsKindPosition => 'posición';

  @override
  String get smsKindNote => 'nota';

  @override
  String get smsKindPhoto => 'foto';

  @override
  String get smsKindVoice => 'nota de voz';

  @override
  String get smsKindIncident => 'incidente o avería';

  @override
  String get smsKindEnd => 'fin de la navegación';

  @override
  String smsDestination(String destination) {
    return 'Destino: $destination.';
  }

  @override
  String smsPositionLine(String position, String link) {
    return 'Posición $position: $link';
  }

  @override
  String get smsGpsUnavailable => 'GPS NO DISPONIBLE';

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
    return 'Nota de voz: $link';
  }

  @override
  String smsIncidentLine(String link) {
    return 'Detalles: $link';
  }

  @override
  String smsFollowLine(String link) {
    return 'Seguir la navegación: $link';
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
    return 'SOS $name (continuación). Puerto base: $port. Motor: $engine. Autonomía: $range. Combustible: $fuel. Velocidad: $speed. Manga: $width. Calado: $draft.';
  }

  @override
  String smsResultAuto(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count destinatarios',
      one: '1 destinatario',
    );
    return 'SMS: enviado automáticamente a $_temp0';
  }

  @override
  String get smsResultServer =>
      'SMS: NautiLink lo envía a sus amigos en unos diez minutos';

  @override
  String get smsResultPrefilled =>
      'SMS: rellenado en la mensajería, pulse «Enviar»';

  @override
  String get smsResultOff => 'SMS: desactivado para este tipo de mensaje';

  @override
  String get smsResultNoRecipient =>
      'SMS: ningún amigo marcado con número de teléfono';

  @override
  String get smsResultNoPermission =>
      'SMS: envío no autorizado, posición enviada solo al servidor';

  @override
  String get smsResultFailed => 'SMS: no se ha podido abrir la mensajería';

  @override
  String get smsPermissionTitle => 'Envío de SMS';

  @override
  String get smsPermissionExplain =>
      'NautiLink envía él mismo a sus amigos los SMS de SOS y de navegación, incluso con la pantalla apagada. En los ajustes de Android, abra «Permisos», luego «SMS», y elija «Permitir». Si SMS aparece en gris, pulse primero ⋮ arriba a la derecha y luego «Permitir ajustes restringidos». Sin este permiso, el SMS de SOS se abrirá rellenado y las posiciones automáticas irán solo al servidor.';

  @override
  String get smsPermissionOpen => 'Abrir los ajustes';

  @override
  String smsAutoFailed(String phone) {
    return 'SMS no enviado a $phone';
  }

  @override
  String get retry => 'Reintentar';

  @override
  String sosSmsAutoSent(int count) {
    return 'SMS de SOS enviados automáticamente: $count';
  }

  @override
  String get sosSmsRetrying => 'SMS de SOS fallidos: nuevo intento cada minuto';

  @override
  String get sosSmsStopRetry => 'Dejar de reintentar los SMS';

  @override
  String get batteryTitle => 'Posiciones con la pantalla apagada';

  @override
  String get batteryExplain =>
      'Para que las posiciones automáticas continúen con la pantalla apagada, permita en la siguiente pantalla que NautiLink ignore la optimización de la batería, y mantenga activadas las notificaciones de NautiLink.';

  @override
  String get batterySamsung =>
      'En Samsung: Ajustes > Batería > Límites de uso en segundo plano, ponga NautiLink en «Aplicaciones que nunca se suspenden».';

  @override
  String get batteryXiaomi =>
      'En Xiaomi: active el «Inicio automático» de NautiLink, ponga su ahorro de batería en «Sin restricciones» y bloquéela en las aplicaciones recientes.';

  @override
  String get batteryOther =>
      'Si su teléfono tiene sus propios ajustes de ahorro de batería, permita que NautiLink funcione en segundo plano.';

  @override
  String get batteryOpen => 'Abrir el ajuste';

  @override
  String get later => 'Más tarde';

  @override
  String get iosStartWarning =>
      'En iPhone, los SMS no se envían solos: el mensaje se abre rellenado y usted pulsa «Enviar», también para un SOS. Las posiciones automáticas no se envían por SMS.';

  @override
  String iosStartNoEmail(String names) {
    return 'Amigos sin correo electrónico, que no serán avisados: $names';
  }

  @override
  String get iosSosOffline =>
      'Sin Internet, la alerta al servidor no puede salir del iPhone. Se enviará automáticamente en cuanto vuelva la conexión. Envíe el SMS rellenado y alerte ya a los servicios de salvamento: canal 16 de VHF o 196.';

  @override
  String get followFollowers => 'Amigos';

  @override
  String get followBoatSheet => 'Ficha del barco';

  @override
  String get followSosAlerts => 'Alertas SOS de la navegación';

  @override
  String get followNoPosition => 'Ninguna posición recibida.';

  @override
  String get followLoadError =>
      'Navegación no disponible: compruebe la conexión, o el acceso ha sido retirado.';

  @override
  String get followListen => 'Escuchar';

  @override
  String get followStop => 'Parar';

  @override
  String get followFileMissing =>
      'Archivo todavía no recibido por el servidor.';

  @override
  String get photoOpen => 'Abrir la foto a pantalla completa';

  @override
  String get photoClose => 'Cerrar';

  @override
  String get photoShare => 'Compartir';

  @override
  String get photoShareFailed => 'No se ha podido compartir la foto.';

  @override
  String get boatHomePort => 'Puerto base';

  @override
  String get boatLength => 'Eslora';

  @override
  String get boatWidth => 'Manga';

  @override
  String get boatRegistration => 'Matrícula';

  @override
  String get boatEngine => 'Motor';

  @override
  String get boatDraft => 'Calado';

  @override
  String get scopeThisVoyage => 'Solo esta navegación';

  @override
  String get addPersonPending => 'Nuevo contacto, guardado al iniciar';

  @override
  String get settingsLanguage => 'Idioma';

  @override
  String get languageFrench => 'Français (francés)';

  @override
  String get languageEnglish => 'English (inglés)';

  @override
  String get destinationOnMap => 'Elegir en el mapa';

  @override
  String get destinationMapHint => 'Toque el mapa en el lugar adonde va.';

  @override
  String get destinationSearching => 'Buscando el nombre del lugar…';

  @override
  String get destinationNoName =>
      'Ningún nombre de lugar para este punto: toque más cerca de la costa o de un puerto.';

  @override
  String get destinationNameError =>
      'Nombre del lugar no disponible: compruebe la conexión a Internet.';

  @override
  String get validate => 'Confirmar';

  @override
  String get eventEdit => 'Modificar';

  @override
  String get eventDelete => 'Eliminar';

  @override
  String get eventDeleteConfirm =>
      '¿Eliminar esta entrada del cuaderno de bitácora?';

  @override
  String get eventChangeOffline =>
      'No es posible modificar sin Internet: vuelva a intentarlo cuando vuelva la conexión.';

  @override
  String get eventFullLog => 'Ver en el cuaderno de bitácora completo';

  @override
  String get subscribeDone => 'Suscripción abierta por 10 años: ¡gracias!';

  @override
  String get subscribeRefused =>
      'Pago no confirmado: la suscripción no está abierta.';

  @override
  String get subscribeCanceled => 'Compra anulada.';

  @override
  String get subscribePending =>
      'Pago recibido por la tienda: la suscripción se abrirá cuando vuelva la conexión.';

  @override
  String subscribePrice(String price) {
    return 'Suscribirse — $price';
  }

  @override
  String get pushTitle => 'Notificaciones de mis amigos en el mar';

  @override
  String get pushStart => 'Inicio de navegación';

  @override
  String get pushEnd => 'Fin de navegación';

  @override
  String get pushPhoto => 'Nueva foto';

  @override
  String get pushSosAlways => 'Las alertas SOS se notifican siempre.';

  @override
  String get inviteSmsSent =>
      'Invitación enviada por SMS, con copia a su número.';

  @override
  String timeWithUtc(String local, String utc) {
    return '$local ($utc UTC)';
  }

  @override
  String get alertedFriends => 'Amigos avisados';

  @override
  String get alertByEmail => 'Correo electrónico';

  @override
  String get alertBySms => 'SMS';

  @override
  String get weatherButton => 'Tiempo';

  @override
  String get weatherSettingHint =>
      'Elija el sitio abierto por el botón «Tiempo»';

  @override
  String get weatherSitesHelp =>
      'El sitio elegido se abre con el botón «Tiempo» de la pantalla de navegación. Lista común a todos los patrones, los sitios más elegidos primero.';

  @override
  String get weatherSitesError =>
      'El servidor no responde: compruebe su conexión a Internet.';

  @override
  String get weatherAddSite => 'Añadir un sitio meteorológico';

  @override
  String get weatherSiteName => 'Nombre del sitio';

  @override
  String get weatherSiteUrl => 'Dirección (URL)';

  @override
  String get weatherSiteMissing => 'Indique un nombre y una dirección.';

  @override
  String get weatherSiteToReview =>
      'Sitio verificado y añadido: puedes elegirlo; se ofrecerá a los demás cuando lo acepte un administrador.';

  @override
  String get weatherCheckAndAdd => 'Comprobar y añadir';

  @override
  String get weatherChecking => 'Comprobando el sitio…';

  @override
  String weatherSiteUrlHelp(String latitude, String longitude, String town) {
    return 'La dirección se comprueba antes de guardarla: el sitio debe responder. Para abrirlo en el lugar del barco, ponga $latitude, $longitude o $town (municipio) en la dirección.';
  }

  @override
  String weatherChosenBy(int count) {
    return 'Elegido por $count patrones';
  }

  @override
  String get weatherMeteoFrance => 'Météo-France';

  @override
  String get weatherWindy => 'Windy';

  @override
  String get voyageEndingSending => 'Navegación terminada, enviando';

  @override
  String get homeSecurityRules => 'Normas de seguridad en el mar';

  @override
  String get loginSubtitle => 'Acceda a su cuenta NautiLink';

  @override
  String get showPassword => 'Mostrar la contraseña';

  @override
  String get hidePassword => 'Ocultar la contraseña';

  @override
  String get mapAttribution =>
      'Datos del mapa © colaboradores de OpenStreetMap · balizamiento © OpenSeaMap';

  @override
  String get contactsFriends =>
      'Cada contacto es un amigo: puede seguir sus navegaciones y recibir sus mensajes por los canales marcados al iniciar («Correo electrónico», «SMS»). Sus alertas SOS le llegan siempre, por todos los canales conocidos, marcados o no.';

  @override
  String get filterFriend => 'Mis amigos en el mar';

  @override
  String get joinedInfo =>
      'Navegación compartida: usted añade posiciones, notas, fotos, notas de voz y SOS, y este teléfono también envía las posiciones automáticas; el fin queda en el teléfono que la inició.';

  @override
  String get recapBackHome => 'Volver al inicio';

  @override
  String get recapSkipper => 'Patrón responsable';

  @override
  String get recapOffline =>
      'Resumen hecho con los datos del teléfono: el fin se enviará al servidor cuando vuelva la conexión.';

  @override
  String weatherWind(String speed) {
    return 'viento $speed nudos';
  }

  @override
  String weatherSea(String state) {
    return 'mar $state';
  }

  @override
  String get weatherUnavailable => 'Tiempo no disponible';

  @override
  String get deleteAccount => 'Eliminar mi cuenta';

  @override
  String get deleteAccountHint => 'Inmediato y definitivo';

  @override
  String get deleteAccountText =>
      'Su cuenta se elimina de inmediato y para siempre, con sus barcos, navegaciones, cuadernos de bitácora, fotos, notas de voz, amigos y los accesos que ha dado y recibido. Sus amigos ya no ven sus navegaciones. No se puede recuperar nada.';

  @override
  String get deleteAccountSubscription =>
      'Su suscripción se pierde, sin reembolso. Las copias de seguridad del servidor se limpian de ella en un plazo de 30 días.';

  @override
  String get deleteAccountConfirm =>
      'Quiero eliminar mi cuenta y todos sus datos';

  @override
  String get deleteAccountPassword => 'Contraseña';

  @override
  String get deleteAccountNoPassword =>
      'Cuenta creada con Google o Apple: la eliminación se confirma sin volver a iniciar sesión.';

  @override
  String get deleteAccountDone =>
      'Su cuenta y todos sus datos se han eliminado.';

  @override
  String get footerPrivacy => 'Privacidad';

  @override
  String footerNavigator(String name) {
    return 'Navegante: $name';
  }

  @override
  String logOfBoat(String boat) {
    return 'Registro de $boat';
  }

  @override
  String logOfSkipperBoat(String skipper, String boat) {
    return 'Registro de $skipper en $boat';
  }

  @override
  String logNumber(int number) {
    return 'N.º $number · ';
  }

  @override
  String get logMonths => 'ene,feb,mar,abr,may,jun,jul,ago,sep,oct,nov,dic';

  @override
  String get logUnderWay => 'en curso';

  @override
  String logMile(String miles) {
    return '$miles milla';
  }

  @override
  String logMiles(String miles) {
    return '$miles millas';
  }

  @override
  String logTowards(String place) {
    return 'hacia $place';
  }

  @override
  String get detailNumber => 'Número';

  @override
  String get detailInfoTitle => 'Información';

  @override
  String get detailMapTitle => 'Mapa';

  @override
  String get backgroundTitle => 'Fondo de pantalla';

  @override
  String get backgroundDefault =>
      'Imagen por defecto: el velero en el mar. Puede sustituirla por su propia imagen, en la aplicación y en la Web.';

  @override
  String get backgroundCustom =>
      'Su imagen es el fondo de la aplicación y de la Aplicación web, para esta cuenta.';

  @override
  String get backgroundFormat =>
      'Formato: foto JPEG o PNG, 5 MB como máximo, al menos 600 píxeles de ancho (1000 o más recomendados), preferiblemente en vertical como la imagen por defecto (1000 × 2787 píxeles). Se muestra siempre a todo el ancho de la pantalla, desde arriba: la parte superior de la imagen se ve detrás de la banda. Debajo de la imagen, cuando la pantalla es más larga, el fondo es azul claro.';

  @override
  String get backgroundChoose => 'Elegir una imagen';

  @override
  String get backgroundReplace => 'Sustituir la imagen';

  @override
  String get backgroundReset => 'Volver a la imagen por defecto';

  @override
  String get backgroundOffline =>
      'Sin conexión: el fondo se podrá cambiar cuando haya Internet.';

  @override
  String get detailNext => 'Siguiente';

  @override
  String get detailPrevious => 'Anterior';

  @override
  String get detailEdit => 'Modificar';

  @override
  String get detailEditTitle => 'Modificar la navegación';

  @override
  String get detailSkipperHint => 'Vacío: usted mismo.';

  @override
  String get detailStart => 'Inicio';

  @override
  String get detailEnd => 'Fin';

  @override
  String get detailHoursHint =>
      'Hora del teléfono. Cambiar las horas no cambia su cuota; las posiciones fuera de las nuevas horas se conservan pero ya no se muestran en el recorrido.';

  @override
  String get detailLaterFields =>
      'El destino, el barco y las horas se pueden modificar una vez terminada la navegación.';

  @override
  String get detailEndBeforeStart => 'El fin no puede ser anterior al inicio.';

  @override
  String get detailSaved => 'Cambios guardados.';

  @override
  String get detailAddTitle => 'Añadir al cuaderno de bitácora';

  @override
  String get detailAddText => 'Texto o información';

  @override
  String get detailAddPhoto => 'Añadir una foto';

  @override
  String get detailAddVoice => 'Añadir una nota de voz';

  @override
  String get detailAddHint =>
      'La entrada toma la hora en que la hace y va al final del cuaderno de bitácora.';

  @override
  String get detailAdd => 'Añadir';

  @override
  String get detailAdded => 'Entrada guardada en el cuaderno de bitácora.';

  @override
  String get detailAddPending =>
      'Entrada guardada en el teléfono, enviada al volver la conexión.';

  @override
  String get detailDelete => 'Eliminar la navegación';

  @override
  String get detailDeleteConfirm =>
      '¿Eliminar esta navegación? Va a la papelera de la Aplicación web, donde se puede restaurar durante 30 días; sus amigos ya no tienen acceso a ella.';

  @override
  String get detailDeleted => 'Navegación movida a la papelera.';

  @override
  String distanceTravelled(String distance) {
    return 'Distancia recorrida: $distance millas náuticas';
  }

  @override
  String get publicLinkTitle => 'Enlace público';

  @override
  String get publicLinkHelp =>
      'Quien tenga este enlace ve esta página sin cuenta, en solo lectura, sin la lista de amigos.';

  @override
  String get publicLinkSetting => 'Enlace público para mis nuevas navegaciones';

  @override
  String get publicLinkSettingHelp =>
      'Cada navegación tiene su propio enlace: quien lo tenga ve la página de la navegación sin cuenta, hasta tres meses después de su fin. Puede desactivarlo navegación por navegación.';

  @override
  String get menuAccount => 'Mi cuenta';

  @override
  String get accountEmail => 'Dirección de correo electrónico:';

  @override
  String get accountEmailNotVerified => '(todavía no confirmada)';

  @override
  String get accountPhoneHint =>
      'En formato internacional, por ejemplo +34 612 34 56 78. Recibe una copia de los SMS enviados a sus amigos.';

  @override
  String get accountReceiveSms =>
      'Recibir los SMS de las navegaciones que sigo';

  @override
  String get accountFollowTitle => 'Cuando sigo una navegación';

  @override
  String get accountFollowHelp =>
      'Estos ajustes se aplican a todos los patrones que sigue. Las alertas SOS y las alertas de retraso llegan siempre.';

  @override
  String get accountEmailsStart =>
      'Correo electrónico al inicio de una navegación';

  @override
  String get settingsBoats => 'Barcos';

  @override
  String get settingsVoyageSms => 'Navegaciones y SMS';

  @override
  String get boatsNone => 'Todavía no tiene ningún barco.';

  @override
  String get boatAdd => 'Añadir un barco';

  @override
  String get boatNew => 'Nuevo barco';

  @override
  String get boatType => 'Tipo';

  @override
  String get boatSailboat => 'Velero';

  @override
  String get boatMotorboat => 'Barco a motor';

  @override
  String get boatLengthFeet => 'Eslora (pies)';

  @override
  String get boatWidthMeters => 'Manga (m)';

  @override
  String get boatAutonomy => 'Autonomía';

  @override
  String get boatFuel => 'Capacidad de combustible (L)';

  @override
  String get boatSpeed => 'Velocidad (nudos)';

  @override
  String get boatDraftMeters => 'Calado (m)';

  @override
  String get boatNumberInvalid => 'Número no válido';

  @override
  String get boatSaved => 'Barco guardado.';

  @override
  String get boatPhoto => 'Foto del barco';

  @override
  String get boatPhotoChoose => 'Elegir una foto';

  @override
  String get boatPhotoHint => 'Foto JPEG, 5 MB como máximo.';

  @override
  String get boatDelete => 'Eliminar el barco';

  @override
  String get boatDeleteTitle => '¿Eliminar este barco?';

  @override
  String boatDeleteBody(String nom) {
    return 'El barco «$nom» se eliminará definitivamente.';
  }

  @override
  String get boatDeleteTripsTitle => '¿Eliminar también sus navegaciones?';

  @override
  String get boatDeleteConfirm => 'Eliminar';

  @override
  String get boatDeleted => 'Barco eliminado.';

  @override
  String get sosYourName => 'Su nombre (opcional)';

  @override
  String get continueWithoutPassword => 'Continuar sin cuenta';

  @override
  String get continueWithoutPasswordText =>
      'Advertencia beta y luego una cuenta guardada en este teléfono, sin correo electrónico ni contraseña.';

  @override
  String get defaultAccountBanner =>
      'Cuenta sin contraseña: se pierde si cambia de teléfono.';

  @override
  String get protectAccount => 'Proteger mi cuenta';

  @override
  String get signInLink => 'Iniciar sesión';

  @override
  String get firstLaunchTitle => 'Bienvenido a NautiLink';

  @override
  String get protectText =>
      'Añada un correo electrónico y una contraseña, o su cuenta de Google o de Apple: sigue siendo la misma cuenta, sus datos se conservan.';

  @override
  String get protectDone =>
      'Cuenta protegida. Confirme su dirección con el enlace enviado por correo electrónico.';

  @override
  String get protectDoneProvider => 'Cuenta protegida.';

  @override
  String get protectEmailTaken =>
      'Esta dirección ya tiene una cuenta: se le ha enviado un enlace para elegir si fusionar las dos cuentas.';

  @override
  String get defaultAccountLabel => 'Identificador (para indicar al soporte)';

  @override
  String get nameRequiredTitle => 'Su nombre';

  @override
  String get nameRequiredText =>
      'Sus amigos verán este nombre en los mensajes enviados de su parte.';

  @override
  String get phoneOptional => 'Teléfono (opcional)';

  @override
  String get limitFriends =>
      'Una cuenta sin contraseña tiene como máximo 2 amigos. Proteja su cuenta para añadir más.';

  @override
  String get subscribeProtect => 'Proteja primero su cuenta para suscribirse.';

  @override
  String get addFriendOffline =>
      'Podrá añadir un amigo cuando recupere la conexión.';

  @override
  String get absorbTitle => 'Cuenta sin contraseña en este teléfono';

  @override
  String get absorbText =>
      'Este teléfono tenía una cuenta sin contraseña, con amigos o navegaciones. ¿Añadirlos a la cuenta con la que acaba de iniciar sesión? Si no, se queda en este teléfono y la recuperará al cerrar sesión.';

  @override
  String get absorbMerge => 'Fusionar';

  @override
  String get absorbKeep => 'Guardar en este teléfono';

  @override
  String get deleteAccountDefault =>
      'Cuenta sin contraseña: la eliminación se confirma sin contraseña.';

  @override
  String limitEmails(int n) {
    return 'Límite de $n correos electrónicos al día alcanzado: sus amigos ya no reciben hoy correos de NautiLink de su parte.';
  }

  @override
  String get limitEmailsSms => 'Los SMS siguen saliendo.';

  @override
  String frequencySeconds(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count segundos',
      one: '1 segundo',
    );
    return '$_temp0';
  }

  @override
  String get positionFrequency => 'Frecuencia de las posiciones';

  @override
  String get positionFrequencyHelp =>
      'Cuanto más cercanas son las posiciones, más precisa es la polar de velocidades, pero más se gasta la batería del teléfono.';

  @override
  String get engine => 'Motor';

  @override
  String engineState(String state) {
    return 'Motor: $state';
  }

  @override
  String get engineOn => 'en marcha';

  @override
  String get engineOff => 'parado';

  @override
  String get sails => 'Velamen';

  @override
  String sailsState(String sails) {
    return 'Velamen: $sails';
  }

  @override
  String get noSail => 'ninguna vela';

  @override
  String get defaultSails =>
      'Vela mayor,Génova,Spinnaker simétrico,Spinnaker asimétrico,Foque';

  @override
  String get otherSail => 'Otra vela';

  @override
  String get noSailsInSheet =>
      'Añada las velas del barco a su ficha para marcarlas aquí.';

  @override
  String get saveSails => 'Guardar el velamen';

  @override
  String get gust => 'Racha';

  @override
  String get wind => 'Viento';

  @override
  String windState(String wind) {
    return 'Viento: $wind';
  }

  @override
  String windValue(String speed, String direction) {
    return '$speed nudos del $direction°';
  }

  @override
  String get windForecast => 'Météo-France';

  @override
  String get windHelp =>
      'Viento real observado a bordo. Sustituye al de Météo-France para la polar durante una hora.';

  @override
  String get windSpeedKnots => 'Fuerza (nudos)';

  @override
  String get windFrom => 'Viene del (grados)';

  @override
  String get saveWind => 'Guardar el viento';

  @override
  String get windInvalid =>
      'Viento no válido: fuerza de 0 a 100 nudos, dirección de 0 a 359 grados.';

  @override
  String get boatSails => 'Velas (una por línea)';

  @override
  String get boatSailsHelp =>
      'Sirven para el botón «Velamen» durante la navegación y para la polar de velocidades.';

  @override
  String get boatPolar => 'Polar del barco';

  @override
  String get voyagePolar => 'Polar de la navegación';

  @override
  String get polarKnots => 'Nudos';

  @override
  String get polarPercent => '% del viento';

  @override
  String get polarClassicForces => 'Fuerzas habituales';

  @override
  String get polarVoyageForces => 'Fuerzas de la navegación';

  @override
  String get polarAllSails => 'Todos los velámenes';

  @override
  String polarNote(int count) {
    return 'Polar hecha con el viento previsto por Météo-France, salvo el viento introducido con «Viento» o un archivo meteorológico importado, y con la velocidad sobre el fondo: la corriente cuenta; los momentos a motor se descartan. $count puntos.';
  }

  @override
  String get polarEmpty => 'Aún no hay suficientes puntos para la polar.';

  @override
  String get livePolar => 'Polar en directo';

  @override
  String get polarInfo => 'Info';

  @override
  String get polarAllures =>
      'Rumbos del barco, según su polar: la curva de puntos da la velocidad óptima según el rumbo, para la fuerza del viento del momento; las rectas verdes, el mejor ángulo de ceñida, a babor y a estribor; las rectas naranjas, el mejor ángulo de descenso: hacia el destino cuando se conoce (mejor VMG hacia él, a babor y a estribor), si no, en empopada. Estos ángulos dan el mejor VMG (Velocity Made Good), es decir, la velocidad real de avance hacia el viento o hacia el destino. El rendimiento esperado depende de la fuerza del viento: cada curva de la polar corresponde a una fuerza. Evite los ángulos donde la curva está cerca del centro, sobre todo proa al viento: el barco avanza poco.';

  @override
  String get replay => 'Reproducir';

  @override
  String get replayPolar => 'Reproducir la polar';

  @override
  String get livePolarHelp =>
      'La polar se actualiza cada 5 segundos con el GPS del teléfono, incluso sin red. Los puntos de los últimos 10 minutos se atenúan con el tiempo; el punto rojo es el momento presente.';

  @override
  String get replayPolarHelp =>
      '«Reproducir» muestra cómo se construyó la polar.';

  @override
  String polarPoints(int count) {
    return '$count puntos.';
  }

  @override
  String get polarUnavailable =>
      'Polar no disponible por ahora: compruebe la conexión.';

  @override
  String get polarTrueWind => 'Viento real';

  @override
  String get polarStarboard => 'Amura de estribor';

  @override
  String get polarPort => 'Amura de babor';

  @override
  String get polarKnotsShort => 'nd';

  @override
  String get pointCloseHauledTight => 'Ceñida';

  @override
  String get pointCloseHauled => 'Ceñida';

  @override
  String get pointCloseReach => 'Descuartelar';

  @override
  String get pointBeamReachOpen => 'Través abierto';

  @override
  String get pointBeam => 'Través';

  @override
  String get pointBroadReach => 'Largo';

  @override
  String get pointRunning => 'Empopada';

  @override
  String get exportPolar => 'Polar';

  @override
  String seaStateLine(String state, String height) {
    return 'Mar $state $height m';
  }

  @override
  String latestWind(String wind, String cardinal, String time, String source) {
    return '$wind ($cardinal)\n$source $time';
  }

  @override
  String get forecastWindLegend => 'Viento previsto';

  @override
  String get compassPoints =>
      'N,NNE,NE,ENE,E,ESE,SE,SSE,S,SSO,SO,OSO,O,ONO,NO,NNO';

  @override
  String get compassPointsFull =>
      'norte,nornordeste,nordeste,estenordeste,este,estesudeste,sudeste,sudsudeste,sur,sudsudoeste,sudoeste,oestesudoeste,oeste,oestenoroeste,noroeste,nornoroeste';

  @override
  String latestWindShort(String force, String gusts, String direction) {
    return 'Viento $force nd, rachas $gusts nd, $direction°';
  }

  @override
  String latestWindShortNoGusts(String force, String direction) {
    return 'Viento $force nd, $direction°';
  }

  @override
  String get monthsShort => 'ene,feb,mar,abr,may,jun,jul,ago,sep,oct,nov,dic';

  @override
  String get phoneNetwork => 'Red de mi teléfono';

  @override
  String get phoneNetworkChoose => 'Elegir mi operador';

  @override
  String get phoneNetworkHelpAndroid =>
      'Propuesto según la tarjeta SIM de los SMS. Se guarda solo para este teléfono: sirve para la cobertura de la red móvil en las alertas y en los mapas.';

  @override
  String get phoneNetworkHelpIphone =>
      'El iPhone no da el operador a las aplicaciones: elíjalo usted. Se guarda solo para este teléfono: sirve para la cobertura de la red móvil en las alertas y en los mapas.';

  @override
  String get networkUnknown => 'No lo sé';

  @override
  String get coverageButton => 'Cobertura';

  @override
  String get coveragePointNone => 'Ningún mapa de cobertura para este punto.';

  @override
  String get coverageLevelNone => 'ninguna';

  @override
  String get coverageUseInternet => 'Internet';

  @override
  String get coverageUseSms => 'Llamadas y SMS';

  @override
  String get mapMyPosition => 'Mi posición';

  @override
  String get mapPositionDenied =>
      'Posición no disponible: permita la localización.';

  @override
  String get mapHeadingUnknown =>
      'Rumbo desconocido: aparece cuando el barco avanza.';

  @override
  String get coverageHide => 'Ocultar la cobertura';

  @override
  String get coverageVeryGood => 'cobertura muy buena';

  @override
  String get coverageGood => 'buena cobertura';

  @override
  String get coverageLimited => 'cobertura limitada';

  @override
  String get coverageNone => 'transparente: zona desconocida para la Arcep';

  @override
  String get coverageHatching =>
      'Rayado \\: Internet · rayado /: llamadas y SMS · cruzado: ambos';

  @override
  String coverageSource(String quarter) {
    return 'Fuente: Arcep, Mon réseau mobile, $quarter';
  }

  @override
  String get coverageSourceNoQuarter => 'Fuente: Arcep, Mon réseau mobile';

  @override
  String get coverageDisclaimer =>
      'Mapa teórico de la Arcep, que no garantiza nada.';

  @override
  String get coverageNoOperator =>
      'La red de su teléfono es desconocida: se muestra la cobertura de Orange. Elija la suya en «Ajustes».';

  @override
  String get lateSegments => 'Posiciones llegadas con retraso (¿sin red?)';

  @override
  String get contributeGaps => 'Contribuir al mapa de zonas sin red';

  @override
  String get contributeGapsHelp =>
      'Si está marcado, las posiciones de sus navegaciones llegadas con retraso (sin red) alimentan el mapa de zonas sin red, sin su nombre: el servidor solo guarda recuentos por cuadrícula de 100 m. Si se desmarca, dejan de contar.';

  @override
  String get networkGapsLegend =>
      'Red a menudo ausente (posiciones de los usuarios)';

  @override
  String sosPositionSms(String boat, String position, String time) {
    return 'SOS $boat: posición GPS $position a las $time';
  }

  @override
  String sosPositionChosenSms(String boat, String position, String time) {
    return 'SOS $boat: posición $position a las $time (elegida en el mapa)';
  }

  @override
  String get sosPositionChooseOnMap => 'Elegir la posición del SOS en el mapa';

  @override
  String sosPositionSent(String position, String time) {
    return 'Posición del SOS enviada: $position a las $time.';
  }

  @override
  String get positionCauseDenied =>
      'Posición no enviada: ubicación denegada para NautiLink.';

  @override
  String get positionCauseOff =>
      'Posición no enviada: la ubicación del teléfono está desactivada.';

  @override
  String get positionCauseTimeout =>
      'Posición no enviada: tiempo agotado, el GPS no respondió.';

  @override
  String get positionMapTitle => 'Posición en el mapa';

  @override
  String get positionMapHint => 'Toque el mapa para colocar la posición.';

  @override
  String get positionChosenOnMap => 'elegida en el mapa';

  @override
  String get myDataTitle => 'Mis datos';

  @override
  String get myDataExportJson => 'Exportar mis datos (JSON)';

  @override
  String get myDataExportGpx => 'Exportar mis trazas (GPX)';

  @override
  String get trashTitle => 'Papelera';

  @override
  String get trashHint =>
      'Una navegación eliminada permanece aquí 30 días y luego se elimina definitivamente. Sus amigos no tienen acceso a ella mientras está en la papelera.';

  @override
  String get trashEmpty => 'La papelera está vacía.';

  @override
  String get trashRestore => 'Restaurar';

  @override
  String trashDeletedOn(String date) {
    return 'Eliminación definitiva el $date';
  }

  @override
  String get trashRestored => 'Navegación restaurada.';

  @override
  String get forumMenu => 'Foro';

  @override
  String get rateMenu => 'Valore NautiLink';

  @override
  String get smsServerTitle => 'SMS enviados por NautiLink';

  @override
  String get smsServerHint =>
      'SMS que su teléfono no envió: NautiLink los envía en su lugar, con la suscripción.';

  @override
  String get smsServerTypeOverdue => 'Alerta de retraso';

  @override
  String get smsServerTypeStart => 'Inicio';

  @override
  String get smsServerTypeEnd => 'Fin';

  @override
  String get smsServerTypePosition => 'Posición';

  @override
  String get smsServerTypeNote => 'Nota';

  @override
  String get smsServerTypePhoto => 'Foto';

  @override
  String get smsServerTypeVoice => 'Nota de voz';

  @override
  String get smsServerTypeIncident => 'Incidente - avería';

  @override
  String get smsServerDelivered => 'Recibido';

  @override
  String get smsServerNotDelivered => 'No recibido';

  @override
  String get smsServerPending => 'Por enviar';

  @override
  String get smsServerSent => 'Enviado';

  @override
  String get smsServerFailed => 'Error';

  @override
  String get smsServerLimit => 'No enviado: límite alcanzado';

  @override
  String get smsServerNoSubscription =>
      'No enviado: reservado a la suscripción';

  @override
  String get smsServerNotSetUp =>
      'No enviado: SMS del servidor no configurados';

  @override
  String get accountUnsubscribed =>
      'Se ha dado de baja: NautiLink ya no envía correos a esta dirección, salvo las alertas SOS, la confirmación de dirección y la contraseña olvidada.';

  @override
  String get accountResubscribe => 'Volver a recibir los correos de NautiLink';

  @override
  String distanceNmOne(String distance) {
    return '$distance milla náutica';
  }

  @override
  String get mapRecenter => 'Recentrar';

  @override
  String get mapCoverage => 'Cobertura de la red';

  @override
  String get allureHeadToWind => 'Proa al viento';

  @override
  String get allureCloseHauled => 'Ceñida';

  @override
  String get allureCloseReach => 'Descuartelar';

  @override
  String get allureBeamReach => 'Través';

  @override
  String get allureBroadReach => 'Largo';

  @override
  String get allureDeepReach => 'Aleta';

  @override
  String get allureRunning => 'Empopada';

  @override
  String get allureHeadToWindHelp =>
      'El velero no puede avanzar proa al viento';

  @override
  String get allureCloseHauledHelp => 'Viento de proa, velas cazadas';

  @override
  String get allureCloseReachHelp => 'Viento algo más abierto que en ceñida';

  @override
  String get allureBeamReachHelp => 'Viento perpendicular al barco';

  @override
  String get allureBroadReachHelp => 'Viento de popa, por el costado';

  @override
  String get allureDeepReachHelp => 'Viento muy de popa';

  @override
  String get allureRunningHelp => 'Viento directamente de popa';

  @override
  String get allureColumn => 'Rumbo';

  @override
  String get allureAngleColumn => 'Ángulo del viento';

  @override
  String get allureDescriptionColumn => 'Descripción';

  @override
  String get instrumentsButton => 'Instrumentos';

  @override
  String get instrumentRose => 'Rosa y curvas';

  @override
  String get instrumentPrevious => 'Instrumento anterior';

  @override
  String get instrumentNext => 'Instrumento siguiente';

  @override
  String get instrumentTangage => 'Cabeceo y balance';

  @override
  String get tangageRoll => 'Balance (escora)';

  @override
  String get tangagePitch => 'Cabeceo';

  @override
  String get tangagePort => 'babor';

  @override
  String get tangageStarboard => 'estribor';

  @override
  String get tangageBowUp => 'proa arriba';

  @override
  String get tangageBowDown => 'proa abajo';

  @override
  String get tangageLevel => 'nivelado';

  @override
  String get tangageUnavailable =>
      'Sensor de movimiento no disponible en este dispositivo.';

  @override
  String get tangageMax => 'Escora máxima reciente';

  @override
  String get tangageLegend =>
      'balance (azul) y cabeceo (turquesa) · últimos 2 minutos';

  @override
  String get curvesHeading => 'Rumbo';

  @override
  String get curvesLive => 'En directo';

  @override
  String get curvesDegrees => 'grados';

  @override
  String curvesShown(String duree) {
    return '$duree visibles';
  }

  @override
  String curvesShownBefore(String duree, String heure) {
    return '$duree visibles, antes de las $heure';
  }

  @override
  String get mignonSetting => 'Mascota';

  @override
  String get mignonHint =>
      'Un pequeño personaje se pasea por las pantallas; tóquelo para ver el siguiente.';

  @override
  String get routeComputing => 'Calculando la ruta a vela…';

  @override
  String get routeTitle => 'Ruta a vela';

  @override
  String get routeTacks => 'Viradas';

  @override
  String get routePolarBoat => 'Polar de este barco.';

  @override
  String get routePolarGeneric =>
      'Polar tipo: no hay suficientes medidas de este barco.';

  @override
  String get routeWind => 'Viento previsto';

  @override
  String get routeDepthsWarning =>
      'No se tienen en cuenta los fondos ni los peligros.';

  @override
  String get routeNoWind => 'Viento desconocido: no se propone ninguna ruta.';

  @override
  String get routeLightWind =>
      'Viento demasiado flojo: no se propone ninguna ruta.';

  @override
  String get routeNoCoast =>
      'Costa desconocida aquí: no se propone ninguna ruta.';

  @override
  String get routeTooFar =>
      'Destino a más de 30 millas: no se propone ninguna ruta.';

  @override
  String get routeStartOnLand =>
      'Posición en tierra según el mapa: no se propone ninguna ruta.';

  @override
  String get routeEndOnLand => 'Destino en tierra: no se propone ninguna ruta.';

  @override
  String get routeUnreachable =>
      'Destino inalcanzable sin tocar la costa: no se propone ninguna ruta.';

  @override
  String get routeError =>
      'Ruta a vela no disponible: sin red o servidor inaccesible.';

  @override
  String get routeOffline =>
      'Sin conexión: ruta menos fiable, trazada según las imágenes del mapa del teléfono.';

  @override
  String get mapPointAdd => 'Poner un punto en el centro del mapa';

  @override
  String get mapPointRemove => 'Quitar el punto';

  @override
  String get instrumentMeteo => 'Meteo';

  @override
  String get meteoAir => 'Aire';

  @override
  String get meteoWater => 'Agua';

  @override
  String get meteoUnavailable => 'no disponible';

  @override
  String get meteoStorm => 'Tormenta';

  @override
  String get meteoFair => 'Buen tiempo';

  @override
  String get meteoStable => 'Estable';

  @override
  String get meteoRiseSlow => 'Subida lenta';

  @override
  String get meteoRiseFast => 'Subida rápida';

  @override
  String get meteoFallSlow => 'Bajada lenta';

  @override
  String get meteoFallFast => 'Bajada rápida — posible temporal';

  @override
  String get meteoPressureUnavailable => 'Presión no disponible';

  @override
  String get meteoTrendUnavailable => 'Tendencia no disponible';

  @override
  String get meteoCurve => 'Presión en las 3 últimas horas';

  @override
  String get meteoSourceSensor => 'sensor del teléfono';

  @override
  String get meteoSourceWeather => 'meteorología';

  @override
  String get meteoPer3h => 'hPa / 3 h';

  @override
  String get meteoWind => 'Viento';

  @override
  String get meteoWaves => 'Olas';

  @override
  String get meteoKnots => 'nudos';

  @override
  String meteoGusts(String speed) {
    return 'Rachas $speed nudos';
  }

  @override
  String get meteoGustsUnavailable => 'Rachas no disponibles';

  @override
  String meteoSeaState(String state) {
    return 'Mar $state';
  }

  @override
  String meteoWindModel(String model) {
    return 'Viento: $model';
  }

  @override
  String meteoWaveModel(String model) {
    return 'Olas: $model';
  }

  @override
  String meteoForecast(String time) {
    return 'previsión del $time';
  }

  @override
  String meteoReadAgo(int minutes) {
    return 'Meteorología leída hace $minutes min.';
  }

  @override
  String get meteoWaterNone => 'Temperatura del agua: ninguna fuente.';

  @override
  String get meteoAltitude => 'Altitud GPS';

  @override
  String meteoSeaLevel(String pression) {
    return 'Al nivel del mar · medida: $pression hPa';
  }

  @override
  String get meteoNotCorrected => 'Presión sin corregir por la altitud';

  @override
  String get meteoLoading => 'Cargando el tiempo…';

  @override
  String get meteoOffline => 'No se pudo leer la meteorología.';

  @override
  String curvesDiagnostic(String position, String vitesse, String source) {
    return 'Incertidumbre: posición ± $position m, velocidad ± $vitesse m/s · Fuente: $source';
  }

  @override
  String get curvesSourcePositions => 'posiciones';

  @override
  String get compassMention => 'Brújula';

  @override
  String get compassNotAligned => 'Brújula sin ajustar';

  @override
  String get compassSetting => 'Rumbo por brújula';

  @override
  String get compassHint =>
      'Mientras se espera el GPS, o a muy baja velocidad, el rumbo lo da la brújula del teléfono. Ajuste guardado en este aparato.';

  @override
  String get gpsDelayTitle => 'Posiciones GPS';

  @override
  String get gpsDelayHint =>
      'Intervalo entre dos posiciones enviadas durante una navegación. Vale para las navegaciones iniciadas después.';

  @override
  String get gpsCruise => 'Crucero';

  @override
  String get gpsCruiseHint => 'Ahorra batería';

  @override
  String get gpsNormal => 'Normal';

  @override
  String get gpsNormalHint => 'Ajuste habitual';

  @override
  String get gpsRace => 'Regata';

  @override
  String get gpsRaceHint => 'Traza precisa, más consumo de batería';

  @override
  String get gpsCustom => 'Personalizado';

  @override
  String get gpsCustomHint => 'Su elección';

  @override
  String get gpsBatteryWarning =>
      'Por debajo de 1 minuto, la batería se gasta mucho más rápido y el envío consume más datos móviles.';
}
