import 'dart:async';
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/cap_boussole.dart';
import '../reel/filtre_vitesse.dart';
import '../reel/journal_gps.dart';
import '../reel/unite_vitesse.dart';
import '../theme.dart';
import 'mode_nuit.dart';

/// Limites des allures de « Polaire en direct » (RG-NAV-71), en degrés
/// depuis l'étrave, marquées par un petit trait sur la couronne de la rose
/// (RG-NAV-74).
const limitesAlluresRose = [45.0, 60.0, 90.0, 110.0, 140.0, 160.0];

/// Couronne de la rose : rien de 0 à [debutCouronne] de chaque côté de
/// l'étrave, vert ou rouge jusqu'à [debutArriere], blanc au-delà.
const debutCouronne = 40.0;
const debutArriere = 160.0;

/// Allure du moment d'après l'angle, de 0° à 180°, entre la direction d'où
/// vient le vent et le cap (RG-NAV-74) ; secteurs de RG-NAV-71.
String nomAllure(AppLocalizations l, double angle) {
  final a = angle.abs();
  if (a < 30) return l.allureHeadToWind;
  if (a < 45) return l.allureCloseHauled;
  if (a < 60) return l.allureCloseReach;
  if (a < 110) return l.allureBeamReach;
  if (a < 140) return l.allureBroadReach;
  if (a < 160) return l.allureDeepReach;
  return l.allureRunning;
}

/// Angle, de −180° à 180°, de la direction d'où vient le vent [vent] par
/// rapport au cap [cap] : positif à tribord, négatif à bâbord.
double angleDuVent(double vent, double cap) {
  final d = ((vent - cap) % 360 + 360) % 360;
  return d > 180 ? d - 360 : d;
}

/// Instrument « Rose » de « Instruments » (RG-NAV-74) : rose des vents cap en
/// haut, voilier au centre, cap en haut sous le repère rouge, vitesse en très
/// gros dans la coque, allure du moment ; couronne des allures fixe par
/// rapport au bateau ; graduations, degrés, lettres et flèche du vent prévu
/// tournent avec le cap. Sans cap, la rose garde sa dernière orientation.
class InstrumentRose extends StatefulWidget {
  const InstrumentRose({
    super.key,
    required this.positions,
    this.mesures,
    this.unite = UniteVitesse.noeuds,
    this.ventRecu,
    this.journal,
    this.orientationGardee,
    this.boussole,
  });

  /// Cap à la boussole (RG-NAV-90) ; vide : réglage désactivé.
  final CapBoussole? boussole;

  final SourcePosition positions;

  /// Orientation gardée entre la rose et sa pleine page : lue à l'ouverture,
  /// tenue à jour ensuite.
  final ValueNotifier<double>? orientationGardee;

  /// Mesures du GPS partagées avec l'autre partie de « Rose & courbes »
  /// (un seul abonnement au GPS) ; vide : celles de [positions].
  final Stream<MesureVitesse>? mesures;
  final UniteVitesse unite;

  /// Dernier vent reçu pour la navigation (`dernierVent`, RG-NAV-56).
  final Map<String, Object?>? Function()? ventRecu;

  /// Mesures du GPS de la navigation (RG-NAV-67), pour reprendre le
  /// lissage là où il en est.
  final List<MesureVitesse> Function()? journal;

  @override
  State<InstrumentRose> createState() => _InstrumentRoseState();
}

class _InstrumentRoseState extends State<InstrumentRose> {
  final _filtre = FiltreVitesseRoute();
  StreamSubscription<MesureVitesse>? _abonnement;
  Timer? _horloge;

  /// Dernier cap connu : orientation gardée à l'arrêt (nord en haut tant
  /// qu'aucun cap n'a été connu).
  late double _orientation = widget.orientationGardee?.value ?? 0;

  /// Un cap a déjà été connu : l'allure se calcule avec la dernière
  /// orientation quand le bateau s'arrête.
  bool _capConnu = false;

  void _changerNuit() => setState(() {});

  @override
  void initState() {
    super.initState();
    modeNuit.addListener(_changerNuit);
    widget.boussole?.addListener(_changerNuit);
    final journal = widget.journal?.call() ?? const <MesureVitesse>[];
    rejouerMesures(
      journal,
      DateTime.now(),
      depuis: DateTime.now().subtract(const Duration(minutes: 2)),
      ajouter: _filtre.ajouter,
      chaqueSeconde: (_) {},
    );
    _abonnement = (widget.mesures ?? widget.positions.mesuresVitesse()).listen(
      (m) => setState(() => _filtre.ajouter(m)),
    );
    _horloge = Timer.periodic(
      const Duration(seconds: 1),
      (_) => setState(() {}),
    );
  }

  @override
  void dispose() {
    modeNuit.removeListener(_changerNuit);
    widget.boussole?.removeListener(_changerNuit);
    _horloge?.cancel();
    unawaited(_abonnement?.cancel());
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final nuit = modeNuit.value;
    final valeur = _filtre.valeurA(DateTime.now());
    final maintenant = DateTime.now();
    final choisi = widget.boussole?.choisir(
      maintenant,
      valeur.vitesseNoeuds,
      valeur.routeDegres,
    );
    final cap = choisi == null ? valeur.routeDegres : choisi.degres;
    final mention = switch (choisi?.mention) {
      MentionCap.compas => l.compassMention,
      MentionCap.nonRecale => l.compassNotAligned,
      _ => null,
    };
    if (cap != null) {
      _orientation = cap;
      widget.orientationGardee?.value = cap;
      _capConnu = true;
    }
    final recu = widget.ventRecu?.call();
    final vent = (recu?['directionDegres'] as num?)?.toDouble();
    // Force et rafales en nœuds, aux coins hauts (RG-NAV-74).
    String noeuds(String cle) {
      final n = (recu?[cle] as num?)?.round();
      return '${n ?? '—'} ${l.knotsUnit}';
    }

    final forceVent = noeuds('vitesseNoeuds');
    final rafales = noeuds('rafalesNoeuds');
    final francais = !l.localeName.startsWith('en');
    // Nord, est, sud, ouest dans la langue (parmi les 16 points).
    final points = l.compassPoints.split(',');
    final v = valeur.vitesseNoeuds;
    var vitesse = '—';
    if (v != null) {
      final t = widget.unite.depuisNoeuds(v).toStringAsFixed(1);
      vitesse = francais ? t.replaceAll('.', ',') : t;
    }
    final texteCap = cap == null
        ? '—'
        : (cap.round() % 360).toString().padLeft(3, '0');
    final allure = vent == null || !_capConnu
        ? null
        : nomAllure(l, angleDuVent(vent, cap ?? _orientation));
    final texte = nuit ? rougeNuit : Theme.of(context).colorScheme.onSurface;
    final unite = widget.unite.nom(l.knotsUnit);
    return Semantics(
      label:
          '${l.curvesHeading} $texteCap'
          '${mention == null ? '' : ' $mention'}, ${l.speedLabel} $vitesse $unite'
          '${allure == null ? '' : ', $allure'}'
          ', ${l.wind} $forceVent, ${l.gust} $rafales',
      child: Center(
        child: Padding(
          padding: const EdgeInsets.all(2),
          child: AspectRatio(
            aspectRatio: 1,
            child: CustomPaint(
              key: const Key('rose'),
              painter: PeintreRose(
                orientation: _orientation,
                lettres: [for (var i = 0; i < 16; i += 4) points[i]],
                cap: texteCap,
                mention: mention,
                vitesse: vitesse,
                unite: unite,
                allure: allure,
                ventDegres: vent,
                coinVent: '${l.wind}\n$forceVent',
                coinRafale: '${l.gust}\n$rafales',
                nuit: nuit,
                texte: texte,
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Dessin de la rose (RG-NAV-74), d'après une maquette de 360 points de
/// côté : cercle de 174 de rayon, lettres et degrés à 134, couronne à 98.
class PeintreRose extends CustomPainter {
  PeintreRose({
    required this.orientation,
    required this.lettres,
    required this.cap,
    this.mention,
    required this.vitesse,
    required this.unite,
    required this.allure,
    required this.ventDegres,
    required this.coinVent,
    required this.coinRafale,
    required this.nuit,
    required this.texte,
  });

  /// Cap en degrés qui oriente la rose (le dernier connu).
  final double orientation;

  /// Lettres du nord, de l'est, du sud et de l'ouest.
  final List<String> lettres;

  /// Textes du cap (« 045 » ou « — »), de la vitesse et de son unité.
  final String cap;

  /// « Compas » ou « Compas non recalé » sous le cap (RG-NAV-90) ; vide
  /// avec la route du GPS.
  final String? mention;
  final String vitesse;
  final String unite;

  /// Nom de l'allure du moment ; vide sans vent ou sans cap.
  final String? allure;

  /// Direction d'où vient le vent prévu, en degrés vrais ; vide : pas de
  /// flèche.
  final double? ventDegres;

  /// « Vent » et « Rafale » avec leur force, sur deux lignes, en haut à
  /// gauche et à droite, hors du cercle.
  final String coinVent, coinRafale;
  final bool nuit;

  /// Couleur des écritures : celle du texte de l'écran, rouge la nuit.
  final Color texte;

  static const _vert = Color(0xFF2E9E44);
  static const _bleuVent = Color(0xFF1A73E8);

  @override
  void paint(Canvas canvas, Size size) {
    final centre = size.center(Offset.zero);
    // Marges réduites : la rose occupe presque tout le carré (RG-NAV-74).
    final k = size.shortestSide / 352;
    Offset point(double degres, double rayon) {
      final a = degres * pi / 180;
      return centre + Offset(sin(a), -cos(a)) * rayon * k;
    }

    final rouge = nuit ? rougeNuit : NlColors.alert;
    // Bord turquoise, sans disque de fond.
    canvas.drawCircle(
      centre,
      174 * k,
      Paint()
        ..color = nuit ? rougeNuit : NlColors.turquoise
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2 * k,
    );

    // Couronne des allures, fixe par rapport au bateau.
    void arc(
      double de,
      double a,
      Color couleur,
      double epaisseur, {
      double rayon = 98,
      bool pointille = false,
    }) {
      final r = Rect.fromCircle(center: centre, radius: rayon * k);
      final pinceau = Paint()
        ..color = couleur
        ..style = PaintingStyle.stroke
        ..strokeWidth = epaisseur * k;
      final debut = (de - 90) * pi / 180, balayage = (a - de) * pi / 180;
      if (!pointille) {
        canvas.drawArc(r, debut, balayage, false, pinceau);
        return;
      }
      const pas = 4.0; // degrés : trait de 1,5° tous les 4°
      for (var d = de; d < a; d += pas) {
        canvas.drawArc(
          r,
          (d - 90) * pi / 180,
          min(1.5, a - d) * pi / 180,
          false,
          pinceau,
        );
      }
    }

    if (nuit) {
      arc(
        360 - debutArriere,
        360 - debutCouronne,
        rougeNuit.withValues(alpha: 0.85),
        10,
      );
      for (final r in [93.5, 102.5]) {
        arc(debutCouronne, debutArriere, rougeNuit, 1.5, rayon: r);
      }
      arc(debutArriere, 360 - debutArriere, rougeNuit, 3, pointille: true);
    } else {
      arc(debutCouronne, debutArriere, _vert, 10);
      arc(360 - debutArriere, 360 - debutCouronne, NlColors.alert, 10);
      arc(debutArriere, 360 - debutArriere, const Color(0xFFB3B3B3), 12);
      arc(debutArriere + 0.4, 360 - debutArriere - 0.4, Colors.white, 9);
    }
    final trait = Paint()..strokeWidth = 2 * k;
    for (final a in limitesAlluresRose) {
      trait.color = nuit ? rougeNuit : Colors.black;
      canvas.drawLine(point(a, 91), point(a, 105), trait);
      trait.color = Colors.black;
      canvas.drawLine(point(-a, 91), point(-a, 105), trait);
    }

    // Graduations, qui tournent avec le cap.
    final grad = Paint()..color = texte.withValues(alpha: nuit ? 0.8 : 1);
    for (var d = 0; d < 360; d += 10) {
      final long = d % 30 == 0;
      grad.strokeWidth = (long ? 2 : 1) * k;
      canvas.drawLine(
        point(d - orientation, 172),
        point(d - orientation, long ? 154 : 164),
        grad,
      );
    }
    final poids = nuit ? FontWeight.w300 : FontWeight.w500;
    void ecrire(
      String t,
      Offset centreTexte,
      double taille, {
      FontWeight? graisse,
      Color? couleur,
      double? largeurMax,
    }) {
      var tp = _texte(
        t,
        taille * k,
        graisse ?? FontWeight.w400,
        couleur ?? texte,
      );
      final lm = largeurMax == null ? null : largeurMax * k;
      if (lm != null && tp.width > lm) {
        tp = _texte(
          t,
          taille * k * lm / tp.width,
          graisse ?? FontWeight.w400,
          couleur ?? texte,
        );
      }
      tp.paint(canvas, centreTexte - Offset(tp.width / 2, tp.height / 2));
    }

    // Lettres (à la place de 0, 90, 180 et 270) et degrés dans le cercle,
    // qui tournent avec le cap ; rien sous le cap écrit en haut.
    for (var d = 0; d < 360; d += 30) {
      final rel = d - orientation;
      if (sousLeCap(rel)) continue;
      if (d % 90 == 0) {
        ecrire(
          lettres[d ~/ 90],
          point(rel, 134),
          24,
          graisse: nuit ? FontWeight.w300 : FontWeight.w700,
        );
      } else {
        ecrire('$d', point(rel, 134), 14);
      }
    }

    for (final (bloc, droite) in [(coinVent, false), (coinRafale, true)]) {
      final t = TextPainter(
        text: TextSpan(
          text: bloc,
          style: TextStyle(
            color: texte,
            fontSize: 17 * k,
            fontWeight: nuit ? FontWeight.w300 : FontWeight.w700,
            height: 1.15,
          ),
        ),
        textAlign: droite ? TextAlign.right : TextAlign.left,
        textDirection: TextDirection.ltr,
      )..layout();
      final x = droite
          ? size.width / 2 + 175 * k - t.width
          : size.width / 2 - 175 * k;
      t.paint(canvas, Offset(x, size.height / 2 - 175 * k));
    }

    // Flèche du vent sur la couronne, qui tourne avec le cap.
    final vent = ventDegres;
    if (vent != null) {
      final rel = vent - orientation;
      final a = rel * pi / 180;
      final dir = Offset(sin(a), -cos(a));
      final cote = Offset(cos(a), sin(a));
      final couleur = nuit ? rougeNuit : _bleuVent;
      canvas.drawLine(
        point(rel, 128),
        point(rel, 114),
        Paint()
          ..color = couleur
          ..strokeWidth = 7 * k,
      );
      final pointe = centre + dir * 96 * k, base = centre + dir * 116 * k;
      canvas.drawPath(
        Path()
          ..moveTo(pointe.dx, pointe.dy)
          ..lineTo((base + cote * 12 * k).dx, (base + cote * 12 * k).dy)
          ..lineTo((base - cote * 12 * k).dx, (base - cote * 12 * k).dy)
          ..close(),
        Paint()..color = couleur,
      );
    }

    // Repère rouge fixe, base sur le cercle et pointe vers le centre, et cap
    // dessous, par-dessus le reste.
    canvas.drawPath(
      Path()
        ..moveTo(centre.dx, centre.dy - 153 * k)
        ..lineTo(centre.dx + 10 * k, centre.dy - 170 * k)
        ..lineTo(centre.dx - 10 * k, centre.dy - 170 * k)
        ..close(),
      Paint()..color = rouge,
    );
    ecrire(cap, centre + Offset(0, -124 * k), 46, graisse: poids);

    // Voilier vu de dessus, étrave en haut.
    Offset p(double x, double y) => centre + Offset(x * k, y * k);
    final a0 = p(0, -92);
    final coque = Path()
      ..moveTo(a0.dx, a0.dy)
      ..cubicTo(
        p(42, -66).dx,
        p(42, -66).dy,
        p(56, -30).dx,
        p(56, -30).dy,
        p(54, 6).dx,
        p(54, 6).dy,
      )
      ..lineTo(p(48, 70).dx, p(48, 70).dy)
      ..cubicTo(
        p(38, 90).dx,
        p(38, 90).dy,
        p(-38, 90).dx,
        p(-38, 90).dy,
        p(-48, 70).dx,
        p(-48, 70).dy,
      )
      ..lineTo(p(-54, 6).dx, p(-54, 6).dy)
      ..cubicTo(
        p(-56, -30).dx,
        p(-56, -30).dy,
        p(-42, -66).dx,
        p(-42, -66).dy,
        a0.dx,
        a0.dy,
      )
      ..close();
    canvas.drawPath(
      coque,
      Paint()
        ..color = (nuit ? rougeNuit : NlColors.turquoise).withValues(
          alpha: nuit ? 0.16 : 0.18,
        ),
    );
    canvas.drawPath(
      coque,
      Paint()
        ..color = nuit ? rougeNuit : NlColors.button
        ..style = PaintingStyle.stroke
        ..strokeJoin = StrokeJoin.round
        ..strokeWidth = (nuit ? 3 : 3.5) * k,
    );
    canvas.drawCircle(
      p(0, -62),
      5 * k,
      Paint()..color = nuit ? rougeNuit : NlColors.button,
    );
    // Mention de la boussole sous le cap, par-dessus la coque (RG-NAV-90).
    final m = mention;
    if (m != null) {
      final t = _texte(
        m,
        13 * k,
        nuit ? FontWeight.w400 : FontWeight.w700,
        nuit ? rougeNuit : const Color(0xFF8A5200),
      );
      final r = RRect.fromRectAndRadius(
        Rect.fromCenter(
          center: p(0, -90),
          width: t.width + 14 * k,
          height: 20 * k,
        ),
        Radius.circular(10 * k),
      );
      canvas.drawRRect(
        r,
        Paint()..color = nuit ? Colors.black : const Color(0xFFFFF3D6),
      );
      canvas.drawRRect(
        r,
        Paint()
          ..color = nuit ? rougeNuit : const Color(0xFFB26A00)
          ..style = PaintingStyle.stroke
          ..strokeWidth = k,
      );
      t.paint(canvas, p(0, -90) - Offset(t.width / 2, t.height / 2));
    }

    // Toujours une allure : « — » sans vent prévu ni cap connu.
    ecrire(allure ?? '—', p(0, -40), 16, graisse: poids, largeurMax: 96);
    ecrire(vitesse, p(0, 12), 92, graisse: poids, largeurMax: 100);
    ecrire(unite, p(0, 64), 15, largeurMax: 80);
  }

  /// Vrai quand un degré ou une lettre à l'angle [rel] du haut tomberait
  /// sous le cap écrit en haut de la rose.
  static bool sousLeCap(double rel) {
    final a = (rel % 360 + 360) % 360;
    return a < 22 || a > 338;
  }

  static TextPainter _texte(
    String t,
    double taille,
    FontWeight graisse,
    Color couleur,
  ) => TextPainter(
    text: TextSpan(
      text: t,
      style: TextStyle(
        color: couleur,
        fontSize: taille,
        fontWeight: graisse,
        fontFeatures: const [FontFeature.tabularFigures()],
        height: 1,
      ),
    ),
    textDirection: TextDirection.ltr,
  )..layout();

  @override
  bool shouldRepaint(PeintreRose o) =>
      o.orientation != orientation ||
      !listEquals(o.lettres, lettres) ||
      o.cap != cap ||
      o.mention != mention ||
      o.vitesse != vitesse ||
      o.unite != unite ||
      o.allure != allure ||
      o.ventDegres != ventDegres ||
      o.coinVent != coinVent ||
      o.coinRafale != coinRafale ||
      o.nuit != nuit ||
      o.texte != texte;
}
