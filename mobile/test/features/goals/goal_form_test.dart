import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/core/network/json.dart';
import 'package:microinvest_edu/features/goals/data/goals_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

void main() {
  late SignedIn app;

  setUp(() => app = SignedIn());

  Future<void> fill(
    WidgetTester tester, {
    String title = 'Ноутбук',
    String target = '120000',
    String contribution = '3000,50',
    String months = '36',
  }) async {
    await tester.enterText(find.byKey(const Key('goal-title')), title);
    await tester.enterText(find.byKey(const Key('goal-target')), target);
    await tester.enterText(
      find.byKey(const Key('goal-contribution')),
      contribution,
    );
    await tester.enterText(find.byKey(const Key('goal-months')), months);
    await tester.tap(find.byKey(const Key('goal-save')));
    await tester.pumpAndSettle();
  }

  testWidgets(
    'главный экран: пустое состояние целей, сумма и прогресс раздельно',
    (tester) async {
      await app.pump(tester);
      expect(find.text('Главная'), findsWidgets);
      expect(find.text('Виртуальные средства'), findsOneWidget);
      expect(find.text('0,00 ₽'), findsOneWidget);
      expect(find.text('Учебный'), findsOneWidget);
      await tester.scrollUntilVisible(
        find.textContaining('Целей пока нет'),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.scrollUntilVisible(
        find.text('Расчётный сценарий'),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.scrollUntilVisible(
        find.byKey(const Key('learning-progress')),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      expect(find.byKey(const Key('learning-progress')), findsOneWidget);
    },
  );

  testWidgets('клиентская проверка не отправляет запрос', (tester) async {
    await app.pump(tester);
    await goTo(tester, '/goals/new');
    await fill(tester, title: '  ', target: '0', contribution: '', months: '0');
    expect(find.text('Введите название'), findsOneWidget);
    expect(find.textContaining('От 1,00'), findsOneWidget);
    expect(find.textContaining('Введите сумму'), findsOneWidget);
    expect(find.text('От 1 до 600 месяцев'), findsOneWidget);
    verifyNever(() => app.goals.create(any()));
  });

  testWidgets('422 от сервера подсвечивает поле details.field', (tester) async {
    when(() => app.goals.create(any())).thenThrow(
      apiError(
        ApiErrorCode.validation,
        message: 'Проверьте введённые данные',
        field: 'contribution_amount',
      ),
    );
    await app.pump(tester);
    await goTo(tester, '/goals/new');
    await fill(tester);
    final field = find.byKey(const Key('goal-contribution'));
    expect(
      find.descendant(
        of: field,
        matching: find.text('Проверьте введённые данные'),
      ),
      findsOneWidget,
    );
    final sent =
        verify(() => app.goals.create(captureAny())).captured.single
            as GoalInput;
    expect(sent.toJson(), {
      'title': 'Ноутбук',
      'target_amount': '120000.00',
      'contribution_amount': '3000.50',
      'period_months': 36,
    });
  });

  testWidgets('успешное создание: список обновлён, возврат назад', (
    tester,
  ) async {
    var created = false;
    when(() => app.goals.create(any())).thenAnswer((_) async {
      created = true;
      return goal(title: 'Ноутбук');
    });
    when(() => app.goals.list()).thenAnswer(
      (_) async => ApiPage<Goal>(
        items: created ? [goal(title: 'Ноутбук')] : const [],
        limit: 100,
        offset: 0,
        hasMore: false,
      ),
    );
    await app.pump(tester);
    await tester.scrollUntilVisible(
      find.text('Новая цель'),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.drag(find.byType(Scrollable).first, const Offset(0, -150));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Новая цель'));
    await tester.pumpAndSettle();
    await fill(tester);
    expect(find.text('Цель создана'), findsOneWidget);
    expect(find.text('Ноутбук'), findsOneWidget);
    expect(find.textContaining('120 000,00 ₽'), findsOneWidget);
  });

  testWidgets('изменение отправляет только изменённые поля', (tester) async {
    when(() => app.goals.get('g1'))
        .thenAnswer((_) async => goal(title: 'Ноутбук'));
    when(() => app.goals.update('g1', any()))
        .thenAnswer((_) async => goal(title: 'Отпуск'));
    await app.pump(tester);
    await goTo(tester, '/goals/g1');
    expect(find.text('Изменить цель'), findsOneWidget);
    await tester.enterText(find.byKey(const Key('goal-title')), 'Отпуск');
    await tester.tap(find.byKey(const Key('goal-save')));
    await tester.pumpAndSettle();
    final patch = verify(() => app.goals.update('g1', captureAny()))
        .captured
        .single;
    expect(patch, {'title': 'Отпуск'});
  });
}
