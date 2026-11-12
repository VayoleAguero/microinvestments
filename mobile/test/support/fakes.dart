import 'package:flutter/material.dart';
import 'package:flutter_riverpod/misc.dart' show Override;
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/money/money.dart';
import 'package:microinvest_edu/core/network/json.dart' show ApiPage;
import 'package:microinvest_edu/core/providers.dart';
import 'package:microinvest_edu/core/storage/token_storage.dart';
import 'package:microinvest_edu/features/achievements/data/achievements_repository.dart';
import 'package:microinvest_edu/features/goals/data/goals_repository.dart';
import 'package:microinvest_edu/features/learning/data/learning_repository.dart';
import 'package:microinvest_edu/features/portfolio/data/portfolio_repository.dart';
import 'package:microinvest_edu/features/projection/data/projection_repository.dart';
import 'package:microinvest_edu/features/streak/data/streak_repository.dart';
import 'package:mocktail/mocktail.dart';

import 'harness.dart';

class MockGoalsRepository extends Mock implements GoalsRepository {}

class MockPortfolioRepository extends Mock implements PortfolioRepository {}

class MockLearningRepository extends Mock implements LearningRepository {}

class MockProjectionRepository extends Mock implements ProjectionRepository {}

class MockAchievementsRepository extends Mock
    implements AchievementsRepository {}

class MockStreakRepository extends Mock implements StreakRepository {}

Streak streakOf(int current, {bool today = false, int? longest}) => Streak(
  current: current,
  longest: longest ?? current,
  todayCompleted: today,
  timeZone: 'Europe/Moscow',
  week: [
    for (var i = 6; i >= 0; i--)
      StreakDay(
        DateTime.utc(2026, 11, 12).subtract(Duration(days: i)),
        i == 0 ? today : (i <= current - (today ? 1 : 0)),
      ),
  ],
);

const portfolioId = '9f1c2d3e-4b5a-4c6d-8e7f-a0b1c2d3e4f5';

Portfolio portfolio([String total = '0.00', int count = 0]) => Portfolio(
  id: portfolioId,
  title: 'Учебный портфель',
  totalContributed: Money.fromApi(total),
  transactionCount: count,
  disclaimer: 'Все суммы и операции виртуальные',
);

Goal goal({String id = 'g1', String title = 'Обучение'}) => Goal(
  id: id,
  title: title,
  targetAmount: Money.fromApi('120000.00'),
  contributionAmount: Money.fromApi('3000.00'),
  periodMonths: 36,
  createdAt: DateTime.utc(2026, 11, 8),
  updatedAt: DateTime.utc(2026, 11, 8),
);

/// Дублёры всех репозиториев вошедшего пользователя с нейтральными ответами по умолчанию.
class SignedIn {
  SignedIn() {
    registerFallbackValue(Money.zero);
    registerFallbackValue(<String, dynamic>{});
    registerFallbackValue(
      const GoalInput(
        title: 't',
        targetAmount: Money.zero,
        contributionAmount: Money.zero,
        periodMonths: 1,
      ),
    );
    when(() => auth.me()).thenAnswer((_) async => testUser);
    when(() => achievements.list()).thenAnswer((_) async => const []);
    when(() => portfolios.primary()).thenAnswer((_) async => portfolio());
    when(() => goals.list()).thenAnswer(
      (_) async =>
          const ApiPage<Goal>(items: [], limit: 100, offset: 0, hasMore: false),
    );
    when(() => learning.progress())
        .thenAnswer((_) async => const LearningProgress(3, 0, 0));
    when(() => learning.course()).thenAnswer((_) async => const Course([]));
    when(() => streaks.streak()).thenAnswer((_) async => streakOf(0));
  }

  final auth = MockAuthRepository();
  final goals = MockGoalsRepository();
  final portfolios = MockPortfolioRepository();
  final learning = MockLearningRepository();
  final projections = MockProjectionRepository();
  final achievements = MockAchievementsRepository();
  final streaks = MockStreakRepository();

  /// Пояс «устройства» в тестах; совпадает с серверным — PATCH /me не вызывается.
  String deviceTimeZone = 'Europe/Moscow';
  final tokens = MemoryTokenStorage('valid-token');

  /// Подмены репозиториев данных (без auth).
  List<Override> get dataOverrides => [
    goalsRepositoryProvider.overrideWithValue(goals),
    portfolioRepositoryProvider.overrideWithValue(portfolios),
    learningRepositoryProvider.overrideWithValue(learning),
    projectionRepositoryProvider.overrideWithValue(projections),
    achievementsRepositoryProvider.overrideWithValue(achievements),
    streakRepositoryProvider.overrideWithValue(streaks),
    deviceTimeZoneProvider.overrideWithValue(() async => deviceTimeZone),
  ];

  List<Override> get overrides => [
    authRepositoryProvider.overrideWithValue(auth),
    ...dataOverrides,
  ];

  Future<void> pump(
    WidgetTester tester, {
    List<Override> extra = const [],
    Size size = const Size(400, 800),
    double textScale = 1.0,
    ThemeMode themeMode = ThemeMode.system,
  }) => pumpApp(
    tester,
    tokens: tokens,
    size: size,
    textScale: textScale,
    themeMode: themeMode,
    overrides: [...overrides, ...extra],
  );
}
