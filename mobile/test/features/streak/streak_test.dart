import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/features/auth/data/auth_repository.dart';
import 'package:microinvest_edu/features/streak/data/streak_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

Future<void> scrollTo(WidgetTester tester, Finder f) => tester
    .scrollUntilVisible(f, 200, scrollable: find.byType(Scrollable).first);

void main() {
  test('склонение дней', () {
    expect([0, 1, 2, 4, 5, 11, 12, 14, 21, 22, 25, 101, 111].map(daysLabel), [
      '0 дней',
      '1 день',
      '2 дня',
      '4 дня',
      '5 дней',
      '11 дней',
      '12 дней',
      '14 дней',
      '21 день',
      '22 дня',
      '25 дней',
      '101 день',
      '111 дней',
    ]);
  });

  testWidgets('новый пользователь: 0 дней и подсказка начать серию', (
    tester,
  ) async {
    final app = SignedIn();
    await app.pump(tester);
    await scrollTo(tester, find.byKey(const Key('streak-hint')));
    expect(find.byKey(const Key('streak-card')), findsOneWidget);
    expect(find.text('0 дней'), findsOneWidget);
    expect(find.text('Пройдите урок, чтобы начать серию'), findsOneWidget);
    for (var i = 0; i < 7; i++) {
      expect(find.byKey(Key('streak-day-$i')), findsOneWidget);
    }
  });

  testWidgets('серия под угрозой: сегодня занятия ещё не было', (tester) async {
    final app = SignedIn();
    when(() => app.streaks.streak()).thenAnswer((_) async => streakOf(3));
    await app.pump(tester);
    await scrollTo(tester, find.byKey(const Key('streak-hint')));
    expect(find.text('3 дня'), findsOneWidget);
    expect(
      find.text(
        'Серия: 3 дня подряд. Пройдите урок сегодня, чтобы её сохранить',
      ),
      findsOneWidget,
    );
  });

  testWidgets('сегодня выполнено', (tester) async {
    final app = SignedIn();
    when(() => app.streaks.streak())
        .thenAnswer((_) async => streakOf(5, today: true));
    await app.pump(tester);
    await scrollTo(tester, find.byKey(const Key('streak-hint')));
    expect(find.text('5 дней'), findsOneWidget);
    expect(find.text('Сегодня занятие выполнено'), findsOneWidget);
  });

  testWidgets('ошибка загрузки серии не ломает главную', (tester) async {
    final app = SignedIn();
    when(() => app.streaks.streak()).thenThrow(apiError(ApiErrorCode.network));
    await app.pump(tester);
    await scrollTo(tester, find.byKey(const Key('streak-card')));
    expect(find.text('Серия занятий сейчас недоступна'), findsOneWidget);
    await scrollTo(tester, find.byKey(const Key('learning-progress')));
    expect(find.byKey(const Key('learning-progress')), findsOneWidget);
  });

  testWidgets('пояс устройства отличается от серверного → PATCH /me', (
    tester,
  ) async {
    final app = SignedIn()..deviceTimeZone = 'Asia/Vladivostok';
    when(() => app.streaks.setTimeZone(any())).thenAnswer(
      (_) async => const User(
        id: 'u',
        email: 'student@example.org',
        timeZone: 'Asia/Vladivostok',
      ),
    );
    await app.pump(tester);
    verify(() => app.streaks.setTimeZone('Asia/Vladivostok')).called(1);
  });

  testWidgets('429 при смене пояса не показывается пользователю', (
    tester,
  ) async {
    final app = SignedIn()..deviceTimeZone = 'Asia/Vladivostok';
    when(() => app.streaks.setTimeZone(any()))
        .thenThrow(apiError(ApiErrorCode.timeZoneChangeLimit));
    await app.pump(tester);
    verify(() => app.streaks.setTimeZone('Asia/Vladivostok')).called(1);
    expect(find.byType(SnackBar), findsNothing);
    await scrollTo(tester, find.byKey(const Key('streak-hint')));
    expect(find.text('0 дней'), findsOneWidget);
  });

  testWidgets('тот же пояс — PATCH /me не вызывается', (tester) async {
    final app = SignedIn();
    await app.pump(tester);
    verifyNever(() => app.streaks.setTimeZone(any()));
  });

  testWidgets('профиль: лучшая серия и часовой пояс', (tester) async {
    final app = SignedIn();
    when(() => app.streaks.streak())
        .thenAnswer((_) async => streakOf(2, today: true, longest: 7));
    await app.pump(tester);
    await goTo(tester, '/profile');
    expect(find.text('7 дней · сейчас 2 дня'), findsOneWidget);
    expect(find.text('Europe/Moscow'), findsOneWidget);
  });
}
