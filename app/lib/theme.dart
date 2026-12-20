import 'dart:math' as math;

import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import 'depot/depot.dart';
import 'data.dart';
import 'l10n/app_localizations.dart';

/// Couleurs de l'identité graphique du 2026-11-26 (docs/05-identite-marque.md
/// §15, D-157), qui remplace le design « Radar de pluie » (D-69, D-70) ; thème
/// sombre de D-97.
class NlColors {
  static const sky = Color(0xFFF4FAFE); // fond des écrans
  static const skyTop = Color(0xFFDDEFFB); // haut du dégradé ciel
  static const ink = Color(0xFF0B2A55); // bleu marine : titres, texte
  static const ink2 = Color(0xFF4A6380); // texte secondaire
  static const accent = Color(0xFF1565C0); // liens
  static const turquoise = Color(0xFF17A2B0); // traits, décors
  static const button = Color(0xFF0B7F86); // boutons : contraste AA (D-161)
  // Palette unique des boutons (D-207, §15 « Boutons ») : action et choisi en
  // [button], non choisi en [choice] ; le bleu [accent] reste aux liens.
  static const choice = Color(0xFFD9F2F3); // bouton non choisi
  static const onChoice = ink;
  static const line = Color(0xFFD6E6F2);
  // Bleu clair sous un fond d'écran personnel (RG-PRM-08).
  static const fondPerso = Color(0xFFCFE8F8);
  // Thème sombre : version sombre de la palette bleue, textes en rouge
  // (D-235, qui remplace les couleurs de D-97).
  static const skyDark = Color(0xFF0B2E4F);
  static const skyTopDark = Color(0xFF0F3A60);
  static const accentDark = Color(0xFF8FC8FF); // liens
  static const buttonDark = Color(0xFF7B83FF); // boutons d'action
  static const choiceDark = Color(0xFF3B428F); // bouton non choisi
  static const onChoiceDark = Color(0xFFFFFFFF);
  static const inkDark = Color(0xFFFFB3B3); // titres, texte : rouge
  static const ink2Dark = Color(0xFFFF9A9A); // texte secondaire : rouge
  static const surfaceDark = Color(0xFF124A6E);
  static const lineDark = Color(0xFF24577F);
  static const onAccentDark = Color(0xFF08172A);
  static const alertDark = Color(0xFFE35D5D);
  // Avertissement bêta : rouge sur rose (§15).
  static const betaBg = Color(0xFFFDE8E8);
  static const betaFg = Color(0xFFB3261E);
  static const betaBgDark = Color(0xFF3A1518);
  static const betaFgDark = Color(0xFFFFB4AB);
  // Noms historiques, conservés pour le reste du code.
  static const navy = ink;
  static const teal = button;
  static const aqua = accentDark;
  static const white = Color(0xFFFFFFFF);
  static const lightGrey = sky;
  static const alert = Color(0xFFD94343);
  static const beta = betaBg;
}

/// Inter partout (§15) ; les chiffres des chronomètres en chiffres tabulaires.
const kFont = 'Inter';
const kDisplayFont = kFont;
const kMonoFont = kFont;

/// Taille de la police de tous les boutons de la vraie application, SOS et
/// PAN compris (D-325, docs/05-identite-marque.md §15).
const double kTaillePoliceBouton = 15;

/// Police des boutons sans fond, surélevés et des choix de la vraie
/// application (D-325).
const policeBouton = TextStyle(
  fontFamily: kFont,
  fontSize: kTaillePoliceBouton,
  fontWeight: FontWeight.w600,
);

/// Taille de police commune des boutons d'un écran (D-339) : la plus grande,
/// jusqu'à celle du thème agrandie par le réglage du téléphone, à laquelle
/// le libellé de chaque bouton tient sur une ligne. Un libellé long ne se
/// réduit donc plus seul.
class TaillePoliceBoutons extends InheritedWidget {
  const TaillePoliceBoutons({
    super.key,
    required this.taille,
    required super.child,
  });

  /// Taille finale en pixels logiques, réglage du téléphone compris.
  final double taille;

  static double? de(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<TaillePoliceBoutons>()?.taille;

  /// [libelles] : libellé de chaque bouton et largeur dont il dispose.
  static double calculer(
    BuildContext context,
    List<(String, double)> libelles,
  ) {
    final voulue = MediaQuery.textScalerOf(context).scale(kTaillePoliceBouton);
    final style = Theme.of(context).filledButtonTheme.style?.textStyle
        ?.resolve(const {});
    var facteur = 1.0;
    for (final (texte, largeur) in libelles) {
      final p = TextPainter(
        text: TextSpan(
          text: texte,
          style: (style ?? policeBouton).copyWith(fontSize: voulue),
        ),
        textDirection: TextDirection.ltr,
        maxLines: 1,
      )..layout();
      // Un pixel de marge pour les arrondis.
      if (p.width > largeur - 1) {
        facteur = math.min(facteur, math.max(largeur - 1, 1) / p.width);
      }
      p.dispose();
    }
    return voulue * facteur;
  }

  @override
  bool updateShouldNotify(TaillePoliceBoutons ancien) =>
      ancien.taille != taille;
}

/// Libellé d'un bouton sur une ligne, à la taille commune de l'écran
/// ([TaillePoliceBoutons]) ; sans elle, se réduit au besoin.
class LibelleBouton extends StatelessWidget {
  const LibelleBouton(this.texte, {super.key});
  final String texte;

  @override
  Widget build(BuildContext context) {
    final taille = TaillePoliceBoutons.de(context);
    return FittedBox(
      fit: BoxFit.scaleDown,
      child: Text(
        texte,
        maxLines: 1,
        softWrap: false,
        textScaler: taille == null ? null : TextScaler.noScaling,
        style: taille == null ? null : TextStyle(fontSize: taille),
      ),
    );
  }
}

/// Titres en Inter ExtraBold, resserrés (§15).
TextStyle displayStyle(double size, {double weight = 800, Color? color}) =>
    TextStyle(
      fontFamily: kDisplayFont,
      fontSize: size,
      fontWeight: weight >= 750
          ? FontWeight.w800
          : (weight >= 650 ? FontWeight.w700 : FontWeight.w600),
      letterSpacing: -0.2,
      color: color,
      height: 1.15,
    );

/// Thème de l'application. [reel] : vraie application, au look du
/// 2026-11-27 (D-178, §15) : texte plus petit, formes plus rondes, menu sur
/// la couleur de fond des pages ; la démonstration, figée (D-144), garde le
/// thème du 2026-11-26.
ThemeData nlTheme(Brightness brightness, {bool reel = false}) {
  final dark = brightness == Brightness.dark;
  final bg = dark ? NlColors.skyDark : NlColors.sky;
  final fg = dark ? NlColors.inkDark : NlColors.ink;
  final accent = dark ? NlColors.accentDark : NlColors.accent;
  final bouton = dark ? NlColors.buttonDark : NlColors.button;
  final ligne = dark ? NlColors.lineDark : NlColors.line;
  final choix = dark ? NlColors.choiceDark : NlColors.choice;
  final surChoix = dark ? NlColors.onChoiceDark : NlColors.onChoice;
  final scheme =
      ColorScheme.fromSeed(
        seedColor: NlColors.button,
        brightness: brightness,
      ).copyWith(
        primary: bouton,
        onPrimary: dark ? NlColors.onAccentDark : NlColors.white,
        secondary: accent,
        error: dark ? NlColors.alertDark : NlColors.alert,
        surface: dark ? NlColors.surfaceDark : NlColors.white,
        onSurface: fg,
        // Texte secondaire (sous-titres…) ; rouge en thème sombre (D-235).
        onSurfaceVariant: dark ? NlColors.ink2Dark : NlColors.ink2,
        outline: ligne,
      );
  final base = ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    brightness: brightness,
    fontFamily: kFont,
  );
  const pilule = StadiumBorder();
  final theme = base.copyWith(
    // Vraie application : fond des pages presque opaque sur le fond d'eau
    // ([FondEau], docs/assets/canetteMer.png, 2026-11-30) : l'image ne se
    // devine plus que de loin et ses reflets ne passent plus sous le texte
    // (D-240, au lieu de 82 % de D-178).
    scaffoldBackgroundColor: reel ? bg.withValues(alpha: kVoilePages) : bg,
    textTheme: base.textTheme.copyWith(
      headlineSmall: displayStyle(24, color: fg),
      titleLarge: displayStyle(20, color: fg),
      titleMedium: displayStyle(16, weight: 700, color: fg),
    ),
    appBarTheme: AppBarTheme(
      backgroundColor: dark ? NlColors.skyTopDark : NlColors.white,
      foregroundColor: fg,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      scrolledUnderElevation: 2,
      shadowColor: const Color(0x220B2A55),
      centerTitle: false,
      titleTextStyle: displayStyle(20, color: fg),
      shape: Border(bottom: BorderSide(color: ligne)),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        minimumSize: const Size.fromHeight(56),
        backgroundColor: bouton,
        foregroundColor: scheme.onPrimary,
        elevation: 2,
        shadowColor: NlColors.turquoise.withValues(alpha: .4),
        textStyle: const TextStyle(
          fontFamily: kFont,
          fontSize: 17,
          fontWeight: FontWeight.w700,
        ),
        shape: pilule,
      ),
    ),
    // Bouton non choisi, turquoise clair (D-207).
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        minimumSize: const Size.fromHeight(52),
        foregroundColor: surChoix,
        backgroundColor: choix,
        side: BorderSide(color: choix, width: 1.2),
        textStyle: const TextStyle(
          fontFamily: kFont,
          fontSize: 16,
          fontWeight: FontWeight.w600,
        ),
        shape: pilule,
      ),
    ),
    // Boutons sans fond (« Annuler »…) : texte turquoise foncé, le bleu étant
    // réservé aux liens (D-207).
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(foregroundColor: bouton),
    ),
    elevatedButtonTheme: ElevatedButtonThemeData(
      style: ElevatedButton.styleFrom(
        backgroundColor: bouton,
        foregroundColor: scheme.onPrimary,
        shape: pilule,
      ),
    ),
    floatingActionButtonTheme: FloatingActionButtonThemeData(
      backgroundColor: bouton,
      foregroundColor: scheme.onPrimary,
    ),
    // Choix (filtres, type de note…) : choisi en turquoise foncé, les autres
    // en turquoise clair (D-207).
    segmentedButtonTheme: SegmentedButtonThemeData(
      style: ButtonStyle(
        backgroundColor: WidgetStateProperty.resolveWith(
          (s) => s.contains(WidgetState.disabled)
              ? null
              : (s.contains(WidgetState.selected) ? bouton : choix),
        ),
        foregroundColor: WidgetStateProperty.resolveWith(
          (s) => s.contains(WidgetState.disabled)
              ? null
              : (s.contains(WidgetState.selected)
                    ? scheme.onPrimary
                    : surChoix),
        ),
        iconColor: WidgetStateProperty.resolveWith(
          (s) => s.contains(WidgetState.disabled)
              ? null
              : (s.contains(WidgetState.selected)
                    ? scheme.onPrimary
                    : surChoix),
        ),
        side: WidgetStatePropertyAll(BorderSide(color: ligne)),
      ),
    ),
    chipTheme: base.chipTheme.copyWith(
      color: WidgetStateProperty.resolveWith(
        (s) => s.contains(WidgetState.disabled)
            ? null
            : (s.contains(WidgetState.selected) ? bouton : choix),
      ),
      labelStyle: TextStyle(
        fontFamily: kFont,
        fontWeight: FontWeight.w600,
        color: WidgetStateColor.resolveWith(
          (s) => s.contains(WidgetState.selected) ? scheme.onPrimary : surChoix,
        ),
      ),
      checkmarkColor: scheme.onPrimary,
      side: BorderSide(color: choix),
      shape: pilule,
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: scheme.surface,
      // Étiquette flottante (« Personnes à bord »…) : posée sur le bord du
      // champ, hors de son fond, donc sur l'image de fond (canette-mer.jpg ou
      // fond personnel, RG-PRM-08) ; en texte foncé et gras sur la couleur des
      // champs, lisible sur n'importe quel fond (AA, TODO-5.21).
      floatingLabelStyle: WidgetStateTextStyle.resolveWith(
        (s) => TextStyle(
          fontFamily: kFont,
          fontWeight: FontWeight.w700,
          color: s.contains(WidgetState.error)
              ? (dark ? NlColors.betaFgDark : NlColors.betaFg)
              : fg,
          backgroundColor: scheme.surface,
        ),
      ),
      border: OutlineInputBorder(
        borderRadius: BorderRadius.circular(14),
        borderSide: BorderSide(color: ligne),
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(14),
        borderSide: BorderSide(color: ligne),
      ),
    ),
    cardTheme: CardThemeData(
      elevation: 2,
      shadowColor: const Color(0x1F0B2A55),
      color: scheme.surface,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(16),
        side: BorderSide(color: ligne),
      ),
    ),
  );
  if (!reel) return theme;
  // D-178 : texte plus petit, formes plus rondes.
  final texte = Typography.englishLike2021
      .merge(theme.textTheme)
      .apply(fontSizeFactor: .92);
  final rond = BorderRadius.circular(22);
  return theme.copyWith(
    textTheme: texte.copyWith(
      headlineSmall: displayStyle(22, color: fg),
      titleLarge: displayStyle(18, color: fg),
      titleMedium: displayStyle(15, weight: 700, color: fg),
    ),
    appBarTheme: theme.appBarTheme.copyWith(
      titleTextStyle: displayStyle(18, color: fg),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: theme.filledButtonTheme.style!.copyWith(
        minimumSize: const WidgetStatePropertyAll(Size.fromHeight(50)),
        textStyle: const WidgetStatePropertyAll(
          TextStyle(
            fontFamily: kFont,
            fontSize: kTaillePoliceBouton,
            fontWeight: FontWeight.w700,
          ),
        ),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: theme.outlinedButtonTheme.style!.copyWith(
        minimumSize: const WidgetStatePropertyAll(Size.fromHeight(48)),
        textStyle: const WidgetStatePropertyAll(
          TextStyle(
            fontFamily: kFont,
            fontSize: kTaillePoliceBouton,
            fontWeight: FontWeight.w600,
          ),
        ),
      ),
    ),
    // D-325 : boutons sans fond, boutons surélevés et choix à la même taille
    // de police que les boutons d'action et non choisis.
    textButtonTheme: TextButtonThemeData(
      style: theme.textButtonTheme.style!.copyWith(
        textStyle: const WidgetStatePropertyAll(policeBouton),
      ),
    ),
    elevatedButtonTheme: ElevatedButtonThemeData(
      style: theme.elevatedButtonTheme.style!.copyWith(
        textStyle: const WidgetStatePropertyAll(policeBouton),
      ),
    ),
    segmentedButtonTheme: SegmentedButtonThemeData(
      style: theme.segmentedButtonTheme.style!.copyWith(
        textStyle: const WidgetStatePropertyAll(policeBouton),
      ),
    ),
    floatingActionButtonTheme: theme.floatingActionButtonTheme.copyWith(
      extendedTextStyle: policeBouton,
    ),
    inputDecorationTheme: theme.inputDecorationTheme.copyWith(
      contentPadding: const EdgeInsets.symmetric(horizontal: 18, vertical: 14),
      border: OutlineInputBorder(
        borderRadius: rond,
        borderSide: BorderSide(color: ligne),
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: rond,
        borderSide: BorderSide(color: ligne),
      ),
      focusedBorder: OutlineInputBorder(
        borderRadius: rond,
        borderSide: BorderSide(color: bouton, width: 1.6),
      ),
    ),
    cardTheme: theme.cardTheme.copyWith(
      shape: RoundedRectangleBorder(
        borderRadius: rond,
        side: BorderSide(color: ligne),
      ),
    ),
    // D-178 : menu ⋮ aux angles arrondis, sur la couleur de fond des pages.
    popupMenuTheme: PopupMenuThemeData(
      color: bg,
      surfaceTintColor: Colors.transparent,
      elevation: 6,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(18),
        side: BorderSide(color: ligne),
      ),
      textStyle: TextStyle(fontFamily: kFont, fontSize: 15, color: fg),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: bg,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(26)),
    ),
    bottomSheetTheme: BottomSheetThemeData(
      backgroundColor: bg,
      surfaceTintColor: Colors.transparent,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(26)),
      ),
    ),
    chipTheme: theme.chipTheme.copyWith(shape: pilule),
    snackBarTheme: const SnackBarThemeData(
      behavior: SnackBarBehavior.floating,
      shape: StadiumBorder(),
    ),
  );
}

/// Rouge du mode nuit : lisible dans le noir sans éblouir.
const rougeNuit = Color(0xFFE00000);

/// Rouge sombre des traits et des cadres du mode nuit.
const _traitNuit = Color(0xFF7A0000);

/// Vrai si [context] est affiché avec [themeNuit].
bool estNuit(BuildContext context) =>
    Theme.of(context).scaffoldBackgroundColor == Colors.black;

/// Bleu des boutons « Vitesse & cap » et « Polaire en direct » de l'écran de
/// navigation (D-387) : le bleu des liens, qui garde le contraste AA avec son
/// texte en thème clair comme en sombre.
Color boutonBleu(BuildContext context) =>
    Theme.of(context).brightness == Brightness.dark
    ? NlColors.accentDark
    : NlColors.accent;

/// Texte et icône des boutons bleus (D-387).
Color boutonBleuTexte(BuildContext context) =>
    Theme.of(context).brightness == Brightness.dark
    ? NlColors.onAccentDark
    : Colors.white;

/// Vert du bouton « Instruments » de l'écran de navigation (RG-NAV-73,
/// D-20dec26-17:58-54) : contraste AA avec son texte.
Color boutonVert(BuildContext context) =>
    Theme.of(context).brightness == Brightness.dark
    ? const Color(0xFF81C784)
    : const Color(0xFF2E7D32);

/// Texte et icône du bouton vert « Instruments ».
Color boutonVertTexte(BuildContext context) =>
    Theme.of(context).brightness == Brightness.dark
    ? NlColors.onAccentDark
    : Colors.white;

/// Couleur des icônes turquoise, rouge en mode nuit.
Color couleurIcone(BuildContext context) =>
    estNuit(context) ? rougeNuit : NlColors.teal;

/// Thème du mode nuit de l'écran de navigation (RG-NAV-46, D-344) : fond
/// noir, textes et bords rouges, rien de blanc ni de clair (D-328).
final ThemeData themeNuit = _themeNuit();

ThemeData _themeNuit() {
  final t = nlTheme(Brightness.dark, reel: true);
  const noir = Colors.black;
  const bord = BorderSide(color: _traitNuit);
  ButtonStyle bouton(ButtonStyle? s) => (s ?? const ButtonStyle()).copyWith(
    backgroundColor: const WidgetStatePropertyAll(noir),
    foregroundColor: WidgetStateProperty.resolveWith(
      (e) => e.contains(WidgetState.disabled) ? _traitNuit : rougeNuit,
    ),
    side: WidgetStateProperty.resolveWith(
      (e) => BorderSide(
        color: e.contains(WidgetState.disabled) ? _traitNuit : rougeNuit,
      ),
    ),
    elevation: const WidgetStatePropertyAll(0),
  );
  OutlineInputBorder cadre(Color c) => OutlineInputBorder(
    borderRadius: BorderRadius.circular(22),
    borderSide: BorderSide(color: c),
  );
  const texteChamp = TextStyle(
    fontFamily: kFont,
    color: rougeNuit,
    backgroundColor: noir,
  );
  return t.copyWith(
    scaffoldBackgroundColor: noir,
    canvasColor: noir,
    dividerColor: _traitNuit,
    iconTheme: const IconThemeData(color: rougeNuit),
    colorScheme: t.colorScheme.copyWith(
      primary: rougeNuit,
      onPrimary: noir,
      primaryContainer: noir,
      onPrimaryContainer: rougeNuit,
      secondary: rougeNuit,
      onSecondary: noir,
      secondaryContainer: noir,
      onSecondaryContainer: rougeNuit,
      tertiary: rougeNuit,
      onTertiary: noir,
      error: rougeNuit,
      onError: noir,
      surface: noir,
      surfaceContainerLowest: noir,
      surfaceContainerLow: noir,
      surfaceContainer: noir,
      surfaceContainerHigh: noir,
      surfaceContainerHighest: noir,
      onSurface: rougeNuit,
      onSurfaceVariant: rougeNuit,
      outline: _traitNuit,
      outlineVariant: _traitNuit,
      inverseSurface: noir,
      onInverseSurface: rougeNuit,
      inversePrimary: rougeNuit,
    ),
    textTheme: t.textTheme.apply(bodyColor: rougeNuit, displayColor: rougeNuit),
    appBarTheme: t.appBarTheme.copyWith(
      backgroundColor: noir,
      foregroundColor: rougeNuit,
      titleTextStyle: displayStyle(18, color: rougeNuit),
      shape: const Border(bottom: bord),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: bouton(t.filledButtonTheme.style),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: bouton(t.outlinedButtonTheme.style),
    ),
    textButtonTheme: TextButtonThemeData(
      style: t.textButtonTheme.style!.copyWith(
        foregroundColor: const WidgetStatePropertyAll(rougeNuit),
      ),
    ),
    cardTheme: t.cardTheme.copyWith(
      color: noir,
      elevation: 0,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(22),
        side: bord,
      ),
    ),
    listTileTheme: const ListTileThemeData(
      iconColor: rougeNuit,
      textColor: rougeNuit,
    ),
    dialogTheme: t.dialogTheme.copyWith(
      backgroundColor: noir,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(26),
        side: bord,
      ),
    ),
    bottomSheetTheme: t.bottomSheetTheme.copyWith(backgroundColor: noir),
    snackBarTheme: t.snackBarTheme.copyWith(
      backgroundColor: noir,
      contentTextStyle: const TextStyle(fontFamily: kFont, color: rougeNuit),
      shape: const StadiumBorder(side: bord),
    ),
    inputDecorationTheme: t.inputDecorationTheme.copyWith(
      fillColor: noir,
      labelStyle: texteChamp,
      floatingLabelStyle: texteChamp,
      hintStyle: const TextStyle(fontFamily: kFont, color: _traitNuit),
      border: cadre(_traitNuit),
      enabledBorder: cadre(_traitNuit),
      focusedBorder: cadre(rougeNuit),
    ),
  );
}

/// Fond des écrans (§15) : dégradé ciel et vagues en bas, derrière le contenu.
/// Garde son ancien nom (décor « Radar de pluie » jusqu'à D-157).
class RadarBackground extends StatelessWidget {
  const RadarBackground({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) {
    // Vraie application (D-178) : fond uni des pages (isobares retirées,
    // D-190).
    if (DepotScope.reel(context)) {
      return Material(
        color: Theme.of(context).scaffoldBackgroundColor,
        child: child,
      );
    }
    final dark = Theme.of(context).brightness == Brightness.dark;
    return DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          stops: const [0, .45],
          colors: dark
              ? const [NlColors.skyTopDark, NlColors.skyDark]
              : const [NlColors.skyTop, NlColors.sky],
        ),
      ),
      child: child,
    );
  }
}

/// Bandeau photo du bateau, en haut de l'accueil et de la connexion (D-178,
/// étude Nautilinkimages261126.png) : la photo, le logo, « NautiLink » et la
/// signature, puis une vague turquoise et la vague blanche (couleur des
/// pages). [actions] : boutons posés en haut à droite (menu ⋮ de l'accueil).
class BandeauPhoto extends StatelessWidget {
  const BandeauPhoto({
    super.key,
    this.hauteur = 230,
    this.actions,
    this.basDroite,
  });
  final double hauteur;
  final Widget? actions;

  /// Posé sur la mer, à droite au-dessus des vagues (drapeaux de la langue
  /// de l'écran de connexion, D-255).
  final Widget? basDroite;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final haut = MediaQuery.paddingOf(context).top;
    return SizedBox(
      key: const Key('bandeau-photo'),
      height: hauteur + haut,
      child: Stack(
        fit: StackFit.expand,
        clipBehavior: Clip.none,
        children: [
          Image(
            // Haut du fond d'écran du compte, s'il en a un (RG-PRM-08).
            image: imageDeFond(
              context
                  .getInheritedWidgetOfExactType<DepotScope>()
                  ?.notifier
                  ?.fondEcran
                  .value,
            ),
            fit: BoxFit.cover,
            // Haut de l'image de fond ([FondEau]) : ciel et voilier, sans
            // raccord visible avec le fond.
            alignment: Alignment.topCenter,
            excludeFromSemantics: true,
          ),
          // Ciel éclairci derrière le logo et le nom.
          const DecoratedBox(
            decoration: BoxDecoration(
              gradient: LinearGradient(
                begin: Alignment.topLeft,
                end: Alignment(.5, .2),
                colors: [Color(0xB3F4FAFE), Color(0x00F4FAFE)],
              ),
            ),
          ),
          Positioned(
            left: 16,
            right: actions == null ? 16 : 52,
            top: haut + 16,
            child: Row(
              children: [
                // Logo : ouvre le site vitrine (D-405).
                Semantics(
                  link: true,
                  label: 'nautilink.org',
                  child: GestureDetector(
                    key: const Key('brand-logo-site'),
                    onTap: () => launchUrl(
                      Uri.parse(siteUrl),
                      mode: LaunchMode.externalApplication,
                    ),
                    child: ClipRRect(
                      borderRadius: BorderRadius.circular(14),
                      child: Image.asset(
                        'assets/logo-nautilink.png',
                        key: const Key('brand-logo'),
                        width: 56,
                        height: 56,
                        excludeFromSemantics: true,
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: 10),
                Flexible(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        'NautiLink',
                        style: displayStyle(26, color: NlColors.ink),
                      ),
                      Text(
                        'Your sea, your safety, your story.',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: theme.textTheme.bodySmall?.copyWith(
                          color: NlColors.ink,
                          fontStyle: FontStyle.italic,
                          fontWeight: FontWeight.w500,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          if (actions != null)
            Positioned(right: 4, top: haut + 4, child: actions!),
          if (basDroite != null)
            Positioned(right: 16, bottom: 44, child: basDroite!),
          Positioned(
            left: 0,
            right: 0,
            bottom: -1,
            height: 48,
            child: CustomPaint(
              painter: _VagueBandeauPainter(theme.scaffoldBackgroundColor),
            ),
          ),
        ],
      ),
    );
  }
}

class _VagueBandeauPainter extends CustomPainter {
  const _VagueBandeauPainter(this.fond);
  final Color fond;

  Path _vague(
    Size s,
    double gauche,
    double creux,
    double bosse,
    double droite,
  ) => Path()
    ..moveTo(0, s.height * gauche)
    ..cubicTo(
      s.width * .3,
      s.height * creux,
      s.width * .65,
      s.height * bosse,
      s.width,
      s.height * droite,
    )
    ..lineTo(s.width, s.height)
    ..lineTo(0, s.height)
    ..close();

  @override
  void paint(Canvas canvas, Size size) {
    canvas.drawPath(
      _vague(size, .2, .95, -.2, .15),
      Paint()..color = NlColors.turquoise.withValues(alpha: .9),
    );
    canvas.drawPath(_vague(size, .5, 1.15, .05, .45), Paint()..color = fond);
  }

  @override
  bool shouldRepaint(covariant _VagueBandeauPainter old) => old.fond != fond;
}

/// Vagues turquoise et bleues (§15), au-dessus du pied de page.
class Vagues extends StatelessWidget {
  const Vagues({super.key, this.hauteur = 36});
  final double hauteur;

  @override
  Widget build(BuildContext context) => SizedBox(
    height: hauteur,
    width: double.infinity,
    child: const CustomPaint(painter: _VaguesPainter()),
  );
}

class _VaguesPainter extends CustomPainter {
  const _VaguesPainter();

  Path _vague(Size s, double base, double amplitude, double decalage) {
    final p = Path()..moveTo(0, s.height * base);
    for (var i = 0; i < 2; i++) {
      final x0 = s.width * i / 2;
      final w = s.width / 2;
      p.cubicTo(
        x0 + w * .25 + decalage,
        s.height * (base - amplitude),
        x0 + w * .75 + decalage,
        s.height * (base + amplitude),
        x0 + w,
        s.height * base,
      );
    }
    return p
      ..lineTo(s.width, s.height)
      ..lineTo(0, s.height)
      ..close();
  }

  @override
  void paint(Canvas canvas, Size size) {
    canvas.drawPath(
      _vague(size, .45, .35, 0),
      Paint()..color = NlColors.turquoise.withValues(alpha: .22),
    );
    canvas.drawPath(
      _vague(size, .65, .3, 30),
      Paint()..color = NlColors.accent.withValues(alpha: .18),
    );
  }

  @override
  bool shouldRepaint(covariant _VaguesPainter oldDelegate) => false;
}

/// Bouton SOS rouge « SOS - Mayday », réservé à l'alerte (RG-SOS-01, D-225) ;
/// icône d'alerte sans le mot « SOS », déjà dans le libellé (D-241).
class SosButton extends StatelessWidget {
  const SosButton({super.key, required this.onPressed});
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) => _BoutonRouge(
    onPressed: onPressed,
    icon: Icons.crisis_alert,
    label: AppLocalizations.of(context).sosButton,
  );
}

/// Bouton rouge « PAN - Incident » de l'écran de navigation, à côté de
/// « SOS - Mayday » : saisie d'un incident ou d'une avarie (RG-JRN-11, D-225).
class PanButton extends StatelessWidget {
  const PanButton({super.key, required this.onPressed});
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) => _BoutonRouge(
    onPressed: onPressed,
    icon: Icons.report_problem_outlined,
    label: AppLocalizations.of(context).panButton,
  );
}

/// Bouton rouge (`#D94343`) des alertes ; le libellé se réduit pour tenir
/// quand deux boutons sont côte à côte.
class _BoutonRouge extends StatelessWidget {
  const _BoutonRouge({
    required this.onPressed,
    required this.icon,
    required this.label,
  });
  final VoidCallback? onPressed;
  final IconData icon;
  final String label;

  @override
  Widget build(BuildContext context) {
    // Vraie application : même taille que les autres boutons (D-325) ; la
    // démonstration, figée (D-144), garde 19.
    final theme = Theme.of(context);
    if (TaillePoliceBoutons.de(context) != null) {
      // Écran de navigation (D-339) : icône au-dessus du libellé, comme
      // « Note », pour lui laisser la largeur du bouton.
      return FilledButton(
        style: FilledButton.styleFrom(
          backgroundColor: theme.colorScheme.error,
          // Mode nuit : fond rouge, texte noir, rien de blanc (D-344).
          foregroundColor: estNuit(context) ? Colors.black : NlColors.white,
          minimumSize: const Size.fromHeight(72),
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 8),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(22),
          ),
        ),
        onPressed: onPressed,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 28),
            const SizedBox(height: 2),
            LibelleBouton(label),
          ],
        ),
      );
    }
    final reel =
        theme.filledButtonTheme.style?.textStyle?.resolve({})?.fontSize ==
        kTaillePoliceBouton;
    return FilledButton.icon(
      style: FilledButton.styleFrom(
        backgroundColor: theme.colorScheme.error,
        foregroundColor: NlColors.white,
        minimumSize: const Size.fromHeight(64),
        textStyle: theme.textTheme.labelLarge?.copyWith(
          fontSize: reel ? kTaillePoliceBouton : 19,
          fontWeight: FontWeight.w700,
          letterSpacing: .5,
        ),
      ),
      onPressed: onPressed,
      icon: Icon(icon, size: 28),
      label: FittedBox(fit: BoxFit.scaleDown, child: Text(label)),
    );
  }
}

/// Message d'erreur : texte noir sur fond blanc, liseré rouge, quel que soit
/// le thème (comme l'Application web).
class MessageErreur extends StatelessWidget {
  const MessageErreur(this.texte, {super.key});
  final String texte;

  @override
  Widget build(BuildContext context) => Container(
    width: double.infinity,
    padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
    decoration: BoxDecoration(
      color: NlColors.white,
      border: Border.all(color: NlColors.alert, width: 2),
      borderRadius: BorderRadius.circular(8),
    ),
    child: Text(texte, style: const TextStyle(color: Color(0xFF000000))),
  );
}

/// Carte d'erreur (refus, échec d'envoi) : noir sur fond blanc, liseré rouge.
class CarteErreur extends StatelessWidget {
  const CarteErreur({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final nuit = estNuit(context); // noir et rouge (D-344)
    final texte = nuit ? rougeNuit : const Color(0xFF000000);
    return Card(
      color: nuit ? Colors.black : NlColors.white,
      shape: RoundedRectangleBorder(
        side: const BorderSide(color: NlColors.alert, width: 2),
        borderRadius: BorderRadius.circular(12),
      ),
      child: ListTileTheme.merge(
        textColor: texte,
        child: DefaultTextStyle.merge(
          style: TextStyle(color: texte),
          child: child,
        ),
      ),
    );
  }
}

/// Version, build et commit de l'application (D-128, docs/09-versions.md),
/// fournis par le workflows « AppAndroidAPK » et « AppIphoneIPA » (`--dart-define=NAUTILINK_VERSION=…`,
/// `NAUTILINK_BUILD`, `NAUTILINK_COMMIT`) ; vides en construction locale.
const String buildVersion = String.fromEnvironment('NAUTILINK_VERSION');
const String buildNumber = String.fromEnvironment('NAUTILINK_BUILD');
const String buildCommit = String.fromEnvironment('NAUTILINK_COMMIT');

/// Exécution du workflow qui a construit l'application (`NAUTILINK_EXECUTION`),
/// lien du build du pied de page (RG-WEB-24) ; vide en construction locale.
const String buildExecution = String.fromEnvironment('NAUTILINK_EXECUTION');

/// Dépôt affiché dans le pied de page.
const String repositoryUrl = 'https://github.com/gmoulard/NautiLink';

/// Mention du sponsor : la SRT et son guidon.
class SponsorFooter extends StatelessWidget {
  const SponsorFooter({super.key});

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final theme = Theme.of(context);
    final dark = theme.brightness == Brightness.dark;
    return Container(
      width: double.infinity,
      // Fond de l'application, en thème clair comme en sombre (D-97).
      decoration: BoxDecoration(
        color: theme.scaffoldBackgroundColor,
        border: const Border(
          top: BorderSide(color: Color(0xFFF8D818), width: 3),
        ),
      ),
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Image.asset(
            'assets/sponsor-srt.png',
            height: 30,
            semanticLabel: l.sponsorLogoLabel,
          ),
          const SizedBox(width: 10),
          Flexible(
            child: Text(
              l.sponsorText,
              style: TextStyle(
                color: dark ? NlColors.inkDark : const Color(0xFF1E3296),
                fontWeight: FontWeight.w700,
              ),
            ),
          ),
          const SizedBox(width: 10),
          // TODO-3.13 : petit lien vers le site de présentation.
          InkWell(
            onTap: () => launchUrl(
              Uri.parse(siteUrl),
              mode: LaunchMode.externalApplication,
            ),
            child: Padding(
              padding: const EdgeInsets.only(top: 2),
              child: Text(
                l.footerSiteLink,
                style: theme.textTheme.bodySmall?.copyWith(
                  decoration: TextDecoration.underline,
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Bandeau rappelant que tout est simulé.
class DemoBanner extends StatelessWidget {
  const DemoBanner({super.key});

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      color: NlColors.beta,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 6),
      child: Text(
        AppLocalizations.of(context).demoBanner,
        style: const TextStyle(
          color: NlColors.betaFg,
          fontWeight: FontWeight.w600,
          fontSize: 13,
        ),
        textAlign: TextAlign.center,
      ),
    );
  }
}

/// Cadre de tous les écrans (`MaterialApp.builder`). Dans la démonstration
/// (figée, D-144), le pied de page [BuildFooterLine] reste fixé en bas de
/// l'écran (D-128) ; dans la vraie application, il est intégré à la fin de
/// chaque page, après les boutons, avec le lien vers le mémo sécurité en mer
/// (`PiedDePage`, D-166).
/// Fond d'eau derrière tous les écrans de la vraie application
/// (`assets/canette-mer.jpg`, copie réduite de docs/assets/canetteMer.png,
/// choisi par l'utilisateur le 2026-11-30) ; les pages le laissent voir par
/// leur fond translucide ([nlTheme]).
/// Opacité du fond des pages de la vraie application sur l'image de fond
/// (D-240).
const kVoilePages = .95;

class FondEau extends StatelessWidget {
  const FondEau({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final fond = context
        .getInheritedWidgetOfExactType<DepotScope>()
        ?.notifier
        ?.fondEcran;
    // Écrans au-dessus de la barre de navigation du téléphone (D-240) : le
    // contenu ne passe plus dessous ; la barre garde le fond des pages.
    final bas = MediaQuery.paddingOf(context).bottom;
    final horsBarre = Column(
      children: [
        Expanded(
          child: MediaQuery.removePadding(
            context: context,
            removeBottom: true,
            child: child,
          ),
        ),
        SizedBox(
          key: const Key('marge-barre-telephone'),
          height: bas,
          width: double.infinity,
          child: ColoredBox(color: Theme.of(context).scaffoldBackgroundColor),
        ),
      ],
    );
    Widget cadre(Uint8List? perso) => DecoratedBox(
      key: Key(perso == null ? 'fond-defaut' : 'fond-perso'),
      decoration: BoxDecoration(
        // Fond d'écran personnel (RG-PRM-08) : bleu clair sous l'image.
        color: perso == null ? const Color(0xFF2272B6) : NlColors.fondPerso,
        // À la largeur de l'écran, depuis le haut : le ciel et le voilier
        // derrière le bandeau, la mer derrière les pages.
        image: DecorationImage(
          image: imageDeFond(perso),
          fit: BoxFit.fitWidth,
          alignment: Alignment.topCenter,
        ),
      ),
      child: horsBarre,
    );
    if (fond == null) return cadre(null);
    return ValueListenableBuilder<Uint8List?>(
      valueListenable: fond,
      builder: (_, perso, _) => cadre(perso),
    );
  }
}

/// Image de fond : celle du compte (RG-PRM-08), sinon l'image par défaut.
ImageProvider imageDeFond(Uint8List? perso) => perso == null
    ? const AssetImage('assets/canette-mer.jpg')
    : MemoryImage(perso);

class AppFrame extends StatelessWidget {
  const AppFrame({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    if (DepotScope.reel(context)) return FondEau(child: child);
    final theme = Theme.of(context);
    return Column(
      children: [
        Expanded(
          // Le pied de page prend la marge du bas (barre de gestes) à sa charge.
          child: MediaQuery.removePadding(
            context: context,
            removeBottom: true,
            child: child,
          ),
        ),
        Material(
          color: theme.scaffoldBackgroundColor,
          child: SafeArea(
            top: false,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
              child: BuildFooterLine(
                style: theme.textTheme.bodySmall?.copyWith(fontSize: 11),
              ),
            ),
          ),
        ),
      ],
    );
  }
}

/// « Tous droits réservés · NautiLink · Version bêta · V0.0.1 · build 12 ·
/// commit 93b0f97 » ; « NautiLink » ouvre le site vitrine (D-149, D-178). La démonstration,
/// figée (D-144), garde l'adresse du dépôt (D-128).
class BuildFooterLine extends StatelessWidget {
  const BuildFooterLine({super.key, this.style, this.beta});

  final TextStyle? style;

  /// Vraie application : lien « Version bêta », vers l'avertissement, qui
  /// remplace le bandeau bêta (D-178, RG-CPT-07).
  final VoidCallback? beta;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final linkStyle = (style ?? const TextStyle()).copyWith(
      decoration: TextDecoration.underline,
    );
    final build = buildVersion.isEmpty
        ? l.buildLocal
        : l.buildInfo(
            buildVersion,
            buildNumber,
            buildCommit.length > 7 ? buildCommit.substring(0, 7) : buildCommit,
          );
    final reel = DepotScope.reel(context);
    return Wrap(
      alignment: WrapAlignment.center,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Text('${l.rightsReserved} · ', style: style),
        InkWell(
          key: const Key('footer-site'),
          onTap: () => launchUrl(
            Uri.parse(reel ? siteUrl : repositoryUrl),
            mode: LaunchMode.externalApplication,
          ),
          child: Text(reel ? l.appTitle : repositoryUrl, style: linkStyle),
        ),
        if (beta != null) ...[
          Text(' · ', style: style),
          InkWell(
            key: const Key('footer-beta'),
            onTap: beta,
            child: Text(l.betaBanner, style: linkStyle),
          ),
        ],
        Text(' · $build', style: style),
      ],
    );
  }
}
