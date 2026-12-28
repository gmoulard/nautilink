// Parcours de tous les écrans de la galerie du kit de communication
// (TODO-21dec26-12:15-827), sur le compte d'exemple posé par
// outils/captures/compte-exemple.py. Sert à l'émulateur Android et au
// simulateur d'iPhone.

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/main.dart' show navigateurApp;
import 'package:nautilink/screens/navigation_reel.dart'
    show PositionCarteScreen;
import 'package:nautilink/theme.dart' show PanButton, SosButton;

const emailExemple = 'marin@example.org';
const motDePasseExemple = 'capture-nautilink';

/// Capture de l'écran affiché, sous le nom de la galerie.
typedef Capture = Future<void> Function(String nom);

/// Passe sur chaque écran ; rend la liste des parties qui ont échoué, les
/// autres étant capturées quand même.
Future<List<String>> parcourir(
  WidgetTester t,
  Capture capture, {
  Future<void> Function()? navigateur,
}) async {
  final l = lookupAppLocalizations(const Locale('fr'));
  final echecs = <String>[];

  Future<void> pause([int millisecondes = 800]) async {
    final fin = DateTime.now().add(Duration(milliseconds: millisecondes));
    do {
      await t.pump(const Duration(milliseconds: 100));
      await Future<void>.delayed(const Duration(milliseconds: 50));
    } while (DateTime.now().isBefore(fin));
  }

  Future<void> attendre(Finder f, {int secondes = 30}) async {
    final fin = DateTime.now().add(Duration(seconds: secondes));
    while (f.evaluate().isEmpty) {
      if (DateTime.now().isAfter(fin)) {
        throw StateError('introuvable : $f');
      }
      await pause(200);
    }
  }

  Finder cle(String k) => find.byKey(Key(k));
  Finder commence(String debut) => find.byWidgetPredicate((w) {
    final k = w.key;
    return k is ValueKey<String> && k.value.startsWith(debut);
  });

  /// Liste verticale de l'écran affiché, s'il y en a une.
  ScrollPosition? liste() {
    for (final e in find.byType(Scrollable).evaluate()) {
      final s = (e as StatefulElement).state as ScrollableState;
      if (s.position.axis == Axis.vertical &&
          s.position.hasContentDimensions &&
          s.position.maxScrollExtent > 0 &&
          s.widget.restorationId != 'editable') {
        return s.position;
      }
    }
    return null;
  }

  /// Amène l'élément à l'écran : une longue liste ne construit que ce qui se
  /// voit, et garde sa place quand on y revient.
  Future<void> montrer(Finder f) async {
    await pause(300);
    if (f.evaluate().isEmpty) {
      liste()?.jumpTo(0);
      await pause(300);
      for (var i = 0; i < 40 && f.evaluate().isEmpty; i++) {
        final p = liste();
        if (p == null || p.pixels >= p.maxScrollExtent) break;
        p.jumpTo((p.pixels + 300).clamp(0, p.maxScrollExtent));
        await pause(200);
      }
    }
    await attendre(f, secondes: 15);
    await t.ensureVisible(f.first);
    await pause(300);
  }

  Future<void> toucher(Finder f) async {
    await montrer(f);
    await t.tap(f.first);
    await pause();
  }

  Future<void> saisir(Finder f, String texte) async {
    await montrer(f);
    await t.enterText(f, texte);
    FocusManager.instance.primaryFocus?.unfocus();
    await pause();
  }

  Future<void> photo(String nom) async {
    await pause(1200);
    await capture(nom);
  }

  Future<void> retour() async {
    FocusManager.instance.primaryFocus?.unfocus();
    navigateurApp.currentState!.pop();
    await pause();
  }

  Future<void> racine() async {
    FocusManager.instance.primaryFocus?.unfocus();
    navigateurApp.currentState!.popUntil((r) => r.isFirst);
    await pause();
  }

  /// Ferme les explications qui précèdent un envoi (autorisations, batterie).
  Future<void> fermerExplications(Finder attendu) async {
    final fin = DateTime.now().add(const Duration(seconds: 60));
    while (attendu.evaluate().isEmpty) {
      if (DateTime.now().isAfter(fin)) {
        throw StateError('introuvable : $attendu');
      }
      final plusTard = find.text(l.later);
      if (plusTard.evaluate().isNotEmpty) {
        await t.tap(plusTard.first);
      } else if (find.byType(AlertDialog).evaluate().isNotEmpty &&
          find.text(l.ok).evaluate().isNotEmpty) {
        await t.tap(find.text(l.ok).first);
      }
      await pause(500);
    }
  }

  Future<void> etape(String nom, Future<void> Function() faire) async {
    try {
      await faire();
    } catch (e) {
      echecs.add('$nom : $e');
      debugPrint('Captures, $nom : $e');
    }
    await racine();
  }

  Future<void> menu(String entree) async {
    await toucher(find.byType(PopupMenuButton<String>));
    await toucher(find.text(entree));
  }

  await etape('compte', () async {
    await attendre(cle('first-sign-in'));
    await photo('00-avertissement-premier-lancement');
    await toucher(cle('first-sign-in'));
    await photo('01-connexion');
    await toucher(find.text(l.createAccount));
    await photo('91-creer-compte');
    await retour();
    await toucher(find.text(l.forgotPassword));
    await photo('92-mot-de-passe-oublie');
    await retour();
    await retour();
    await toucher(cle('first-accept'));
    await photo('93-continuer-sans-compte');
    await toucher(cle('first-continue'));
    await attendre(find.text(l.startVoyage));
    await photo('94-accueil-compte-par-defaut');
    await toucher(find.byType(PopupMenuButton<String>));
    await photo('95-menu-compte-par-defaut');
    await retour();
    await menu(l.menuSettings);
    await photo('96-parametres-compte-par-defaut');
    await toucher(cle('protect-account'));
    await photo('97-proteger-compte');
  });

  await etape('connexion', () async {
    if (cle('first-accept').evaluate().isNotEmpty) {
      await toucher(cle('first-sign-in'));
    } else {
      await menu(l.loginButton);
    }
    await saisir(cle('login-email'), emailExemple);
    await saisir(cle('login-password'), motDePasseExemple);
    await toucher(find.widgetWithText(FilledButton, l.loginButton));
    final fin = DateTime.now().add(const Duration(seconds: 60));
    while (cle('login-email').evaluate().isNotEmpty) {
      if (DateTime.now().isAfter(fin)) throw StateError('connexion refusée');
      if (cle('absorb-merge').evaluate().isNotEmpty) {
        await toucher(cle('absorb-merge'));
      }
      await pause(500);
    }
    await pause(5000); // bateaux, amis et navigations reçus du serveur
  });

  await etape('accueil', () async {
    await photo('02-accueil');
    await toucher(find.byType(PopupMenuButton<String>));
    await photo('03-menu');
    await retour();
    await menu(l.menuQuota);
    await photo('30-offre-abonnement');
    await racine();
    await menu(l.menuAssistance);
    await photo('33-assistance');
    await racine();
    await toucher(cle('home-memo'));
    await pause(3000);
    await photo('42-memo-securite');
    await racine();
    await menu(l.menuSosHistory);
    await photo('31-alertes-sos');
  });
  if (navigateur != null) await etape('couverture', navigateur);

  await etape('amis', () async {
    await menu(l.menuContacts);
    await photo('10-mes-amis');
    await toucher(cle('contact-add'));
    await photo('12-ajouter-ami');
    await retour();
    await toucher(
      find.byWidgetPredicate(
        (w) =>
            w is InkWell &&
            w.key is ValueKey<String> &&
            (w.key! as ValueKey<String>).value.startsWith('contact-'),
      ),
    );
    await photo('11-fiche-ami');
  });

  await etape('parametres', () async {
    await menu(l.menuSettings);
    await photo('20-parametres');
    await toucher(
      find.byWidgetPredicate((w) {
        final k = w.key;
        return k is ValueKey<String> &&
            k.value.startsWith('boat-') &&
            k.value.length == 'boat-'.length + 36;
      }),
    );
    await photo('21-fiche-bateau');
    await retour();
    await toucher(cle('settings-trash'));
    await photo('22-corbeille');
    await retour();
    await toucher(cle('settings-weather'));
    await photo('23-meteo');
    await retour();
    await toucher(cle('account-delete'));
    await photo('24-supprimer-compte');
  });

  await etape('demarrer', () async {
    await toucher(find.text(l.startVoyage));
    await attendre(cle('start-send'));
    await photo('60-demarrer-navigation');
    await toucher(cle('start-settings'));
    await photo('61-parametres-navigation');
    await retour();
    await toucher(cle('start-destination-map'));
    await pause(3000);
    await photo('62-destination-carte');
    await retour();
    await toucher(cle('start-add-person'));
    await photo('63-ajouter-personne');
    await retour();
    navigateurApp.currentState!.push(
      MaterialPageRoute<void>(builder: (_) => const PositionCarteScreen()),
    );
    await pause(3000);
    await photo('65-position-sur-carte-sans-gps');
    await retour();
    await saisir(cle('start-destination'), 'Les Glénan');
    await toucher(cle('start-send'));
    await fermerExplications(find.text(l.voyageStarted));
    await photo('66-confirmation-envoi');
    await toucher(find.text(l.ok));
    await attendre(cle('terminer-navigation'));
    await photo('67-navigation-en-cours');
  });

  Future<void> reprendre() async {
    await toucher(find.text(l.resumeVoyage));
    await attendre(cle('terminer-navigation'));
  }

  await etape('accueil en navigation', () async {
    await photo('02b-accueil-navigation-en-cours');
  });

  await etape('en navigation', () async {
    await reprendre();
    await toucher(find.text(l.noteButton));
    await saisir(cle('note-text'), 'Dauphins à tribord !');
    await photo('70-note');
    await toucher(find.text(l.validateSend));
    await attendre(find.text(l.noteSent));
    await photo('71-resultat-envoi');
    await toucher(find.text(l.ok));
    await toucher(cle('send-position'));
    await attendre(find.text(l.positionSent));
    await photo('72-position-envoyee');
    await toucher(find.text(l.ok));
    await toucher(cle('voyage-params'));
    await photo('77-parametres-navigation-en-cours');
  });

  await etape('instruments', () async {
    await reprendre();
    await toucher(cle('instruments-ouvrir'));
    const noms = {
      'rose-courbes': '73-instruments-rose-courbes',
      'vitesse-cap': '74-instrument-vitesse-cap',
      'polaire': '75-instrument-polaire-direct',
      'carte': '76-instrument-carte',
      'tangage': '77b-instrument-tangage',
      'meteo': '78-instrument-meteo',
    };
    for (var i = 0; i < noms.length; i++) {
      await pause(2000);
      final affiche = noms.keys.where(
        (k) => cle('instrument-$k').evaluate().isNotEmpty,
      );
      if (affiche.isNotEmpty) await photo(noms[affiche.first]!);
      await toucher(cle('instrument-suivant'));
    }
    await toucher(cle('mode-nuit'));
    await photo('79-instrument-mode-nuit');
    await toucher(cle('mode-nuit'));
  });

  await etape('PAN', () async {
    await reprendre();
    await toucher(find.byType(PanButton));
    await photo('80-pan-incident');
    await toucher(find.text(l.cancel));
  });

  await etape('SOS', () async {
    await reprendre();
    await toucher(find.byType(SosButton));
    FocusManager.instance.primaryFocus?.unfocus();
    await photo('81-sos-confirmation');
    await toucher(find.text(l.sosConfirm));
    await attendre(cle('sos-after'));
    await pause(4000);
    await photo('82-sos-envoye');
    await toucher(cle('sos-after'));
    await photo('83-que-faire-maintenant');
    await toucher(cle('sos-after-ok'));
  });

  await etape('fin', () async {
    await reprendre();
    await toucher(cle('terminer-navigation'));
    await photo('84-terminer-confirmation');
    await toucher(find.text(l.end));
    await attendre(find.text(l.voyageFinished));
    await photo('85-apres-fin');
    await toucher(find.text(l.ok));
    await pause(3000);
    await photo('86-recapitulatif');
  });

  await etape('log de nav', () async {
    await toucher(find.text(l.logNav));
    await attendre(commence('carte-log-'));
    await pause(3000);
    await photo('50-log-de-nav');
    await toucher(commence('carte-log-'));
    await attendre(cle('detail-title'));
    await pause(3000);
    await photo('51-detail-navigation');
    await toucher(cle('detail-edit'));
    await photo('52-modification-navigation');
  });

  await etape('navigation d\'une amie', () async {
    await toucher(find.text(l.logNav));
    final log = find.byWidgetPredicate((w) {
      final k = w.key;
      return k is ValueKey<String> &&
          k.value.startsWith('log-') &&
          !k.value.startsWith('log-navigateur|');
    });
    // La flèche : le milieu du titre porte les boutons d'export.
    await toucher(
      find.descendant(of: log, matching: find.byIcon(Icons.expand_more)),
    );
    // La carte de l'amie suit le titre qu'on vient d'ouvrir : la dernière.
    await attendre(commence('carte-log-'));
    final p = liste();
    p?.jumpTo(p.maxScrollExtent);
    await pause();
    await t.ensureVisible(commence('carte-log-').last);
    await t.tap(commence('carte-log-').last);
    await pause();
    await attendre(cle('follow-live'));
    await pause(3000);
    await photo('53-navigation-ami-en-cours');
  });

  return echecs;
}
