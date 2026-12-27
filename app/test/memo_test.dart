import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/data.dart';
import 'package:nautilink/screens/memo.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('mémo sécurité en mer intégré : copie à jour de la section #securite de site/index.html (RG-SOS-22, D-192)', () async {
    final integre = await rootBundle.loadString(securityMemoAsset);
    final dossier = Directory.systemTemp.createTempSync('memo');
    final attendu = '${dossier.path}/securite.html';
    final r = Process.runSync('sh', ['outils/copier-memo.sh', attendu]);
    expect(r.exitCode, 0, reason: '${r.stderr}');
    final site = File(attendu).readAsStringSync();
    dossier.deleteSync(recursive: true);
    expect(
      integre == site,
      isTrue,
      reason:
          'Mémo de l\'application périmé : lancer app/outils/copier-memo.sh',
    );
    // Même page publiée sur le site pour les liens des applications (D-193).
    expect(
      File('../site/memo.html').readAsStringSync() == site,
      isTrue,
      reason: 'site/memo.html périmé : lancer app/outils/copier-memo.sh',
    );
    expect(integre, contains('Mémo sécurité en mer'));
    expect(integre, contains('196'));
    // Mémo, puis avertissement ; lisible hors ligne, sans les ressources du site.
    expect(integre, contains('id="securite"'));
    expect(integre, contains('id="avertissement"'));
    expect(integre, contains('Préparer son message MAYDAY'));
    expect(integre, isNot(contains('href="style.css"')));
    expect(integre, isNot(contains('src="assets/')));
    expect(integre, isNot(contains('class="topnav"')));
  });

  test('mémo en anglais : copie à jour de site/en/index.html, ouverte quand l\'application est en anglais (RG-PRM-09, D-231, TODO-5.35)', () async {
    final integre = await rootBundle.loadString(securityMemoAssetEn);
    final dossier = Directory.systemTemp.createTempSync('memo');
    final attendu = '${dossier.path}/securite-en.html';
    final r = Process.runSync('sh', ['outils/copier-memo.sh', attendu, 'en']);
    expect(r.exitCode, 0, reason: '${r.stderr}');
    final site = File(attendu).readAsStringSync();
    dossier.deleteSync(recursive: true);
    expect(
      integre == site,
      isTrue,
      reason: 'Mémo anglais de l\'application périmé : lancer app/outils/copier-memo.sh',
    );
    expect(
      File('../site/en/memo.html').readAsStringSync() == site,
      isTrue,
      reason: 'site/en/memo.html périmé : lancer app/outils/copier-memo.sh',
    );
    expect(integre, contains('<html lang="en"'));
    expect(integre, contains('Safety at sea memo'));
    expect(integre, contains('id="securite"'));
    expect(integre, contains('id="avertissement"'));
    expect(integre, isNot(contains('href="style.css"')));
    // Copie et lien du site choisis selon la langue de l'application.
    expect(securityMemoAssetFor(const Locale('en')), securityMemoAssetEn);
    expect(securityMemoAssetFor(const Locale('fr')), securityMemoAsset);
    expect(
      securityMemoUrlFor(const Locale('en')),
      'https://nautilink.org/en/memo.html',
    );
    expect(securityMemoUrlFor(const Locale('fr')), securityMemoUrl);
    expect(securityMemoAssetFor(const Locale('pt')), securityMemoAssetEn);
  });

  // Mémo en espagnol, italien et allemand (D-356, TODO-5.86) : copie
  // intégrée et page du site tirées de site/<langue>/index.html, à jour.
  for (final (langue, titre) in [
    ('es', 'Memo de seguridad en el mar'),
    ('it', 'Promemoria sicurezza in mare'),
    ('de', 'Merkblatt Sicherheit auf See'),
  ]) {
    test('mémo $langue à jour', () {
      final dossier = Directory.systemTemp.createTempSync('memo');
      final attendu = '${dossier.path}/securite-$langue.html';
      final r = Process.runSync('sh', [
        'outils/copier-memo.sh',
        attendu,
        langue,
      ]);
      expect(r.exitCode, 0, reason: r.stderr.toString());
      final site = File(attendu).readAsStringSync();
      final asset = 'assets/memo/securite-$langue.html';
      expect(
        File(asset).readAsStringSync() == site,
        isTrue,
        reason: '$asset périmé : lancer app/outils/copier-memo.sh',
      );
      expect(
        File('../site/$langue/memo.html').readAsStringSync() == site,
        isTrue,
        reason:
            'site/$langue/memo.html périmé : lancer app/outils/copier-memo.sh',
      );
      expect(site, contains('<html lang="$langue"'));
      expect(site, contains(titre));
      expect(site, contains('id="avertissement"'));
      expect(securityMemoAssetFor(Locale(langue)), asset);
      expect(
        securityMemoUrlFor(Locale(langue)),
        'https://nautilink.org/$langue/memo.html',
      );
      dossier.deleteSync(recursive: true);
    });
  }
}
