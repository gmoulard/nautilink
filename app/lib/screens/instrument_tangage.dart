import 'dart:async';
import 'dart:math';

import 'package:flutter/material.dart';
import 'package:sensors_plus/sensors_plus.dart';

import '../l10n/app_localizations.dart';
import '../theme.dart';
import 'mode_nuit.dart';

/// Une mesure de l'accéléromètre du téléphone, en m/s² (x vers la droite de
/// l'écran, y vers le haut du téléphone, z hors de l'écran ; téléphone à plat,
/// écran vers le ciel : z vaut environ +9,8).
class MesureMouvement {
  const MesureMouvement(this.x, this.y, this.z);
  final double x;
  final double y;
  final double z;
}

/// Roulis et tangage du bateau, en degrés (RG-NAV-80).
class AnglesBateau {
  const AnglesBateau(this.roulis, this.tangage);

  /// Positif : gîte sur tribord.
  final double roulis;

  /// Positif : l'avant monte.
  final double tangage;
}

/// Téléphone à plat, écran vers le ciel.
const mesureAPlat = MesureMouvement(0, 0, 9.81);

/// Angles du bateau d'après une mesure d'accéléromètre (RG-NAV-80), par
/// rapport à la position [zero] où le bateau est tenu pour droit : à plat, sur
/// un socle incliné ou debout, en portrait ou en paysage. Le côté gauche ou
/// droit du téléphone tel qu'il est posé désigne le travers du bateau ; la
/// verticale de [zero] et ce travers donnent l'avant, écran vers l'arrière
/// quand le téléphone est relevé. Sans pesanteur mesurable (chute libre), 0 et
/// 0.
AnglesBateau anglesDepuisMesure(
  MesureMouvement m, {
  MesureMouvement zero = mesureAPlat,
}) {
  (double, double, double) unite(double x, double y, double z) {
    final n = sqrt(x * x + y * y + z * z);
    return n == 0 ? (0, 0, 0) : (x / n, y / n, z / n);
  }

  if (sqrt(m.x * m.x + m.y * m.y + m.z * m.z) < 1) {
    return const AnglesBateau(0, 0);
  }
  final (ux, uy, uz) = unite(zero.x, zero.y, zero.z);
  // Travers (vers tribord) : la droite du téléphone en portrait ou à plat ;
  // en paysage relevé, son haut ou son bas, selon le côté qui est en l'air.
  final (tx, ty) = ux.abs() > 0.5 && ux.abs() > uy.abs()
      ? (0.0, ux > 0 ? -1.0 : 1.0)
      : (uy < -0.5 ? -1.0 : 1.0, 0.0);
  final d = tx * ux + ty * uy;
  final (rx, ry, rz) = unite(tx - d * ux, ty - d * uy, -d * uz);
  // Avant = verticale × travers.
  final (fx, fy, fz) = (
    uy * rz - uz * ry,
    uz * rx - ux * rz,
    ux * ry - uy * rx,
  );
  final haut = m.x * ux + m.y * uy + m.z * uz;
  final roulis = atan2(-(m.x * rx + m.y * ry + m.z * rz), haut) * 180 / pi;
  final tangage = atan2(m.x * fx + m.y * fy + m.z * fz, haut) * 180 / pi;
  return AnglesBateau(roulis, tangage);
}

/// Mesures de l'accéléromètre du téléphone (paquet `sensors_plus` : capteur
/// d'Android et de l'iPhone, capteurs du navigateur sur le Web).
Stream<MesureMouvement> mesuresMouvementReelles() =>
    accelerometerEventStream(samplingPeriod: SensorInterval.uiInterval)
        .map((e) => MesureMouvement(e.x, e.y, e.z));

class _Point {
  const _Point(this.quand, this.roulis, this.tangage);
  final DateTime quand;
  final double roulis;
  final double tangage;
}

/// Instrument « Tangage & roulis » de « Instruments » (RG-NAV-73, RG-NAV-80) :
/// horizon artificiel, roulis et tangage en degrés, courbe des 2 dernières
/// minutes, état « Capteur de mouvement indisponible ».
class InstrumentTangage extends StatefulWidget {
  const InstrumentTangage({
    super.key,
    this.mesures = mesuresMouvementReelles,
    this.delaiIndisponible = const Duration(seconds: 3),
    this.maintenant = DateTime.now,
  });

  final Stream<MesureMouvement> Function() mesures;

  /// Sans mesure pendant ce délai, le capteur est dit indisponible.
  final Duration delaiIndisponible;
  final DateTime Function() maintenant;

  @override
  State<InstrumentTangage> createState() => _InstrumentTangageState();
}

class _InstrumentTangageState extends State<InstrumentTangage> {
  static const _duree = Duration(minutes: 2);
  static const _lissage = 0.2;

  /// La position des premières mesures devient le zéro (RG-NAV-80).
  static const _dureeZero = Duration(seconds: 1);
  DateTime? _debutZero;
  MesureMouvement _zero = const MesureMouvement(0, 0, 0);

  StreamSubscription<MesureMouvement>? _abonnement;
  Timer? _attente;
  double? _x, _y, _z;
  AnglesBateau _angles = const AnglesBateau(0, 0);
  final List<_Point> _histo = [];
  bool _indisponible = false;

  void _changerNuit() => setState(() {});

  @override
  void initState() {
    super.initState();
    modeNuit.addListener(_changerNuit);
    _armer();
    try {
      _abonnement = widget.mesures().listen(
        _recevoir,
        onError: (Object e) => _declarerIndisponible(),
        onDone: _declarerIndisponible,
      );
    } catch (_) {
      _indisponible = true;
    }
  }

  void _armer() {
    _attente?.cancel();
    _attente = Timer(widget.delaiIndisponible, _declarerIndisponible);
  }

  void _declarerIndisponible() {
    if (!mounted) return;
    setState(() => _indisponible = true);
  }

  void _recevoir(MesureMouvement m) {
    // Lissage de l'accélération (filtre passe-bas), pour que l'horizon ne
    // tremble pas avec les vibrations du bateau.
    _x = _x == null ? m.x : _x! + _lissage * (m.x - _x!);
    _y = _y == null ? m.y : _y! + _lissage * (m.y - _y!);
    _z = _z == null ? m.z : _z! + _lissage * (m.z - _z!);
    final t = widget.maintenant();
    _debutZero ??= t;
    // Somme des mesures de la première seconde : sa direction est le zéro.
    if (t.difference(_debutZero!) < _dureeZero) {
      _zero = MesureMouvement(_zero.x + m.x, _zero.y + m.y, _zero.z + m.z);
    }
    final a = anglesDepuisMesure(MesureMouvement(_x!, _y!, _z!), zero: _zero);
    if (_histo.isEmpty ||
        t.difference(_histo.last.quand) >= const Duration(milliseconds: 200)) {
      _histo.add(_Point(t, a.roulis, a.tangage));
    }
    _histo.removeWhere((p) => t.difference(p.quand) > _duree);
    _armer();
    setState(() {
      _angles = a;
      _indisponible = false;
    });
  }

  @override
  void dispose() {
    modeNuit.removeListener(_changerNuit);
    _attente?.cancel();
    _abonnement?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final nuit = modeNuit.value;
    final texte = nuit ? rougeNuit : NlColors.ink;
    final discret = nuit ? rougeNuit : NlColors.ink2;
    final cadre = nuit ? rougeNuit : NlColors.line;
    final roulis = _angles.roulis;
    final tangage = _angles.tangage;

    String cote(double a, String plus, String moins) {
      if (a.abs() < 1) return l.tangageLevel;
      return a > 0 ? plus : moins;
    }

    Widget carte(
      String cleValeur,
      String cleCote,
      String titre,
      String valeur,
      String sens,
    ) {
      return Expanded(
        child: Container(
          padding: const EdgeInsets.all(8),
          decoration: BoxDecoration(
            border: Border.all(color: cadre),
            borderRadius: BorderRadius.circular(10),
            color: nuit ? Colors.black : Colors.white,
          ),
          child: Column(
            children: [
              Text(titre, style: TextStyle(color: discret, fontSize: 12)),
              Text(
                valeur,
                key: Key(cleValeur),
                style: TextStyle(
                  color: texte,
                  fontSize: 30,
                  fontWeight: FontWeight.bold,
                ),
              ),
              Text(
                sens,
                key: Key(cleCote),
                style: TextStyle(color: discret, fontSize: 12),
              ),
            ],
          ),
        ),
      );
    }

    final maxRoulis = _histo.fold<double>(0, (m, p) => max(m, p.roulis.abs()));
    final horizon = AspectRatio(
      aspectRatio: 1,
      child: CustomPaint(
        key: const Key('tangage-horizon'),
        painter: _HorizonPainter(
          roulis: _indisponible ? 0 : roulis,
          tangage: _indisponible ? 0 : tangage,
          nuit: nuit,
        ),
      ),
    );
    final details = Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          children: [
            carte(
              'tangage-roulis',
              'tangage-cote-roulis',
              l.tangageRoll,
              _indisponible ? '—' : '${roulis.abs().round()}°',
              _indisponible
                  ? ''
                  : cote(roulis, l.tangageStarboard, l.tangagePort),
            ),
            const SizedBox(width: 10),
            carte(
              'tangage-tangage',
              'tangage-cote-tangage',
              l.tangagePitch,
              _indisponible ? '—' : '${tangage.abs().round()}°',
              _indisponible
                  ? ''
                  : cote(tangage, l.tangageBowUp, l.tangageBowDown),
            ),
          ],
        ),
        const SizedBox(height: 10),
        SizedBox(
          height: 100,
          width: double.infinity,
          child: DecoratedBox(
            decoration: BoxDecoration(
              border: Border.all(color: cadre),
              borderRadius: BorderRadius.circular(10),
              color: nuit ? Colors.black : Colors.white,
            ),
            child: CustomPaint(
              key: const Key('tangage-courbe'),
              painter: _CourbePainter(
                points: _indisponible ? const [] : List.of(_histo),
                nuit: nuit,
                duree: _duree,
              ),
            ),
          ),
        ),
        const SizedBox(height: 6),
        Text(
          _indisponible ? l.tangageUnavailable : l.tangageLegend,
          key: Key(_indisponible ? 'tangage-indispo' : 'tangage-legende'),
          textAlign: TextAlign.center,
          style: TextStyle(color: discret, fontSize: 13),
        ),
        if (!_indisponible)
          Text(
            '${l.tangageMax} : ${maxRoulis.round()}°',
            key: const Key('tangage-max'),
            textAlign: TextAlign.center,
            style: TextStyle(color: discret, fontSize: 13),
          ),
      ],
    );

    return LayoutBuilder(
      builder: (context, c) {
        final paysage = c.maxWidth > c.maxHeight;
        final corps = paysage
            ? Row(
                children: [
                  Expanded(child: Center(child: horizon)),
                  const SizedBox(width: 16),
                  Expanded(
                    child: Center(child: SingleChildScrollView(child: details)),
                  ),
                ],
              )
            : Column(
                children: [
                  Expanded(child: Center(child: horizon)),
                  const SizedBox(height: 10),
                  details,
                ],
              );
        return Padding(padding: const EdgeInsets.all(14), child: corps);
      },
    );
  }
}

/// Horizon artificiel : ciel, mer, graduations de 10° et 20°, arc de ±90° chiffré
/// avec repère de gîte, silhouette d'avion fixe (RG-NAV-80).
class _HorizonPainter extends CustomPainter {
  _HorizonPainter({
    required this.roulis,
    required this.tangage,
    required this.nuit,
  });

  final double roulis;
  final double tangage;
  final bool nuit;

  @override
  void paint(Canvas canvas, Size size) {
    final r = min(size.width, size.height) / 2 - 24;
    final centre = Offset(size.width / 2, size.height / 2);
    final k = r * 3 / 140; // pixels par degré de tangage
    final marque = nuit ? rougeNuit : Colors.white;
    canvas.save();
    canvas.translate(centre.dx, centre.dy);
    canvas.clipPath(
      Path()..addOval(Rect.fromCircle(center: Offset.zero, radius: r)),
    );
    canvas.rotate(-roulis * pi / 180);
    canvas.translate(0, tangage * k);
    final ciel = Paint()..color = nuit ? Colors.black : NlColors.turquoise;
    final mer = Paint()..color = nuit ? Colors.black : NlColors.ink;
    canvas.drawRect(Rect.fromLTRB(-4 * r, -4 * r, 4 * r, 0), ciel);
    canvas.drawRect(Rect.fromLTRB(-4 * r, 0, 4 * r, 4 * r), mer);
    final trait = Paint()
      ..color = marque
      ..strokeWidth = 1.5;
    canvas.drawLine(
      Offset(-4 * r, 0),
      Offset(4 * r, 0),
      trait..strokeWidth = 2,
    );
    trait.strokeWidth = 1.5;
    for (final a in const [-20, -10, 10, 20]) {
      final demi = (a % 20 == 0 ? 34 : 20) * r / 140;
      canvas.drawLine(Offset(-demi, a * k), Offset(demi, a * k), trait);
      final tp = TextPainter(
        text: TextSpan(
          text: '${a.abs()}',
          style: TextStyle(color: marque, fontSize: 11 * r / 140),
        ),
        textDirection: TextDirection.ltr,
      )..layout();
      tp.paint(canvas, Offset(demi + 6, a * k - tp.height / 2));
    }
    canvas.restore();

    canvas.save();
    canvas.translate(centre.dx, centre.dy);
    canvas.drawCircle(
      Offset.zero,
      r,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 4
        ..color = nuit ? rougeNuit : NlColors.line,
    );
    // Arc de -90° à 90° tous les 10°, chiffres autour ; le repère va du côté
    // de la gîte et montre sa valeur (négative sur bâbord).
    final graduation = Paint()
      ..color = nuit ? rougeNuit : NlColors.ink
      ..strokeWidth = 2.5;
    for (var a = -90; a <= 90; a += 10) {
      canvas.save();
      canvas.rotate(a * pi / 180);
      canvas.drawLine(
        Offset(0, -r),
        Offset(0, -r + (a % 30 == 0 ? 16 : 10) * r / 140),
        graduation,
      );
      final tp = TextPainter(
        text: TextSpan(
          text: '$a',
          style: TextStyle(
            color: nuit ? rougeNuit : NlColors.ink,
            fontSize: max(8, 11 * r / 140),
          ),
        ),
        textDirection: TextDirection.ltr,
      )..layout();
      // Chiffre droit, à sa place sur le cercle.
      canvas.translate(0, -r - 13);
      canvas.rotate(-a * pi / 180);
      tp.paint(canvas, Offset(-tp.width / 2, -tp.height / 2));
      canvas.restore();
    }
    canvas.save();
    canvas.rotate(roulis.clamp(-90, 90) * pi / 180);
    canvas.drawPath(
      Path()
        ..moveTo(0, -r)
        ..relativeLineTo(-8, 14)
        ..relativeLineTo(16, 0)
        ..close(),
      Paint()..color = nuit ? rougeNuit : NlColors.accent,
    );
    canvas.restore();
    // Silhouette d'avion, fixe par rapport au bateau.
    final s = r / 140;
    final avion = Path()
      ..moveTo(-60 * s, 0)
      ..lineTo(-20 * s, 0)
      ..moveTo(60 * s, 0)
      ..lineTo(20 * s, 0)
      ..moveTo(0, -4 * s)
      ..lineTo(0, 4 * s);
    canvas.drawPath(
      avion,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 8
        ..color = nuit ? Colors.black : const Color(0xFF082B46),
    );
    canvas.drawPath(
      avion,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 4
        ..color = nuit ? rougeNuit : Colors.white,
    );
    canvas.restore();
  }

  @override
  bool shouldRepaint(_HorizonPainter old) =>
      old.roulis != roulis || old.tangage != tangage || old.nuit != nuit;
}

/// Courbes du roulis et du tangage sur les 2 dernières minutes.
class _CourbePainter extends CustomPainter {
  _CourbePainter({
    required this.points,
    required this.nuit,
    required this.duree,
  });

  final List<_Point> points;
  final bool nuit;
  final Duration duree;

  @override
  void paint(Canvas canvas, Size size) {
    final milieu = size.height / 2;
    canvas.drawLine(
      Offset(0, milieu),
      Offset(size.width, milieu),
      Paint()
        ..color = nuit ? rougeNuit : NlColors.line
        ..strokeWidth = 1,
    );
    if (points.length < 2) return;
    final fin = points.last.quand;
    var amplitude = 10.0;
    for (final p in points) {
      amplitude = max(amplitude, max(p.roulis.abs(), p.tangage.abs()));
    }
    Path chemin(double Function(_Point) valeur) {
      final c = Path();
      var premier = true;
      for (final p in points) {
        final x =
            size.width *
            (1 - fin.difference(p.quand).inMilliseconds / duree.inMilliseconds);
        final y = milieu - valeur(p) / amplitude * (milieu - 4);
        if (premier) {
          c.moveTo(x, y);
          premier = false;
        } else {
          c.lineTo(x, y);
        }
      }
      return c;
    }

    Paint stylo(Color c) => Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2
      ..color = c;
    canvas.drawPath(
      chemin((p) => p.roulis),
      stylo(nuit ? rougeNuit : NlColors.accent),
    );
    canvas.drawPath(
      chemin((p) => p.tangage),
      stylo(nuit ? rougeNuit : NlColors.turquoise),
    );
  }

  @override
  bool shouldRepaint(_CourbePainter old) => true;
}
