/// Journal de bord affiché (RG-JRN-13, D-448) : une position automatique
/// est cachée quand l'entrée affichée juste avant est aussi une position
/// automatique avec le même nom de lieu le plus proche (seuls l'heure et la
/// position changent) ; elle est affichée quand ce nom change. Les autres
/// entrées restent toutes ; les exports gardent toutes les positions.
/// [journal] dans l'ordre chronologique.
List<T> journalAffiche<T>(
  Iterable<T> journal,
  String Function(T) type,
  String? Function(T) lieu,
) {
  final r = <T>[];
  for (final e in journal) {
    if (r.isNotEmpty &&
        type(e) == 'position_automatique' &&
        type(r.last) == 'position_automatique' &&
        (lieu(r.last) ?? '') == (lieu(e) ?? '')) {
      continue;
    }
    r.add(e);
  }
  return r;
}
