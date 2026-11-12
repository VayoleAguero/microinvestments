import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/features/achievements/data/achievements_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

void main() {
  late SignedIn app;
  setUp(() => app = SignedIn());

  testWidgets('достижения: пустое состояние', (tester) async {
    await app.pump(tester);
    await goTo(tester, '/achievements');
    expect(find.byKey(const Key('achievements-empty')), findsOneWidget);
    expect(find.textContaining('только за обучение'), findsOneWidget);
  });

  testWidgets('достижения: полученные и закрытые', (tester) async {
    when(() => app.achievements.list()).thenAnswer(
      (_) async => [
        Achievement(
          code: 'FIRST_LESSON_PASSED',
          title: 'Первый урок пройден',
          description: 'Успешно пройден тест первого учебного модуля.',
          unlocked: true,
          earnedAt: DateTime.utc(2026, 11, 8, 12),
        ),
        const Achievement(
          code: 'ALL_LESSONS_PASSED',
          title: 'Все уроки пройдены',
          description: 'Пройдены тесты всех учебных модулей.',
          unlocked: false,
        ),
      ],
    );
    await app.pump(tester);
    await goTo(tester, '/achievements');
    expect(find.text('Получено 1 из 2'), findsOneWidget);
    expect(
      find.descendant(
        of: find.byKey(const Key('achievement-FIRST_LESSON_PASSED')),
        matching: find.byIcon(Icons.emoji_events),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: find.byKey(const Key('achievement-ALL_LESSONS_PASSED')),
        matching: find.byIcon(Icons.lock_outline),
      ),
      findsOneWidget,
    );
    expect(find.textContaining('Получено 8 ноября 2026'), findsOneWidget);
  });

  testWidgets('достижения: ошибка и повтор', (tester) async {
    var fail = true;
    when(() => app.achievements.list()).thenAnswer((_) async {
      if (fail) throw apiError(ApiErrorCode.internal);
      return const [];
    });
    await app.pump(tester);
    await goTo(tester, '/achievements');
    expect(find.text('Повторить'), findsOneWidget);
    fail = false;
    await tester.tap(find.text('Повторить'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('achievements-empty')), findsOneWidget);
  });

  testWidgets('профиль: email; выход с подтверждением удаляет токен', (
    tester,
  ) async {
    await app.pump(tester);
    await tester.tap(find.text('Профиль'));
    await tester.pumpAndSettle();
    expect(find.text('student@example.org'), findsOneWidget);

    await tester.scrollUntilVisible(
      find.byKey(const Key('logout')),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.tap(find.byKey(const Key('logout')));
    await tester.pumpAndSettle();
    expect(
      find.textContaining('перестанет здесь использоваться'),
      findsOneWidget,
    );
    await tester.tap(find.text('Отмена'));
    await tester.pumpAndSettle();
    expect(
      await app.tokens.read(),
      isNotNull,
      reason: 'отмена — токен на месте',
    );

    await tester.tap(find.byKey(const Key('logout')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('confirm-logout')));
    await tester.pumpAndSettle();
    expect(await app.tokens.read(), isNull);
    expect(find.byType(NavigationBar), findsNothing);
    expect(find.text('Уже есть аккаунт — войти'), findsOneWidget);
  });
}
