import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/money/money.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/core/network/json.dart';
import 'package:microinvest_edu/features/portfolio/data/portfolio_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

VirtualTransaction tx(int i) => VirtualTransaction(
  id: 'tx-$i',
  amount: Money.fromApi('${100 + i}.00'),
  createdAt: DateTime.utc(2026, 11, 8, 12, i % 60),
);

void main() {
  late SignedIn app;

  setUp(() => app = SignedIn());

  testWidgets(
    'портфель: сумма, дисклеймер, без сети — последние данные только для чтения',
    (tester) async {
      var online = true;
      when(() => app.portfolios.primary()).thenAnswer((_) async {
        if (!online) throw apiError(ApiErrorCode.network);
        return portfolio('4500.00', 2);
      });
      await app.pump(tester);
      await tester.tap(find.text('Портфель'));
      await tester.pumpAndSettle();
      expect(find.text('4 500,00 ₽'), findsWidgets);
      expect(find.text('Все суммы и операции виртуальные'), findsOneWidget);
      expect(find.byKey(const Key('offline-banner')), findsNothing);

      online = false;
      await tester.fling(find.byType(ListView), const Offset(0, 400), 1000);
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('offline-banner')), findsOneWidget);
      expect(find.byKey(const Key('portfolio-total')), findsOneWidget);
      final button = tester.widget<ButtonStyleButton>(
        find.byKey(const Key('open-contribute')),
      );
      expect(button.onPressed, isNull, reason: 'без сети взнос недоступен');

      online = true;
      await tester.tap(find.text('Повторить'));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('offline-banner')), findsNothing);
    },
  );

  testWidgets('история: подгрузка второй страницы по has_more', (tester) async {
    when(
      () => app.portfolios.transactions(
        portfolioId,
        limit: any(named: 'limit'),
        offset: any(named: 'offset'),
      ),
    ).thenAnswer((inv) async {
      final offset = inv.namedArguments[#offset] as int;
      return offset == 0
          ? ApiPage(
              items: [for (var i = 0; i < 20; i++) tx(i)],
              limit: 20,
              offset: 0,
              hasMore: true,
            )
          : ApiPage(
              items: [for (var i = 20; i < 25; i++) tx(i)],
              limit: 20,
              offset: 20,
              hasMore: false,
            );
    });
    await app.pump(tester);
    await goTo(tester, '/portfolio/history');
    expect(find.text('Виртуальный взнос 100,00 ₽'), findsOneWidget);
    await tester.scrollUntilVisible(
      find.text('Виртуальный взнос 124,00 ₽'),
      300,
      scrollable: find.byType(Scrollable).first,
    );
    expect(find.text('Виртуальный взнос 124,00 ₽'), findsOneWidget);
    verify(() => app.portfolios.transactions(portfolioId, limit: 20, offset: 0))
        .called(1);
    verify(
      () => app.portfolios.transactions(portfolioId, limit: 20, offset: 20),
    ).called(1);
  });

  testWidgets('история: пустое состояние и ошибка с повтором', (tester) async {
    var fail = true;
    when(
      () => app.portfolios.transactions(
        portfolioId,
        limit: any(named: 'limit'),
        offset: any(named: 'offset'),
      ),
    ).thenAnswer((_) async {
      if (fail) throw apiError(ApiErrorCode.internal);
      return const ApiPage<VirtualTransaction>(
        items: [],
        limit: 20,
        offset: 0,
        hasMore: false,
      );
    });
    await app.pump(tester);
    await goTo(tester, '/portfolio/history');
    expect(find.textContaining('Код запроса: rid-test'), findsOneWidget);
    fail = false;
    await tester.tap(find.text('Повторить'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Операций пока нет'), findsOneWidget);
  });
}
