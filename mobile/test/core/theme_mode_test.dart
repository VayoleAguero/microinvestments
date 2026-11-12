import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fakes.dart';
import '../support/harness.dart';

void main() {
  testWidgets('профиль: переключатель темы меняет тему приложения', (
    tester,
  ) async {
    final app = SignedIn();
    await app.pump(tester);
    await goTo(tester, '/profile');
    MaterialApp material() =>
        tester.widget<MaterialApp>(find.byType(MaterialApp));
    expect(material().themeMode, ThemeMode.system);
    await tester.scrollUntilVisible(
      find.text('Тёмная'),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.tap(find.text('Тёмная'));
    await tester.pumpAndSettle();
    expect(material().themeMode, ThemeMode.dark);
    expect(
      Theme.of(tester.element(find.text('Тёмная'))).brightness,
      Brightness.dark,
    );
    await tester.tap(find.text('Светлая'));
    await tester.pumpAndSettle();
    expect(material().themeMode, ThemeMode.light);
  });
}
