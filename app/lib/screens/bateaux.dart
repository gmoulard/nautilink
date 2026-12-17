import 'dart:typed_data';

import 'package:flutter/material.dart';

import '../depot/modeles.dart';
import '../l10n/app_localizations.dart';
import '../reel/api.dart' show ErreurApi;
import '../reel/depot_reel.dart';
import '../theme.dart';
import 'connexion.dart' show messageErreur;
import 'pied.dart';

/// Libellé du type de bateau (« Voilier », « Bateau à moteur »).
String libelleTypeBateau(AppLocalizations l, String type) =>
    type == 'moteur' ? l.boatMotorboat : l.boatSailboat;

/// Rubrique « Bateaux » de « Paramètres » (vraie application, D-252) : une
/// ligne par bateau du compte (nom, type, port d'attache, téléphone associé,
/// RG-BAT-02), qui ouvre sa fiche, puis « Ajouter un bateau ».
class RubriqueBateaux extends StatelessWidget {
  const RubriqueBateaux({super.key, required this.depot});
  final DepotReel depot;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return FutureBuilder<String>(
      future: depot.appareilCourant(),
      builder: (context, appareil) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (depot.bateaux.isEmpty)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Text(l.boatsNone, key: const Key('boats-none')),
            ),
          for (final b in depot.bateaux)
            Card(
              child: ListTile(
                key: Key('boat-${b.id}'),
                leading: Icon(
                  b.type == 'moteur' ? Icons.directions_boat : Icons.sailing,
                ),
                title: Text(b.nom),
                subtitle: Text(
                  [
                    libelleTypeBateau(l, b.type),
                    if ((b.portAttache ?? '').isNotEmpty) b.portAttache!,
                    '${l.boatPhone} : ${_telephone(l, b, appareil.data)}',
                  ].join(' · '),
                ),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => FicheBateauScreen(depot: depot, bateau: b),
                  ),
                ),
              ),
            ),
          const SizedBox(height: 4),
          Align(
            alignment: Alignment.centerLeft,
            child: OutlinedButton.icon(
              key: const Key('boat-add'),
              icon: const Icon(Icons.add),
              label: Text(l.boatAdd),
              onPressed: () => Navigator.of(context).push(
                MaterialPageRoute(
                  builder: (_) => FicheBateauScreen(depot: depot),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

String _telephone(AppLocalizations l, BateauNl b, String? appareil) =>
    switch (b.appareilAssocieId) {
      null => l.boatPhoneNone,
      final id when id == appareil => l.boatPhoneThis,
      _ => l.boatPhoneOther,
    };

/// Nombre saisi (virgule ou point) ; vide : `null` ; illisible : NaN.
double? _nombre(String texte) {
  final t = texte.trim().replaceAll(',', '.');
  if (t.isEmpty) return null;
  final n = double.tryParse(t);
  return n == null || n < 0 ? double.nan : n;
}

String _texteNombre(double? n) {
  if (n == null) return '';
  return n == n.roundToDouble() ? n.toInt().toString() : n.toString();
}

/// Fiche d'un bateau (RG-BAT-01), créée ou modifiée depuis « Paramètres »
/// (D-252), comme « Bateaux » de l'Application web : nom, type, longueur en
/// pieds, largeur, immatriculation, port d'attache, moteur, autonomie,
/// carburant, vitesse, tirant d'eau ; une fois créée, photo et « Associer ce
/// téléphone » (RG-BAT-02).
class FicheBateauScreen extends StatefulWidget {
  const FicheBateauScreen({super.key, required this.depot, this.bateau});
  final DepotReel depot;
  final BateauNl? bateau;

  @override
  State<FicheBateauScreen> createState() => _FicheBateauScreenState();
}

/// Champs de la fiche, sous leur nom dans l'API (schéma `BateauModifiable`).
const _textes = [
  'nom',
  'immatriculation',
  'portAttache',
  'moteur',
  'autonomie',
];
const _nombres = [
  'longueurPieds',
  'largeurMetres',
  'capaciteCarburantLitres',
  'vitesseNoeuds',
  'tirantEauMetres',
];

class _FicheBateauScreenState extends State<FicheBateauScreen> {
  late BateauNl? _bateau = widget.bateau;
  final _champs = <String, TextEditingController>{};
  late String _type = widget.bateau?.type ?? 'voilier';
  bool _occupe = false;
  String? _erreur;
  String? _appareil;
  Uint8List? _photo;

  Map<String, Object?> _valeurs(BateauNl? b) => {
    'nom': b?.nom,
    'immatriculation': b?.immatriculation,
    'portAttache': b?.portAttache,
    'moteur': b?.moteur,
    'autonomie': b?.autonomie,
    'longueurPieds': b?.longueurPieds,
    'largeurMetres': b?.largeurMetres,
    'capaciteCarburantLitres': b?.capaciteCarburantLitres,
    'vitesseNoeuds': b?.vitesseNoeuds,
    'tirantEauMetres': b?.tirantEauMetres,
  };

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    // Sans voile : voilure par défaut proposée (RG-BAT-01, TODO-6.67),
    // enregistrée avec la fiche.
    final c = _champs['voiles']!;
    if (!_voilesParDefaut) {
      _voilesParDefaut = true;
      if (c.text.isEmpty) {
        c.text = AppLocalizations.of(context).defaultSails
            .split(',')
            .join('\n');
      }
    }
  }

  bool _voilesParDefaut = false;

  @override
  void initState() {
    super.initState();
    final v = _valeurs(_bateau);
    for (final k in _textes) {
      _champs[k] = TextEditingController(text: (v[k] as String?) ?? '');
    }
    for (final k in _nombres) {
      _champs[k] = TextEditingController(text: _texteNombre(v[k] as double?));
    }
    _champs['voiles'] = TextEditingController(
      text: (_bateau?.voiles ?? const []).join('\n'),
    );
    widget.depot.appareilCourant().then((id) {
      if (mounted) setState(() => _appareil = id);
    });
    final b = _bateau;
    if (b != null && b.aUnePhoto) {
      widget.depot.photoBateau(b.id).then((p) {
        if (mounted) setState(() => _photo = p);
      });
    }
  }

  @override
  void dispose() {
    for (final c in _champs.values) {
      c.dispose();
    }
    super.dispose();
  }

  /// Champs à envoyer : tous à la création, ceux qui changent ensuite
  /// (RG-COM-04) ; `null` efface un champ facultatif. Vide : rien à faire ;
  /// `null` : un nombre est illisible.
  Map<String, Object?>? _aEnvoyer() {
    final avant = _valeurs(_bateau);
    final creation = _bateau == null;
    final r = <String, Object?>{};
    if (creation || _type != _bateau!.type) r['type'] = _type;
    for (final k in _textes) {
      final t = _champs[k]!.text.trim();
      final v = t.isEmpty && k != 'nom' ? null : t;
      if (creation ? v != null : v != (avant[k] ?? (k == 'nom' ? '' : null))) {
        r[k] = v;
      }
    }
    for (final k in _nombres) {
      final n = _nombre(_champs[k]!.text);
      if (n != null && n.isNaN) return null;
      if (creation ? n != null : n != avant[k]) r[k] = n;
    }
    // Voiles, une par ligne (RG-BAT-01, D-372) : le serveur retire les
    // vides et les doublons.
    final voiles = _voiles(_champs['voiles']!.text);
    if (creation
        ? voiles.isNotEmpty
        : voiles.join('\n') != (_bateau?.voiles ?? const []).join('\n')) {
      r['voiles'] = voiles;
    }
    return r;
  }

  static List<String> _voiles(String texte) => [
    for (final v in texte.split('\n'))
      if (v.trim().isNotEmpty) v.trim(),
  ];

  Future<void> _enregistrer(Map<String, Object?> champs) async {
    final l = AppLocalizations.of(context);
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      final b = await widget.depot.enregistrerBateau(_bateau?.id, champs);
      if (!mounted) return;
      setState(() => _bateau = b);
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(l.boatSaved)));
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  Future<void> _choisirPhoto() async {
    final l = AppLocalizations.of(context);
    final b = _bateau;
    if (b == null) return;
    setState(() => _erreur = null);
    try {
      final p = await widget.depot.poserPhotoBateau(b.id);
      if (p != null && mounted) setState(() => _photo = p);
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    }
  }

  Future<void> _associer() async {
    final l = AppLocalizations.of(context);
    final b = _bateau;
    if (b == null) return;
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      final n = await widget.depot.associerBateau(b.id);
      if (mounted) setState(() => _bateau = n);
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  Future<bool> _confirmer(String titre, String corps) async {
    final l = AppLocalizations.of(context);
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(titre),
        content: Text(corps),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(l.cancel),
          ),
          TextButton(
            key: const Key('boat-delete-confirm'),
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(l.boatDeleteConfirm),
          ),
        ],
      ),
    );
    return ok ?? false;
  }

  /// « Supprimer le bateau » (RG-BAT-07) : confirmation, puis, si le bateau
  /// a des navigations (`confirmation_requise`), seconde confirmation qui
  /// annonce leur suppression.
  Future<void> _supprimer() async {
    final l = AppLocalizations.of(context);
    final b = _bateau;
    if (b == null) return;
    if (!await _confirmer(l.boatDeleteTitle, l.boatDeleteBody(b.nom))) return;
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      try {
        await widget.depot.supprimerBateau(b.id);
      } on ErreurApi catch (e) {
        if (e.code != 'confirmation_requise') rethrow;
        if (!mounted) return;
        if (!await _confirmer(l.boatDeleteTripsTitle, e.message)) return;
        await widget.depot.supprimerBateau(b.id, avecNavigations: true);
      }
      if (!mounted) return;
      final messager = ScaffoldMessenger.of(context);
      Navigator.of(context).pop();
      messager.showSnackBar(SnackBar(content: Text(l.boatDeleted)));
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final b = _bateau;
    final envoi = _aEnvoyer();
    final nomVide = _champs['nom']!.text.trim().isEmpty;
    final peutEnregistrer =
        !_occupe && envoi != null && envoi.isNotEmpty && !nomVide;
    final libelles = {
      'nom': l.name,
      'immatriculation': l.boatRegistration,
      'portAttache': l.boatHomePort,
      'moteur': l.boatEngine,
      'autonomie': l.boatAutonomy,
      'longueurPieds': l.boatLengthFeet,
      'largeurMetres': l.boatWidthMeters,
      'capaciteCarburantLitres': l.boatFuel,
      'vitesseNoeuds': l.boatSpeed,
      'tirantEauMetres': l.boatDraftMeters,
    };
    Widget champ(String k) {
      final nombre = _nombres.contains(k);
      final n = nombre ? _nombre(_champs[k]!.text) : null;
      return Padding(
        padding: const EdgeInsets.only(bottom: 12),
        child: TextField(
          key: Key('boat-field-$k'),
          controller: _champs[k],
          maxLength: nombre ? null : 200,
          keyboardType: nombre
              ? const TextInputType.numberWithOptions(decimal: true)
              : TextInputType.text,
          textCapitalization: k == 'nom' || k == 'portAttache'
              ? TextCapitalization.words
              : TextCapitalization.none,
          decoration: InputDecoration(
            labelText: libelles[k],
            errorText: n != null && n.isNaN ? l.boatNumberInvalid : null,
            border: const OutlineInputBorder(),
          ),
          onChanged: (_) => setState(() {}),
        ),
      );
    }

    return Scaffold(
      appBar: AppBar(title: Text(b?.nom ?? l.boatNew)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          champ('nom'),
          DropdownButtonFormField<String>(
            key: const Key('boat-field-type'),
            initialValue: _type,
            isExpanded: true,
            decoration: InputDecoration(
              labelText: l.boatType,
              border: const OutlineInputBorder(),
            ),
            items: [
              for (final t in ['voilier', 'moteur'])
                DropdownMenuItem(
                  value: t,
                  child: Text(libelleTypeBateau(l, t)),
                ),
            ],
            onChanged: (v) => setState(() => _type = v ?? _type),
          ),
          const SizedBox(height: 12),
          for (final k in [
            'longueurPieds',
            'largeurMetres',
            'immatriculation',
            'portAttache',
            'moteur',
            'autonomie',
            'capaciteCarburantLitres',
            'vitesseNoeuds',
            'tirantEauMetres',
          ])
            champ(k),
          TextField(
            key: const Key('boat-field-voiles'),
            controller: _champs['voiles'],
            minLines: 2,
            maxLines: 6,
            keyboardType: TextInputType.multiline,
            textCapitalization: TextCapitalization.sentences,
            decoration: InputDecoration(
              labelText: l.boatSails,
              helperText: l.boatSailsHelp,
              helperMaxLines: 3,
              border: const OutlineInputBorder(),
            ),
            onChanged: (_) => setState(() {}),
          ),
          const SizedBox(height: 12),
          Align(
            alignment: Alignment.centerRight,
            child: FilledButton(
              key: const Key('boat-save'),
              onPressed: peutEnregistrer ? () => _enregistrer(envoi) : null,
              child: Text(b == null ? l.boatAdd : l.save),
            ),
          ),
          if (_erreur != null) ...[
            const SizedBox(height: 8),
            MessageErreur(_erreur!, key: const Key('boat-error')),
          ],
          if (b != null) ...[
            const Divider(height: 32),
            Text(l.boatPhoto, style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            if (_photo != null)
              ClipRRect(
                borderRadius: BorderRadius.circular(12),
                child: Image.memory(
                  _photo!,
                  key: const Key('boat-photo'),
                  height: 180,
                  fit: BoxFit.cover,
                ),
              ),
            Text(l.boatPhotoHint, style: Theme.of(context).textTheme.bodySmall),
            Align(
              alignment: Alignment.centerLeft,
              child: OutlinedButton.icon(
                key: const Key('boat-photo-choose'),
                icon: const Icon(Icons.photo_library_outlined),
                label: Text(l.boatPhotoChoose),
                onPressed: _occupe ? null : _choisirPhoto,
              ),
            ),
            const Divider(height: 32),
            Text(
              '${l.boatPhone} : ${_telephone(l, b, _appareil)}',
              key: const Key('boat-phone'),
            ),
            if (_appareil != null &&
                b.appareilAssocieId != _appareil &&
                widget.depot.plateforme != null)
              Align(
                alignment: Alignment.centerLeft,
                child: OutlinedButton.icon(
                  key: const Key('boat-associate'),
                  icon: const Icon(Icons.phone_android),
                  label: Text(l.boatPhoneAssociate),
                  onPressed: _occupe ? null : _associer,
                ),
              ),
            const Divider(height: 32),
            Align(
              alignment: Alignment.centerLeft,
              child: OutlinedButton.icon(
                key: const Key('boat-delete'),
                icon: const Icon(Icons.delete_outline),
                label: Text(l.boatDelete),
                onPressed: _occupe ? null : _supprimer,
              ),
            ),
          ],
          const PiedDePage(),
        ],
      ),
    );
  }
}
