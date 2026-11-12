import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/core/network/idempotency.dart';
import 'package:microinvest_edu/core/widgets/progress_ring.dart';
import 'package:microinvest_edu/features/learning/data/learning_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

const m1 = '10000000-0000-4000-8000-000000000001';

ModuleDetail module({bool passed = false, bool locked = false}) => ModuleDetail(
  id: m1,
  title: 'Регулярные небольшие взносы',
  body: 'Регулярные взносы — это привычка откладывать фиксированную сумму.',
  status: passed
      ? ModuleStatus.passed
      : (locked ? ModuleStatus.locked : ModuleStatus.notStarted),
  cards: const [
    LessonCard(CardKind.text, 'Главное', 'Маленькая сумма каждый месяц.'),
    LessonCard(CardKind.example, 'Пример', '500 ₽ в месяц — 6 000 ₽ за год.'),
    LessonCard(CardKind.warning, 'Риск', 'Доходность не гарантирована.'),
  ],
  questions: [
    for (var q = 1; q <= 3; q++)
      QuizQuestion('q$q', 'Вопрос $q?', [
        for (var o = 1; o <= 3; o++) QuizOption('q$q-o$o', 'Вариант $q.$o'),
      ]),
  ],
);

AttemptResult attempt({
  int score = 3,
  bool passed = true,
  List<EarnedAchievement> earned = const [],
  int selected = 1,
  AttemptStreak? streak,
}) => AttemptResult(
  attemptId: 'a1',
  streak: streak,
  score: score,
  total: 3,
  passed: passed,
  newAchievements: earned,
  results: [
    for (var q = 1; q <= 3; q++)
      QuestionResult(
        questionId: 'q$q',
        selectedOptionId: 'q$q-o$selected',
        correct: selected == 1,
        correctOptionId: 'q$q-o1',
        explanation: 'Пояснение $q',
      ),
  ],
);

/// Листает карточки урока до страницы теста.
Future<void> nextToQuizPage(WidgetTester tester) async {
  while (find.byKey(const Key('lesson-next')).evaluate().isNotEmpty) {
    await tester.tap(find.byKey(const Key('lesson-next')));
    await tester.pumpAndSettle();
  }
}

void main() {
  late SignedIn app;
  late List<String> keys;

  setUp(() {
    app = SignedIn();
    keys = [];
    when(() => app.learning.course()).thenAnswer(
      (_) async => const Course([
        CourseUnit(
          id: 'u1',
          title: 'Основы',
          description: 'Первые шаги',
          modules: [
            ModuleSummary(
              id: m1,
              title: 'Регулярные небольшие взносы',
              order: 1,
            ),
          ],
        ),
      ]),
    );
    when(() => app.learning.module(m1)).thenAnswer((_) async => module());
  });

  Future<void> openQuiz(WidgetTester tester) async {
    var n = 0;
    await app.pump(
      tester,
      size: const Size(400, 2000),
      extra: [
        idempotencyKeyGeneratorProvider.overrideWithValue(() => 'key-${++n}'),
      ],
    );
    await tester.tap(find.text('Обучение').last);
    await tester.pumpAndSettle();
    expect(find.textContaining('Доступен'), findsOneWidget);
    await tester.tap(find.byKey(const Key('module-$m1')));
    await tester.pumpAndSettle();
    expect(find.textContaining('привычка откладывать'), findsOneWidget);
    await nextToQuizPage(tester);
    await tester.tap(find.byKey(const Key('start-quiz')));
    await tester.pumpAndSettle();
  }

  Future<void> answerAll(WidgetTester tester, {int option = 1}) async {
    for (var q = 1; q <= 3; q++) {
      final f = find.byKey(Key('option-q$q-o$option'));
      await tester.scrollUntilVisible(
        f,
        200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.tap(f);
      await tester.pump();
    }
    await tester.scrollUntilVisible(
      find.byKey(const Key('submit-quiz')),
      200,
      scrollable: find.byType(Scrollable).first,
    );
  }

  FilledButton submitButton(WidgetTester tester) =>
      tester.widget<FilledButton>(find.byKey(const Key('submit-quiz')));

  testWidgets(
    'отправка недоступна, пока не отвечены все вопросы; PASS и достижение',
    (tester) async {
      when(() => app.learning.submit(any(), any(), any()))
          .thenAnswer((inv) async {
            keys.add(inv.positionalArguments[2] as String);
            return attempt(
              streak: const AttemptStreak(1, true),
              earned: const [
                EarnedAchievement(
                  'FIRST_LESSON_PASSED',
                  'Первый урок пройден',
                  'Успешно пройден тест первого учебного модуля.',
                ),
              ],
            );
          });
      await openQuiz(tester);
      expect(submitButton(tester).onPressed, isNull);
      expect(find.text('Ответьте на все вопросы'), findsOneWidget);
      await answerAll(tester);
      expect(submitButton(tester).onPressed, isNotNull);
      await tester.tap(find.byKey(const Key('submit-quiz')));
      await tester.pumpAndSettle();

      expect(find.text('Тест пройден'), findsOneWidget);
      expect(find.text('Верных ответов: 3 из 3'), findsOneWidget);
      expect(find.text('Серия: 1 день подряд'), findsOneWidget);
      expect(
        find.byKey(const Key('new-achievement-FIRST_LESSON_PASSED')),
        findsOneWidget,
      );
      final sent = verify(() => app.learning.submit(m1, captureAny(), any()))
          .captured
          .single;
      expect(sent, {'q1': 'q1-o1', 'q2': 'q2-o1', 'q3': 'q3-o1'});
      expect(keys, ['key-1']);
    },
  );

  testWidgets('FAIL: без наград, разбор с верными ответами и пояснениями', (
    tester,
  ) async {
    when(() => app.learning.submit(any(), any(), any()))
        .thenAnswer((_) async => attempt(score: 0, passed: false, selected: 2));
    await openQuiz(tester);
    await answerAll(tester, option: 2);
    await tester.tap(find.byKey(const Key('submit-quiz')));
    await tester.pumpAndSettle();
    expect(find.text('Тест пока не пройден'), findsOneWidget);
    expect(find.text('Верных ответов: 0 из 3'), findsOneWidget);
    expect(find.textContaining('Новые достижения'), findsNothing);
    expect(find.byKey(const Key('quiz-streak')), findsNothing);
    // Разбор: правильный ответ раскрывается только после отправки, из ответа сервера.
    final review = find.byKey(const Key('review-q1'));
    await tester.scrollUntilVisible(
      review,
      200,
      scrollable: find.byType(Scrollable).first,
    );
    expect(
      find.descendant(
        of: review,
        matching: find.text('Ваш ответ: Вариант 1.2'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: review,
        matching: find.text('Верный ответ: Вариант 1.1'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(of: review, matching: find.text('Пояснение 1')),
      findsOneWidget,
    );
  });

  testWidgets('урок листается по карточкам; прогресс урока растёт', (
    tester,
  ) async {
    await app.pump(tester, size: const Size(400, 900));
    await tester.tap(find.text('Обучение').last);
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('module-$m1')));
    await tester.pumpAndSettle();
    int progress() => tester
        .widget<SegmentedProgress>(find.byKey(const Key('lesson-progress')))
        .current;
    expect(find.text('1 / 5'), findsOneWidget);
    final start = progress();
    await tester.tap(find.byKey(const Key('lesson-next')));
    await tester.pumpAndSettle();
    expect(find.text('Маленькая сумма каждый месяц.'), findsOneWidget);
    expect(progress(), greaterThan(start));
    await tester.tap(find.byKey(const Key('lesson-next')));
    await tester.pumpAndSettle();
    expect(find.text('Пример'), findsWidgets);
    await tester.tap(find.byKey(const Key('lesson-back')));
    await tester.pumpAndSettle();
    expect(find.text('Маленькая сумма каждый месяц.'), findsOneWidget);
    await nextToQuizPage(tester);
    expect(find.text('5 / 5'), findsOneWidget);
    expect(find.byKey(const Key('start-quiz')), findsOneWidget);
  });

  testWidgets('заблокированный урок: читать можно, тест закрыт', (
    tester,
  ) async {
    when(() => app.learning.module(m1))
        .thenAnswer((_) async => module(locked: true));
    await app.pump(tester, size: const Size(400, 900));
    await tester.tap(find.text('Обучение').last);
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('module-$m1')));
    await tester.pumpAndSettle();
    expect(find.textContaining('привычка откладывать'), findsOneWidget);
    await nextToQuizPage(tester);
    expect(find.byKey(const Key('lesson-locked')), findsOneWidget);
    expect(find.byKey(const Key('start-quiz')), findsNothing);
  });

  testWidgets(
    'обрыв связи → повтор отправки тем же ключом; смена ответа → новый ключ',
    (tester) async {
      var call = 0;
      when(() => app.learning.submit(any(), any(), any()))
          .thenAnswer((inv) async {
            keys.add(inv.positionalArguments[2] as String);
            call++;
            if (call <= 2) throw apiError(ApiErrorCode.network);
            return attempt();
          });
      await openQuiz(tester);
      await answerAll(tester);
      await tester.tap(find.byKey(const Key('submit-quiz')));
      await tester.pumpAndSettle();
      expect(find.text('Нет связи с сервером'), findsOneWidget);
      expect(find.text('Повторить отправку'), findsOneWidget);
      await tester.tap(find.byKey(const Key('submit-quiz')));
      await tester.pumpAndSettle();
      expect(keys, ['key-1', 'key-1']);

      // другой ответ — другой payload: новый ключ, иначе сервер ответил бы 409
      await tester.scrollUntilVisible(
        find.byKey(const Key('option-q1-o2')),
        -200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.tap(find.byKey(const Key('option-q1-o2')));
      await tester.pump();
      await tester.scrollUntilVisible(
        find.byKey(const Key('submit-quiz')),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.tap(find.byKey(const Key('submit-quiz')));
      await tester.pumpAndSettle();
      expect(keys, ['key-1', 'key-1', 'key-2']);
      expect(find.text('Тест пройден'), findsOneWidget);
    },
  );

  testWidgets('переход урок → урок открывает новый урок с первой страницы', (
    tester,
  ) async {
    when(() => app.learning.module('m2')).thenAnswer(
      (_) async => const ModuleDetail(
        id: 'm2',
        title: 'Второй урок',
        body: 'Вводный текст второго урока.',
        questions: [],
        cards: [LessonCard(CardKind.tip, 'Совет', 'Короткий совет.')],
      ),
    );
    await app.pump(tester, size: const Size(400, 900));
    await tester.tap(find.text('Обучение').last);
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('module-$m1')));
    await tester.pumpAndSettle();
    await nextToQuizPage(tester);
    expect(find.text('5 / 5'), findsOneWidget);
    tester.element(find.byType(Navigator).first).go('/learning/m2');
    await tester.pumpAndSettle();
    expect(find.text('1 / 3'), findsOneWidget);
    expect(find.text('Вводный текст второго урока.'), findsOneWidget);
    expect(find.byKey(const Key('lesson-next')), findsOneWidget);
  });
}
