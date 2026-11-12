import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/features/learning/data/learning_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../support/fakes.dart';
import '../support/harness.dart';

const _course = Course([
  CourseUnit(
    id: 'u1',
    title: 'Деньги под контролем',
    description: 'Бюджет и подушка',
    modules: [
      ModuleSummary(
        id: 'm1',
        title: 'Бюджет',
        order: 1,
        status: ModuleStatus.passed,
      ),
      ModuleSummary(id: 'm2', title: 'Подушка', order: 2),
      ModuleSummary(
        id: 'm3',
        title: 'Вклады',
        order: 3,
        status: ModuleStatus.locked,
      ),
    ],
  ),
]);

/// Ключевые экраны E3 §4: зона касания ≥ 48, подписи у нажимаемых элементов, контраст
/// текста — встроенные проверки Flutter (accessibility guidelines), в светлой и тёмной теме.
void main() {
  const screens = ['/home', '/goals', '/learning', '/profile', '/achievements'];

  for (final mode in [ThemeMode.light, ThemeMode.dark]) {
    for (final route in screens) {
      testWidgets('${mode.name} $route: доступность', (tester) async {
        final handle = tester.ensureSemantics();
        final app = SignedIn();
        when(() => app.learning.course()).thenAnswer((_) async => _course);
        when(() => app.streaks.streak())
            .thenAnswer((_) async => streakOf(3, today: true));
        await app.pump(tester, themeMode: mode);
        if (route != '/home') await goTo(tester, route);
        expect(
          Theme.of(tester.element(find.byType(Scaffold).last)).brightness,
          mode == ThemeMode.dark ? Brightness.dark : Brightness.light,
        );
        await expectLater(tester, meetsGuideline(androidTapTargetGuideline));
        await expectLater(tester, meetsGuideline(labeledTapTargetGuideline));
        await expectLater(tester, meetsGuideline(textContrastGuideline));
        handle.dispose();
      });
    }
  }

  testWidgets('онбординг: доступность и дисклеймер на первом слайде', (
    tester,
  ) async {
    final handle = tester.ensureSemantics();
    await pumpApp(tester, overrides: const []);
    expect(find.textContaining('нет реальных денег'), findsOneWidget);
    await expectLater(tester, meetsGuideline(androidTapTargetGuideline));
    await expectLater(tester, meetsGuideline(textContrastGuideline));
    handle.dispose();
  });
}
