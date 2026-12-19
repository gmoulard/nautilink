import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/depot_reel.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/compte.dart' show SettingsScreen;
import 'package:nautilink/screens/dashboard.dart' show SeaMap;
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show reveal, setPhone, tapText;

/// Fond d'écran personnel du compte (RG-PRM-08, D-202) : relu du serveur
/// quand sa version change, posé et retiré depuis « Paramètres », derrière
/// tous les écrans à la place de l'image par défaut.
void main() {
  late FauxServeurNautiLink serveur;

  setUp(() {
    SharedPreferences.setMockInitialValues({
      // Téléphone qui a déjà porté un compte : écran de connexion (RG-CPT-18).
      'nautilink.compteEmail': 'ancien@exemple.fr',
    });
    FlutterSecureStorage.setMockInitialValues({});
    serveur = FauxServeurNautiLink();
    SeaMap.tilesEnabled = false;
  });

  // PNG transparent de 1 × 1 pixel, décodable par Flutter.
  final png = Uint8List.fromList(const [
    0x89,
    0x50,
    0x4E,
    0x47,
    0x0D,
    0x0A,
    0x1A,
    0x0A,
    0x00,
    0x00,
    0x00,
    0x0D,
    0x49,
    0x48,
    0x44,
    0x52,
    0x00,
    0x00,
    0x00,
    0x01,
    0x00,
    0x00,
    0x00,
    0x01,
    0x08,
    0x06,
    0x00,
    0x00,
    0x00,
    0x1F,
    0x15,
    0xC4,
    0x89,
    0x00,
    0x00,
    0x00,
    0x0D,
    0x49,
    0x44,
    0x41,
    0x54,
    0x78,
    0x9C,
    0x63,
    0x00,
    0x01,
    0x00,
    0x00,
    0x05,
    0x00,
    0x01,
    0x0D,
    0x0A,
    0x2D,
    0xB4,
    0x00,
    0x00,
    0x00,
    0x00,
    0x49,
    0x45,
    0x4E,
    0x44,
    0xAE,
    0x42,
    0x60,
    0x82,
  ]);

  Future<DepotReel> connecter(WidgetTester tester) async {
    setPhone(tester);
    final session = await tester.runAsync(StockageSession.ouvrir);
    final depot = serveur.depot(
      session!,
      BaseMemoire(),
      choisirImage: () async => (png, 'image/png'),
    );
    await tester.pumpWidget(NautiLinkApp(depot: depot));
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
    return depot;
  }

  testWidgets('fond du compte relu à la connexion, puis retiré', (
    tester,
  ) async {
    serveur.fond = png;
    serveur.versionFond = 1;
    final depot = await connecter(tester);
    await tester.runAsync(depot.actualiser);
    await tester.pump();
    expect(depot.fondEcran.value, png);
    expect(find.byKey(const Key('fond-perso')), findsOneWidget);
    final appels = serveur.appels.where((a) => a == 'GET /v1/fond-ecran');
    final avant = appels.length;
    // Version inchangée : l'image n'est pas relue.
    await tester.runAsync(depot.actualiser);
    expect(
      serveur.appels.where((a) => a == 'GET /v1/fond-ecran').length,
      avant,
    );
    // Retiré sur le Web : l'image par défaut revient.
    serveur.fond = null;
    await tester.runAsync(depot.actualiser);
    await tester.pump();
    expect(depot.fondEcran.value, isNull);
    expect(find.byKey(const Key('fond-defaut')), findsOneWidget);
  });

  testWidgets('« Paramètres » : explication, choix et retrait de l\'image', (
    tester,
  ) async {
    final depot = await connecter(tester);
    final nav = tester.state<NavigatorState>(find.byType(Navigator).first);
    nav.push(MaterialPageRoute(builder: (_) => const SettingsScreen()));
    await tester.pumpAndSettle();
    await reveal(tester, find.byKey(const Key('fond-format')));
    expect(find.textContaining('JPEG ou PNG, 5 Mo au plus'), findsOneWidget);
    expect(find.byKey(const Key('fond-retirer')), findsNothing);
    await tester.tap(find.byKey(const Key('fond-choisir')));
    await tester.runAsync(() => Future<void>.delayed(Duration.zero));
    await tester.pumpAndSettle();
    expect(serveur.fond, png);
    expect(depot.fondEcran.value, png);
    await reveal(tester, find.byKey(const Key('fond-retirer')));
    expect(find.text("Remplacer l'image"), findsOneWidget);
    await tester.tap(find.byKey(const Key('fond-retirer')));
    await tester.pumpAndSettle();
    expect(serveur.fond, isNull);
    expect(depot.fondEcran.value, isNull);
    expect(find.text('Choisir une image'), findsOneWidget);
  });

  testWidgets(
    'D-240 : pages presque opaques, rien sous la barre du téléphone',
    (tester) async {
      await connecter(tester);
      tester.view.padding = FakeViewPadding(
        bottom: 48 * tester.view.devicePixelRatio,
      );
      addTearDown(tester.view.resetPadding);
      await tester.pump();
      final ecran = tester.getSize(find.byType(MaterialApp));
      final marge = find.byKey(const Key('marge-barre-telephone'));
      expect(tester.getSize(marge).height, 48);
      // Les écrans s'arrêtent au-dessus de la barre.
      expect(
        tester.getBottomLeft(find.byType(Navigator).first).dy,
        ecran.height - 48,
      );
      final theme = Theme.of(tester.element(find.byType(Navigator).first));
      expect(theme.scaffoldBackgroundColor.a, closeTo(.95, .01));
    },
  );
}
