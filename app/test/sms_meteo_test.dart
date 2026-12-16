import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/depot.dart';
import 'package:nautilink/reel/api.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/conduite.dart';
import 'package:nautilink/reel/sms.dart';
import 'package:nautilink/reel/sms_meteo.dart';
import 'package:nautilink/reel/sms_navigation.dart';

import 'faux_serveur.dart';

/// SMS météo du début (RG-SMS-10, D-198).
void main() {
  var n = 0;
  String id() => 'id${n++}';

  const meteo = <String, Object?>{
    'releveeLe': '2026-11-26T13:32:00Z',
    'heurePrevision': '2026-11-26T14:00:00Z',
    'source': 'Météo-France',
    'ventVitesseNoeuds': 12.4,
    'ventDirectionDegres': 225,
    'pressionHpa': 1015.4,
    'hauteurVaguesMetres': 0.84,
    'etatMer': 'peu agitée',
    'modele': 'AROME',
  };

  NavigationLocale navigation({bool rejointe = false}) => NavigationLocale(
    id: 'nav1',
    nom: 'Alizé — Houat',
    bateauId: 'b1',
    bateauNom: 'Alizé',
    debut: DateTime.utc(2026, 11, 26, 13, 30),
    personnesABord: 2,
    personnesAlertees: const ['c1'],
    rejointe: rejointe,
  );

  late FauxSms canal;
  late SmsNavigation sms;
  late String langue;

  void monter() {
    canal = FauxSms(autorisee: true);
    langue = 'fr';
    sms = SmsNavigation(
      canal: canal,
      envois: EnvoisSms(canal: canal, nouvelId: id),
      profil: () => const ProfilNl(
        email: 'marin@example.org',
        nom: 'Marin',
        emailVerifie: true,
        telephone: '+33600000000',
        langue: 'fr',
      ),
      contacts: () => const [
        ContactNl(id: 'c1', nom: 'Claire', telephone: '+33611111111'),
      ],
      bateaux: () => const [],
      langue: () => langue,
      pageNavigation: (id) => 'https://essai.example/navigations/$id',
      statutsSos: (a, s) async {},
    );
  }

  setUp(monter);

  test('texte du SMS météo : heure du relevé selon RG-PRM-07, donnée absente omise, rien sans météo', () {
    const hiver = Duration(hours: 1);
    expect(
      sms.texteMeteo('Alizé', meteo, decalage: hiver),
      'NautiLink Alizé — météo au départ à 14:32 (13:32 UTC) : vent du sud-ouest 12 nœuds, mer peu agitée, pression 1015 hPa (Météo-France, modèle AROME).',
    );
    langue = 'en';
    expect(
      sms.texteMeteo('Alizé', meteo, decalage: hiver),
      'NautiLink Alizé — weather at departure at 14:32 (13:32 UTC): wind from the south-west 12 knots, sea slight, pressure 1015 hPa (Météo-France, AROME model).',
    );
    langue = 'fr';
    final partiel = {...meteo}
      ..remove('hauteurVaguesMetres')
      ..remove('etatMer')
      ..remove('ventDirectionDegres')
      ..remove('modele');
    expect(
      sms.texteMeteo('Alizé', partiel, decalage: hiver),
      'NautiLink Alizé — météo au départ à 14:32 (13:32 UTC) : vent 12 nœuds, pression 1015 hPa (Météo-France).',
    );
    expect(
      sms.texteMeteo('Alizé', const {
        'releveeLe': '2026-11-26T13:32:00Z',
        'source': 'Météo-France',
        'indisponible': true,
      }),
      isNull,
    );
    expect(directionVent(90), "d'est");
    expect(directionVent(0), 'du nord');
    expect(directionVent(225, langue: 'es'), 'del sudoeste');
    expect(directionVent(225, langue: 'it'), 'da sudovest');
    expect(directionVent(225, langue: 'de'), 'aus Südwest');
    expect(etatMerTraduit('peu agitée', 'es'), 'marejada');
    expect(etatMerTraduit('peu agitée', 'it'), 'mosso');
    expect(etatMerTraduit('peu agitée', 'de'), 'leicht bewegte See');
    expect(etatMerTraduit('peu agitée', 'fr'), 'peu agitée');
  });

  group('attente de la météo du départ', () {
    late BaseMemoire base;
    late Map<String, Object?> serveur;
    late bool enFile;
    late int lectures;
    late DateTime maintenant;

    SmsMeteoDebut attente() => SmsMeteoDebut(
      base: base,
      sms: sms,
      lire: (id) async {
        lectures++;
        if (serveur.isEmpty) throw const ErreurApi(404, 'introuvable', '');
        return serveur;
      },
      demarrageEnFile: (_) async => enFile,
      maintenant: () => maintenant,
    );

    setUp(() {
      base = BaseMemoire();
      serveur = {};
      enFile = true;
      lectures = 0;
      maintenant = DateTime.utc(2026, 11, 26, 13, 31);
    });

    List<DestinataireSms> dests() =>
        sms.destinataires(navigation(), 'debut', null);

    test('SMS envoyé dès la réception de la météo, même tard, une seule fois, aux destinataires du SMS de début', () async {
      final a = attente();
      await a.attendre(navigation(), dests());
      // Démarrage encore dans la file : navigation introuvable, attente gardée.
      await a.verifier();
      expect(canal.envoyes, isEmpty);
      // Reçue, sans météo encore.
      enFile = false;
      serveur = {'id': 'nav1', 'debut': '2026-11-26T13:30:00Z'};
      await a.verifier();
      expect(canal.envoyes, isEmpty);
      // Application rouverte bien plus tard : l'attente est relue dans la base.
      maintenant = maintenant.add(const Duration(hours: 2));
      serveur = {...serveur, 'meteoDepart': meteo, 'etat': 'terminee'};
      final b = attente();
      await b.verifier();
      expect(canal.envoyes.map((s) => s.$2), ['+33611111111', '+33600000000']);
      expect(
        canal.envoyes.first.$3,
        startsWith('NautiLink Alizé — météo au départ à '),
      );
      await b.verifier();
      expect(canal.envoyes.length, 2);
      expect(await b.attentes(), isEmpty);
    });

    test(
      '« Météo indisponible » : aucun SMS ; sans permission : aucun SMS (D-91)',
      () async {
        final a = attente();
        enFile = false;
        await a.attendre(navigation(), dests());
        serveur = {
          'id': 'nav1',
          'debut': '2026-11-26T13:30:00Z',
          'meteoDepart': {
            'releveeLe': '2026-11-26T14:35:00Z',
            'source': 'Météo-France',
            'indisponible': true,
          },
        };
        await a.verifier();
        expect(canal.envoyes, isEmpty);
        expect(await a.attentes(), isEmpty);

        canal.autorisee = false;
        await a.attendre(navigation(), dests());
        serveur = {...serveur, 'meteoDepart': meteo};
        await a.verifier();
        expect(canal.envoyes, isEmpty);
        expect(canal.preremplis, isEmpty);
        expect(await a.attentes(), isEmpty);
      },
    );

    test('attente retirée quand le serveur ne relèvera plus la météo ; navigation rejointe : rien', () async {
      final a = attente();
      await a.attendre(navigation(rejointe: true), dests());
      expect(await a.attentes(), isEmpty);
      await a.attendre(navigation(), dests());
      enFile = false;
      serveur = {'id': 'nav1', 'debut': '2026-11-26T13:30:00Z'};
      maintenant = DateTime.utc(2026, 11, 26, 16, 31);
      await a.verifier();
      expect(await a.attentes(), isEmpty);
      // Navigation supprimée sur le serveur, démarrage reçu : retirée.
      await a.attendre(navigation(), dests());
      serveur = {};
      await a.verifier();
      expect(await a.attentes(), isEmpty);
      expect(lectures, 2);
      expect(canal.envoyes, isEmpty);
    });
  });
}
