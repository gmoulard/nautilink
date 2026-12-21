import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/screens/couverture_calque.dart';

/// Dalle de 256 px opaque sur toute sa largeur, ou sur sa moitié gauche.
Future<Uint8List> _dalle({required bool moitie}) async {
  final enregistreur = ui.PictureRecorder();
  Canvas(enregistreur).drawRect(
    Rect.fromLTWH(0, 0, moitie ? 128 : 256, 256),
    Paint()..color = const Color(0xFF000000),
  );
  final image = await enregistreur.endRecording().toImage(256, 256);
  final png = await image.toByteData(format: ui.ImageByteFormat.png);
  return png!.buffer.asUint8List();
}

class _Dalles extends TileProvider {
  _Dalles(this.png);
  final Uint8List png;
  @override
  ImageProvider getImage(TileCoordinates coordinates, TileLayer options) =>
      MemoryImage(png);
}

/// Couleur la plus fréquente d'une zone de l'image : le fond voilé, entre
/// les hachures.
int _couleurDominante(ByteData pixels, int largeur, int x0, int x1) {
  final compte = <int, int>{};
  for (var y = 0; y < largeur; y++) {
    for (var x = x0; x < x1; x++) {
      final c = pixels.getUint32((y * largeur + x) * 4);
      compte[c] = (compte[c] ?? 0) + 1;
    }
  }
  return compte.entries.reduce((a, b) => a.value >= b.value ? a : b).key;
}

void main() {
  testWidgets(
    'D-21dec26-09:32-534 : voile uniforme sur la zone couverte, même là où '
    'Internet et appels et SMS se recouvrent',
    (tester) async {
      tester.view.physicalSize = const Size(256, 256);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final (internet, sms) = (await tester.runAsync(
        () async => (await _dalle(moitie: false), await _dalle(moitie: true)),
      ))!;
      // Carte centrée sur une dalle entière : moitié gauche couverte par les
      // deux usages, moitié droite par Internet seul.
      const zoom = 8.0;
      final centre = const Epsg3857().offsetToLatLng(
        const Offset(256 * 80.5, 256 * 90.5),
        zoom,
      );
      final cle = GlobalKey();
      await tester.pumpWidget(
        Directionality(
          textDirection: TextDirection.ltr,
          child: RepaintBoundary(
            key: cle,
            child: Container(
              color: Colors.white,
              child: FlutterMap(
                options: MapOptions(initialCenter: centre, initialZoom: zoom),
                children: calquesCouverture(
                  CouvertureCarte(
                    internet: _Dalles(internet),
                    sms: _Dalles(sms),
                    couleur: couleurOperateur('sfr'),
                  ),
                ),
              ),
            ),
          ),
        ),
      );
      for (var i = 0; i < 5; i++) {
        await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 50)),
        );
        await tester.pump(const Duration(milliseconds: 200));
      }
      final pixels = (await tester.runAsync(() async {
        final boite =
            cle.currentContext!.findRenderObject()! as RenderRepaintBoundary;
        final image = await boite.toImage();
        return image.toByteData();
      }))!;
      final deux = _couleurDominante(pixels, 256, 4, 124);
      final une = _couleurDominante(pixels, 256, 132, 252);
      // Le voile est là (pas blanc), et le même des deux côtés.
      expect(deux, isNot(0xFFFFFFFF));
      expect(une, deux);
      expect(find.byKey(const Key('carte-couverture-voile')), findsOneWidget);
    },
  );
}
