import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/modeles.dart';
import 'package:nautilink/reel/sms_navigation.dart';

/// Valeurs affichées tant que rien n'est reçu du serveur : celles d'un
/// nouveau compte (RG-PRM-06, TS-PRM-06, `parametresNouveauCompte` du serveur).
void main() {
  test('paramètres d\'un nouveau compte tant que rien n\'est reçu', () {
    final p = ParametresGeneraux.depuisJson(const {})!;
    expect(p.smsActifs, isTrue);
    expect(p.frequenceSecondes, 300);
    for (final cle in ['debut', 'positionsAutomatiques', 'incidents', 'fin']) {
      expect(p.smsParType[cle] ?? smsParDefaut(cle), isTrue, reason: cle);
    }
    for (final cle in [
      'positionsManuelles',
      'notes',
      'photos',
      'notesVocales',
    ]) {
      expect(p.smsParType[cle] ?? smsParDefaut(cle), isFalse, reason: cle);
    }
  });

  test('photoEnMms reçu du serveur : sans effet, jamais renvoyé (D-388)', () {
    final p = ParametresGeneraux.depuisJson(const {'photoEnMms': true})!;
    expect(p.versJson().containsKey('photoEnMms'), isFalse);
  });
}
