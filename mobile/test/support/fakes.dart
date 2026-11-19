import 'package:flutter/material.dart';
import 'package:flutter_riverpod/misc.dart' show Override;
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/money/money.dart';
import 'package:microinvest_edu/core/network/json.dart' show ApiPage;
import 'package:microinvest_edu/core/providers.dart';
import 'package:microinvest_edu/core/storage/token_storage.dart';
import 'package:microinvest_edu/features/achievements/data/achievements_repository.dart';
import 'package:microinvest_edu/features/goals/data/goals_repository.dart';
import 'package:microinvest_edu/features/invest/data/invest_repository.dart';
import 'package:microinvest_edu/features/learning/data/learning_repository.dart';
import 'package:microinvest_edu/features/portfolio/data/portfolio_repository.dart';
import 'package:microinvest_edu/features/projection/data/projection_repository.dart';
import 'package:mocktail/mocktail.dart';

import 'harness.dart';

class MockGoalsRepository extends Mock implements GoalsRepository {}

class MockPortfolioRepository extends Mock implements PortfolioRepository {}

class MockLearningRepository extends Mock implements LearningRepository {}

class MockProjectionRepository extends Mock implements ProjectionRepository {}

class MockAchievementsRepository extends Mock
    implements AchievementsRepository {}

class MockInvestRepository extends Mock implements InvestRepository {}

/// Ответ GET /investment-ideas (как у Go API).
InvestmentPlan investPlan({String? goalId = 'g1', String rate = '13.90'}) =>
    InvestmentPlan.fromJson({
      'goal': goalId == null ? null : {'id': goalId, 'title': 'Обучение'},
      'risk_profile': 'balanced',
      'horizon_months': 36,
      'horizon': 'long',
      'horizon_label': '3–7 лет',
      'horizon_note': 'Срок 3–7 лет: акции успевают восстановиться.',
      'monthly_contribution': '3000.00',
      'expected_annual_rate_percent': rate,
      'allocations': [
        _alloc('money_market', 'Фонды денежного рынка', 10, '300.00'),
        _alloc('ofz', 'ОФЗ — облигации федерального займа', 30, '900.00'),
        _alloc('corp_bonds', 'Корпоративные облигации', 15, '450.00'),
        _alloc('stocks', 'Акции через фонд на индекс', 40, '1200.00'),
        _alloc('gold', 'Золото', 5, '150.00'),
      ],
      'steps': ['Сначала подушка безопасности.', 'Откройте брокерский счёт.'],
      'warnings': ['Гарантированной доходности не бывает.'],
      'market': {
        'as_of': '2026-11-17',
        'key_rate_percent': '14.00',
        'summary': 'Ключевая ставка — 14 %.',
        'sources': [
          {
            'title': 'Банк России',
            'url': 'https://www.cbr.ru/hd_base/keyrate/',
          },
        ],
      },
      'learn_course_slug': 'investing-practice',
      'disclaimer': 'Учебная модель распределения, а не индивидуальная инвестиционная рекомендация.',
    });

Map<String, dynamic> _alloc(String code, String title, int share, String m) => {
  'code': code,
  'title': title,
  'share_percent': share,
  'monthly_amount': m,
  'expected_rate_percent': '13.00',
  'rate_range': '13–14 %',
  'risk_level': 'low',
  'liquidity': 'В любой торговый день',
  'why': 'Потому что надёжно.',
  'how_to_buy': ['Найдите фонд в приложении брокера.'],
};

/// Ответ GET /investment-ideas/purchase (как у Go API).
PurchasePlan investPurchase({String amount = '1500.00'}) =>
    PurchasePlan.fromJson({
      'amount': amount,
      'amount_source': 'portfolio',
      'goal': null,
      'risk_profile': 'balanced',
      'horizon_months': 36,
      'horizon_label': '3–7 лет',
      'expected_annual_rate_percent': '13.90',
      'orders': amount == '0.00'
          ? <Object>[]
          : [
              {
                'class': 'stocks',
                'class_title': 'Акции через фонд на индекс',
                'kind': 'fund',
                'secid': 'EQMX',
                'name': 'БПИФ Индекс МосБиржи',
                'lots': 7,
                'lot_size': 1,
                'lot_price': '135.25',
                'cost': '946.75',
                'yield_percent': null,
                'maturity_date': null,
                'sector': null,
                'reason': 'Самый ликвидный фонд класса.',
              },
              {
                'class': 'ofz',
                'class_title': 'ОФЗ',
                'kind': 'bond',
                'secid': 'SU26237RMFS6',
                'name': 'ОФЗ 26237',
                'lots': 1,
                'lot_size': 1,
                'lot_price': '553.00',
                'cost': '553.00',
                'yield_percent': '15.10',
                'maturity_date': '2029-03-14',
                'sector': null,
                'reason': 'Ступень лесенки ОФЗ.',
              },
            ],
      'classes': [
        {
          'class': 'stocks',
          'title': 'Акции',
          'target_percent': 40,
          'target_amount': '600.00',
          'actual_amount': amount == '0.00' ? '0.00' : '946.75',
        },
        {
          'class': 'ofz',
          'title': 'ОФЗ',
          'target_percent': 60,
          'target_amount': '900.00',
          'actual_amount': amount == '0.00' ? '0.00' : '553.00',
        },
      ],
      'invested': amount == '0.00' ? '0.00' : '1499.75',
      'cash_left': amount == '0.00' ? '0.00' : '0.25',
      'notes': amount == '0.00'
          ? ['Сумма накоплений пока 0 ₽ — добавьте взнос.']
          : <String>[],
      'source': {
        'name': 'Московская биржа, MOEX ISS',
        'url': 'https://iss.moex.com/iss/reference/',
        'fetched_at': '2026-11-19T09:00:00Z',
        'stale': false,
      },
      'disclaimer': 'Учебный подбор по открытым данным биржи.',
    });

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
    when(() => learning.course(any()))
        .thenAnswer((_) async => const Course([]));
    when(() => learning.courses()).thenAnswer((_) async => const []);
    registerFallbackValue(const InvestQuery());
    when(() => invest.plan(any())).thenAnswer((_) async => investPlan());
    when(() => invest.purchase(any()))
        .thenAnswer((_) async => investPurchase());
  }

  final auth = MockAuthRepository();
  final goals = MockGoalsRepository();
  final portfolios = MockPortfolioRepository();
  final learning = MockLearningRepository();
  final projections = MockProjectionRepository();
  final achievements = MockAchievementsRepository();
  final invest = MockInvestRepository();
  final tokens = MemoryTokenStorage('valid-token');

  /// Подмены репозиториев данных (без auth).
  List<Override> get dataOverrides => [
    goalsRepositoryProvider.overrideWithValue(goals),
    portfolioRepositoryProvider.overrideWithValue(portfolios),
    learningRepositoryProvider.overrideWithValue(learning),
    projectionRepositoryProvider.overrideWithValue(projections),
    achievementsRepositoryProvider.overrideWithValue(achievements),
    investRepositoryProvider.overrideWithValue(invest),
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
