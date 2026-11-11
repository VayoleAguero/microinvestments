import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/money/money.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/features/portfolio/application/contribution_controller.dart';
import 'package:microinvest_edu/features/portfolio/data/portfolio_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';
import 'contribution_controller_test.dart' show okResult;

void main() {
  late SignedIn app;
  late List<String> sentKeys;

  setUp(() {
    app = SignedIn();
    sentKeys = [];
  });

  Future<void> openAndConfirm(WidgetTester tester, String input) async {
    var n = 0;
    await app.pump(
      tester,
      extra: [
        idempotencyKeyGeneratorProvider.overrideWithValue(() => 'key-${++n}'),
      ],
    );
    await goTo(tester, '/portfolio/contribute');
    await tester.enterText(find.byKey(const Key('contribution-amount')), input);
    await tester.tap(find.byKey(const Key('contribution-submit')));
    await tester.pumpAndSettle();
    expect(find.text('Добавить виртуальный взнос 1 500,00 ₽?'), findsOneWidget);
    await tester.tap(find.byKey(const Key('confirm-contribution')));
    await tester.pump();
  }

  testWidgets('Pending: кнопка заблокирована; успех показывает итог', (
    tester,
  ) async {
    final gate = Completer<ContributionResult>();
    when(() => app.portfolios.contribute(any(), any(), any()))
        .thenAnswer((inv) {
          sentKeys.add(inv.positionalArguments[2] as String);
          return gate.future;
        });
    await openAndConfirm(tester, '1500');
    expect(find.byKey(const Key('contribution-pending')), findsOneWidget);
    final submit = tester.widget<FilledButton>(
      find.byKey(const Key('contribution-submit')),
    );
    expect(submit.onPressed, isNull);
    gate.complete(okResult());
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('contribution-success')), findsOneWidget);
    expect(find.textContaining('Всего внесено: 1 500,00 ₽'), findsOneWidget);
    verify(
      () => app.portfolios.contribute(
        portfolioId,
        Money.fromApi('1500.00'),
        'key-1',
      ),
    ).called(1);
  });

  testWidgets('тайм-аут → Uncertain → «Повторить отправку» с тем же ключом', (
    tester,
  ) async {
    var attempt = 0;
    when(() => app.portfolios.contribute(any(), any(), any()))
        .thenAnswer((inv) async {
          sentKeys.add(inv.positionalArguments[2] as String);
          if (attempt++ == 0) throw apiError(ApiErrorCode.timeout);
          return okResult(created: false);
        });
    await openAndConfirm(tester, '1500,00');
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('contribution-uncertain')), findsOneWidget);
    expect(
      find.byKey(const Key('contribution-amount')),
      findsNothing,
      reason: 'сумму не изменить',
    );
    await tester.tap(find.byKey(const Key('contribution-retry')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('contribution-success')), findsOneWidget);
    expect(find.textContaining('уже была сохранена ранее'), findsOneWidget);
    expect(sentKeys, ['key-1', 'key-1']);
  });

  testWidgets('409 — объяснение и новая операция с новым ключом', (
    tester,
  ) async {
    var attempt = 0;
    when(() => app.portfolios.contribute(any(), any(), any()))
        .thenAnswer((inv) async {
          sentKeys.add(inv.positionalArguments[2] as String);
          if (attempt++ == 0) throw apiError(ApiErrorCode.idempotencyConflict);
          return okResult();
        });
    await openAndConfirm(tester, '1500');
    await tester.pumpAndSettle();
    expect(find.textContaining('Начните операцию заново'), findsOneWidget);
    await tester.tap(find.byKey(const Key('contribution-submit')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('confirm-contribution')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('contribution-success')), findsOneWidget);
    expect(sentKeys, ['key-1', 'key-2']);
  });
}
