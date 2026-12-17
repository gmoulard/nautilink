import 'package:flutter/material.dart';

import '../l10n/app_localizations.dart';
import '../reel/depot_reel.dart';
import '../reel/reseau_telephone.dart';

/// « Réseau de mon téléphone » de « Paramètres » (RG-PRM-10, D-379) :
/// « Orange », « SFR », « Bouygues Telecom », « Free », les réseaux d'outre-mer
/// de l'Arcep (D-395) ou « Je ne sais pas ».
/// Sur Android, l'opérateur de la carte SIM des SMS est proposé d'office ;
/// sur iPhone, rien n'est choisi tant que le navigateur ne l'a pas fait.
/// Gardé sur le téléphone et envoyé au serveur avec lui, au retour du réseau
/// s'il n'y en a pas (RG-COM-04).
class ReglageReseauTelephone extends StatelessWidget {
  const ReglageReseauTelephone({super.key, required this.depot});
  final DepotReel depot;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final aide = depot.plateforme == 'ios'
        ? l.phoneNetworkHelpIphone
        : l.phoneNetworkHelpAndroid;
    return ListenableBuilder(
      listenable: depot,
      builder: (context, _) {
        final choix = depot.reseauTelephone;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              l.phoneNetwork,
              key: const Key('settings-network'),
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 4),
            Text(aide, style: Theme.of(context).textTheme.bodySmall),
            const SizedBox(height: 12),
            DropdownButtonFormField<ReseauTelephone>(
              key: ValueKey('phone-network-${choix?.code}'),
              isExpanded: true,
              initialValue: choix,
              hint: Text(l.phoneNetworkChoose),
              items: [
                for (final r in ReseauTelephone.operateurs)
                  DropdownMenuItem(value: r, child: Text(r.nom)),
                DropdownMenuItem(
                  value: ReseauTelephone.inconnu,
                  child: Text(l.networkUnknown),
                ),
              ],
              onChanged: (r) {
                if (r != null) depot.choisirReseauTelephone(r);
              },
            ),
          ],
        );
      },
    );
  }
}
