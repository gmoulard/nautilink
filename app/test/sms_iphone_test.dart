import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/reel/sms.dart';

void main() {
  final binding = TestWidgetsFlutterBinding.ensureInitialized();

  test('iPhone : ni positions automatiques ni météo par SMS (RG-IOS-02)', () {
    final sms = SmsIPhone();
    expect(sms.disponible, isTrue);
    expect(sms.automatique, isFalse);
    for (final t in [
      'debut',
      'position_manuelle',
      'note',
      'photo',
      'note_vocale',
      'incident',
      'fin',
    ]) {
      expect(sms.propose(t), isTrue, reason: t);
    }
    for (final t in ['position_automatique', 'meteo']) {
      expect(sms.propose(t), isFalse, reason: t);
    }
  });

  test(
    'iPhone : la fenêtre de message reçoit les numéros et le texte',
    () async {
      MethodCall? recu;
      binding.defaultBinaryMessenger.setMockMethodCallHandler(
        const MethodChannel('fr.nautilink/sms'),
        (appel) async {
          recu = appel;
          return true;
        },
      );
      expect(await SmsIPhone().ouvrirPrerempli(['0600000000'], 'SOS'), isTrue);
      expect(recu?.method, 'ouvrirPrerempli');
      expect(recu?.arguments, {
        'numeros': ['0600000000'],
        'texte': 'SOS',
      });
    },
  );
}
