import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/depot/modeles.dart';
import 'package:nautilink/l10n/app_localizations.dart';
import 'package:nautilink/screens/apercu_trace.dart';
import 'package:nautilink/screens/home.dart';

/// Log de nav de l'application mobile au format de l'Application web
/// (D-156, TODO-5.17) : numéro de la navigation pour son bateau (RG-NAV-40),
/// une ligne par navigation, par bateau, en cours d'abord.
void main() {
  final fr = lookupAppLocalizations(const Locale('fr'));
  final en = lookupAppLocalizations(const Locale('en'));

  ResumeNavigation nav(
    String id, {
    required DateTime debut,
    DateTime? fin,
    String bateau = 'Alizé',
    double distance = 7 * 1852,
    int? numero,
    String? destination,
    String? arrivee,
  }) => ResumeNavigation(
    id: id,
    nom: '$bateau — $id',
    enCours: fin == null,
    debut: debut,
    fin: fin,
    bateauId: bateau,
    bateauNom: bateau,
    distanceMetres: distance,
    numero: numero,
    destination: destination,
    lieuArrivee: arrivee,
  );

  test('titre d\'une ligne : comme l\'Application web', () {
    final debut = DateTime(2026, 11, 26, 14);
    final fin = DateTime(2026, 11, 26, 18);
    expect(
      titreLog(
        fr,
        nav(
          'a',
          debut: debut,
          fin: fin,
          numero: 3,
          destination: 'Toulon darse vieille',
        ),
      ),
      'n° 3 · 26-nov-26 14:00-18:00 7 milles vers Toulon darse vieille',
    );
    expect(
      titreLog(fr, nav('a', debut: debut, fin: fin, arrivee: 'Port-Tudy')),
      '26-nov-26 14:00-18:00 7 milles vers Port-Tudy',
    );
    expect(
      titreLog(
        fr,
        nav('a', debut: debut, distance: 700, numero: 1, arrivee: 'Port-Tudy'),
      ),
      'n° 1 · 26-nov-26 14:00-en cours 0,4 mille',
    );
    expect(
      titreLog(fr, nav('a', debut: debut, fin: fin, distance: 1852)),
      '26-nov-26 14:00-18:00 1 mille',
    );
    expect(
      titreLog(
        en,
        nav('a', debut: debut, fin: fin, numero: 2, destination: 'Groix'),
      ),
      'No. 2 · 26-Nov-26 14:00-18:00 7 miles to Groix',
    );
  });

  test('rangement : par bateau dans l\'ordre alphabétique (D-246), en cours d\'abord, puis du plus récent', () {
    final t = DateTime(2026, 11, 20, 9);
    final groupes = logParBateau([
      nav('ancienne', debut: t, fin: t.add(const Duration(hours: 1))),
      nav(
        'mistral',
        debut: t.add(const Duration(days: 1)),
        fin: t.add(const Duration(days: 1, hours: 1)),
        bateau: 'Mistral',
      ),
      nav('zephyr', debut: t.add(const Duration(days: 5)), bateau: 'Zéphyr'),
      nav('bise', debut: t, fin: t, bateau: 'bise'),
      nav(
        'recente',
        debut: t.add(const Duration(days: 2)),
        fin: t.add(const Duration(days: 2, hours: 1)),
      ),
      nav('encours', debut: t.add(const Duration(hours: 3))),
    ]);
    expect(groupes.map((g) => g.$1), ['Alizé', 'bise', 'Mistral', 'Zéphyr']);
    expect(groupes[0].$2.map((n) => n.id), ['encours', 'recente', 'ancienne']);
  });

  test('résumé lu de l\'API : numéro, destination, lieu d\'arrivée', () {
    final n = ResumeNavigation.depuisJson({
      'id': 'x',
      'nom': 'Alizé — Groix',
      'etat': 'terminee',
      'numero': 4,
      'debut': '2026-11-26T14:00:00+01:00',
      'fin': '2026-11-26T18:00:00+01:00',
      'destination': {'texte': ' Groix '},
      'lieuArrivee': {
        'nom': null,
        'position': {
          'latitude': 47.6,
          'longitude': -3.45,
          'heureAcquisition': '2026-11-26T18:00:00+01:00',
        },
      },
    })!;
    expect(n.numero, 4);
    expect(n.destination, 'Groix');
    expect(n.lieuArrivee, '47,6000 N, 3,4500 O');
    final relu = ResumeNavigation.depuisJson(n.versJson())!;
    expect(
      (relu.numero, relu.destination, relu.lieuArrivee),
      (4, 'Groix', '47,6000 N, 3,4500 O'),
    );
  });

  test('carte du log de nav : en-tête sans heure de fin ni destination '
      '(RG-NAV-78)', () {
    final debut = DateTime(2026, 12, 16, 18, 10);
    expect(
      enteteLog(
        fr,
        nav('a', debut: debut, distance: 0, numero: 16, destination: 'Groix'),
      ),
      'n° 16 · 16-déc-26 18:10 0,0 mille',
    );
    expect(
      enteteLog(
        fr,
        nav(
          'a',
          debut: debut,
          fin: DateTime(2026, 12, 16, 20),
          distance: 7 * 1852,
        ),
      ),
      '16-déc-26 18:10 7 milles',
    );
    expect(
      enteteLog(en, nav('a', debut: debut, distance: 1852, numero: 2)),
      'No. 2 · 16-Dec-26 18:10 1 mile',
    );
  });

  test('aperçus : lus de la réponse des tracés, relus de la copie locale', () {
    final lus = apercusDeTraces([
      {
        'id': 'n1',
        'points': [
          {'latitude': 47.6, 'longitude': -3.5},
          {'latitude': 47.7, 'longitude': -3.4},
        ],
      },
      {'id': 'n2', 'points': []},
    ]);
    expect(lus.keys, ['n1']);
    expect(lus['n1']!.length, 2);
    final copie = apercusDepuisJson(apercusEnJson(lus));
    expect(copie['n1']!.last.latitude, 47.7);
    expect(copie['n1']!.last.longitude, -3.4);
    // Départ vers le nord-est : cap entre 0 et 90°.
    expect(capFinTrace(lus['n1']!), inExclusiveRange(0, 1.5708));
    expect(capFinTrace(lus['n1']!.sublist(0, 1)), 0);
  });
}
