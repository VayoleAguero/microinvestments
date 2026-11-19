import 'dart:convert' show base64Encode;
import 'dart:io' show Platform;

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:integration_test/integration_test.dart';
import 'package:microinvest_edu/core/storage/token_storage.dart';
import 'package:microinvest_edu/main.dart' as app;

import 'fixtures/learning_answers.dart';

/// Полный сценарий P7 против запущенного Compose (реальный Go API + Rust + PostgreSQL):
/// регистрация → главная (0,00 ₽) → цель → взнос 1 500,00 → история → прогноз →
/// 3 урока → 2 достижения.
///
///   flutter test integration_test/app_flow_test.dart -d emulator-5554 \
///     --dart-define=API_BASE_URL=http://10.0.2.2:8080
///   # со скриншотами в docs/screenshots:
///   flutter drive --driver=test_driver/integration_test.dart \
///     --target=integration_test/app_flow_test.dart -d emulator-5554 \
///     --dart-define=API_BASE_URL=http://10.0.2.2:8080
void main() {
  final binding = IntegrationTestWidgetsFlutterBinding.ensureInitialized();
  const nbsp = ' ';

  testWidgets('регистрация → цель → взнос → прогноз → обучение → достижения', (
    tester,
  ) async {
    var surfaceReady = false;
    Future<void> shot(String name) async {
      await tester.pumpAndSettle();
      if (Platform.isAndroid && !surfaceReady) {
        await binding.convertFlutterSurfaceToImage();
        surfaceReady = true;
        await tester.pumpAndSettle();
      }
      final png = await binding.takeScreenshot(name);
      // При `flutter test` драйвера нет, а приложение после прогона удаляется
      // вместе с кэшем. Поэтому PNG печатается в вывод теста кусками base64:
      //   [png] <name> <i>/<n> <chunk>
      // и собирается на хосте: scripts/extract-screenshots.sh <лог>.
      final b64 = base64Encode(png);
      const chunk = 2000;
      final n = (b64.length + chunk - 1) ~/ chunk;
      for (var i = 0; i < n; i++) {
        final end = (i + 1) * chunk < b64.length ? (i + 1) * chunk : b64.length;
        // ignore: avoid_print — debugPrint ограничивает скорость и режет строки
        print('[png] $name ${i + 1}/$n ${b64.substring(i * chunk, end)}');
      }
      debugPrint('[flow] screenshot $name ${png.length} bytes');
    }

    /// Ждёт появления виджета: ответы реального API приходят не за один кадр.
    Future<void> waitFor(
      Finder f, {
      Duration timeout = const Duration(seconds: 30),
    }) async {
      final end = DateTime.now().add(timeout);
      while (f.evaluate().isEmpty) {
        if (DateTime.now().isAfter(end)) fail('не дождались: $f');
        await tester.pump(const Duration(milliseconds: 200));
      }
      await tester.pumpAndSettle();
    }

    Future<void> go(String location) async {
      tester.element(find.byType(Navigator).first).go(location);
      await tester.pumpAndSettle();
    }

    Future<void> tapVisible(Finder f) async {
      await tester.scrollUntilVisible(
        f,
        150,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.tap(f);
      await tester.pumpAndSettle();
    }

    String rub(String v) => '$v$nbsp₽';

    // Чистый старт: токен прошлого прогона удаляется из защищённого хранилища.
    debugPrint('[flow] 0 start');
    await SecureTokenStorage().delete();
    await app.main();
    await waitFor(find.text('Продолжить'));
    await shot('01_onboarding');

    debugPrint('[flow] 1 register');
    // 1. Регистрация с уникальным email.
    final email =
        'p7-flow-${DateTime.now().millisecondsSinceEpoch}@example.org';
    await tester.tap(find.text('Продолжить'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('email')), email);
    await tester.enterText(
      find.byKey(const Key('password')),
      'Uchebnyi-parol-2026',
    );
    await shot('02_register');
    await tester.tap(find.byKey(const Key('submit')));
    await waitFor(find.byKey(const Key('total-contributed')));

    // 2. Главный экран нового пользователя: виртуальных средств 0,00 ₽.
    expect(
      find.descendant(
        of: find.byKey(const Key('total-contributed')),
        matchRoot: true,
        matching: find.text(rub('0,00')),
      ),
      findsOneWidget,
    );
    await shot('03_dashboard_empty');

    debugPrint('[flow] 3 goal');
    // 3. Цель.
    await go('/goals/new');
    await tester.enterText(find.byKey(const Key('goal-title')), 'Ноутбук');
    await tester.enterText(find.byKey(const Key('goal-target')), '120000');
    await tester.enterText(find.byKey(const Key('goal-contribution')), '1500');
    await tester.enterText(find.byKey(const Key('goal-months')), '12');
    await shot('04_goal_form');
    await tapVisible(find.byKey(const Key('goal-save')));
    await waitFor(find.text('Ноутбук'));
    await shot('05_goals');

    debugPrint('[flow] 4 contribution');
    // 4. Виртуальный взнос 1 500,00 с подтверждением.
    await go('/portfolio/contribute');
    await tester.enterText(
      find.byKey(const Key('contribution-amount')),
      '1500',
    );
    await tester.tap(find.byKey(const Key('contribution-submit')));
    await tester.pumpAndSettle();
    expect(
      find.text('Добавить виртуальный взнос ${rub('1${nbsp}500,00')}?'),
      findsOneWidget,
    );
    await tester.tap(find.byKey(const Key('confirm-contribution')));
    await waitFor(find.byKey(const Key('contribution-success')));
    expect(
      find.textContaining('Всего внесено: ${rub('1${nbsp}500,00')}'),
      findsOneWidget,
    );
    await shot('06_contribution_success');

    debugPrint('[flow] 5 history');
    // 5. История операций.
    await go('/portfolio/history');
    await waitFor(find.text('Виртуальный взнос ${rub('1${nbsp}500,00')}'));
    await shot('07_history');

    debugPrint('[flow] 6 projection');
    // 6. Прогноз (Rust через Go API).
    await go('/projection');
    await tester.enterText(find.byKey(const Key('projection-initial')), '1500');
    await tester.enterText(
      find.byKey(const Key('projection-periodic')),
      '1500',
    );
    await tester.enterText(find.byKey(const Key('projection-months')), '12');
    await tester.enterText(find.byKey(const Key('projection-rate')), '6');
    await tapVisible(find.byKey(const Key('projection-submit')));
    await waitFor(find.byKey(const Key('projection-final')));
    expect(find.textContaining('гарантия доходности'), findsWidgets);
    await shot('08_projection_result');

    // 7. Первые три урока курса (открываются по очереди): правильные ответы — из
    // fixture, а не из API. Урок листается по карточкам до страницы теста.
    var n = 0;
    for (final MapEntry(key: moduleId, value: answers)
        in learningModules.entries.take(3)) {
      n++;
      debugPrint('[flow] 7 lesson $n');
      await go('/learning/$moduleId');
      await waitFor(find.byKey(const Key('lesson-next')));
      if (n == 1) await shot('09_lesson');
      while (find.byKey(const Key('lesson-next')).evaluate().isNotEmpty) {
        await tester.tap(find.byKey(const Key('lesson-next')));
        await tester.pumpAndSettle();
      }
      await waitFor(find.byKey(const Key('start-quiz')));
      await tapVisible(find.byKey(const Key('start-quiz')));
      await waitFor(find.text('Отвечено 0 из ${answers.length}'));
      for (final option in answers.values) {
        await tapVisible(find.byKey(Key('option-$option')));
      }
      if (n == 1) await shot('10_quiz');
      await tapVisible(find.byKey(const Key('submit-quiz')));
      await waitFor(find.byKey(const Key('quiz-verdict')));
      expect(find.text('Тест пройден'), findsOneWidget, reason: 'модуль $n');
      expect(
        find.text('Верных ответов: ${answers.length} из ${answers.length}'),
        findsOneWidget,
      );
      if (n == 1) {
        expect(
          find.byKey(const Key('new-achievement-FIRST_LESSON_PASSED')),
          findsOneWidget,
        );
        await shot('11_quiz_result_first_achievement');
      }
      if (n == 3) {
        expect(
          find.byKey(const Key('new-achievement-THREE_LESSONS_PASSED')),
          findsOneWidget,
        );
      }
    }

    debugPrint('[flow] 8 achievements');
    // 8. Достижения: получены 2 из 14 (3 за число уроков, 2 за курсы, 9 за разделы).
    await go('/achievements');
    await waitFor(find.byKey(const Key('achievements-count')));
    expect(find.text('Получено 2 из 14'), findsOneWidget);
    await shot('12_achievements');

    debugPrint('[flow] 9 dashboard');
    // 9. Главный экран отражает данные API.
    await go('/home');
    await waitFor(find.byKey(const Key('total-contributed')));
    expect(
      find.descendant(
        of: find.byKey(const Key('total-contributed')),
        matchRoot: true,
        matching: find.text(rub('1${nbsp}500,00')),
      ),
      findsOneWidget,
    );
    await shot('13_dashboard_final');

    debugPrint('[flow] 9b invest');
    // 9b. «Куда вложить» (E8): модельный план и подбор бумаг Мосбиржи на 1 500 ₽.
    // Биржа — внешний сервис: если она недоступна, экран обязан показать ошибку с «Повторить».
    await tapVisible(find.byKey(const Key('invest-card-rate')));
    await shot('22_dashboard_invest_card');
    await go('/invest');
    await waitFor(find.byKey(const Key('invest-rate')));
    await shot('23_invest_plan');
    const down = 'Данные биржи временно недоступны';
    final market = find.byKey(const Key('invest-amount'));
    await waitFor(
      find.byWidgetPredicate(
        (w) =>
            w.key == const Key('invest-amount') ||
            (w is Text && (w.data ?? '').contains(down)),
      ),
      timeout: const Duration(seconds: 45),
    );
    if (market.evaluate().isNotEmpty) {
      expect(
        find.descendant(
          of: market,
          matchRoot: true,
          matching: find.text(rub('1${nbsp}500,00')),
        ),
        findsOneWidget,
      );
      await tapVisible(find.byKey(const Key('invest-source')));
      debugPrint('[flow] invest: подбор по данным MOEX');
    } else {
      expect(find.textContaining(down), findsOneWidget);
      debugPrint('[flow] invest: биржа недоступна — показана ошибка');
    }
    await shot('24_invest_purchase');
    await tapVisible(find.byKey(const Key('invest-learn')));
    await shot('25_invest_sources');

    debugPrint('[flow] 10 learning path');
    // 10. Путь курса: 3 урока пройдены, следующий доступен.
    await go('/learning');
    await waitFor(find.byKey(const Key('learning-progress-header')));
    await shot('14_learning_path');

    debugPrint('[flow] 10b investing course');
    // 10b. Второй курс (E5): выбор чипом, его первый урок открыт и сдаётся без
    // прохождения первого курса. Ответы — 18-й модуль fixture (первый урок курса).
    await tapVisible(find.byKey(const Key('course-investing-masters')));
    await waitFor(find.text('Раздел 1. Мышление инвестора'));
    await shot('19_course_picker_investing');
    final invest = learningModules.entries.elementAt(17);
    await go('/learning/${invest.key}');
    await waitFor(find.byKey(const Key('lesson-next')));
    await shot('20_investing_lesson');
    while (find.byKey(const Key('lesson-next')).evaluate().isNotEmpty) {
      await tester.tap(find.byKey(const Key('lesson-next')));
      await tester.pumpAndSettle();
    }
    await tapVisible(find.byKey(const Key('start-quiz')));
    await waitFor(find.text('Отвечено 0 из ${invest.value.length}'));
    for (final option in invest.value.values) {
      await tapVisible(find.byKey(Key('option-$option')));
    }
    await tapVisible(find.byKey(const Key('submit-quiz')));
    await waitFor(find.byKey(const Key('quiz-verdict')));
    expect(
      find.text('Тест пройден'),
      findsOneWidget,
      reason: 'урок курса инвестирования',
    );
    await shot('21_investing_quiz_result');

    debugPrint('[flow] 10c practice course');
    // 10c. Третий курс (E8) выбирается чипом и показывает свои разделы.
    await go('/learning');
    await waitFor(find.byKey(const Key('learning-progress-header')));
    await tapVisible(find.byKey(const Key('course-investing-practice')));
    await waitFor(find.text('Раздел 1. Первые шаги инвестора'));
    await shot('26_course_practice');

    debugPrint('[flow] 11 dark theme');
    // 11. Тёмная тема через профиль (выбор хранится на устройстве) и ключевые экраны.
    await go('/profile');
    await tapVisible(find.text('Тёмная'));
    expect(
      Theme.of(tester.element(find.text('Тёмная'))).brightness,
      Brightness.dark,
    );
    await shot('15_dark_profile');
    for (final (route, wait, name) in [
      ('/home', const Key('total-contributed'), '16_dark_dashboard'),
      ('/invest', const Key('invest-rate'), '27_dark_invest'),
      ('/learning', const Key('learning-progress-header'), '17_dark_learning'),
      (
        '/achievements',
        const Key('achievements-count'),
        '18_dark_achievements',
      ),
    ]) {
      await go(route);
      await waitFor(find.byKey(wait));
      await shot(name);
    }
    await go('/profile');
    await tapVisible(find.text('Системная'));
  });
}
