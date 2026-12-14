import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/screens/photo_plein_ecran.dart';

/// Image PNG de 1 × 1 pixel.
final png = Uint8List.fromList(const [
  0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, //
  0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
  0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, 0x89, 0x00, 0x00, 0x00,
  0x0D, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9C, 0x63, 0xF8, 0xCF, 0xC0, 0xF0,
  0x1F, 0x00, 0x05, 0x00, 0x01, 0xFF, 0x89, 0x99, 0x3D, 0x1D, 0x00, 0x00,
  0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82,
]);

/// Photo du journal ouverte en plein écran, agrandie à deux doigts et
/// partagée (RG-JRN-12, D-327).
void main() {
  Widget appli(PartagePhoto partager) => MaterialApp(
    locale: const Locale('fr'),
    localizationsDelegates: AppLocalizations.localizationsDelegates,
    supportedLocales: AppLocalizations.supportedLocales,
    home: Builder(
      builder: (context) => Scaffold(
        body: TextButton(
          onPressed: () => PhotoPleinEcran.ouvrir(
            context,
            png,
            'nautilink-e1.jpg',
            partager: partager,
          ),
          child: const Text('ouvrir'),
        ),
      ),
    ),
  );

  testWidgets('plein écran, zoom, « Partager » puis « Fermer »', (
    tester,
  ) async {
    Uint8List? envoye;
    String? nom;
    await tester.pumpWidget(
      appli((o, n, _) async {
        envoye = o;
        nom = n;
      }),
    );
    await tester.tap(find.text('ouvrir'));
    await tester.pumpAndSettle();

    final zoom = tester.widget<InteractiveViewer>(
      find.byKey(const Key('photo-zoom')),
    );
    expect(zoom.maxScale, greaterThan(1));
    expect(find.text('Partager'), findsOneWidget);

    await tester.tap(find.byKey(const Key('photo-partager')));
    await tester.pumpAndSettle();
    expect(envoye, png);
    expect(nom, 'nautilink-e1.jpg');

    await tester.tap(find.byKey(const Key('photo-fermer')));
    await tester.pumpAndSettle();
    expect(find.byType(PhotoPleinEcran), findsNothing);
  });

  testWidgets('partage impossible : message', (tester) async {
    await tester.pumpWidget(appli((_, _, _) async => throw Exception('non')));
    await tester.tap(find.text('ouvrir'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('photo-partager')));
    await tester.pumpAndSettle();
    expect(find.text('Impossible de partager la photo.'), findsOneWidget);
  });
}
