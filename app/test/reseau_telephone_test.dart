import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/reseau_telephone.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/reel/telephone.dart';
import 'package:nautilink/screens/reseau_reglages.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';

/// Téléphone Android dont la carte SIM des SMS a le code [mccMnc].
class FauxTelephone extends TelephoneAndroid {
  const FauxTelephone(this.mccMnc);
  final String mccMnc;

  @override
  Future<String> operateurSim() async => mccMnc;
}

/// « Réseau de mon téléphone » (RG-PRM-10, D-379, TS-PRM-13).
void main() {
  late FauxServeurNautiLink serveur;
  late StockageSession session;
  late BaseLocale base;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    FlutterSecureStorage.setMockInitialValues({});
    session = await StockageSession.ouvrir();
    base = BaseMemoire();
    serveur = FauxServeurNautiLink();
  });

  test('codes MCC+MNC des opérateurs, comme le serveur', () {
    expect(ReseauTelephone.depuisMccMnc('20801'), ReseauTelephone.orange);
    expect(ReseauTelephone.depuisMccMnc('20810'), ReseauTelephone.sfr);
    expect(ReseauTelephone.depuisMccMnc('20820'), ReseauTelephone.bouygues);
    expect(ReseauTelephone.depuisMccMnc('20815'), ReseauTelephone.free);
    expect(ReseauTelephone.depuisMccMnc('99999'), ReseauTelephone.inconnu);
    expect(ReseauTelephone.depuisMccMnc(''), ReseauTelephone.inconnu);
    expect(ReseauTelephone.depuisMccMnc(null), ReseauTelephone.inconnu);
  });

  test('réseaux d\'outre-mer de l\'Arcep, ZEOP compris (D-395)', () {
    expect(ReseauTelephone.depuisMccMnc('34001'), ReseauTelephone.orca);
    expect(ReseauTelephone.depuisMccMnc('34020'), ReseauTelephone.digic);
    expect(ReseauTelephone.depuisMccMnc('64710'), ReseauTelephone.srr);
    expect(ReseauTelephone.depuisMccMnc('64702'), ReseauTelephone.telc);
    expect(ReseauTelephone.depuisMccMnc('64703'), ReseauTelephone.telc);
    expect(ReseauTelephone.depuisMccMnc('64701'), ReseauTelephone.maor);
    expect(ReseauTelephone.depuisMccMnc('64704'), ReseauTelephone.zeop);
    expect(ReseauTelephone.depuisMccMnc('34099'), ReseauTelephone.inconnu);
    expect(ReseauTelephone.depuisCode('zeop'), ReseauTelephone.zeop);
    expect(ReseauTelephone.operateurs, hasLength(14));
    expect(
      ReseauTelephone.operateurs,
      isNot(contains(ReseauTelephone.inconnu)),
    );
  });

  test('codes gardés et envoyés au serveur', () {
    expect(ReseauTelephone.depuisCode('sfr'), ReseauTelephone.sfr);
    expect(ReseauTelephone.depuisCode(' Orange '), ReseauTelephone.orange);
    expect(ReseauTelephone.depuisCode(''), ReseauTelephone.inconnu);
    expect(ReseauTelephone.depuisCode(null), ReseauTelephone.inconnu);
    expect(ReseauTelephone.orange.nom, 'Orange');
    expect(ReseauTelephone.bouygues.nom, 'Bouygues Telecom');
  });

  test('Android : l\'opérateur de la carte SIM est proposé et envoyé avec le téléphone', () async {
    final d = serveur.depot(
      session,
      base,
      telephone: const FauxTelephone('20801'),
    );
    await d.ouvrir();
    await d.connexion('marin@example.org', 'secret123');
    final id = await session.appareilId();
    expect(d.reseauTelephone, ReseauTelephone.orange);
    expect(
      serveur.corps['PUT /v1/appareils/$id'],
      containsPair('operateur', 'orange'),
    );
    expect(session.reseauEnvoye, isTrue);
  });

  test(
    'Android : carte SIM inconnue ou absente, rien n\'est proposé',
    () async {
      final d = serveur.depot(
        session,
        base,
        telephone: const FauxTelephone(''),
      );
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      final id = await session.appareilId();
      expect(d.reseauTelephone, isNull);
      expect(
        serveur.corps['PUT /v1/appareils/$id'],
        isNot(contains('operateur')),
      );
    },
  );

  test('téléphone resté à un autre compte : identifiant neuf, un seul nouvel essai', () async {
    final ancien = await session.appareilId();
    final d = serveur.depot(session, base);
    serveur.refusAppareil = (id) => id == ancien;
    await d.ouvrir();
    await d.connexion('marin@example.org', 'secret123');
    final neuf = await session.appareilId();
    expect(neuf, isNot(ancien));
    expect(serveur.appels, contains('PUT /v1/appareils/$neuf'));
    expect(d.erreurEnregistrement, isNull);
    expect(await session.renouvelerAppareilId(ancien), neuf);

    // Refus qui persiste : deux essais, puis l'erreur est gardée.
    serveur.refusAppareil = (_) => true;
    serveur.appels.clear();
    await d.enregistrerTelephone();
    expect(
      serveur.appels.where((a) => a.startsWith('PUT /v1/appareils/')),
      hasLength(2),
    );
    expect(d.erreurEnregistrement, isNotNull);
  });

  test(
    'changement de compte : même identifiant, sans refus (RG-BAT-08)',
    () async {
      final d = serveur.depot(session, base);
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      final id = await session.appareilId();
      await d.deconnecter();
      serveur.appels.clear();
      await d.connexion('autre@example.org', 'secret123');
      expect(serveur.appels, contains('PUT /v1/appareils/$id'));
      expect(await session.appareilId(), id);
      expect(d.erreurEnregistrement, isNull);
    },
  );

  test('iPhone : rien n\'est choisi ; le choix est gardé et envoyé', () async {
    final d = serveur.depot(session, base, plateforme: 'ios');
    await d.ouvrir();
    await d.connexion('marin@example.org', 'secret123');
    expect(d.reseauTelephone, isNull);

    await d.choisirReseauTelephone(ReseauTelephone.sfr);
    final id = await session.appareilId();
    expect(d.reseauTelephone, ReseauTelephone.sfr);
    expect(session.reseauTelephone, 'sfr');
    expect(
      serveur.corps['PUT /v1/appareils/$id'],
      containsPair('operateur', 'sfr'),
    );
    expect(session.reseauEnvoye, isTrue);

    // « Je ne sais pas » : réglage vide, envoyé comme tel.
    await d.choisirReseauTelephone(ReseauTelephone.inconnu);
    expect(d.reseauTelephone, ReseauTelephone.inconnu);
    expect(
      serveur.corps['PUT /v1/appareils/$id'],
      containsPair('operateur', ''),
    );
  });

  test('un choix déjà fait n\'est pas remplacé par la carte SIM', () async {
    final d = serveur.depot(
      session,
      base,
      telephone: const FauxTelephone('20801'),
    );
    await d.ouvrir();
    await d.connexion('marin@example.org', 'secret123');
    await d.choisirReseauTelephone(ReseauTelephone.free);
    await d.enregistrerTelephone();
    expect(d.reseauTelephone, ReseauTelephone.free);
  });

  test(
    'hors connexion : le choix est gardé puis envoyé au retour (RG-COM-04)',
    () async {
      final d = serveur.depot(session, base, plateforme: 'ios');
      await d.ouvrir();
      await d.connexion('marin@example.org', 'secret123');
      serveur.coupe = true;
      await d.choisirReseauTelephone(ReseauTelephone.bouygues);
      expect(session.reseauTelephone, 'bouygues');
      expect(session.reseauEnvoye, isFalse);

      serveur.coupe = false;
      await d.enregistrerTelephone();
      final id = await session.appareilId();
      expect(
        serveur.corps['PUT /v1/appareils/$id'],
        containsPair('operateur', 'bouygues'),
      );
      expect(session.reseauEnvoye, isTrue);
    },
  );

  testWidgets(
    '« Réseau de mon téléphone » : iPhone sans choix, puis choix d\'un opérateur',
    (tester) async {
      tester.view.physicalSize = const Size(800, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final d = serveur.depot(session, base, plateforme: 'ios');
      await tester.runAsync(() async {
        await d.ouvrir();
        await d.connexion('marin@example.org', 'secret123');
      });
      await tester.pumpWidget(
        MaterialApp(
          locale: const Locale('fr'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(body: ReglageReseauTelephone(depot: d)),
        ),
      );
      expect(find.text('Réseau de mon téléphone'), findsOneWidget);
      expect(find.text('Choisir mon opérateur'), findsOneWidget);
      await tester.tap(find.byType(DropdownButtonFormField<ReseauTelephone>));
      await tester.pumpAndSettle();
      expect(find.text('Bouygues Telecom'), findsOneWidget);
      expect(find.text('Je ne sais pas'), findsOneWidget);
      await tester.runAsync(() async {
        await tester.tap(find.text('Free').last);
        await Future<void>.delayed(const Duration(milliseconds: 50));
      });
      await tester.pumpAndSettle();
      expect(d.reseauTelephone, ReseauTelephone.free);
      expect(find.text('Free'), findsOneWidget);
    },
  );
}
