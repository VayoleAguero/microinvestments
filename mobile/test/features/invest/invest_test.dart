import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/core/network/json.dart' show ApiPage;
import 'package:microinvest_edu/features/invest/data/invest_repository.dart';
import 'package:mocktail/mocktail.dart';

import 'package:microinvest_edu/features/invest/presentation/allocation_bar.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

void main() {
  late SignedIn app;

  setUp(() => app = SignedIn());

  Future<void> scrollTo(WidgetTester tester, Finder f) => tester
      .scrollUntilVisible(f, 300, scrollable: find.byType(Scrollable).first);

  testWidgets('главная: виджет «Куда вложить» с ориентиром и долями', (
    tester,
  ) async {
    await app.pump(tester);
    await scrollTo(tester, find.byKey(const Key('invest-card-rate')));
    expect(find.text('Куда вложить накопления'), findsOneWidget);
    expect(find.textContaining('≈ 13,90 % годовых'), findsOneWidget);
    expect(
      find.bySemanticsLabel(RegExp('Распределение: .*ОФЗ.* 30 %')),
      findsOneWidget,
    );
  });

  testWidgets('экран: план, подбор бумаг биржи, источник и дисклеймер', (
    tester,
  ) async {
    await app.pump(tester);
    await goTo(tester, '/invest');
    expect(find.byKey(const Key('invest-rate')), findsOneWidget);
    expect(find.text('≈ 13,90 % годовых'), findsOneWidget);
    expect(find.text('План для цели «Обучение»'), findsOneWidget);

    await scrollTo(tester, find.byKey(const Key('order-EQMX')));
    expect(find.text('EQMX'), findsOneWidget);
    expect(find.textContaining('7 лотов × 135,25'), findsOneWidget);
    await scrollTo(tester, find.byKey(const Key('order-SU26237RMFS6')));
    expect(find.textContaining('погашение 14.03.2029'), findsOneWidget);
    expect(find.textContaining('доходность 15,10 %'), findsOneWidget);
    await scrollTo(tester, find.byKey(const Key('invest-source')));
    expect(find.textContaining('MOEX ISS'), findsOneWidget);
    await scrollTo(tester, find.byKey(const Key('invest-learn')));
    await scrollTo(
      tester,
      find.textContaining('а не индивидуальная инвестиционная рекомендация'),
    );
  });

  testWidgets('смена профиля перезапрашивает план с risk=aggressive', (
    tester,
  ) async {
    when(() => app.goals.list()).thenAnswer(
      (_) async =>
          ApiPage(items: [goal()], limit: 100, offset: 0, hasMore: false),
    );
    await app.pump(tester);
    await goTo(tester, '/invest');
    await tester.tap(find.text('Смелый'));
    await tester.pumpAndSettle();
    final calls = verify(() => app.invest.plan(captureAny())).captured;
    final last = calls.last as InvestQuery;
    expect(last.risk, RiskProfile.aggressive);
    expect(last.goalId, 'g1');
  });

  testWidgets('биржа недоступна: план есть, подбор — ошибка с «Повторить»', (
    tester,
  ) async {
    when(() => app.invest.purchase(any())).thenThrow(
      const ApiError(code: ApiErrorCode.marketUnavailable, status: 503),
    );
    await app.pump(tester);
    await goTo(tester, '/invest');
    expect(find.byKey(const Key('invest-rate')), findsOneWidget);
    await scrollTo(
      tester,
      find.textContaining('Данные биржи временно недоступны'),
    );
    expect(find.text('Повторить'), findsWidgets);
  });

  testWidgets('накоплений нет: подсказка добавить взнос', (tester) async {
    when(() => app.invest.purchase(any()))
        .thenAnswer((_) async => investPurchase(amount: '0.00'));
    await app.pump(tester);
    await goTo(tester, '/invest');
    await scrollTo(tester, find.text('Добавить взнос'));
    expect(find.textContaining('добавьте взнос'), findsOneWidget);
  });

  testWidgets('«Рассчитать рост» подставляет ставку плана в расчёт', (
    tester,
  ) async {
    await app.pump(tester);
    await goTo(tester, '/invest');
    await tester.ensureVisible(find.byKey(const Key('invest-project')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('invest-project')));
    await tester.pumpAndSettle();
    expect(find.text('Расчётный сценарий'), findsOneWidget);
    await scrollTo(tester, find.byKey(const Key('projection-rate')));
    final rate = tester.widget<EditableText>(
      find.descendant(
        of: find.byKey(const Key('projection-rate')),
        matching: find.byType(EditableText),
      ),
    );
    expect(rate.controller.text, '13,90');
  });

  testWidgets('полоса распределения видна: сегменты высотой 14', (
    tester,
  ) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: AllocationBar(
            legend: false,
            slices: [
              AllocationSlice('ofz', 'ОФЗ', 60),
              AllocationSlice('stocks', 'Акции', 40),
            ],
          ),
        ),
      ),
    );
    final boxes = tester
        .widgetList<ColoredBox>(
          find.descendant(
            of: find.byType(AllocationBar),
            matching: find.byType(ColoredBox),
          ),
        )
        .toList();
    final sizes = [
      for (final e
          in find
              .descendant(
                of: find.byType(AllocationBar),
                matching: find.byType(ColoredBox),
              )
              .evaluate())
        (e.renderObject! as RenderBox).size,
    ];
    expect(boxes, hasLength(2));
    expect(
      sizes.every((s) => s.height == 14 && s.width > 0),
      isTrue,
      reason: '$sizes',
    );
  });
}
