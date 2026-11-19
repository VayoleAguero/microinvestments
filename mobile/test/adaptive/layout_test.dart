import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/money/money.dart';
import 'package:microinvest_edu/core/network/json.dart';
import 'package:microinvest_edu/core/providers.dart';
import 'package:microinvest_edu/core/storage/token_storage.dart';
import 'package:microinvest_edu/features/achievements/data/achievements_repository.dart';
import 'package:microinvest_edu/features/learning/data/learning_repository.dart';
import 'package:microinvest_edu/features/portfolio/data/portfolio_repository.dart';
import 'package:microinvest_edu/features/projection/application/projection_controller.dart';
import 'package:microinvest_edu/features/projection/data/projection_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../features/learning/quiz_test.dart' show m1, module;
import '../features/projection/projection_test.dart' show projection;
import '../support/fakes.dart';
import '../support/harness.dart';

/// Адаптивность (P7.12): каждый экран строится без overflow и других исключений
/// на узком телефоне, в альбомной ориентации и с крупным шрифтом.
const configs = <(String, Size, double)>[
  ('узкий 320×568', Size(320, 568), 1.0),
  ('альбомная 800×360', Size(800, 360), 1.0),
  ('шрифт 200 %', Size(400, 800), 2.0),
];

const signedInRoutes = [
  '/home',
  '/goals',
  '/goals/new',
  '/goals/g1',
  '/portfolio',
  '/portfolio/history',
  '/portfolio/contribute',
  '/projection',
  '/projection/result',
  '/invest',
  '/learning',
  '/learning/$m1',
  '/learning/$m1/quiz',
  '/achievements',
  '/profile',
];

SignedIn richData() {
  final app = SignedIn();
  final longGoal = goal(
    title: 'Очень длинное название учебной цели на несколько лет вперёд',
  );
  when(() => app.goals.list()).thenAnswer(
    (_) async => ApiPage(
      items: [
        longGoal,
        goal(id: 'g2'),
      ],
      limit: 100,
      offset: 0,
      hasMore: false,
    ),
  );
  when(() => app.goals.get(any())).thenAnswer((_) async => longGoal);
  when(() => app.portfolios.primary())
      .thenAnswer((_) async => portfolio('9999999999.99', 42));
  when(
    () => app.portfolios.transactions(
      any(),
      limit: any(named: 'limit'),
      offset: any(named: 'offset'),
    ),
  ).thenAnswer(
    (_) async => ApiPage(
      items: [
        for (var i = 0; i < 5; i++)
          VirtualTransaction(
            id: 'tx$i',
            amount: Money.fromApi('1000000.00'),
            createdAt: DateTime.utc(2026, 11, 8, 12, i),
          ),
      ],
      limit: 20,
      offset: 0,
      hasMore: false,
    ),
  );
  when(() => app.learning.progress())
      .thenAnswer((_) async => const LearningProgress(3, 2, 66));
  when(() => app.learning.course()).thenAnswer(
    (_) async => const Course([
      CourseUnit(
        id: 'u1',
        title: 'Основы личных финансов и привычка копить',
        description: 'Доходы, расходы, бюджет',
        modules: [
          ModuleSummary(
            id: m1,
            title: 'Регулярные небольшие взносы и привычка копить',
            order: 1,
            status: ModuleStatus.passed,
          ),
          ModuleSummary(id: 'm2', title: 'Сложный процент', order: 2),
        ],
      ),
    ]),
  );
  when(() => app.learning.module(any()))
      .thenAnswer((_) async => module(passed: true));
  when(() => app.achievements.list()).thenAnswer(
    (_) async => [
      Achievement(
        code: 'FIRST_LESSON_PASSED',
        title: 'Первый урок пройден',
        description: 'Успешно пройден тест первого учебного модуля.',
        unlocked: true,
        earnedAt: DateTime.utc(2026, 11, 8),
      ),
      const Achievement(
        code: 'ALL_LESSONS_PASSED',
        title: 'Все уроки пройдены',
        description: 'Пройдены тесты всех учебных модулей.',
        unlocked: false,
      ),
    ],
  );
  when(() => app.projections.calculate(any()))
      .thenAnswer((_) async => projection(finalValue: '9999999999.99'));
  return app;
}

void main() {
  setUpAll(() {
    registerFallbackValue(
      ProjectionInput(
        initialAmount: Money.zero,
        periodicContribution: Money.zero,
        months: 1,
        rate: Rate.tryParseInput('0')!,
      ),
    );
  });

  for (final (name, size, scale) in configs) {
    group(name, () {
      testWidgets('экраны без входа', (tester) async {
        final app = SignedIn();
        await pumpApp(
          tester,
          tokens: MemoryTokenStorage(),
          size: size,
          textScale: scale,
          overrides: [
            authRepositoryProvider.overrideWithValue(app.auth),
            ...app.dataOverrides,
          ],
        );
        for (final route in ['/onboarding', '/login', '/register']) {
          await goTo(tester, route);
          expect(tester.takeException(), isNull, reason: route);
        }
      });

      testWidgets('экраны вошедшего пользователя', (tester) async {
        final app = richData();
        await app.pump(tester, size: size, textScale: scale);
        final container = ProviderScope.containerOf(
          tester.element(find.byType(Navigator).first),
        );
        await container
            .read(projectionProvider.notifier)
            .calculate(
              ProjectionInput(
                initialAmount: Money.fromApi('100.00'),
                periodicContribution: Money.fromApi('100.00'),
                months: 1,
                rate: Rate.tryParseInput('6')!,
              ),
            );
        for (final route in signedInRoutes) {
          await goTo(tester, route);
          expect(tester.takeException(), isNull, reason: route);
        }
      });
    });
  }
}
