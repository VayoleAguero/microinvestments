import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fakes.dart';

void main() {
  testWidgets('нижняя навигация: Главная · Цели · Обучение · Профиль', (
    tester,
  ) async {
    final app = SignedIn();
    await app.pump(tester);
    final bar = find.byType(NavigationBar);
    expect(bar, findsOneWidget);
    for (final label in ['Главная', 'Цели', 'Обучение', 'Профиль']) {
      expect(
        find.descendant(of: bar, matching: find.text(label)),
        findsOneWidget,
        reason: label,
      );
    }
    await tester.tap(find.descendant(of: bar, matching: find.text('Цели')));
    await tester.pumpAndSettle();
    expect(tester.widget<NavigationBar>(bar).selectedIndex, 1);
    expect(find.byType(NavigationBar), findsOneWidget);
  });

  testWidgets('главная: бейдж «Учебный» у баланса, без карточки серии', (
    tester,
  ) async {
    final app = SignedIn();
    await app.pump(tester);
    expect(find.text('Учебный'), findsOneWidget);
    expect(find.text('Здравствуйте!'), findsOneWidget);
    expect(find.byKey(const Key('total-contributed')), findsOneWidget);
    await tester.scrollUntilVisible(
      find.byKey(const Key('continue-learning')),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    expect(find.byKey(const Key('streak-card')), findsNothing);
  });
}
