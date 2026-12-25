import 'dart:async';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:nautilink/screens/mignon.dart';

/// Coffre du téléphone (Keystore, trousseau) simulé pour tous les essais.
Future<void> testExecutable(FutureOr<void> Function() testMain) async {
  FlutterSecureStorage.setMockInitialValues({});
  // Le mignon redessine sans cesse (RG-NAV-77) : essayé à part.
  mignonActif = false;
  await testMain();
}
