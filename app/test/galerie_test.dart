import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/reel/galerie.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const canal = MethodChannel('gal');
  late List<String> appels;
  var accorde = true;

  setUp(() {
    appels = [];
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(canal, (c) async {
          appels.add(c.method);
          return c.method == 'putImageBytes' ? null : accorde;
        });
  });

  test('photo copiée dans la galerie (RG-JRN-14)', () async {
    accorde = true;
    await enregistrerDansGalerie(Uint8List(3), 'essai');
    expect(appels, contains('putImageBytes'));
  });

  test('autorisation refusée : rien enregistré, pas d\'erreur', () async {
    accorde = false;
    await enregistrerDansGalerie(Uint8List(3), 'essai');
    expect(appels, isNot(contains('putImageBytes')));
  });
}
