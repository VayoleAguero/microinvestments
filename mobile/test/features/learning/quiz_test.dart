import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/core/network/idempotency.dart';
import 'package:microinvest_edu/features/learning/data/learning_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

const m1 = '10000000-0000-4000-8000-000000000001';

ModuleDetail module({bool passed = false}) => ModuleDetail(
  id: m1,
  title: 'Регулярные небольшие взносы',
  body: 'Регулярные взносы — это привычка откладывать фиксированную сумму.',
  passed: passed,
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
}) => AttemptResult(
  attemptId: 'a1',
  score: score,
  total: 3,
  passed: passed,
  newAchievements: earned,
);

void main() {
  late SignedIn app;
  late List<String> keys;

  setUp(() {
    app = SignedIn();
    keys = [];
    when(() => app.learning.modules()).thenAnswer(
      (_) async => const [
        ModuleSummary(
          id: m1,
          title: 'Регулярные небольшие взносы',
          order: 1,
          passed: false,
        ),
      ],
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
    expect(find.text('Не начат'), findsOneWidget);
    await tester.tap(find.byKey(const Key('module-$m1')));
    await tester.pumpAndSettle();
    expect(find.textContaining('привычка откладывать'), findsOneWidget);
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

  testWidgets('FAIL: без наград и без показа правильных ответов', (
    tester,
  ) async {
    when(() => app.learning.submit(any(), any(), any()))
        .thenAnswer((_) async => attempt(score: 1, passed: false));
    await openQuiz(tester);
    await answerAll(tester, option: 2);
    await tester.tap(find.byKey(const Key('submit-quiz')));
    await tester.pumpAndSettle();
    expect(find.text('Тест пока не пройден'), findsOneWidget);
    expect(find.text('Верных ответов: 1 из 3'), findsOneWidget);
    expect(find.textContaining('Новые достижения'), findsNothing);
    expect(
      find.textContaining('Вариант'),
      findsNothing,
      reason: 'варианты/ответы не раскрываются',
    );
    expect(find.textContaining('правильн'), findsNothing);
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
}
