// Скриншоты всех разделов приложения без эмулятора (E8).
//
// Экраны настоящие: приложение целиком (роутер, тема, шрифт Manrope, иконки Material), а данные —
// сохранённые ответы Go API тестового стенда (tool/screenshot_data.sh). PNG пишутся в
// docs/screenshots/app/. В обычном `flutter test` тест пропускается: картинки зависят от шрифтов
// платформы и не годятся для сравнения в CI.
//
//   cd mobile && SCREENSHOTS=1 flutter test test/screenshots --update-goldens
import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/misc.dart' show Override;
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/money/money.dart';
import 'package:microinvest_edu/core/network/json.dart';
import 'package:microinvest_edu/core/providers.dart';
import 'package:microinvest_edu/core/storage/token_storage.dart';
import 'package:microinvest_edu/features/achievements/data/achievements_repository.dart';
import 'package:microinvest_edu/features/auth/data/auth_repository.dart';
import 'package:microinvest_edu/features/goals/data/goals_repository.dart';
import 'package:microinvest_edu/features/invest/data/invest_repository.dart';
import 'package:microinvest_edu/features/learning/data/learning_repository.dart';
import 'package:microinvest_edu/features/portfolio/data/portfolio_repository.dart';
import 'package:microinvest_edu/features/projection/data/projection_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../support/fakes.dart';
import '../support/harness.dart';

final _enabled = Platform.environment['SCREENSHOTS'] == '1';
const _out = '../../../docs/screenshots/app';
const _phone = Size(393, 852);

Json _data(String name) =>
    jsonDecode(File('test/screenshots/data/$name.json').readAsStringSync())
        as Json;

Future<void> _loadFont(String family, List<String> files) async {
  final loader = FontLoader(family);
  for (final f in files) {
    final bytes = File(f).readAsBytesSync();
    loader.addFont(Future.value(ByteData.sublistView(bytes)));
  }
  await loader.load();
}

/// Демо-пользователь: все репозитории отвечают сохранёнными ответами API.
SignedIn _demo() {
  final app = SignedIn();
  final courses = ApiPage.fromJson(_data('courses'), CourseSummary.fromJson);
  final bySlug = {for (final c in courses.items) c.id: c.slug};
  final first = ModuleDetail.fromJson(_data('module'));
  when(() => app.auth.me()).thenAnswer((_) async => User.fromJson(_data('me')));
  when(
    () => app.goals.list(
      limit: any(named: 'limit'),
      offset: any(named: 'offset'),
    ),
  ).thenAnswer((_) async => ApiPage.fromJson(_data('goals'), Goal.fromJson));
  when(() => app.goals.list())
      .thenAnswer((_) async => ApiPage.fromJson(_data('goals'), Goal.fromJson));
  when(() => app.goals.get(any()))
      .thenAnswer((_) async => Goal.fromJson(_data('goal')));
  when(() => app.portfolios.primary())
      .thenAnswer((_) async => Portfolio.fromJson(_data('portfolio')));
  when(() => app.portfolios.get(any()))
      .thenAnswer((_) async => Portfolio.fromJson(_data('portfolio')));
  when(
    () => app.portfolios.transactions(
      any(),
      limit: any(named: 'limit'),
      offset: any(named: 'offset'),
    ),
  ).thenAnswer(
    (_) async =>
        ApiPage.fromJson(_data('transactions'), VirtualTransaction.fromJson),
  );
  when(() => app.learning.courses()).thenAnswer((_) async => courses.items);
  when(() => app.learning.course(any())).thenAnswer(
    (i) async =>
        Course.fromJson(_data('course-${bySlug[i.positionalArguments.first]}')),
  );
  when(() => app.learning.course()).thenAnswer(
    (_) async => Course.fromJson(_data('course-financial-literacy')),
  );
  when(() => app.learning.module(any())).thenAnswer(
    (i) async => i.positionalArguments.first == first.id
        ? first
        : ModuleDetail.fromJson(_data('module-next')),
  );
  when(() => app.learning.submit(any(), any(), any()))
      .thenAnswer((_) async => AttemptResult.fromJson(_data('attempt')));
  when(() => app.learning.progress())
      .thenAnswer((_) async => LearningProgress.fromJson(_data('progress')));
  when(() => app.achievements.list()).thenAnswer(
    (_) async =>
        ApiPage.fromJson(_data('achievements'), Achievement.fromJson).items,
  );
  when(() => app.invest.plan(any())).thenAnswer(
    (i) async => InvestmentPlan.fromJson(
      _data(
        (i.positionalArguments.first as InvestQuery).risk ==
                RiskProfile.aggressive
            ? 'ideas-aggressive'
            : 'ideas',
      ),
    ),
  );
  when(() => app.invest.purchase(any()))
      .thenAnswer((_) async => PurchasePlan.fromJson(_data('purchase')));
  when(() => app.projections.calculate(any()))
      .thenAnswer((_) async => Projection.fromJson(_data('projection')));
  return app;
}

void main() {
  setUpAll(() async {
    registerFallbackValue(
      ProjectionInput(
        initialAmount: Money.zero,
        periodicContribution: Money.zero,
        months: 1,
        rate: Rate.tryParseInput('0')!,
      ),
    );
    final sdk = File(Platform.resolvedExecutable).parent.parent.parent.parent;
    final material = '${sdk.path}/artifacts/material_fonts';
    await _loadFont('Manrope', [
      for (final w in ['Regular', 'Medium', 'Bold', 'ExtraBold'])
        'assets/fonts/Manrope-$w.ttf',
    ]);
    await _loadFont('Roboto', [
      for (final w in ['regular', 'medium', 'bold']) '$material/roboto-$w.ttf',
    ]);
    await _loadFont('MaterialIcons', ['$material/materialicons-regular.otf']);
  });

  Future<void> shot(WidgetTester tester, String name) async {
    await tester.pumpAndSettle();
    await expectLater(
      find.byType(MaterialApp),
      matchesGoldenFile('$_out/$name.png'),
    );
  }

  Future<void> scrollTo(
    WidgetTester tester,
    Finder f, {
    bool up = false,
  }) async {
    await tester.scrollUntilVisible(
      f,
      up ? -200 : 200,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.pumpAndSettle();
  }

  Future<void> scrollBy(WidgetTester tester, double dy) async {
    await tester.drag(find.byType(Scrollable).first, Offset(0, -dy));
    await tester.pumpAndSettle();
  }

  Future<void> pumpDemo(
    WidgetTester tester, {
    ThemeMode theme = ThemeMode.light,
  }) async {
    tester.view.devicePixelRatio = 2.5;
    addTearDown(tester.view.resetDevicePixelRatio);
    await _demo().pump(tester, size: _phone, themeMode: theme);
  }

  testWidgets(
    'вход, регистрация, онбординг',
    skip: !_enabled,
    _shadows((tester) async {
      tester.view.devicePixelRatio = 2.5;
      addTearDown(tester.view.resetDevicePixelRatio);
      final app = _demo();
      await pumpApp(
        tester,
        tokens: MemoryTokenStorage(),
        size: _phone,
        themeMode: ThemeMode.light,
        overrides: <Override>[
          authRepositoryProvider.overrideWithValue(app.auth),
          ...app.dataOverrides,
        ],
      );
      await goTo(tester, '/onboarding');
      await shot(tester, '01_onboarding');
      await goTo(tester, '/login');
      await shot(tester, '02_login');
      await goTo(tester, '/register');
      await tester.enterText(
        find.byKey(const Key('email')),
        'anna@example.org',
      );
      await tester.enterText(
        find.byKey(const Key('password')),
        'Kopilka-2026!',
      );
      await shot(tester, '03_register');
    }),
  );

  testWidgets(
    'главная, цели, портфель',
    skip: !_enabled,
    _shadows((tester) async {
      await pumpDemo(tester);
      await goTo(tester, '/home');
      await shot(tester, '04_home');
      await scrollTo(tester, find.byKey(const Key('invest-open')));
      await shot(tester, '05_home_invest_widget');
      await scrollBy(tester, 600);
      await shot(tester, '06_home_learning_goals');

      await goTo(tester, '/goals');
      await shot(tester, '07_goals');
      final goalId = Goal.fromJson(_data('goal')).id;
      await goTo(tester, '/goals/$goalId');
      await shot(tester, '08_goal_detail');
      await goTo(tester, '/goals/new');
      await shot(tester, '09_goal_form');

      await goTo(tester, '/portfolio');
      await shot(tester, '10_portfolio');
      await goTo(tester, '/portfolio/contribute');
      await shot(tester, '11_contribute');
      await goTo(tester, '/portfolio/history');
      await shot(tester, '12_history');
    }),
  );

  testWidgets(
    'куда вложить и расчёт роста',
    skip: !_enabled,
    _shadows((tester) async {
      await pumpDemo(tester);
      await goTo(tester, '/invest');
      await shot(tester, '13_invest_plan');
      await scrollTo(tester, find.byKey(const Key('invest-amount')));
      await shot(tester, '14_invest_purchase');
      await scrollBy(tester, 650);
      await shot(tester, '15_invest_orders');
      await scrollBy(tester, 650);
      await shot(tester, '16_invest_orders_more');
      await scrollTo(tester, find.byKey(const Key('howto-stocks')));
      await shot(tester, '17_invest_how_to_buy');
      await scrollTo(tester, find.byKey(const Key('invest-learn')));
      await shot(tester, '18_invest_market_sources');

      await scrollTo(tester, find.byKey(const Key('invest-risk')), up: true);
      await tester.tap(find.text('Смелый'));
      await shot(tester, '19_invest_aggressive');

      await tester.ensureVisible(find.byKey(const Key('invest-project')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('invest-project')));
      await shot(tester, '20_projection_form');
      await scrollTo(tester, find.byKey(const Key('projection-submit')));
      await tester.tap(find.byKey(const Key('projection-submit')));
      await tester.pumpAndSettle();
      await shot(tester, '21_projection_result');
    }),
  );

  testWidgets(
    'обучение, урок, тест, достижения, профиль',
    skip: !_enabled,
    _shadows((tester) async {
      await pumpDemo(tester);
      await goTo(tester, '/learning');
      await shot(tester, '22_learning_financial_literacy');
      await scrollTo(tester, find.byKey(const Key('course-investing-masters')));
      await tester.tap(find.byKey(const Key('course-investing-masters')));
      await shot(tester, '23_learning_investing_masters');
      await scrollTo(
        tester,
        find.byKey(const Key('course-investing-practice')),
      );
      await tester.tap(find.byKey(const Key('course-investing-practice')));
      await shot(tester, '24_learning_investing_practice');

      final module = ModuleDetail.fromJson(_data('module'));
      await goTo(tester, '/learning/${module.id}');
      await shot(tester, '25_lesson_card');
      await tester.tap(find.byKey(const Key('lesson-next')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('lesson-next')));
      await shot(tester, '26_lesson_example');

      final key = jsonDecode(
        File('../contracts/fixtures/learning_answer_key.json')
            .readAsStringSync(),
      ) as Json;
      final correct =
          ((key['modules'] as List).cast<Json>().firstWhere(
                    (m) => m['module_id'] == module.id,
                  )['correct']
                  as Map)
              .cast<String, String>();
      await goTo(tester, '/learning/${module.id}/quiz');
      var n = 0;
      for (final option in correct.values) {
        await scrollTo(tester, find.byKey(Key('option-$option')));
        await tester.tap(find.byKey(Key('option-$option')));
        await tester.pumpAndSettle();
        if (++n == 2) await shot(tester, '27_quiz');
      }
      await scrollTo(tester, find.byKey(const Key('submit-quiz')));
      await tester.tap(find.byKey(const Key('submit-quiz')));
      await tester.pumpAndSettle();
      await shot(tester, '28_quiz_result');

      await goTo(tester, '/achievements');
      await shot(tester, '29_achievements');
      await goTo(tester, '/profile');
      await shot(tester, '30_profile');
    }),
  );

  testWidgets(
    'тёмная тема',
    skip: !_enabled,
    _shadows((tester) async {
      await pumpDemo(tester, theme: ThemeMode.dark);
      for (final (route, name) in [
        ('/home', '31_dark_home'),
        ('/invest', '32_dark_invest'),
        ('/learning', '33_dark_learning'),
        ('/goals', '34_dark_goals'),
        ('/profile', '35_dark_profile'),
      ]) {
        await goTo(tester, route);
        await shot(tester, name);
      }
      await goTo(tester, '/invest');
      await scrollTo(tester, find.byKey(const Key('invest-amount')));
      await scrollBy(tester, 300);
      await shot(tester, '36_dark_invest_orders');
    }),
  );
}

/// Тени в тестах по умолчанию отключены; для скриншотов включаются на время теста и
/// возвращаются до проверки инвариантов фреймворка.
Future<void> Function(WidgetTester) _shadows(
  Future<void> Function(WidgetTester) body,
) => (tester) async {
  debugDisableShadows = false;
  try {
    await body(tester);
  } finally {
    debugDisableShadows = true;
  }
};
