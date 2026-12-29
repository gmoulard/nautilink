import 'dart:async';
import 'dart:math';

import 'package:flutter/material.dart';

import '../l10n/app_localizations.dart';
import '../reel/meteo_instant.dart';
import '../reel/sms_navigation.dart' show etatMerTraduit;
import '../data.dart' show fmtTime;
import '../theme.dart';
import 'mode_nuit.dart';
import 'suivi_reel.dart' show nomModele;

/// Instrument « Météo » de « Instruments » (RG-NAV-73, RG-NAV-83) : baromètre
/// (cadran, tendance sur 3 heures, courbe), vent (rose, force, rafales,
/// direction), vagues et températures de l'air et de l'eau. La pression vient du capteur du téléphone quand il existe, sinon de
/// la météo ; une donnée absente est dite « indisponible ».
class InstrumentMeteo extends StatefulWidget {
  const InstrumentMeteo({
    super.key,
    required this.relever,
    this.capteur = pressionsReelles,
    this.maintenant = DateTime.now,
    this.altitudes = Stream<double>.empty,
  });

  /// Altitudes du GPS, en mètres au-dessus du niveau de la mer (RG-NAV-91).
  final Stream<double> Function() altitudes;

  /// Météo à la position du moment ; nul sans position ou sans réseau.
  final Future<MeteoInstant?> Function() relever;
  final Stream<double> Function() capteur;
  final DateTime Function() maintenant;

  @override
  State<InstrumentMeteo> createState() => _InstrumentMeteoState();
}

class _InstrumentMeteoState extends State<InstrumentMeteo> {
  static const _actualisation = Duration(minutes: 10);

  StreamSubscription<double>? _abonnement, _gps;
  Timer? _horloge, _reprise;
  int _essais = 0;
  double? _capteur;
  MeteoInstant? _meteo = derniereMeteoInstant;
  DateTime? _demande;
  bool _echec = false, _enCours = false;

  void _changerNuit() => setState(() {});

  @override
  void initState() {
    super.initState();
    modeNuit.addListener(_changerNuit);
    try {
      _abonnement = widget.capteur().listen(
        _mesurer,
        onError: (Object e) {
          if (mounted) setState(() => _capteur = null);
        },
      );
    } catch (_) {
      // Aucun baromètre : pression de la météo.
    }
    _gps = widget.altitudes().listen((metres) {
      if (!mounted || !metres.isFinite) return;
      historiqueAltitude.add((heure: widget.maintenant(), metres: metres));
      setState(() {});
    }, onError: (Object e) {});
    _horloge = Timer.periodic(
      const Duration(seconds: 30),
      (_) => _actualiser(),
    );
    unawaited(_relire());
    unawaited(_actualiser());
  }

  /// Le relevé gardé sur le téléphone, en attendant le nouveau.
  Future<void> _relire() async {
    if (_meteo != null) return;
    final m = await relireMeteo(widget.maintenant());
    if (mounted && _meteo == null && m != null) setState(() => _meteo = m);
  }

  void _mesurer(double hpa) {
    if (!mounted || hpa <= 0) return;
    final t = widget.maintenant();
    historiquePression.removeWhere(
      (p) => t.difference(p.heure) > const Duration(hours: 3, minutes: 10),
    );
    if (historiquePression.isEmpty ||
        t.difference(historiquePression.last.heure) >= _actualisation) {
      historiquePression.add((heure: t, hpa: hpa));
    }
    if (_capteur == null || (hpa - _capteur!).abs() >= 0.05) {
      setState(() => _capteur = hpa);
    }
  }

  Future<void> _actualiser() async {
    final t = widget.maintenant();
    if (_enCours) return;
    if (!_echec &&
        _demande != null &&
        t.difference(_demande!) < _actualisation) {
      setState(() {}); // « il y a … min »
      return;
    }
    _enCours = true;
    final r = await releverUneFois(widget.relever);
    _enCours = false;
    if (!mounted) return;
    setState(() {
      _demande = t;
      _echec = r == null;
      if (r != null) _meteo = r;
    });
    // Après un échec, trois reprises rapprochées, puis toutes les 30 s.
    _reprise?.cancel();
    if (r != null) {
      _essais = 0;
    } else if (_essais < 3) {
      _essais++;
      _reprise = Timer(const Duration(seconds: 5), _actualiser);
    }
  }

  @override
  void dispose() {
    modeNuit.removeListener(_changerNuit);
    _horloge?.cancel();
    _reprise?.cancel();
    _abonnement?.cancel();
    _gps?.cancel();
    super.dispose();
  }

  String _nombre(double v, [int decimales = 1]) {
    final t = v.toStringAsFixed(decimales);
    return Localizations.localeOf(context).languageCode == 'en'
        ? t
        : t.replaceAll('.', ',');
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final nuit = modeNuit.value;
    final texte = nuit ? rougeNuit : NlColors.ink;
    final discret = nuit ? rougeNuit : NlColors.ink2;
    final cadre = nuit ? rougeNuit : NlColors.line;
    final m = _meteo;

    // Pression affichée, série de la courbe et sa source.
    final telephone = _capteur != null;
    final serieMeteo = m?.pressions ?? const <Pression>[];
    // RG-NAV-91 : seul le capteur est corrigé, la météo est déjà au niveau
    // de la mer ; la même altitude pour toute la courbe.
    final altitude = altitudeLissee(widget.maintenant());
    double auNiveauMer(double hpa) =>
        altitude == null ? hpa : pressionNiveauMer(hpa, altitude);
    final pression = _capteur == null
        ? serieMeteo.lastOrNull?.hpa
        : auNiveauMer(_capteur!);
    var serie = serieMeteo;
    var source = l.meteoSourceWeather;
    if (telephone) {
      final s = [
        for (final p in historiquePression)
          (heure: p.heure, hpa: auNiveauMer(p.hpa)),
        (heure: widget.maintenant(), hpa: auNiveauMer(_capteur!)),
      ];
      // La courbe du capteur dès qu'elle remonte à 3 heures ; avant, celle
      // de la météo.
      if (ecartSur3Heures(s) != null || serieMeteo.isEmpty) {
        serie = s;
        source = l.meteoSourceSensor;
      }
    }
    final ecart = ecartSur3Heures(serie);
    final tendance = ecart == null ? null : tendanceDe(ecart);
    final libelle = pression == null
        ? l.meteoPressureUnavailable
        : tendance == null
        ? l.meteoTrendUnavailable
        : '${switch (tendance) {
            Tendance.stable => '→ ${l.meteoStable}',
            Tendance.hausseLente => '↗ ${l.meteoRiseSlow}',
            Tendance.hausseRapide => '↗↗ ${l.meteoRiseFast}',
            Tendance.baisseLente => '↘ ${l.meteoFallSlow}',
            Tendance.baisseRapide => '↘↘ ${l.meteoFallFast}',
          }} · ${ecart! >= 0 ? '+' : '−'}${_nombre(ecart.abs())} ${l.meteoPer3h}';

    final air = m?.temperatureAir;
    final vent = m?.ventNoeuds, rafales = m?.rafalesNoeuds;
    final direction = m?.directionVent;
    final vagues = m?.hauteurVagues;
    final fond = nuit ? Colors.black : Colors.white;
    final decoration = BoxDecoration(
      border: Border.all(color: cadre),
      borderRadius: BorderRadius.circular(12),
      color: fond,
    );
    Widget valeur(String cle, String? v, Color couleur, [double taille = 26]) =>
        SizedBox(
          height: 34,
          child: FittedBox(
            fit: BoxFit.scaleDown,
            child: Text(
              v ?? l.meteoUnavailable,
              key: Key(cle),
              style: TextStyle(
                color: nuit ? rougeNuit : couleur,
                fontSize: v == null ? 15 : taille,
                fontWeight: FontWeight.bold,
              ),
            ),
          ),
        );
    Widget carte(String titre, List<Widget> contenu) => Expanded(
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 6),
        decoration: decoration,
        child: Column(
          children: [
            Text(titre, style: TextStyle(color: discret, fontSize: 12)),
            ...contenu,
          ],
        ),
      ),
    );

    final etat = m?.etatMer;
    final cartes = IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          carte(l.meteoWaves, [
            valeur(
              'meteo-vagues',
              vagues == null ? null : '${_nombre(vagues)} m',
              NlColors.accent,
            ),
            if (vagues != null) ...[
              CustomPaint(
                size: const Size(48, 10),
                painter: _Vague(nuit ? rougeNuit : NlColors.accent),
              ),
              if (etat != null && etat.isNotEmpty)
                Text(
                  l.meteoSeaState(etatMerTraduit(etat, l.localeName)),
                  key: const Key('meteo-mer'),
                  textAlign: TextAlign.center,
                  style: TextStyle(color: discret, fontSize: 12),
                ),
            ],
          ]),
          const SizedBox(width: 8),
          carte(l.meteoAir, [
            valeur(
              'meteo-air',
              air == null ? null : '${_nombre(air)}°',
              NlColors.button,
            ),
          ]),
          const SizedBox(width: 8),
          carte(l.meteoWater, [valeur('meteo-eau', null, NlColors.accent)]),
        ],
      ),
    );

    final cardinaux = l.compassPointsFull.split(',');
    final cadreVent = Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
      decoration: decoration,
      child: Row(
        children: [
          SizedBox.square(
            dimension: 96,
            child: CustomPaint(
              key: const Key('meteo-rose'),
              painter: _RoseVent(
                direction: direction,
                // Nord, est, sud, ouest dans la langue.
                lettres: [
                  for (final i in const [0, 4, 8, 12])
                    l.compassPoints.split(',')[i],
                ],
                nuit: nuit,
              ),
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  l.meteoWind,
                  style: TextStyle(color: discret, fontSize: 12),
                ),
                FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.baseline,
                    textBaseline: TextBaseline.alphabetic,
                    children: [
                      Text(
                        vent == null ? l.meteoUnavailable : '${vent.round()}',
                        key: const Key('meteo-vent'),
                        style: TextStyle(
                          color: texte,
                          fontSize: vent == null ? 15 : 42,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      if (vent != null)
                        Text(
                          ' ${l.meteoKnots}',
                          style: TextStyle(
                            color: texte,
                            fontSize: 15,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                    ],
                  ),
                ),
                if (vent != null)
                  Text(
                    rafales == null
                        ? l.meteoGustsUnavailable
                        : l.meteoGusts('${rafales.round()}'),
                    key: const Key('meteo-rafales'),
                    textAlign: TextAlign.center,
                    style: TextStyle(
                      color: texte,
                      fontSize: 15,
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                if (direction != null)
                  Text(
                    '$direction° (${cardinaux[(direction / 22.5).round() % 16]})',
                    key: const Key('meteo-direction'),
                    textAlign: TextAlign.center,
                    style: TextStyle(color: discret, fontSize: 13),
                  ),
              ],
            ),
          ),
        ],
      ),
    );

    final prevision = m?.heurePrevision?.toLocal();
    final modeles = [
      if (m?.modeleVent case final v?) l.meteoWindModel(nomModele(v)),
      if (m?.modeleVagues case final v?) l.meteoWaveModel(v),
      if (prevision != null)
        l.meteoForecast(
          '${prevision.day} ${l.monthsShort.split(',')[prevision.month - 1]} '
          '${fmtTime(prevision)}',
        ),
    ].join(' · ');
    final note = [
      if (m == null && !_echec) l.meteoLoading,
      if (_echec) l.meteoOffline,
      if (m != null && (air != null || vent != null || vagues != null))
        l.meteoReadAgo(
          max(0, widget.maintenant().difference(m.releveeLe).inMinutes),
        ),
      l.meteoWaterNone,
    ].join(' ');

    // Altitude du GPS en haut à droite du baromètre (RG-NAV-91).
    final cadran = AspectRatio(
      aspectRatio: 300 / 210,
      child: Stack(
        fit: StackFit.expand,
        children: [
          CustomPaint(
            key: const Key('meteo-cadran'),
            painter: _Cadran(
              pression: pression,
              valeur: pression == null ? '—' : _nombre(pression),
              tempete: l.meteoStorm,
              beau: l.meteoFair,
              nuit: nuit,
            ),
          ),
          Align(
            alignment: Alignment.topRight,
            child: FractionallySizedBox(
              widthFactor: 0.24,
              heightFactor: 0.17,
              child: FittedBox(
                alignment: Alignment.topRight,
                child: Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 8,
                    vertical: 3,
                  ),
                  decoration: decoration,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.end,
                    children: [
                      Text(
                        l.meteoAltitude,
                        style: TextStyle(color: discret, fontSize: 11),
                      ),
                      Text(
                        altitude == null ? '—' : '${altitude.round()} m',
                        key: const Key('meteo-altitude'),
                        style: TextStyle(
                          color: texte,
                          fontSize: 19,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
    final tendanceEtCourbe = <Widget>[
      Text(
        libelle,
        key: const Key('meteo-tendance'),
        textAlign: TextAlign.center,
        style: TextStyle(
          color: tendance == Tendance.baisseRapide && !nuit
              ? const Color(0xFFD94343)
              : texte,
          fontSize: 15,
          fontWeight: FontWeight.w600,
        ),
      ),
      if (_capteur case final brute?)
        Text(
          altitude == null
              ? l.meteoNotCorrected
              : l.meteoSeaLevel(_nombre(brute)),
          key: const Key('meteo-altitude-note'),
          textAlign: TextAlign.center,
          style: TextStyle(color: discret, fontSize: 12),
        ),
      const SizedBox(height: 4),
      Container(
        height: 48,
        width: double.infinity,
        decoration: BoxDecoration(
          border: Border.all(color: cadre),
          borderRadius: BorderRadius.circular(12),
          color: nuit ? Colors.black : Colors.white,
        ),
        child: CustomPaint(
          key: const Key('meteo-courbe'),
          painter: _Courbe(serie, nuit),
        ),
      ),
      if (serie.isNotEmpty) ...[
        const SizedBox(height: 4),
        Text(
          [
            '${l.meteoCurve} · $source',
            // Aiguille du capteur, courbe encore de la météo.
            if (telephone && source != l.meteoSourceSensor)
              'hPa : ${l.meteoSourceSensor}',
          ].join(' · '),
          key: const Key('meteo-source'),
          textAlign: TextAlign.center,
          style: TextStyle(color: discret, fontSize: 12),
        ),
      ],
    ];
    final bas = <Widget>[
      cadreVent,
      const SizedBox(height: 8),
      cartes,
      const SizedBox(height: 6),
      if (modeles.isNotEmpty)
        Text(
          modeles,
          key: const Key('meteo-modeles'),
          textAlign: TextAlign.center,
          style: TextStyle(color: discret, fontSize: 11),
        ),
      Text(
        note,
        key: const Key('meteo-note'),
        textAlign: TextAlign.center,
        style: TextStyle(color: discret, fontSize: 11),
      ),
    ];
    // Réduit d'un bloc quand la place manque : rien n'est coupé, sans
    // défilement.
    Widget ajuste(double largeur, List<Widget> enfants) => FittedBox(
      fit: BoxFit.scaleDown,
      child: SizedBox(
        width: largeur,
        child: Column(mainAxisSize: MainAxisSize.min, children: enfants),
      ),
    );
    return LayoutBuilder(
      builder: (context, c) {
        final largeur = c.maxWidth - 28, hauteur = c.maxHeight - 28;
        final paysage = c.maxWidth > c.maxHeight;
        return Padding(
          padding: const EdgeInsets.all(14),
          child: paysage
              ? Row(
                  children: [
                    Expanded(
                      child: Column(
                        children: [
                          Expanded(child: Center(child: cadran)),
                          ...tendanceEtCourbe,
                        ],
                      ),
                    ),
                    const SizedBox(width: 16),
                    Expanded(
                      child: Center(child: ajuste((largeur - 16) / 2, bas)),
                    ),
                  ],
                )
              : Column(
                  children: [
                    Expanded(child: Center(child: cadran)),
                    const SizedBox(height: 4),
                    ConstrainedBox(
                      // Le baromètre garde au moins 120 points.
                      constraints: BoxConstraints(
                        maxHeight: max(0, hauteur - 124),
                      ),
                      child: ajuste(largeur, [
                        ...tendanceEtCourbe,
                        const SizedBox(height: 8),
                        ...bas,
                      ]),
                    ),
                  ],
                ),
        );
      },
    );
  }
}

/// Rose du vent, nord en haut : la flèche part du côté d'où vient le vent et
/// pointe vers le centre.
class _RoseVent extends CustomPainter {
  _RoseVent({
    required this.direction,
    required this.lettres,
    required this.nuit,
  });

  final int? direction;
  final List<String> lettres;
  final bool nuit;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.translate(size.width / 2, size.height / 2);
    canvas.scale(size.shortestSide / 100);
    final encre = nuit ? rougeNuit : NlColors.ink2;
    canvas.drawCircle(
      Offset.zero,
      44,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 3
        ..color = nuit ? rougeNuit : NlColors.line,
    );
    for (final (i, o) in const [
      Offset(0, -30),
      Offset(31, 0),
      Offset(0, 30),
      Offset(-31, 0),
    ].indexed) {
      final p = TextPainter(
        text: TextSpan(
          text: lettres[i],
          style: TextStyle(
            color: encre,
            fontSize: 11,
            fontWeight: FontWeight.bold,
          ),
        ),
        textDirection: TextDirection.ltr,
      )..layout();
      p.paint(canvas, o - Offset(p.width / 2, p.height / 2));
    }
    final d = direction;
    if (d == null) return;
    canvas.rotate(d * pi / 180);
    canvas.drawPath(
      Path()..addPolygon(const [
        Offset(-3, -46),
        Offset(3, -46),
        Offset(3, -20),
        Offset(9, -20),
        Offset(0, -6),
        Offset(-9, -20),
        Offset(-3, -20),
      ], true),
      Paint()..color = nuit ? rougeNuit : NlColors.button,
    );
  }

  @override
  bool shouldRepaint(_RoseVent old) =>
      old.direction != direction || old.nuit != nuit;
}

/// Petit dessin de vague de la carte « Vagues ».
class _Vague extends CustomPainter {
  _Vague(this.couleur);
  final Color couleur;

  @override
  void paint(Canvas canvas, Size size) {
    final quart = size.width / 4, milieu = size.height / 2;
    final chemin = Path()..moveTo(0, milieu);
    for (var i = 0; i < 4; i++) {
      chemin.quadraticBezierTo(
        quart * i + quart / 2,
        i.isEven ? 0 : size.height,
        quart * (i + 1),
        milieu,
      );
    }
    canvas.drawPath(
      chemin,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2.5
        ..strokeCap = StrokeCap.round
        ..color = couleur,
    );
  }

  @override
  bool shouldRepaint(_Vague old) => old.couleur != couleur;
}

/// Cadran du baromètre, de 960 à 1040 hPa sur 240°.
class _Cadran extends CustomPainter {
  _Cadran({
    required this.pression,
    required this.valeur,
    required this.tempete,
    required this.beau,
    required this.nuit,
  });

  final double? pression;
  final String valeur, tempete, beau;
  final bool nuit;

  static double _angle(double hpa) =>
      ((hpa - 1000) / 40 * 120).clamp(-120, 120) * pi / 180;

  @override
  void paint(Canvas canvas, Size size) {
    final k = min(size.width / 300, size.height / 210);
    canvas.translate(size.width / 2, size.height / 2);
    canvas.scale(k);
    canvas.translate(0, 35);
    final encre = nuit ? rougeNuit : NlColors.ink;
    final discret = nuit ? rougeNuit : NlColors.ink2;
    final rect = Rect.fromCircle(center: Offset.zero, radius: 120);
    final arc = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 16
      ..strokeCap = StrokeCap.round;
    if (nuit) {
      arc.color = rougeNuit;
    } else {
      arc.shader = const LinearGradient(
        colors: [Color(0xFFD94343), NlColors.turquoise, NlColors.button],
        stops: [0, .3, 1],
      ).createShader(rect);
    }
    canvas.drawArc(rect, -210 * pi / 180, 240 * pi / 180, false, arc);
    void ecrire(
      String t,
      Offset o,
      double taille,
      Color c, [
      bool gras = false,
    ]) {
      final p = TextPainter(
        text: TextSpan(
          text: t,
          style: TextStyle(
            color: c,
            fontSize: taille,
            fontWeight: gras ? FontWeight.bold : FontWeight.normal,
          ),
        ),
        textDirection: TextDirection.ltr,
      )..layout();
      p.paint(canvas, o - Offset(p.width / 2, p.height / 2));
    }

    for (final v in const [960, 980, 1000, 1020, 1040]) {
      final a = _angle(v.toDouble());
      ecrire('$v', Offset(sin(a) * 96, -cos(a) * 96), 11, discret);
    }
    ecrire(
      tempete,
      const Offset(-112, -100),
      11,
      nuit ? rougeNuit : const Color(0xFFD94343),
    );
    ecrire(
      beau,
      const Offset(112, -84),
      11,
      nuit ? rougeNuit : NlColors.button,
    );
    final p = pression;
    if (p != null) {
      final a = _angle(p);
      canvas.drawLine(
        Offset.zero,
        Offset(sin(a) * 78, -cos(a) * 78),
        Paint()
          ..color = encre
          ..strokeWidth = 4
          ..strokeCap = StrokeCap.round,
      );
    }
    canvas.drawCircle(Offset.zero, 8, Paint()..color = encre);
    ecrire(valeur, const Offset(0, 40), 34, encre, true);
    ecrire('hPa', const Offset(0, 66), 12, discret);
  }

  @override
  bool shouldRepaint(_Cadran old) =>
      old.pression != pression || old.nuit != nuit || old.beau != beau;
}

/// Courbe de la pression sur 3 heures.
class _Courbe extends CustomPainter {
  _Courbe(this.serie, this.nuit);
  final List<Pression> serie;
  final bool nuit;

  @override
  void paint(Canvas canvas, Size size) {
    if (serie.length < 2) return;
    final fin = serie.last.heure;
    final valeurs = serie.map((p) => p.hpa);
    final bas = valeurs.reduce(min) - 0.5, haut = valeurs.reduce(max) + 0.5;
    final chemin = Path();
    for (final (i, p) in serie.indexed) {
      final x =
          size.width *
          (1 - fin.difference(p.heure).inSeconds / (3 * 3600)).clamp(0, 1);
      final y =
          size.height - 8 - (p.hpa - bas) / (haut - bas) * (size.height - 16);
      i == 0 ? chemin.moveTo(x, y) : chemin.lineTo(x, y);
    }
    canvas.drawPath(
      chemin,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2.5
        ..color = nuit ? rougeNuit : NlColors.accent,
    );
  }

  @override
  bool shouldRepaint(_Courbe old) => true;
}
