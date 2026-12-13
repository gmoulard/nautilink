import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/theme.dart';

/// Palette unique des boutons (D-207, docs/05-identite-marque.md §15
/// « Boutons ») : thème clair en turquoise (action et choisi en turquoise
/// foncé, non choisi en turquoise clair ; D-232 annulée par D-243), thème
/// sombre de D-235 ; le bleu des
/// liens n'est jamais celui d'un bouton.
void main() {
  const choisi = {WidgetState.selected};
  const rien = <WidgetState>{};

  for (final (luminosite, action, surAction, choix, surChoix) in [
    (
      Brightness.light,
      const Color(0xFF0B7F86),
      const Color(0xFFFFFFFF),
      const Color(0xFFD9F2F3),
      const Color(0xFF0B2A55),
    ),
    (
      Brightness.dark,
      const Color(0xFF7B83FF),
      const Color(0xFF08172A),
      const Color(0xFF3B428F),
      const Color(0xFFFFFFFF),
    ),
  ]) {
    test('boutons de la vraie application, thème $luminosite', () {
      final t = nlTheme(luminosite, reel: true);
      final plein = t.filledButtonTheme.style!;
      expect(plein.backgroundColor!.resolve(rien), action);
      expect(plein.foregroundColor!.resolve(rien), surAction);
      final contour = t.outlinedButtonTheme.style!;
      expect(contour.backgroundColor!.resolve(rien), choix);
      expect(contour.foregroundColor!.resolve(rien), surChoix);
      expect(t.textButtonTheme.style!.foregroundColor!.resolve(rien), action);
      expect(
        t.elevatedButtonTheme.style!.backgroundColor!.resolve(rien),
        action,
      );
      final segments = t.segmentedButtonTheme.style!;
      expect(segments.backgroundColor!.resolve(choisi), action);
      expect(segments.foregroundColor!.resolve(choisi), surAction);
      expect(segments.backgroundColor!.resolve(rien), choix);
      expect(segments.foregroundColor!.resolve(rien), surChoix);
      expect(t.chipTheme.color!.resolve(choisi), action);
      expect(t.chipTheme.color!.resolve(rien), choix);
      for (final c in [action, choix]) {
        expect(c, isNot(NlColors.accent));
      }
    });

    // TODO-5.21 : étiquette flottante lisible hors du fond du champ.
    testWidgets('étiquette flottante sur fond de champ, thème $luminosite', (
      tester,
    ) async {
      final t = nlTheme(luminosite, reel: true);
      await tester.pumpWidget(
        MaterialApp(
          theme: t,
          home: Scaffold(
            body: TextField(
              controller: TextEditingController(text: '2'),
              decoration: const InputDecoration(
                labelText: 'Personnes à bord',
                border: OutlineInputBorder(),
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      final style = DefaultTextStyle.of(
        tester.element(find.text('Personnes à bord')),
      ).style;
      expect(style.backgroundColor, t.colorScheme.surface);
      expect(style.color, t.colorScheme.onSurface);
      expect(style.fontWeight, FontWeight.w700);
    });
  }

  // D-325 : tous les boutons de la vraie application à la même taille de
  // police, SOS et PAN compris.
  for (final luminosite in Brightness.values) {
    test('même taille de police pour tous les boutons, $luminosite', () {
      final t = nlTheme(luminosite, reel: true);
      double? taille(ButtonStyle? s) => s?.textStyle?.resolve(rien)?.fontSize;
      expect(taille(t.filledButtonTheme.style), kTaillePoliceBouton);
      expect(taille(t.outlinedButtonTheme.style), kTaillePoliceBouton);
      expect(taille(t.textButtonTheme.style), kTaillePoliceBouton);
      expect(taille(t.elevatedButtonTheme.style), kTaillePoliceBouton);
      expect(taille(t.segmentedButtonTheme.style), kTaillePoliceBouton);
      expect(
        t.floatingActionButtonTheme.extendedTextStyle?.fontSize,
        kTaillePoliceBouton,
      );
    });
  }

  testWidgets('SOS et PAN à la taille des autres boutons (D-325)', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: nlTheme(Brightness.light, reel: true),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        locale: const Locale('fr'),
        home: Scaffold(
          body: Column(
            children: [
              SosButton(onPressed: () {}),
              PanButton(onPressed: () {}),
            ],
          ),
        ),
      ),
    );
    for (final libelle in ['SOS - Mayday', 'PAN - Incident']) {
      final style = DefaultTextStyle.of(
        tester.element(find.text(libelle)),
      ).style;
      expect(style.fontSize, kTaillePoliceBouton);
    }
  });
}
