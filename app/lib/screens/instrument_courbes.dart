import 'dart:async';
import 'dart:math';

import 'package:flutter/material.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/filtre_vitesse.dart';
import '../reel/journal_gps.dart';
import '../reel/unite_vitesse.dart';
import '../theme.dart' show rougeNuit;
import 'mode_nuit.dart';
import 'vitesse_cap_dessins.dart';

/// Courbe choisie dans « Courbes » (« Cap » si vrai), gardée tant que
/// l'application reste ouverte (RG-NAV-75).
bool courbeCapChoisie = false;

/// Vue de départ de « Courbes » (RG-NAV-75) : 2 heures de vitesse, 10
/// minutes de cap, jusqu'au moment présent.
const dureeDepartVitesse = Duration(hours: 2);
const dureeDepartCap = Duration(minutes: 10);
const dureeMinCourbes = Duration(minutes: 1);

/// Vue d'une courbe : fin (vide : le moment présent, la vue avance avec
/// lui), durée, et échelle choisie au doigt (vide : échelle d'office).
class VueCourbe {
  VueCourbe(this.duree);
  DateTime? fin;
  Duration duree;
  double? bas;
  double? haut;
}

/// Instrument « Courbes » de « Instruments » (RG-NAV-75,
/// D-20dec26-17:58-54) : vitesse ou cap lissés « Réactif » sur toute la
/// navigation, sans perte (la plus haute et la plus basse des mesures de
/// chaque point de l'écran) ; un doigt déplace la vue, deux doigts changent
/// la durée (à l'horizontale) ou l'écartement de l'échelle (à la verticale),
/// double toucher : vue de départ, toucher simple : pleine page ;
/// « Direct » ramène au moment présent.
class InstrumentCourbes extends StatefulWidget {
  const InstrumentCourbes({
    super.key,
    required this.positions,
    this.mesures,
    this.unite = UniteVitesse.noeuds,
    this.journal,
    this.onToucher,
  });

  final SourcePosition positions;

  /// Mesures du GPS partagées avec l'autre partie de « Rose & courbes »
  /// (un seul abonnement au GPS) ; vide : celles de [positions].
  final Stream<MesureVitesse>? mesures;
  final UniteVitesse unite;

  /// Mesures du GPS de la navigation en cours (RG-NAV-67) : les courbes
  /// partent de son début ; vide : de l'ouverture de l'écran.
  final List<MesureVitesse> Function()? journal;

  /// Toucher simple : mettre le graphe en pleine page, ou la quitter
  /// (RG-NAV-75).
  final VoidCallback? onToucher;

  @override
  State<InstrumentCourbes> createState() => _InstrumentCourbesState();
}

class _InstrumentCourbesState extends State<InstrumentCourbes> {
  final _filtre = FiltreVitesseRoute();
  StreamSubscription<MesureVitesse>? _abonnement;
  Timer? _horloge;

  /// Vitesses en nœuds et routes déroulées (continues en passant par le
  /// nord), une par seconde, depuis le début.
  final _vitesses = <(DateTime, double)>[];
  final _routes = <(DateTime, double)>[];
  late DateTime _debut;
  MesureVitesse? _gps;

  /// Dernière mesure reçue, retenue ou non : incertitudes affichées.
  MesureVitesse? _recue;

  final _vues = {
    false: VueCourbe(dureeDepartVitesse),
    true: VueCourbe(dureeDepartCap),
  };

  /// Doigts posés sur le graphe et zone du tracé, pour les réglages.
  final _doigts = <int, Offset>{};
  Rect _zone = Rect.zero;

  void _changerNuit() => setState(() {});

  @override
  void initState() {
    super.initState();
    modeNuit.addListener(_changerNuit);
    final journal = widget.journal?.call() ?? const <MesureVitesse>[];
    final maintenant = DateTime.now();
    _debut = journal.isEmpty ? maintenant : journal.first.heure;
    rejouerMesures(
      journal,
      maintenant,
      ajouter: (m) {
        if (m.metresParSeconde >= 0) _gps = m;
        _recue = m;
        _filtre.ajouter(m);
      },
      chaqueSeconde: _ajouter,
    );
    _abonnement = (widget.mesures ?? widget.positions.mesuresVitesse()).listen((
      m,
    ) {
      if (m.metresParSeconde >= 0 &&
          (_gps == null || m.heure.isAfter(_gps!.heure))) {
        _gps = m;
      }
      if (_recue == null || m.heure.isAfter(_recue!.heure)) _recue = m;
      _filtre.ajouter(m);
    });
    _horloge = Timer.periodic(const Duration(seconds: 1), (_) {
      setState(() => _ajouter(DateTime.now()));
    });
  }

  void _ajouter(DateTime t) {
    final v = _filtre.valeurA(t);
    if (v.vitesseNoeuds case final n?) _vitesses.add((t, n));
    if (v.routeDegres case final r?) {
      if (_routes.isEmpty) {
        _routes.add((t, r));
      } else {
        final avant = _routes.last.$2;
        final ecart = ((r - avant) % 360 + 540) % 360 - 180;
        _routes.add((t, avant + ecart));
      }
    }
  }

  @override
  void dispose() {
    modeNuit.removeListener(_changerNuit);
    _horloge?.cancel();
    unawaited(_abonnement?.cancel());
    super.dispose();
  }

  bool get _cap => courbeCapChoisie;
  VueCourbe get _vue => _vues[_cap]!;
  List<(DateTime, double)> get _serie => _cap ? _routes : _vitesses;

  /// Valeur affichée : nœuds convertis dans l'unité choisie, ou degrés.
  double _affichee(double v) => _cap ? v : widget.unite.depuisNoeuds(v);

  Duration _total(DateTime maintenant) {
    final d = maintenant.difference(_debut);
    return d < dureeMinCourbes ? dureeMinCourbes : d;
  }

  /// Début et fin de la vue, durée bornée par la navigation.
  (DateTime, DateTime) _fenetre(DateTime maintenant) {
    final v = _vue;
    final total = _total(maintenant);
    if (v.duree > total) v.duree = total;
    if (v.duree < dureeMinCourbes) v.duree = dureeMinCourbes;
    var fin = v.fin ?? maintenant;
    if (fin.isAfter(maintenant)) fin = maintenant;
    final minFin = _debut.add(v.duree);
    if (fin.isBefore(minFin)) {
      fin = minFin.isAfter(maintenant) ? maintenant : minFin;
    }
    return (fin.subtract(v.duree), fin);
  }

  /// Échelle d'office : de 0 au-dessus de la plus grande vitesse affichée,
  /// ou autour des routes affichées ; sinon celle choisie au doigt.
  (double, double) _echelle(DateTime debut, DateTime fin) {
    final v = _vue;
    if (v.bas != null && v.haut != null) return (v.bas!, v.haut!);
    var mini = double.infinity, maxi = -double.infinity;
    for (final (t, x) in _serie) {
      if (t.isBefore(debut) || t.isAfter(fin)) continue;
      final a = _affichee(x);
      mini = min(mini, a);
      maxi = max(maxi, a);
    }
    if (!_cap) {
      final haut = maxi.isFinite ? max(1.0, maxi * 1.15) : 8.0;
      return (0, haut);
    }
    if (!mini.isFinite) {
      final dernier = _routes.isEmpty ? 0.0 : _routes.last.$2;
      return (dernier - 15, dernier + 15);
    }
    final milieu = (mini + maxi) / 2;
    final demi = max(10.0, (maxi - mini) / 2 + 5);
    return (milieu - demi, milieu + demi);
  }

  void _poser(PointerDownEvent e) => _doigts[e.pointer] = e.localPosition;
  void _lever(PointerEvent e) => _doigts.remove(e.pointer);

  void _bouger(PointerMoveEvent e) {
    if (!_doigts.containsKey(e.pointer) || _zone.isEmpty) return;
    final avant = _doigts.values.toList();
    _doigts[e.pointer] = e.localPosition;
    final apres = _doigts.values.toList();
    final maintenant = DateTime.now();
    final (debut, fin) = _fenetre(maintenant);
    final (bas, haut) = _echelle(debut, fin);
    final v = _vue;
    setState(() {
      if (apres.length == 1) {
        final d = apres[0] - avant[0];
        // Un seul sens à la fois : le temps, ou l'échelle.
        if (d.dx.abs() * 2 >= d.dy.abs()) {
          var nouvelleFin = fin.add(v.duree * (-d.dx / _zone.width));
          final minFin = _debut.add(v.duree);
          if (nouvelleFin.isBefore(minFin)) nouvelleFin = minFin;
          v.fin = nouvelleFin.isBefore(maintenant) ? nouvelleFin : null;
        } else {
          final ecart = d.dy / _zone.height * (haut - bas);
          var b = bas + ecart, h = haut + ecart;
          if (!_cap && b < 0) {
            h -= b;
            b = 0;
          }
          v.bas = b;
          v.haut = h;
        }
      } else if (apres.length == 2 && avant.length == 2) {
        final ax = (avant[0].dx - avant[1].dx).abs();
        final bx = (apres[0].dx - apres[1].dx).abs();
        final ay = (avant[0].dy - avant[1].dy).abs();
        final by = (apres[0].dy - apres[1].dy).abs();
        if (ax > 30 && bx > 30) {
          final total = _total(maintenant);
          var duree = v.duree * (ax / bx);
          if (duree > total) duree = total;
          if (duree < dureeMinCourbes) duree = dureeMinCourbes;
          v.duree = duree;
        }
        if (ay > 30 && by > 30) {
          final milieu = (bas + haut) / 2;
          var demi = (haut - bas) / 2 * (ay / by);
          if (demi < 0.05) demi = 0.05;
          var b = milieu - demi, h = milieu + demi;
          if (!_cap && b < 0) {
            h -= b;
            b = 0;
          }
          v.bas = b;
          v.haut = h;
        }
      }
    });
  }

  void _depart() => setState(() {
    final v = _vue;
    v.fin = null;
    v.duree = _cap ? dureeDepartCap : dureeDepartVitesse;
    v.bas = null;
    v.haut = null;
  });

  void _choisir(bool cap) => setState(() => courbeCapChoisie = cap);

  String _duree(AppLocalizations l, Duration d) {
    final francais = !l.localeName.startsWith('en');
    if (d.inMinutes >= 60) {
      final h = (d.inMinutes / 6).round() / 10;
      var t = h == h.roundToDouble() ? '${h.round()}' : '$h';
      if (francais) t = t.replaceAll('.', ',');
      return '$t h';
    }
    return '${max(1, (d.inSeconds / 60).round())} min';
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final nuit = modeNuit.value;
    final texte = nuit ? rougeNuit : Theme.of(context).colorScheme.onSurface;
    final couleurs = nuit
        ? CouleursVitesseCap.nuit(rougeNuit)
        : CouleursVitesseCap.jour(texte);
    final maintenant = DateTime.now();
    final (debut, fin) = _fenetre(maintenant);
    final (bas, haut) = _echelle(debut, fin);
    final direct = _vue.fin == null;
    final francais = !l.localeName.startsWith('en');
    final valeur = _filtre.valeurA(maintenant);
    var gps = _gps;
    if (gps != null &&
        maintenant.difference(gps.heure) > FiltreVitesseRoute.delaiPeremption) {
      gps = null;
    }
    double? filtree, brute;
    if (_cap) {
      filtree = valeur.routeDegres;
      if (gps != null && gps.degres >= 0) brute = gps.degres % 360;
    } else {
      final n = valeur.vitesseNoeuds;
      filtree = n == null ? null : widget.unite.depuisNoeuds(n);
      if (gps != null) {
        brute = widget.unite.depuisNoeuds(gps.metresParSeconde * 3600 / 1852);
      }
    }
    String ecrit(double? x) {
      if (x == null) return '—';
      if (_cap) {
        return ((x.round() % 360 + 360) % 360).toString().padLeft(3, '0');
      }
      final t = x.toStringAsFixed(1);
      return francais ? t.replaceAll('.', ',') : t;
    }

    // Barres au bord droit, à la hauteur de la courbe déroulée.
    double? surCourbe(double? x) {
      if (x == null || !_cap || _routes.isEmpty) return x;
      final dernier = _routes.last.$2;
      return dernier + ((x - dernier) % 360 + 540) % 360 - 180;
    }

    // Diagnostic (RG-NAV-75) : la dernière mesure reçue, même écartée, et
    // la source de la valeur filtrée affichée.
    var recue = _recue;
    if (recue != null &&
        maintenant.difference(recue.heure) >
            FiltreVitesseRoute.delaiPeremption) {
      recue = null;
    }
    String incertitude(double? x, int decimales) {
      if (x == null) return '—';
      final t = x.toStringAsFixed(decimales);
      return francais ? t.replaceAll('.', ',') : t;
    }

    final source = filtree == null
        ? '—'
        : switch (_filtre.source) {
            SourceVitesse.gps => 'GPS',
            null => '—',
          };

    final style = TextStyle(
      color: texte,
      fontSize: 14,
      fontWeight: nuit ? FontWeight.w400 : FontWeight.w600,
      fontFeatures: const [FontFeature.tabularFigures()],
    );
    Widget choix(bool cap, String libelle, String cle) {
      final choisi = _cap == cap;
      final enfant = Text(libelle, maxLines: 1);
      return Expanded(
        child: choisi
            ? FilledButton(
                key: Key(cle),
                style: FilledButton.styleFrom(minimumSize: const Size(0, 44)),
                onPressed: () => _choisir(cap),
                child: enfant,
              )
            : OutlinedButton(
                key: Key(cle),
                style: OutlinedButton.styleFrom(minimumSize: const Size(0, 44)),
                onPressed: () => _choisir(cap),
                child: enfant,
              ),
      );
    }

    return Padding(
      padding: const EdgeInsets.fromLTRB(12, 4, 12, 12),
      child: Column(
        children: [
          Row(
            children: [
              choix(false, l.speedLabel, 'courbe-vitesse'),
              const SizedBox(width: 8),
              choix(true, l.curvesHeading, 'courbe-cap'),
            ],
          ),
          const SizedBox(height: 8),
          Expanded(
            child: LayoutBuilder(
              builder: (context, c) {
                _zone = PeintreCourbes.zoneDe(Size(c.maxWidth, c.maxHeight));
                return GestureDetector(
                  key: const Key('courbes-graphe'),
                  behavior: HitTestBehavior.opaque,
                  onTap: widget.onToucher,
                  onDoubleTap: _depart,
                  child: Listener(
                    onPointerDown: _poser,
                    onPointerMove: _bouger,
                    onPointerUp: _lever,
                    onPointerCancel: _lever,
                    child: CustomPaint(
                      size: Size(c.maxWidth, c.maxHeight),
                      painter: PeintreCourbes(
                        serie: _serie,
                        debut: debut,
                        fin: fin,
                        bas: bas,
                        haut: haut,
                        cap: _cap,
                        convertir: _affichee,
                        couleurs: couleurs,
                        francais: francais,
                        barres: direct
                            ? [
                                if (surCourbe(filtree) case final f?)
                                  BarreVitesse(f),
                                if (surCourbe(brute) case final b?)
                                  BarreVitesse(b, gps: true),
                              ]
                            : const <BarreVitesse>[],
                      ),
                    ),
                  ),
                );
              },
            ),
          ),
          const SizedBox(height: 6),
          Row(
            children: [
              Expanded(
                child: Row(
                  children: [
                    BarreLegende(gps: true, couleurs: couleurs),
                    const SizedBox(width: 6),
                    Flexible(
                      child: Text(
                        'GPS ${ecrit(brute)}',
                        key: const Key('courbes-gps'),
                        style: style,
                      ),
                    ),
                  ],
                ),
              ),
              Text(
                _cap ? l.curvesDegrees : widget.unite.nom(l.knotsUnit),
                style: style,
              ),
              Expanded(
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.end,
                  children: [
                    BarreLegende(gps: false, couleurs: couleurs),
                    const SizedBox(width: 6),
                    Flexible(
                      child: Text(
                        '${_cap ? l.curvesHeading : l.speedLabel} ${ecrit(filtree)}',
                        key: const Key('courbes-valeur'),
                        style: style,
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: 4),
          FittedBox(
            fit: BoxFit.scaleDown,
            child: Text(
              l.curvesDiagnostic(
                incertitude(recue?.precisionMetres, 0),
                incertitude(recue?.precisionVitesse, 1),
                source,
              ),
              key: const Key('courbes-diagnostic'),
              style: style.copyWith(fontSize: 12, fontWeight: FontWeight.w400),
            ),
          ),
          SizedBox(
            height: 44,
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    direct
                        ? l.curvesShown(_duree(l, _vue.duree))
                        : l.curvesShownBefore(
                            _duree(l, _vue.duree),
                            '${fin.hour.toString().padLeft(2, '0')}:'
                            '${fin.minute.toString().padLeft(2, '0')}',
                          ),
                    key: const Key('courbes-duree'),
                    style: style.copyWith(fontWeight: FontWeight.w400),
                  ),
                ),
                if (!direct)
                  OutlinedButton(
                    key: const Key('courbes-direct'),
                    onPressed: () => setState(() => _vue.fin = null),
                    child: Text(l.curvesLive),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Dessin de « Courbes » (RG-NAV-75) : graduations, heures rondes, courbe
/// sans perte (plus haute et plus basse valeur de chaque colonne de
/// l'écran), petites barres au bord droit (RG-NAV-44).
class PeintreCourbes extends CustomPainter {
  PeintreCourbes({
    required this.serie,
    required this.debut,
    required this.fin,
    required this.bas,
    required this.haut,
    required this.cap,
    required this.convertir,
    required this.couleurs,
    required this.francais,
    required this.barres,
  });

  final List<(DateTime, double)> serie;
  final DateTime debut;
  final DateTime fin;
  final double bas;
  final double haut;
  final bool cap;
  final double Function(double) convertir;
  final CouleursVitesseCap couleurs;
  final bool francais;
  final List<BarreVitesse> barres;

  /// Marges du tracé : graduations à gauche, heures en bas, barres à droite.
  static const gauche = 40.0, droite = 56.0, hautMarge = 8.0, basMarge = 22.0;

  /// Zone du tracé dans un graphe de taille [s].
  static Rect zoneDe(Size s) => Rect.fromLTRB(
    gauche,
    hautMarge,
    max(gauche + 1, s.width - droite),
    max(hautMarge + 1, s.height - basMarge),
  );

  /// Coupure de la courbe quand le GPS se tait plus longtemps.
  static const coupure = Duration(seconds: 15);

  static const _pasMinutes = [
    1,
    2,
    5,
    10,
    15,
    20,
    30,
    60,
    120,
    180,
    240,
    360,
    720,
  ];

  @override
  void paint(Canvas canvas, Size size) {
    final z = zoneDe(size);
    final duree = fin.difference(debut).inMilliseconds.toDouble();
    if (duree <= 0 || haut <= bas) return;
    double x(DateTime t) =>
        z.left + t.difference(debut).inMilliseconds / duree * z.width;
    double y(double v) => z.bottom - (v - bas) / (haut - bas) * z.height;
    final grille = Paint()
      ..color = couleurs.grille
      ..strokeWidth = 1;
    final styleAxe = TextStyle(color: couleurs.texteAxe, fontSize: 11);
    void ecrire(
      String t,
      Offset o, {
      bool droiteAlignee = false,
      bool centre = false,
    }) {
      final tp = TextPainter(
        text: TextSpan(text: t, style: styleAxe),
        textDirection: TextDirection.ltr,
      )..layout();
      final double dx = droiteAlignee ? tp.width : (centre ? tp.width / 2 : 0);
      tp.paint(canvas, o - Offset(dx, tp.height / 2));
    }

    // Échelle : pas rond, 6 graduations au plus.
    final etendue = haut - bas;
    final pasY = cap
        ? [
            5.0,
            10.0,
            15.0,
            30.0,
            45.0,
            90.0,
          ].firstWhere((p) => etendue / p <= 6, orElse: () => 90)
        : [
            0.1,
            0.2,
            0.5,
            1.0,
            2.0,
            5.0,
            10.0,
            20.0,
            50.0,
          ].firstWhere((p) => etendue / p <= 6, orElse: () => 50);
    for (var v = (bas / pasY).ceil() * pasY; v <= haut + 1e-9; v += pasY) {
      final yy = y(v);
      canvas.drawLine(Offset(z.left, yy), Offset(z.right, yy), grille);
      final String t;
      if (cap) {
        t = ((v.round() % 360 + 360) % 360).toString().padLeft(3, '0');
      } else {
        final s = pasY < 1 ? v.toStringAsFixed(1) : v.round().toString();
        t = francais ? s.replaceAll('.', ',') : s;
      }
      ecrire(t, Offset(z.left - 6, yy), droiteAlignee: true);
    }

    // Heures rondes, de 4 à 7.
    final minutes = duree / 60000;
    final pas = _pasMinutes.firstWhere(
      (p) => minutes / p <= 7,
      orElse: () => _pasMinutes.last,
    );
    final minuit = DateTime(debut.year, debut.month, debut.day);
    final premier =
        (debut.difference(minuit).inSeconds / 60 / pas).ceil() * pas;
    for (var m = premier; ; m += pas) {
      final t = minuit.add(Duration(minutes: m));
      if (t.isAfter(fin)) break;
      final xx = x(t);
      canvas.drawLine(Offset(xx, z.top), Offset(xx, z.bottom), grille);
      ecrire(
        '${t.hour.toString().padLeft(2, '0')}:${t.minute.toString().padLeft(2, '0')}',
        Offset(xx, z.bottom + basMarge / 2 + 2),
        centre: true,
      );
    }

    // Courbe : colonne par colonne, la plus haute et la plus basse valeur.
    canvas.save();
    canvas.clipRect(z);
    final ligne = Path();
    for (final morceau in pointsCourbe(serie, debut, fin, z.width, convertir)) {
      for (final (k, (px, v)) in morceau.indexed) {
        if (k == 0) {
          ligne.moveTo(z.left + px, y(v));
        } else {
          ligne.lineTo(z.left + px, y(v));
        }
      }
    }
    canvas.drawPath(
      ligne,
      Paint()
        ..color = couleurs.ligne
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2.5
        ..strokeJoin = StrokeJoin.round,
    );
    canvas.restore();

    // Petites barres au bord droit (RG-NAV-44).
    for (final b in barres) {
      final yy = y(b.noeuds);
      if (yy < z.top - 4 || yy > z.bottom + 4) continue;
      final r = Rect.fromLTWH(
        z.right + 4,
        yy - BarreVitesse.epaisseur / 2,
        b.longueur,
        BarreVitesse.epaisseur,
      );
      canvas.drawRect(
        r,
        Paint()..color = b.gps ? couleurs.barreGps : couleurs.barreVitesse,
      );
      if (b.gps) {
        canvas.drawRect(
          r,
          Paint()
            ..color = couleurs.bordBarreGps
            ..style = PaintingStyle.stroke
            ..strokeWidth = 1,
        );
      }
    }
  }

  /// Points de la courbe sur une largeur de [largeur] colonnes, sans perte
  /// (RG-NAV-75) : pour chaque colonne, la première valeur, la plus basse
  /// et la plus haute (dans l'ordre où elles sont venues) et la dernière ;
  /// un morceau par trou de plus de [coupure]. Abscisses en colonnes depuis
  /// le bord gauche du tracé.
  static List<List<(double, double)>> pointsCourbe(
    List<(DateTime, double)> serie,
    DateTime debut,
    DateTime fin,
    double largeur,
    double Function(double) convertir,
  ) {
    final duree = fin.difference(debut).inMilliseconds;
    final morceaux = <List<(double, double)>>[];
    if (duree <= 0 || largeur <= 0) return morceaux;
    var morceau = <(double, double)>[];
    var colonne = -1;
    var premiere = 0.0, mini = 0.0, maxi = 0.0, derniere = 0.0;
    var iMini = 0, iMaxi = 0;
    DateTime? avant;
    void vider() {
      if (colonne < 0) return;
      final x = colonne + 0.5;
      final extremes = iMini <= iMaxi ? [mini, maxi] : [maxi, mini];
      morceau.addAll([
        (x, premiere),
        for (final v in extremes) (x, v),
        (x, derniere),
      ]);
    }

    final fenetreFin = fin.add(coupure);
    for (
      var i = _premierIndex(serie, debut.subtract(coupure));
      i < serie.length;
      i++
    ) {
      final (t, brute) = serie[i];
      if (t.isAfter(fenetreFin)) break;
      final v = convertir(brute);
      if (avant != null && t.difference(avant) > coupure) {
        vider();
        if (morceau.isNotEmpty) morceaux.add(morceau);
        morceau = <(double, double)>[];
        colonne = -1;
      }
      avant = t;
      final c = (t.difference(debut).inMilliseconds / duree * largeur).floor();
      if (c != colonne) {
        vider();
        colonne = c;
        premiere = mini = maxi = v;
        iMini = iMaxi = i;
      } else {
        if (v < mini) {
          mini = v;
          iMini = i;
        }
        if (v > maxi) {
          maxi = v;
          iMaxi = i;
        }
      }
      derniere = v;
    }
    vider();
    if (morceau.isNotEmpty) morceaux.add(morceau);
    return morceaux;
  }

  /// Premier indice de [serie] à l'heure [t] ou après (recherche binaire).
  static int _premierIndex(List<(DateTime, double)> serie, DateTime t) {
    var a = 0, b = serie.length;
    while (a < b) {
      final m = (a + b) ~/ 2;
      if (serie[m].$1.isBefore(t)) {
        a = m + 1;
      } else {
        b = m;
      }
    }
    return a;
  }

  @override
  bool shouldRepaint(PeintreCourbes o) => true;
}
