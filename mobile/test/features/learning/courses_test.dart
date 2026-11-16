import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/features/learning/data/learning_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

const _finance = Course(
  [
    CourseUnit(
      id: 'u1',
      title: 'Деньги под контролем',
      description: 'Бюджет',
      modules: [
        ModuleSummary(
          id: 'm1',
          title: 'Бюджет',
          order: 1,
          status: ModuleStatus.passed,
        ),
      ],
    ),
  ],
  id: 'c1',
  slug: 'financial-literacy',
  title: 'Финансовая грамотность',
);

const _invest = Course(
  [
    CourseUnit(
      id: 'u6',
      title: 'Мышление инвестора',
      description: 'Грэм и Баффет',
      modules: [
        ModuleSummary(id: 'm18', title: 'Инвестор и спекулянт', order: 18),
        ModuleSummary(
          id: 'm19',
          title: 'Мистер Рынок',
          order: 19,
          status: ModuleStatus.locked,
        ),
      ],
    ),
  ],
  id: 'c2',
  slug: 'investing-masters',
  title: 'Инвестирование: уроки великих инвесторов',
  description: 'Принципы долгосрочных инвесторов',
);

const _catalog = [
  CourseSummary(
    id: 'c1',
    slug: 'financial-literacy',
    title: 'Финансовая грамотность',
    totalModules: 1,
    passedModules: 1,
  ),
  CourseSummary(
    id: 'c2',
    slug: 'investing-masters',
    title: 'Инвестирование: уроки великих инвесторов',
    totalModules: 2,
  ),
];

SignedIn _twoCourses() {
  final app = SignedIn();
  when(() => app.learning.courses()).thenAnswer((_) async => _catalog);
  when(() => app.learning.course(null)).thenAnswer((_) async => _finance);
  when(() => app.learning.course('c1')).thenAnswer((_) async => _finance);
  when(() => app.learning.course('c2')).thenAnswer((_) async => _invest);
  return app;
}

void main() {
  testWidgets('выбор курса: переключение загружает выбранный курс, '
      'уроки нумеруются внутри курса', (tester) async {
    final app = _twoCourses();
    await app.pump(tester);
    await goTo(tester, '/learning');

    expect(find.byKey(const Key('course-financial-literacy')), findsOneWidget);
    expect(find.byKey(const Key('course-title')), findsOneWidget);
    expect(find.text('Финансовая грамотность'), findsOneWidget);

    await tester.tap(find.byKey(const Key('course-investing-masters')));
    await tester.pumpAndSettle();

    verify(() => app.learning.course('c2')).called(greaterThanOrEqualTo(1));
    expect(find.text('Раздел 1. Мышление инвестора'), findsOneWidget);
    // display_order в API сквозной (18), а в курсе это урок 1.
    expect(
      find.bySemanticsLabel('Урок 1, Инвестор и спекулянт, Доступен'),
      findsOneWidget,
    );
    expect(find.text('Пройдено 0 из 2 (0 %)'), findsOneWidget);
    final chip = tester.widget<ChoiceChip>(
      find.byKey(const Key('course-investing-masters')),
    );
    expect(chip.selected, isTrue);
    await tester.scrollUntilVisible(
      find.byKey(const Key('module-m19')),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    expect(
      find.bySemanticsLabel('Урок 2, Мистер Рынок, Закрыт'),
      findsOneWidget,
    );
  });

  testWidgets('один курс — без переключателя', (tester) async {
    final app = SignedIn();
    when(() => app.learning.courses()).thenAnswer((_) async => [_catalog[0]]);
    when(() => app.learning.course(null)).thenAnswer((_) async => _finance);
    await app.pump(tester);
    await goTo(tester, '/learning');
    expect(find.byType(ChoiceChip), findsNothing);
    expect(find.byKey(const Key('course-title')), findsOneWidget);
  });

  testWidgets('главная: «Продолжить» ведёт в первый незавершённый курс', (
    tester,
  ) async {
    final app = _twoCourses();
    await app.pump(tester);
    await tester.scrollUntilVisible(
      find.byKey(const Key('continue-learning')),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    expect(find.text('Продолжить: Инвестор и спекулянт'), findsOneWidget);
    verify(() => app.learning.course('c2')).called(greaterThanOrEqualTo(1));
  });

  testWidgets('выбор курса при 200 % без переполнений', (tester) async {
    final app = _twoCourses();
    await app.pump(tester, textScale: 2);
    await goTo(tester, '/learning');
    expect(tester.takeException(), isNull);
    expect(find.byKey(const Key('course-investing-masters')), findsOneWidget);
  });
}
