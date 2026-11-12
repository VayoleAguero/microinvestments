import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/widgets/lesson_node.dart';
import 'package:microinvest_edu/core/widgets/streak_widgets.dart';
import 'package:microinvest_edu/features/learning/data/learning_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

const course = Course([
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
      ModuleSummary(id: 'm2', title: 'Подушка безопасности', order: 2),
      ModuleSummary(
        id: 'm3',
        title: 'Вклады',
        order: 3,
        status: ModuleStatus.locked,
      ),
    ],
  ),
]);

void main() {
  testWidgets(
    'путь курса: узлы с ✓/номером/замком и семантикой, прогресс и серия',
    (tester) async {
      final app = SignedIn();
      when(() => app.learning.course()).thenAnswer((_) async => course);
      when(() => app.learning.progress())
          .thenAnswer((_) async => const LearningProgress(3, 1, 33));
      when(() => app.streaks.streak()).thenAnswer((_) async => streakOf(2));
      await app.pump(tester);
      await goTo(tester, '/learning');

      expect(find.text('Раздел 1. Деньги под контролем'), findsOneWidget);
      expect(find.byKey(const Key('learning-progress-header')), findsOneWidget);
      expect(find.byType(StreakBadge), findsOneWidget);
      final nodes = tester
          .widgetList<LessonNode>(find.byType(LessonNode))
          .toList();
      expect(nodes.map((n) => n.state), [
        LessonNodeState.passed,
        LessonNodeState.available,
        LessonNodeState.locked,
      ]);
      expect(
        find.bySemanticsLabel('Урок 2, Подушка безопасности, Доступен'),
        findsOneWidget,
      );
      expect(find.bySemanticsLabel('Урок 3, Вклады, Закрыт'), findsOneWidget);
      expect(find.byIcon(Icons.lock_rounded), findsOneWidget);
      // Узлы «змейкой»: второй сдвинут относительно первого.
      final x1 = tester.getCenter(find.byKey(const Key('module-m1'))).dx;
      final x2 = tester.getCenter(find.byKey(const Key('module-m2'))).dx;
      expect((x1 - x2).abs(), greaterThan(20));
    },
  );

  testWidgets('путь курса при 200 % без переполнений', (tester) async {
    final app = SignedIn();
    when(() => app.learning.course()).thenAnswer((_) async => course);
    await app.pump(tester, textScale: 2);
    await goTo(tester, '/learning');
    expect(tester.takeException(), isNull);
    expect(find.byKey(const Key('module-m1')), findsOneWidget);
  });
}
