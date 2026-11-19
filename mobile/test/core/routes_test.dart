import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/core/router/not_found_screen.dart';
import 'package:microinvest_edu/core/router/routes.dart';
import 'package:microinvest_edu/features/achievements/presentation/achievements_screen.dart';
import 'package:microinvest_edu/features/auth/presentation/auth_form_screen.dart';
import 'package:microinvest_edu/features/auth/presentation/onboarding_screen.dart';
import 'package:microinvest_edu/features/dashboard/presentation/dashboard_screen.dart';
import 'package:microinvest_edu/features/goals/presentation/goal_form_screen.dart';
import 'package:microinvest_edu/features/goals/presentation/goals_list_screen.dart';
import 'package:microinvest_edu/features/invest/presentation/invest_screen.dart';
import 'package:microinvest_edu/features/learning/presentation/learning_list_screen.dart';
import 'package:microinvest_edu/features/learning/presentation/lesson_screen.dart';
import 'package:microinvest_edu/features/learning/presentation/quiz_result_screen.dart';
import 'package:microinvest_edu/features/learning/presentation/quiz_screen.dart';
import 'package:microinvest_edu/features/portfolio/presentation/contribute_screen.dart';
import 'package:microinvest_edu/features/portfolio/presentation/history_screen.dart';
import 'package:microinvest_edu/features/portfolio/presentation/portfolio_screen.dart';
import 'package:microinvest_edu/features/profile/presentation/profile_screen.dart';
import 'package:microinvest_edu/features/projection/presentation/projection_form_screen.dart';
import 'package:microinvest_edu/features/projection/presentation/projection_result_screen.dart';
import 'package:mocktail/mocktail.dart';

import '../support/fakes.dart';
import '../support/harness.dart';

/// Все шаблоны путей из таблицы маршрутов (с учётом вложенных ShellRoute).
List<String> _patterns(List<RouteBase> routes) => [
  for (final r in routes) ...[if (r is GoRoute) r.path, ..._patterns(r.routes)],
];

bool _matches(String pattern, String path) =>
    RegExp('^${pattern.replaceAll(RegExp(r':[A-Za-z]+'), '[^/]+')}\$')
        .hasMatch(path);

/// Пути переходов из исходников: `context.go/push/pushReplacement('…')`, `Uri(path: '…')`
/// и вкладки нижней навигации. Интерполяция (`$id`, `${m.id}`) заменяется на `x`.
Map<String, String> _navigationTargets() {
  final call = RegExp(
    r"""(?:\.go|\.push|\.pushReplacement)\(\s*'([^']*)'|Uri\(\s*path:\s*'([^']*)'|path:\s*'(/[^']*)',\s*\n?\s*(?:icon|label)""",
  );
  final out = <String, String>{};
  for (final f in Directory('lib').listSync(recursive: true)) {
    if (f is! File || !f.path.endsWith('.dart')) continue;
    if (f.path.replaceAll(r'\', '/').endsWith('core/router/routes.dart')) {
      continue;
    }
    final src = f.readAsStringSync();
    for (final m in call.allMatches(src)) {
      final raw = m.group(1) ?? m.group(2) ?? m.group(3)!;
      final path = raw
          .replaceAll(RegExp(r'\$\{[^}]*\}'), 'x')
          .replaceAll(RegExp(r'\$[A-Za-z_]+'), 'x')
          .split('?')
          .first;
      final line = src.substring(0, m.start).split('\n').length;
      out['${f.path}:$line'] = path;
    }
  }
  return out;
}

void main() {
  test('каждый переход в коде ведёт на объявленный маршрут', () {
    final patterns = _patterns(appRoutes);
    final targets = _navigationTargets();
    // Защита от «пустой» проверки: переходов в приложении заведомо много.
    expect(targets.length, greaterThan(30));
    final broken = {
      for (final e in targets.entries)
        if (!patterns.any((p) => _matches(p, e.value))) e.key: e.value,
    };
    expect(broken, isEmpty, reason: 'переходы на несуществующие пути');
  });

  test('шаблоны маршрутов не дублируются и не перекрываются', () {
    final patterns = _patterns(appRoutes);
    expect(patterns.toSet().length, patterns.length);
    // /goals/new объявлен раньше /goals/:id — иначе «new» стал бы id цели.
    expect(
      patterns.indexOf('/goals/new'),
      lessThan(patterns.indexOf('/goals/:id')),
    );
  });

  group('каждый маршрут открывает свой экран (вошедший пользователь)', () {
    final cases = <String, Type>{
      '/home': DashboardScreen,
      '/goals': GoalsListScreen,
      '/learning': LearningListScreen,
      '/profile': ProfileScreen,
      '/portfolio': PortfolioScreen,
      '/portfolio/history': HistoryScreen,
      '/portfolio/contribute': ContributeScreen,
      '/projection': ProjectionFormScreen,
      '/projection?rate=13.90&goal=g1&initial=1500.00': ProjectionFormScreen,
      '/projection/result': ProjectionResultScreen,
      '/invest': InvestScreen,
      '/goals/new': GoalFormScreen,
      '/goals/g1': GoalFormScreen,
      '/learning/m1': LessonScreen,
      '/learning/m1/quiz': QuizScreen,
      '/learning/m1/result': QuizResultScreen,
      '/achievements': AchievementsScreen,
      '/no/such/page': NotFoundScreen,
    };
    for (final MapEntry(key: location, value: screen) in cases.entries) {
      testWidgets(location, (tester) async {
        final app = SignedIn();
        when(() => app.goals.get(any())).thenAnswer((_) async => goal());
        when(() => app.learning.module(any()))
            .thenThrow(apiError(ApiErrorCode.notFound));
        when(
          () => app.portfolios.transactions(
            any(),
            limit: any(named: 'limit'),
            offset: any(named: 'offset'),
          ),
        ).thenThrow(apiError(ApiErrorCode.notFound));
        await app.pump(tester);
        await goTo(tester, location);
        expect(find.byType(screen), findsOneWidget);
        expect(find.text('Page Not Found'), findsNothing);
        expect(tester.takeException(), isNull);
      });
    }
  });

  testWidgets('неизвестный адрес → «На главную» возвращает на главную', (
    tester,
  ) async {
    await SignedIn().pump(tester);
    await goTo(tester, '/nope');
    expect(find.text('Такого раздела нет'), findsOneWidget);
    await tester.tap(find.byKey(const Key('not-found-home')));
    await tester.pumpAndSettle();
    expect(find.byType(DashboardScreen), findsOneWidget);
  });

  testWidgets(
    'без входа закрытые маршруты ведут на вход, публичные открываются',
    (tester) async {
      final app = SignedIn();
      await pumpApp(
        tester,
        overrides: app.overrides,
      ); // пустое хранилище токена
      expect(find.byType(OnboardingScreen), findsOneWidget);
      for (final location in [
        '/home',
        '/invest',
        '/learning/m1',
        '/goals/g1',
      ]) {
        await goTo(tester, location);
        expect(find.byType(AuthFormScreen), findsOneWidget, reason: location);
      }
      await goTo(tester, '/register');
      expect(find.byType(AuthFormScreen), findsOneWidget);
      await goTo(tester, '/onboarding');
      expect(find.byType(OnboardingScreen), findsOneWidget);
    },
  );
}
