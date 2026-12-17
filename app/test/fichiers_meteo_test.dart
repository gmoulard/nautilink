import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/grib2.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/fichiers_meteo.dart';
import 'package:nautilink/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'grib2_test.dart' show grib2Vent, joindre, neuf;

/// Fichier météo GRIB2 importé dans l'application (RG-NAV-61, RG-NAV-62,
/// D-383) : lu tout de suite, envoyé par la file, gardé sans réseau.
void main() {
  final ref = DateTime.utc(2026, 12, 17, 6);
  // Vent du nord, 7,2 m/s (14 nœuds), de 06:00 à 09:00.
  final grib = joindre([
    for (var h = 0; h <= 3; h++) ...[
      grib2Vent(2, ref, h, 47.8, -3.5, neuf(0)),
      grib2Vent(3, ref, h, 47.8, -3.5, neuf(-7.2)),
    ],
  ]);

  late FauxServeurNautiLink serveur;
  late DepotReel depot;
  (String, Uint8List)? choix;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    final session = await StockageSession.ouvrir();
    serveur = FauxServeurNautiLink()..navigationEnCours = false;
    choix = ('dossier/arome.grib2', grib);
    depot = serveur.depot(
      session,
      BaseMemoire(),
      choisirFichierMeteo: () async => choix,
    );
    await depot.ouvrir();
    await depot.connexion('marin@example.org', 'secret123');
  });

  test('import avec réseau : lu, envoyé avec son nom, vent prévu', () async {
    final f = await depot.meteo.importer('b1', 'dossier/arome.grib2', grib);
    expect(f.nom, 'arome.grib2');
    expect(f.debut, ref);
    await depot.file.envoyer();
    await pumpEventQueue();
    final recu = serveur.fichiersMeteo[f.id]!;
    expect(recu.$1['nom'], 'arome.grib2');
    expect(recu.$2, grib);
    expect(depot.meteo.du('b1').single.envoye, isTrue);
    final v = depot.meteo.ventPrevu(
      'b1',
      47.7,
      -3.4,
      ref.add(const Duration(minutes: 70)),
    )!;
    expect(v.vitesseNoeuds.round(), 14);
    expect(v.directionDegres, 0);
    expect(v.heure, ref.add(const Duration(hours: 1)));
    expect(
      depot.meteo.ventPrevu('b1', 47.7, -3.4, DateTime.utc(2026, 12, 18)),
      isNull,
    );
    expect(depot.meteo.ventPrevu('b2', 47.7, -3.4, ref), isNull);
  });

  test(
    'sans réseau : servi tout de suite, envoyé au retour du réseau',
    () async {
      serveur.coupe = true;
      final f = await depot.meteo.importer('b1', 'arome.grib2', grib);
      await depot.file.envoyer();
      await pumpEventQueue();
      expect(serveur.fichiersMeteo, isEmpty);
      expect(depot.meteo.du('b1').single.envoye, isFalse);
      expect(depot.meteo.ventPrevu('b1', 47.7, -3.4, ref), isNotNull);
      expect(await depot.file.enAttente(), 1);

      serveur.coupe = false;
      await depot.file.envoyer();
      await pumpEventQueue();
      expect(serveur.fichiersMeteo.keys, [f.id]);
      expect(depot.meteo.du('b1').single.envoye, isTrue);
      expect(await depot.file.enAttente(), 0);
    },
  );

  test('fichier refusé avec un message, rien gardé ni envoyé', () async {
    await expectLater(
      depot.meteo.importer('b1', 'x.txt', Uint8List.fromList(utf8.encode('x'))),
      throwsA(ErreurFichierMeteo.pasGrib),
    );
    expect(depot.meteo.du('b1'), isEmpty);
    expect(await depot.file.enAttente(), 0);
  });

  test(
    'fichier importé ailleurs copié sur le téléphone, supprimé ailleurs oublié',
    () async {
      serveur.fichiersMeteo['f-web'] = (
        {
          'id': 'f-web',
          'nom': 'web.grib2',
          'taille': grib.length,
          'debut': '2026-12-17T06:00:00Z',
          'fin': '2026-12-17T09:00:00Z',
          'latMin': 47.6,
          'latMax': 47.8,
          'lonMin': -3.5,
          'lonMax': -3.3,
          'importeLe': '2026-12-17T10:00:00Z',
        },
        grib,
      );
      await depot.meteo.actualiser('b1');
      expect(depot.meteo.du('b1').single.nom, 'web.grib2');
      // Lu en arrière-plan à la première demande, puis servi.
      expect(depot.meteo.ventPrevu('b1', 47.7, -3.4, ref), isNull);
      // La lecture réelle passe par un isolat (compute) : on attend sa fin
      // en temps réel, pumpEventQueue ne la couvre pas.
      for (var i = 0; i < 100; i++) {
        if (depot.meteo.ventPrevu('b1', 47.7, -3.4, ref) != null) break;
        await Future<void>.delayed(const Duration(milliseconds: 50));
      }
      expect(depot.meteo.ventPrevu('b1', 47.7, -3.4, ref), isNotNull);

      serveur.fichiersMeteo.clear();
      await depot.meteo.actualiser('b1');
      expect(depot.meteo.du('b1'), isEmpty);
    },
  );

  test('suppression : sur le serveur, ou de la file s\'il attend', () async {
    final a = await depot.meteo.importer('b1', 'a.grib2', grib);
    await depot.file.envoyer();
    await pumpEventQueue();
    serveur.coupe = true;
    final b = await depot.meteo.importer('b1', 'b.grib2', grib);
    await depot.file.envoyer(); // essai manqué, sans réseau
    await depot.meteo.supprimer(b);
    expect(await depot.file.enAttente(), 0);
    serveur.coupe = false;
    await depot.meteo.supprimer(a);
    expect(serveur.fichiersMeteo, isEmpty);
    expect(depot.meteo.du('b1'), isEmpty);
  });

  Future<void> afficher(WidgetTester tester, Widget w, {bool nuit = false}) =>
      tester.pumpWidget(
        MaterialApp(
          theme: nuit ? themeNuit : null,
          locale: const Locale('fr'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(body: SingleChildScrollView(child: w)),
        ),
      );

  testWidgets('« Fichiers météo » : import, liste, refus', (tester) async {
    await afficher(tester, FichiersMeteoBateau(depot: depot, bateauId: 'b1'));
    await tester.pumpAndSettle();
    expect(find.text('Aucun fichier météo.'), findsOneWidget);
    await tester.runAsync(() async {
      await tester.tap(find.byKey(const Key('meteo-importer')));
      await Future<void>.delayed(const Duration(milliseconds: 50));
    });
    await tester.pumpAndSettle();
    expect(find.text('Fichier météo importé.'), findsOneWidget);
    expect(find.text('arome.grib2'), findsOneWidget);
    expect(find.text('Supprimer'), findsOneWidget);

    choix = (
      'pression.grib2',
      grib2Vent(1, ref, 0, 47.8, -3.5, neuf(1013), cat: 3),
    );
    await tester.runAsync(() async {
      await tester.tap(find.byKey(const Key('meteo-importer')));
      await Future<void>.delayed(const Duration(milliseconds: 50));
    });
    await tester.pumpAndSettle();
    expect(
      find.textContaining('ne contient pas de vent à 10 m'),
      findsOneWidget,
    );
    // Message refermé avant la fin de l'essai.
    await tester.pump(const Duration(seconds: 5));
    await tester.pumpAndSettle();
  });

  testWidgets('ligne « Vent prévu (GRIB) », mode nuit compris', (tester) async {
    await tester.runAsync(
      () => depot.meteo.importer('b1', 'arome.grib2', grib),
    );
    for (final nuit in [false, true]) {
      await afficher(
        tester,
        LigneVentGrib(
          depot: depot,
          bateauId: 'b1',
          lat: 47.7,
          lon: -3.4,
          heure: ref.add(const Duration(minutes: 20)),
        ),
        nuit: nuit,
      );
      expect(
        find.text(
          'Vent prévu (GRIB) : 14 nœuds du 000° à ${_heureLocale(ref)}',
        ),
        findsOneWidget,
      );
    }
    await afficher(
      tester,
      LigneVentGrib(
        depot: depot,
        bateauId: 'b1',
        lat: 40,
        lon: -3.4,
        heure: ref,
      ),
    );
    expect(find.byKey(const Key('vent-grib')), findsNothing);
  });
}

String _heureLocale(DateTime t) {
  final l = t.toLocal();
  return '${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';
}
