import 'dart:async';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:intl/intl.dart';
import 'package:path_provider/path_provider.dart';

import '../data.dart';
import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import 'conduite.dart';
import 'sms.dart';

/// Résultat du circuit SMS d'un envoi, affiché dans la fenêtre « OK »
/// (RG-COM-03).
enum IssueSms {
  /// Pas de SMS : Web, type que l'iPhone n'envoie pas (RG-IOS-02), ou type
  /// que le navigateur n'a pas activé (D-304).
  aucun,

  /// Réglages de la navigation : ce type de SMS ne part pas (RG-SMS-02).
  desactive,

  /// Aucun ami de la navigation avec un numéro (RG-SMS-01).
  sansDestinataire,

  /// Envoyé automatiquement, avec la permission d'envoi de SMS (RG-SMS-03, D-158).
  automatique,

  /// Envoyé automatiquement avec le lien, et MMS prérempli avec la photo
  /// ouvert en plus (RG-SMS-05).
  automatiqueEtMms,

  /// Laissé au serveur, qui envoie le début et la fin (RG-SMS-12, D-350).
  parServeur,

  /// Ouvert prérempli dans l'application SMS (RG-SMS-03).
  prerempli,

  /// MMS ouvert prérempli avec la photo (RG-SMS-05).
  mms,

  /// MMS impossible : SMS avec le lien prérempli à la place (D-49).
  mmsRemplace,

  /// Sans permission d'envoi : positions automatiques au serveur seulement (D-91).
  sansPermission,

  /// L'application SMS n'a pas pu s'ouvrir.
  echec,
}

/// Ligne de résultat du circuit SMS (RG-COM-03).
String? ligneSms(AppLocalizations l, IssueSms i, {int nombre = 0}) =>
    switch (i) {
      IssueSms.aucun => null,
      IssueSms.desactive => l.smsResultOff,
      IssueSms.sansDestinataire => l.smsResultNoRecipient,
      IssueSms.automatique => l.smsResultAuto(nombre),
      IssueSms.automatiqueEtMms =>
        '${l.smsResultAuto(nombre)} · ${l.smsResultMms}',
      IssueSms.parServeur => l.smsResultServer,
      IssueSms.prerempli => l.smsResultPrefilled,
      IssueSms.mms => l.smsResultMms,
      IssueSms.mmsRemplace => l.smsResultMmsFailed,
      IssueSms.sansPermission => l.smsResultNoPermission,
      IssueSms.echec => l.smsResultFailed,
    };

/// Coordonnées d'une position pour un SMS.
String coordonnees(PositionGps p) =>
    '${p.latitude.toStringAsFixed(5)}, ${p.longitude.toStringAsFixed(5)}';

String lienCarte(PositionGps p) =>
    'https://maps.google.com/?q=${p.latitude.toStringAsFixed(5)},${p.longitude.toStringAsFixed(5)}';

/// Heure d'un SMS ou d'un MMS (RG-PRM-07, D-146) : heure locale du
/// téléphone, puis UTC entre parenthèses, « 14:32 (13:32 UTC) » ; avec
/// [avecDate], la date locale en tête et la date UTC dans la parenthèse quand
/// elle diffère. [decalage] : celui du téléphone, sauf dans les essais.
String heureEnvoyee(
  AppLocalizations l,
  DateTime t, {
  bool avecDate = false,
  Duration? decalage,
}) {
  final u = t.toUtc();
  final local = u.add(decalage ?? t.toLocal().timeZoneOffset);
  String jour(DateTime x) => DateFormat.yMMMd(l.localeName).format(x);
  final memeJour =
      local.year == u.year && local.month == u.month && local.day == u.day;
  return l.timeWithUtc(
    avecDate ? l.dateTime(jour(local), fmtTime(local)) : fmtTime(local),
    avecDate && !memeJour ? l.dateTime(jour(u), fmtTime(u)) : fmtTime(u),
  );
}

/// Météo relevée qui donne au moins une donnée (schéma `Meteo`) : jamais de
/// SMS sans météo (RG-SMS-10).
bool avecMeteo(Map<String, Object?> m) =>
    m['indisponible'] != true &&
    (m['ventVitesseNoeuds'] != null ||
        m['pressionHpa'] != null ||
        m['hauteurVaguesMetres'] != null);

/// D'où vient le vent, rose des vents à 16 directions (« du sud-ouest »,
/// « d'est » ; en anglais « from the south-west » ; en espagnol, italien et
/// allemand « del suroeste », « da sudovest », « aus Südwest », D-356).
String directionVent(int degres, {bool anglais = false, String? langue}) {
  const fr = [
    'nord', 'nord-nord-est', 'nord-est', 'est-nord-est', 'est', //
    'est-sud-est', 'sud-est', 'sud-sud-est', 'sud', 'sud-sud-ouest',
    'sud-ouest', 'ouest-sud-ouest', 'ouest', 'ouest-nord-ouest', 'nord-ouest',
    'nord-nord-ouest',
  ];
  const en = [
    'north', 'north-north-east', 'north-east', 'east-north-east', 'east', //
    'east-south-east', 'south-east', 'south-south-east', 'south',
    'south-south-west', 'south-west', 'west-south-west', 'west',
    'west-north-west', 'north-west', 'north-north-west',
  ];
  final i = (((degres % 360) + 360) % 360 / 22.5).round() % 16;
  if (anglais || langue == 'en') return 'from the ${en[i]}';
  if (langue == 'es') return 'del ${_ventEs[i]}';
  if (langue == 'it') return 'da ${_ventIt[i]}';
  if (langue == 'de') return 'aus ${_ventDe[i]}';
  final n = fr[i];
  return n.startsWith('est') || n.startsWith('ouest') ? "d'$n" : 'du $n';
}

const _ventEs = [
  'norte', 'nornordeste', 'nordeste', 'estenordeste', 'este', //
  'estesudeste', 'sudeste', 'sursudeste', 'sur', 'sursudoeste', 'sudoeste',
  'oestesudoeste', 'oeste', 'oestenoroeste', 'noroeste', 'nornoroeste',
];
const _ventIt = [
  'nord', 'nord-nordest', 'nordest', 'est-nordest', 'est', 'est-sudest', //
  'sudest', 'sud-sudest', 'sud', 'sud-sudovest', 'sudovest', 'ovest-sudovest',
  'ovest', 'ovest-nordovest', 'nordovest', 'nord-nordovest',
];
const _ventDe = [
  'Nord', 'Nordnordost', 'Nordost', 'Ostnordost', 'Ost', 'Ostsüdost', //
  'Südost', 'Südsüdost', 'Süd', 'Südsüdwest', 'Südwest', 'Westsüdwest',
  'West', 'Westnordwest', 'Nordwest', 'Nordnordwest',
];

/// État de la mer (échelle de Douglas, donné par le serveur en français)
/// dans la langue du SMS : anglais, espagnol, italien, allemand (D-356) ;
/// en français ou pour un terme inconnu, le terme du serveur.
String etatMerTraduit(String fr, String langue) {
  if (langue == 'en') return etatMerAnglais(fr);
  const termes = {
    // français: [espagnol, italien, allemand]
    'calme': ['calma', 'calmo', 'spiegelglatte See'],
    'calme, ridée': ['rizada', 'quasi calmo', 'ruhige See'],
    'belle': ['marejadilla', 'poco mosso', 'schwach bewegte See'],
    'peu agitée': ['marejada', 'mosso', 'leicht bewegte See'],
    'agitée': ['fuerte marejada', 'molto mosso', 'mäßig bewegte See'],
    'forte': ['gruesa', 'agitato', 'grobe See'],
    'très forte': ['muy gruesa', 'molto agitato', 'sehr grobe See'],
    'grosse': ['arbolada', 'grosso', 'hohe See'],
    'très grosse': ['montañosa', 'molto grosso', 'sehr hohe See'],
    'énorme': ['enorme', 'tempestoso', 'außergewöhnlich schwere See'],
  };
  final i = const ['es', 'it', 'de'].indexOf(langue);
  final t = termes[fr];
  return i < 0 || t == null ? fr : t[i];
}

/// Terme anglais de l'échelle de Douglas donné par le serveur en français.
String etatMerAnglais(String fr) =>
    const {
      'calme': 'calm (glassy)',
      'calme, ridée': 'calm (rippled)',
      'belle': 'smooth',
      'peu agitée': 'slight',
      'agitée': 'moderate',
      'forte': 'rough',
      'très forte': 'very rough',
      'grosse': 'high',
      'très grosse': 'very high',
      'énorme': 'phenomenal',
    }[fr] ??
    fr;

/// Types de SMS (clés de `smsParType`) désactivés tant que le navigateur ne
/// les active pas (RG-PRM-06, D-304).
const smsDesactivesParDefaut = {
  'positionsManuelles',
  'notes',
  'photos',
  'notesVocales',
};

/// Valeur d'un type de SMS que les paramètres ne précisent pas.
bool smsParDefaut(String? cle) => !smsDesactivesParDefaut.contains(cle);

/// SMS d'une navigation, sur Android (RG-SMS-01 à RG-SMS-09, RG-SOS-05 à
/// RG-SOS-08, RG-SOS-12, RG-SOS-16).
///
/// Textes des SMS ordinaires : RG-SMS-16 (`docs/02-regles-metier.md`).
class SmsNavigation {
  SmsNavigation({
    required this.canal,
    required this.envois,
    required this.profil,
    required this.contacts,
    required this.bateaux,
    required this.langue,
    required this.pageNavigation,
    required this.statutsSos,
  });

  final CanalSms canal;
  final EnvoisSms envois;
  final ProfilNl? Function() profil;
  final List<ContactNl> Function() contacts;
  final List<BateauNl> Function() bateaux;
  final String Function() langue;

  /// Adresse de la page de la navigation sur l'Application web, avec
  /// connexion (RG-SMS-09, D-247 : lien des SMS quand le téléphone ne connaît
  /// pas le lien public de la navigation).
  final String Function(String navigationId) pageNavigation;

  /// Envoi des statuts des SMS SOS au serveur (RG-SOS-12).
  final Future<void> Function(String alerteId, List<Map<String, Object?>>)
  statutsSos;

  /// Déclaration au serveur des SMS de début et de fin envoyés par le
  /// téléphone (`sms_navigation`, RG-SMS-12, D-313), pour que le serveur
  /// n'envoie que ceux qui ne sont pas partis.
  Future<void> Function(String navigationId, List<Map<String, Object?>>)?
  declarerSms;

  void _declarer(String navigationId, String type, Iterable<String> numeros) {
    final f = declarerSms;
    final l = [
      for (final t in numeros.toSet())
        {'type': type, 'telephone': t, 'statut': 'accepte_pour_envoi'},
    ];
    if (f == null || l.isEmpty) return;
    unawaited(
      f(navigationId, l).catchError((Object e) {
        debugPrint('Déclaration des SMS : $e');
      }),
    );
  }

  /// iPhone : déclare les numéros quand le navigateur touche « Envoyer »
  /// dans la fenêtre de message (RG-IOS-02, RG-SMS-12).
  void _siEnvoye(void Function() declarer) {
    if (canal.automatique) return;
    unawaited(
      canal.envoiTouche().then((envoye) {
        if (envoye) declarer();
      }, onError: (Object e) => debugPrint('Fenêtre de message : $e')),
    );
  }

  /// Copie de la photo pour le MMS, faite à la prise de vue : elle reste
  /// lisible par l'application SMS après le dépôt de la photo sur le serveur,
  /// qui efface l'original ; remplacée dans les essais.
  Future<String?> Function(String chemin) copierPhoto = _copierPhoto;

  static Future<String?> _copierPhoto(String chemin) async {
    try {
      final d = await getTemporaryDirectory();
      final cible =
          '${d.path}/mms-${DateTime.now().millisecondsSinceEpoch}.jpg';
      await File(chemin).copy(cible);
      return cible;
    } catch (e) {
      debugPrint('Copie de la photo du MMS : $e');
      return null;
    }
  }

  AppLocalizations get _l => lookupAppLocalizations(
    Locale(
      AppLocalizations.supportedLocales.any((x) => x.languageCode == langue())
          ? langue()
          : 'fr',
    ),
  );

  bool get disponible => canal.disponible;

  /// Copie au navigateur, au numéro de son profil (RG-SMS-08). Pas sur
  /// iPhone : aucune fenêtre de message ne s'ouvre pour lui seul (D-303).
  DestinataireSms? get _copie {
    if (!canal.automatique) return null;
    final t = profil()?.telephone;
    return t == null || t.trim().isEmpty ? null : DestinataireSms(t.trim());
  }

  /// Amis avec un numéro, qui reçoivent les SMS de la navigation
  /// (RG-SMS-01, D-176), sans ceux dont « SMS » est décoché au démarrage
  /// (RG-NAV-25, D-166).
  List<DestinataireSms> amisSms(NavigationLocale n) => [
    for (final c in contacts())
      if (c.recevoirSms &&
          (c.telephone?.trim().isNotEmpty ?? false) &&
          n.recoitSms(c.id))
        DestinataireSms(c.telephone!.trim(), contactId: c.id),
  ];

  /// Destinataires d'un SMS de navigation : les amis si les paramètres
  /// le prévoient (RG-SMS-01, RG-SMS-02), et le navigateur en copie ;
  /// personne quand aucun ami ne reçoit ce SMS : amis décochés ou sans
  /// numéro, type désactivé (RG-SMS-08, D-361).
  List<DestinataireSms> destinataires(
    NavigationLocale n,
    String type,
    ParametresGeneraux? defaut,
  ) {
    final amis = prevu(n, type, defaut)
        ? amisSms(n)
        : const <DestinataireSms>[];
    return amis.isEmpty ? const [] : [...amis, ?_copie];
  }

  /// Amis prévenus par SMS SOS : tous les amis qui ont un numéro, cochés
  /// ou non au démarrage (RG-SOS-05, RG-CTC-05, D-176, D-298). [n] : la
  /// navigation en cours, sans effet sur la liste.
  List<DestinataireSms> amisSos(NavigationLocale? n) => [
    for (final c in contacts())
      if (c.telephone?.trim().isNotEmpty ?? false)
        DestinataireSms(c.telephone!.trim(), contactId: c.id),
  ];

  /// Clé des préférences par type (schéma `Parametres`, RG-SMS-02).
  static String? cleType(String type) => switch (type) {
    'debut' => 'debut',
    'position_manuelle' => 'positionsManuelles',
    'note' => 'notes',
    'photo' => 'photos',
    'note_vocale' => 'notesVocales',
    'incident' => 'incidents',
    'fin' => 'fin',
    _ => null,
  };

  /// Vrai quand les paramètres de la navigation prévoient ce type de SMS.
  static bool prevu(
    NavigationLocale n,
    String type,
    ParametresGeneraux? defaut,
  ) {
    final p = n.parametres ?? defaut;
    final k = cleType(type);
    if (p == null) return smsParDefaut(k);
    if (!p.smsActifs) return false;
    return k == null || (p.smsParType[k] ?? smsParDefaut(k));
  }

  /// Texte d'un SMS ordinaire (RG-SMS-16) : en-tête, puis position ou
  /// « GPS NON DISPONIBLE » (RG-SMS-04), note, lien de la photo ou de la
  /// note vocale (RG-SMS-05, RG-SMS-06, RG-SMS-09).
  String texte(
    NavigationLocale n,
    String type, {
    PositionGps? position,
    String? note,
    String? evenementId,
    DateTime? heure,
  }) {
    final l = _l;
    final kind = switch (type) {
      'debut' => l.smsKindStart,
      'note' => l.smsKindNote,
      'photo' => l.smsKindPhoto,
      'note_vocale' => l.smsKindVoice,
      'incident' => l.smsKindIncident,
      'fin' => l.smsKindEnd,
      _ => l.smsKindPosition,
    };
    final page = pageNavigation(n.id);
    // RG-SMS-09, D-247 : lien public de la navigation quand le téléphone
    // le connaît (RG-PAR-15), sinon la page avec connexion ; SMS de début
    // compris.
    final base = n.lienPublic ?? page;
    final lienEvenement = evenementId == null
        ? base
        : '$base#evenement-$evenementId';
    final avecPosition = const {
      'debut',
      'position_manuelle',
      'fin',
    }.contains(type);
    return [
      l.smsHeader(n.bateauNom, kind, heureEnvoyee(l, heure ?? DateTime.now())),
      if (type == 'debut' && (n.destination?.isNotEmpty ?? false))
        l.smsDestination(n.destination!),
      if (avecPosition)
        position == null
            ? l.smsGpsUnavailable
            : l.smsPositionLine(coordonnees(position), lienCarte(position)),
      if (note != null && note.isNotEmpty) l.smsNoteLine(note),
      if (type == 'photo') l.smsPhotoLine(lienEvenement),
      if (type == 'note_vocale') l.smsVoiceLine(lienEvenement),
      // RG-JRN-11 : incident ou avarie, mis en évidence sur la page de la navigation.
      if (type == 'incident') l.smsIncidentLine(lienEvenement),
      if (type == 'debut') l.smsFollowLine(base),
    ].join('\n');
  }

  /// SMS ordinaire envoyé automatiquement avec la permission d'envoi de SMS
  /// (D-158), sinon ouvert prérempli (RG-SMS-03) : début, position manuelle,
  /// note, photo (MMS si prévu, RG-SMS-05), note vocale, incident ou avarie
  /// (RG-JRN-11), fin ; adressé aux
  /// amis de la navigation et au navigateur (copie, RG-SMS-08). [recu] : le
  /// serveur a reçu ce début ou cette fin ; sans la permission, il l'envoie
  /// lui-même et rien ne s'ouvre (D-350).
  Future<(IssueSms, int)> ordinaire(
    NavigationLocale n,
    String type, {
    ParametresGeneraux? defaut,
    PositionGps? position,
    String? note,
    String? evenementId,
    String? photo,
    Set<String>? pour,
    bool recu = false,
  }) async {
    if (!disponible || !canal.propose(type)) return (IssueSms.aucun, 0);
    // Position à la main, note, photo et note vocale non activées : aucun
    // SMS, pas même la copie au navigateur (D-304).
    if (!smsParDefaut(cleType(type)) && !prevu(n, type, defaut)) {
      return (IssueSms.aucun, 0);
    }
    // [pour] : ces amis seulement, et la copie au navigateur (SMS de début
    // d'un ami ajouté en cours de navigation, RG-NAV-42).
    final dests = [
      for (final x in destinataires(n, type, defaut))
        if (pour == null || x.contactId == null || pour.contains(x.contactId))
          x,
    ];
    // Pas de copie au navigateur sans un ami qui reçoit ce SMS (D-361).
    if (!dests.any((x) => x.contactId != null)) {
      return (
        prevu(n, type, defaut) ? IssueSms.sansDestinataire : IssueSms.desactive,
        0,
      );
    }
    final numeros = [for (final x in dests) x.numero];
    final t = texte(
      n,
      type,
      position: position,
      note: note,
      evenementId: evenementId,
    );
    final mms =
        type == 'photo' &&
        photo != null &&
        (n.parametres ?? defaut)?.photoEnMms == true;
    // D-158 : avec la permission, le SMS part automatiquement (3 essais puis
    // « Réessayer », RG-SMS-07) ; la photo, avec son lien (RG-SMS-05).
    // Début et fin déclarés au serveur (RG-SMS-12) : sur Android, chaque SMS
    // accepté par le réseau ; sur iPhone, « Envoyer » touché.
    final declare = type == 'debut' || type == 'fin';
    final amis = [
      for (final x in dests)
        if (x.contactId != null) x.numero,
    ];
    if (await canal.autorise()) {
      await envois.envoyer(
        'sms:$type:${evenementId ?? n.id}',
        dests,
        [t],
        rappel: !declare
            ? null
            : (liste) => _declarer(n.id, type, [
                for (final s in liste)
                  if (s.destinataire.contactId != null &&
                      (s.etat == EtatSms.acceptePourEnvoi ||
                          s.etat == EtatSms.livraisonConfirmee))
                    s.destinataire.numero,
              ]),
      );
      if (mms) {
        try {
          if (await canal.ouvrirPrerempli(numeros, t, image: photo)) {
            return (IssueSms.automatiqueEtMms, numeros.length);
          }
        } catch (e) {
          debugPrint('MMS : $e');
        }
      }
      return (IssueSms.automatique, numeros.length);
    }
    // D-350 : sur Android sans la permission, le téléphone ne sait pas si le
    // SMS prérempli est envoyé ; le serveur l'enverrait aussi (RG-SMS-12) et
    // les amis le recevraient deux fois. Début d'un ami ajouté en cours de
    // navigation ([pour]) : le serveur ne l'envoie pas, il s'ouvre.
    if (recu &&
        declare &&
        pour == null &&
        canal.automatique &&
        n.smsParServeur &&
        amis.isNotEmpty) {
      return (IssueSms.parServeur, amis.length);
    }
    try {
      if (mms) {
        if (await canal.ouvrirPrerempli(numeros, t, image: photo)) {
          return (IssueSms.mms, numeros.length);
        }
        // MMS impossible : SMS avec le lien vers la photo hébergée (D-49).
        return await canal.ouvrirPrerempli(numeros, t)
            ? (IssueSms.mmsRemplace, numeros.length)
            : (IssueSms.echec, 0);
      }
      if (await canal.ouvrirPrerempli(numeros, t)) {
        if (declare) _siEnvoye(() => _declarer(n.id, type, amis));
        return (IssueSms.prerempli, numeros.length);
      }
      return (IssueSms.echec, 0);
    } catch (e) {
      debugPrint('SMS prérempli : $e');
      return (IssueSms.echec, 0);
    }
  }

  /// Texte du SMS météo du début (RG-SMS-10, D-198) : « NautiLink Alizé —
  /// météo au départ à 14:32 (13:32 UTC) : vent du sud-ouest 12 nœuds, mer
  /// peu agitée, pression 1015 hPa (Météo-France, modèle AROME). »,
  /// heure du relevé (`releveeLe`) selon RG-PRM-07 ; une donnée absente est
  /// omise ; `null` sans météo (« Météo indisponible », RG-NAV-38).
  String? texteMeteo(
    String bateauNom,
    Map<String, Object?> m, {
    Duration? decalage,
  }) {
    if (!avecMeteo(m)) return null;
    final l = _l;
    final langue = l.localeName.split(RegExp('[_-]')).first;
    final releve = DateTime.tryParse('${m['releveeLe']}');
    final vent = m['ventVitesseNoeuds'] as num?;
    final direction = m['ventDirectionDegres'] as num?;
    final mer = m['etatMer'] as String?;
    final pression = m['pressionHpa'] as num?;
    final modele = m['modele'] as String?;
    final parties = [
      if (vent != null)
        direction == null
            ? l.smsWeatherWindNoDirection(vent.round().toString())
            : l.smsWeatherWind(
                directionVent(direction.round(), langue: langue),
                vent.round().toString(),
              ),
      if (mer != null && mer.isNotEmpty)
        l.smsWeatherSea(etatMerTraduit(mer, langue)),
      if (pression != null) l.smsWeatherPressure(pression.round().toString()),
    ];
    return l.smsWeatherStart(
      bateauNom,
      releve == null ? '—' : heureEnvoyee(l, releve, decalage: decalage),
      parties.join(', '),
      modele == null || modele.isEmpty
          ? 'Météo-France'
          : l.smsWeatherModel(modele),
    );
  }

  /// SMS météo du début (RG-SMS-10) aux destinataires du SMS de début,
  /// envoyé automatiquement avec la permission d'envoi de SMS (RG-SMS-03),
  /// avec ses nouvelles tentatives (RG-SMS-07) ; sans la permission, rien,
  /// comme les positions automatiques (D-91) ; sans météo, rien.
  Future<IssueSms> meteoDebut(
    String navigationId,
    String bateauNom,
    List<DestinataireSms> dests,
    Map<String, Object?> meteo,
  ) async {
    if (!disponible || !canal.propose('meteo')) return IssueSms.aucun;
    final t = texteMeteo(bateauNom, meteo);
    if (t == null) return IssueSms.desactive;
    if (dests.isEmpty) return IssueSms.sansDestinataire;
    if (!await canal.autorise()) return IssueSms.sansPermission;
    await envois.envoyer('meteo:$navigationId', dests, [t]);
    return IssueSms.automatique;
  }

  /// Invitation par SMS (RG-PAR-11) : envoyée automatiquement à l'invité et
  /// en copie au navigateur avec la permission d'envoi de SMS (D-158) ; sinon
  /// préremplie. Rend l'issue et le nombre de destinataires.
  Future<(IssueSms, int)> invitation(
    String invitationId,
    String numero,
    String texte, {
    String? contactId,
  }) async {
    if (!disponible) return (IssueSms.aucun, 0);
    final dests = [DestinataireSms(numero, contactId: contactId), ?_copie];
    if (await canal.autorise()) {
      await envois.envoyer('invitation:$invitationId', dests, [texte]);
      return (IssueSms.automatique, dests.length);
    }
    try {
      return await canal.ouvrirPrerempli([
            for (final x in dests) x.numero,
          ], texte)
          ? (IssueSms.prerempli, dests.length)
          : (IssueSms.echec, 0);
    } catch (e) {
      debugPrint('Invitation par SMS : $e');
      return (IssueSms.echec, 0);
    }
  }

  /// Second SMS SOS (RG-SOS-08) : autres informations de la fiche bateau.
  String secondSos(BateauNl? b, String nom) {
    String v(String? s) => s == null || s.trim().isEmpty ? '—' : s.trim();
    String n(double? x, String u) => x == null
        ? '—'
        : '${x.toStringAsFixed(x == x.roundToDouble() ? 0 : 1)} $u';
    return _l.sosSmsSecond(
      nom,
      v(b?.portAttache),
      v(b?.moteur),
      v(b?.autonomie),
      n(b?.capaciteCarburantLitres, 'L'),
      n(b?.vitesseNoeuds, 'nd'),
      n(b?.largeurMetres, 'm'),
      n(b?.tirantEauMetres, 'm'),
    );
  }

  /// SMS SOS (RG-SOS-05 à RG-SOS-08, RG-SOS-16) : avec la permission, les deux
  /// SMS partent automatiquement aux amis et au navigateur (copie),
  /// retentés chaque minute, statuts envoyés au serveur (RG-SOS-12) ; sans
  /// elle, le premier et le second SMS s'ouvrent préremplis (RG-AND-04,
  /// RG-SOS-23). Rend l'issue et le nombre de destinataires.
  Future<(IssueSms, int)> sos({
    required String alerteId,
    required NavigationLocale? navigation,
    required String premier,
    required String second,
  }) async {
    if (!disponible) return (IssueSms.aucun, 0);
    final d = amisSos(navigation);
    if (d.isEmpty) return (IssueSms.sansDestinataire, 0);
    final tous = [...d, ?_copie];
    if (await canal.autorise()) {
      await envois.envoyer(
        'sos:$alerteId',
        tous,
        [premier, second],
        sos: true,
        rappel: (liste) => unawaited(
          statutsSos(alerteId, [for (final s in liste) s.versJson()]),
        ),
      );
      return (IssueSms.automatique, tous.length);
    }
    try {
      if (await canal.ouvrirPrerempli([
        for (final x in tous) x.numero,
      ], '$premier\n$second')) {
        // iPhone : SMS SOS déclarés envoyés quand « Envoyer » est touché
        // (RG-SMS-12) ; le serveur l'envoie aux autres numéros.
        _siEnvoye(
          () => unawaited(
            statutsSos(alerteId, [
              for (final x in d)
                {
                  'contactId': x.contactId,
                  'telephone': x.numero,
                  // Premier SMS : celui que le serveur regarde (RG-SMS-12).
                  'rang': 1,
                  'statut': 'accepte_pour_envoi',
                  'essais': 1,
                },
            ]).catchError((Object e) => debugPrint('Statuts SOS : $e')),
          ),
        );
        return (IssueSms.prerempli, tous.length);
      }
      return (IssueSms.echec, 0);
    } catch (e) {
      debugPrint('SMS SOS prérempli : $e');
      return (IssueSms.echec, 0);
    }
  }
}
