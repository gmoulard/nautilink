import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:nautilink/screens/mode_nuit.dart';

class _Tuile extends Fake implements TileImage {}

void main() {
  testWidgets('les tuiles suivent le mode nuit', (t) async {
    addTearDown(() => modeNuit.value = false);
    await t.pumpWidget(
      Directionality(
        textDirection: TextDirection.ltr,
        child: Builder(
          builder: (c) => tuileNuit(c, const SizedBox(), _Tuile()),
        ),
      ),
    );
    expect(find.byType(ColorFiltered), findsNothing);
    expect(fondDeCarte(), const Color(0xFFDCEFF8));
    modeNuit.value = true;
    await t.pump();
    expect(find.byType(ColorFiltered), findsOneWidget);
    expect(fondDeCarte(), Colors.black);
  });
}
