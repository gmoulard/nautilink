import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/exports.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/dashboard.dart' show SeaMap;
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show ouvrirCarte, reveal, setPhone, tapText;

/// Exports du log de nav (RG-NAV-48, D-369) et de l'écran de détail d'une
/// navigation (RG-NAV-50, D-370) : fichier demandé à l'API (RG-NAV-49) puis
/// proposé au partage du téléphone ; sans réseau, un message et rien
/// d'autre.
void main() {
  test('chemins de l\'API et nom du fichier', () {
    expect(cheminExportLog('b1', 'gpx'), '/v1/bateaux/b1/log.gpx');
    expect(
      cheminExportNavigation('n1', 'csv'),
      '/v1/navigations/n1/export.csv',
    );
    expect(
      cheminExportNavigation('n1', 'yaml'),
      '/v1/navigations/n1/export.yaml',
    );
    expect(cheminExportNavigation('n1', 'pdf'), '/v1/navigations/n1/pdf');
    expect(cheminExportNavigation('n1', 'gpx'), '/v1/navigations/n1/trace.gpx');
    // « Polaire » (RG-NAV-54, D-372).
    expect(cheminExportLog('b1', 'pol'), '/v1/bateaux/b1/polaire.pol');
    expect(
      cheminExportNavigation('n1', 'pol'),
      '/v1/navigations/n1/polaire.pol',
    );
    expect(
      nomDuFichier('attachment; filename="log-de-nav-alize.csv"', 'x.csv'),
      'log-de-nav-alize.csv',
    );
    expect(nomDuFichier(null, 'x.csv'), 'x.csv');
    expect(nomDuFichier('attachment; filename="../a"', 'x.csv'), 'x.csv');
    expect(formatsExport, ['csv', 'pdf', 'gpx', 'yaml', 'pol']);
  });

  late FauxServeurNautiLink serveur;
  late List<(String, String)> partages;

  setUp(() {
    SharedPreferences.setMockInitialValues({
      'nautilink.compteEmail': 'ancien@exemple.fr',
    });
    FlutterSecureStorage.setMockInitialValues({});
    serveur = FauxServeurNautiLink();
    SeaMap.tilesEnabled = false;
    partages = [];
    partageExports = (octets, nom, type, origine) async {
      partages.add((nom, type));
    };
  });

  Future<void> ouvrirLog(WidgetTester tester) async {
    setPhone(tester);
    final session = await tester.runAsync(StockageSession.ouvrir);
    await tester.pumpWidget(
      NautiLinkApp(depot: serveur.depot(session!, BaseMemoire())),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('login-email')),
      'marin@example.org',
    );
    await tester.enterText(
      find.byKey(const Key('login-password')),
      'secret123',
    );
    await tapText(tester, 'Se connecter');
    await tapText(tester, 'Log de nav');
  }

  Future<void> toucher(WidgetTester tester, Finder f) async {
    await reveal(tester, f);
    await tester.tap(f);
    await tester.pumpAndSettle();
  }

  testWidgets('log de nav : « Export : CSV PDF GPX YAML » puis partage', (
    tester,
  ) async {
    await ouvrirLog(tester);
    final barre = find.byKey(const Key('exports-navigateur|Alizé'));
    expect(barre, findsOneWidget);
    expect(
      find.descendant(of: barre, matching: find.text('Export :')),
      findsOneWidget,
    );
    for (final f in ['CSV', 'PDF', 'GPX', 'YAML']) {
      expect(
        find.descendant(of: barre, matching: find.text(f)),
        findsOneWidget,
      );
    }
    await toucher(
      tester,
      find.descendant(
        of: barre,
        matching: find.byKey(const Key('export-log-gpx')),
      ),
    );
    expect(serveur.appels, contains('GET /v1/bateaux/b1/log.gpx'));
    expect(partages, [('export-log.gpx', 'application/gpx+xml')]);

    // Sans réseau : un message, rien n'est partagé.
    serveur.coupe = true;
    await toucher(
      tester,
      find.descendant(
        of: barre,
        matching: find.byKey(const Key('export-log-pdf')),
      ),
    );
    expect(find.text('Pas de réseau : rien n\'a été exporté.'), findsOneWidget);
    expect(partages, hasLength(1));
  });

  testWidgets(
    'log de nav : « Polaire » exportée, polaire du bateau repliée (RG-NAV-52, RG-NAV-54)',
    (tester) async {
      await ouvrirLog(tester);
      final barre = find.byKey(const Key('exports-navigateur|Alizé'));
      expect(
        find.descendant(of: barre, matching: find.text('Polaire')),
        findsOneWidget,
      );
      await toucher(
        tester,
        find.descendant(
          of: barre,
          matching: find.byKey(const Key('export-log-pol')),
        ),
      );
      expect(serveur.appels, contains('GET /v1/bateaux/b1/polaire.pol'));
      expect(partages.last, ('export-polaire.pol', 'text/plain'));

      // Repliée : rien n'est demandé avant l'ouverture.
      expect(serveur.polairesDemandees, isEmpty);
      await toucher(tester, find.byKey(const Key('polaire-navigateur|Alizé')));
      expect(serveur.polairesDemandees, hasLength(1));
      expect(find.byKey(const Key('polaire-dessin')), findsOneWidget);
    },
  );

  testWidgets('log de nav : pas de « Fichiers météo » (D-398)', (tester) async {
    await ouvrirLog(tester);
    expect(find.byKey(const Key('meteo-navigateur|Alizé')), findsNothing);
    expect(find.byKey(const Key('meteo-importer')), findsNothing);
  });

  testWidgets(
    'écran de détail : exports d\'une navigation terminée seulement',
    (tester) async {
      await ouvrirLog(tester);
      await ouvrirCarte(tester, 'n0');
      final barre = find.byKey(const Key('detail-exports'));
      expect(barre, findsOneWidget);
      for (final f in ['CSV', 'PDF', 'GPX', 'YAML']) {
        expect(
          find.descendant(of: barre, matching: find.text(f)),
          findsOneWidget,
        );
      }
      await toucher(tester, find.byKey(const Key('export-detail-csv')));
      expect(serveur.appels, contains('GET /v1/navigations/n0/export.csv'));
      await toucher(tester, find.byKey(const Key('export-detail-gpx')));
      expect(serveur.appels, contains('GET /v1/navigations/n0/trace.gpx'));
      expect(partages, [
        ('export-export.csv', 'text/csv'),
        ('export-trace.gpx', 'application/gpx+xml'),
      ]);

      // Navigation en cours : aucun bouton d'export (D-260).
      // L'écran de détail n'a pas de bouton retour d'AppBar : retour par le Navigator.
      Navigator.of(tester.element(find.byKey(const Key('detail')))).pop();
      await tester.pumpAndSettle();
      await ouvrirCarte(tester, 'n1');
      expect(find.byKey(const Key('detail')), findsOneWidget);
      expect(find.byKey(const Key('detail-exports')), findsNothing);
    },
  );

  testWidgets(
    'boutons d\'export sur une ligne, même étroits et en grands caractères '
    '(TODO-20dec26-15:55-529)',
    (tester) async {
      for (final langue in ['fr', 'de', 'es', 'it', 'en']) {
        await tester.pumpWidget(
          MaterialApp(
            locale: Locale(langue),
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: MediaQuery(
              data: const MediaQueryData(
                size: Size(280, 600),
                textScaler: TextScaler.linear(2),
              ),
              child: Scaffold(
                body: SizedBox(
                  width: 280,
                  child: BarreExports(prefixe: 'essai', exporterAu: (_, _) {}),
                ),
              ),
            ),
          ),
        );
        for (final f in formatsExport) {
          final texte = find.descendant(
            of: find.byKey(Key('essai-$f')),
            matching: find.byType(RichText),
          );
          final p = tester.renderObject<RenderParagraph>(texte);
          final ligne = p.getFullHeightForCaret(const TextPosition(offset: 0));
          expect(
            p.text.toPlainText().contains('\n'),
            isFalse,
            reason: '$langue $f',
          );
          expect(
            p.size.height,
            lessThanOrEqualTo(ligne + 0.5),
            reason: '$langue $f : libellé sur plusieurs lignes',
          );
        }
        expect(tester.takeException(), isNull);
      }
    },
  );

  testWidgets(
    'log de nav : « Reprendre » prérempli, nouvelle navigation (RG-NAV-81)',
    (tester) async {
      serveur.n0['frequenceSecondes'] = 60;
      await ouvrirLog(tester);
      // Jamais dans la liste : dans le détail de la dernière navigation.
      expect(find.byKey(const Key('relancer-n0')), findsNothing);
      await ouvrirCarte(tester, 'n0');
      await toucher(tester, find.byKey(const Key('detail-relancer')));
      expect(
        tester
            .widget<EditableText>(
              find.descendant(
                of: find.byKey(const Key('start-destination')),
                matching: find.byType(EditableText),
              ),
            )
            .controller
            .text,
        'Belle-Île',
      );
      await toucher(tester, find.byKey(const Key('start-send')));
      // Sans GPS, le choix sur la carte : retour, départ sans position.
      Navigator.of(tester.element(find.text('Valider'))).pop();
      await tester.pumpAndSettle();
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 100)),
      );
      await tester.pump();
      final envoye = serveur.elements.lastWhere((e) => e.$1 == 'demarrage');
      final c = envoye.$3 as Map;
      expect(envoye.$2, isNot('n0'));
      expect(c['bateauId'], 'b1');
      expect((c['destination'] as Map)['texte'], 'Belle-Île');
      expect(c['chefDeBord'], 'Marin');
      expect(c['frequenceSecondes'], 300); // RG-NAV-05
    },
  );
}
