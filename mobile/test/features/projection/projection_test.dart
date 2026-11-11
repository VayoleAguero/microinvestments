import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/money/money.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/features/projection/data/projection_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

Projection projection({
  String rate = '6.0000',
  String finalValue = '201.00',
}) => Projection.fromJson({
  'initial_amount': '100.00',
  'periodic_contribution': '100.00',
  'months': 1,
  'annual_rate_percent': rate,
  'total_contributed': '200.00',
  'estimated_final_value': finalValue,
  'points': [
    {'month': 0, 'total_contributed': '100.00', 'estimated_value': '100.00'},
    {'month': 1, 'total_contributed': '200.00', 'estimated_value': finalValue},
  ],
  'disclaimer': 'Учебный сценарий, а не гарантия доходности',
});

void main() {
  group('Rate', () {
    test('нормализация и диапазон без double', () {
      expect(Rate.tryParseInput('6')?.value, '6.0000');
      expect(Rate.tryParseInput('-2,5')?.value, '-2.5000');
      expect(Rate.tryParseInput('50')?.tenThousandths, 500000);
      expect(Rate.tryParseInput('-0')?.value, '0.0000');
      for (final bad in ['50.0001', '-51', '6.00001', '06', '1e1', '', '+5']) {
        expect(Rate.tryParseInput(bad), isNull, reason: bad);
      }
      expect(Rate.tryParseInput('6.0000')!.format(), '6 %');
      expect(Rate.tryParseInput('-2.5')!.format(), '-2,5 %');
      expect(Rate.tryParseInput('10')!.format(), '10 %');
    });

    test('ответ с неверным числом точек отклоняется', () {
      expect(
        () => Projection.fromJson({
          'initial_amount': '0.00',
          'periodic_contribution': '0.00',
          'months': 2,
          'annual_rate_percent': '0.0000',
          'total_contributed': '0.00',
          'estimated_final_value': '0.00',
          'points': <Object>[],
          'disclaimer': 'x',
        }),
        throwsFormatException,
      );
    });
  });

  late SignedIn app;
  setUp(() {
    app = SignedIn();
    registerFallbackValue(
      ProjectionInput(
        initialAmount: Money.zero,
        periodicContribution: Money.zero,
        months: 1,
        rate: Rate.tryParseInput('0')!,
      ),
    );
  });

  Future<void> submit(WidgetTester tester, {String rate = '6'}) async {
    await tester.enterText(find.byKey(const Key('projection-initial')), '100');
    await tester.enterText(find.byKey(const Key('projection-periodic')), '100');
    await tester.enterText(find.byKey(const Key('projection-months')), '1');
    await tester.enterText(find.byKey(const Key('projection-rate')), rate);
    await tester.tap(find.byKey(const Key('projection-submit')));
    await tester.pumpAndSettle();
  }

  testWidgets(
    '503 — «Расчёт временно недоступен», «Повторить» отправляет снова',
    (tester) async {
      var calls = 0;
      when(() => app.projections.calculate(any())).thenAnswer((_) async {
        if (calls++ == 0) throw apiError(ApiErrorCode.calculationUnavailable);
        return projection();
      });
      await app.pump(tester);
      await goTo(tester, '/projection');
      expect(
        find.textContaining('не прогноз фактической доходности'),
        findsOneWidget,
      );
      await submit(tester);
      expect(find.text('Расчёт временно недоступен'), findsOneWidget);
      expect(
        find.textContaining('Цели и взносы при этом работают'),
        findsOneWidget,
      );
      expect(find.text('Повторить'), findsOneWidget);
      await tester.tap(find.byKey(const Key('projection-submit')));
      await tester.pumpAndSettle();
      expect(find.text('Результат расчёта'), findsOneWidget);
      expect(calls, 2);
      final sent =
          verify(() => app.projections.calculate(captureAny())).captured.last
              as ProjectionInput;
      expect(sent.toJson(), {
        'initial_amount': '100.00',
        'periodic_contribution': '100.00',
        'months': 1,
        'annual_rate_percent': '6.0000',
      });
    },
  );

  for (final (rate, text) in [
    ('0', 'Сценарий без доходности'),
    ('6', 'положительной ставкой 6 %'),
    ('-12', 'отрицательной ставкой -12 %'),
  ]) {
    testWidgets('сценарий ставки $rate', (tester) async {
      when(() => app.projections.calculate(any())).thenAnswer(
        (_) async => projection(
          rate: Rate.tryParseInput(rate)!.value,
          finalValue: '199.00',
        ),
      );
      await app.pump(tester);
      await goTo(tester, '/projection');
      await submit(tester, rate: rate);
      expect(find.textContaining(text), findsOneWidget);
      expect(find.text('200,00 ₽'), findsWidgets);
      expect(
        find.descendant(
          of: find.byKey(const Key('projection-final')),
          matching: find.text('199,00 ₽'),
        ),
        findsOneWidget,
      );
      expect(find.textContaining('гарантия доходности'), findsOneWidget);
    });
  }

  testWidgets('422 от сервера подсвечивает поле ставки', (tester) async {
    when(() => app.projections.calculate(any())).thenThrow(
      apiError(
        ApiErrorCode.validation,
        field: 'annual_rate_percent',
        message: 'Условная ставка — от -50.0000 до 50.0000 %',
      ),
    );
    await app.pump(tester);
    await goTo(tester, '/projection');
    await submit(tester);
    expect(
      find.descendant(
        of: find.byKey(const Key('projection-rate')),
        matching: find.textContaining('Условная ставка — от'),
      ),
      findsOneWidget,
    );
    expect(find.byKey(const Key('projection-error')), findsNothing);
  });
}
