/// Journal de bord affiché (RG-JRN-13, D-448, D-22dec26-16:44-337) : une position
/// automatique n'est montrée que si son nom de lieu le plus proche diffère du
/// dernier nom connu dans le journal, quelles que soient les entrées entre les
/// deux ; sans nom, elle est cachée. Les autres entrées restent toutes ; les
/// exports gardent toutes les positions. [journal] dans l'ordre chronologique.
List<T> journalAffiche<T>(
  Iterable<T> journal,
  String Function(T) type,
  String? Function(T) lieu,
) {
  final r = <T>[];
  var dernier = '';
  for (final e in journal) {
    final nom = lieu(e) ?? '';
    final repetee =
        type(e) == 'position_automatique' && (nom.isEmpty || nom == dernier);
    if (nom.isNotEmpty) dernier = nom;
    if (!repetee) r.add(e);
  }
  return r;
}
