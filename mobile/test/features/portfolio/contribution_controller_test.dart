import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/money/money.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/features/auth/application/session.dart';
import 'package:microinvest_edu/features/portfolio/application/contribution_controller.dart';
import 'package:microinvest_edu/features/portfolio/data/portfolio_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

ContributionResult okResult({bool created = true}) => ContributionResult(
  transaction: VirtualTransaction(
    id: 'tx-1',
    amount: Money.fromApi('1500.00'),
    createdAt: DateTime.utc(2026, 11, 8),
  ),
  currentTotal: Money.fromApi('1500.00'),
  created: created,
);

void main() {
  late MockPortfolioRepository repo;
  late ProviderContainer c;
  late int keys;
  final amount = Money.fromApi('1500.00');

  setUp(() {
    registerFallbackValue(Money.zero);
    repo = MockPortfolioRepository();
    keys = 0;
    c = ProviderContainer(
      retry: (_, _) => null,
      overrides: [
        currentUserIdProvider.overrideWithValue('u1'),
        portfolioRepositoryProvider.overrideWithValue(repo),
        portfolioProvider.overrideWith((ref) async => portfolio()),
        idempotencyKeyGeneratorProvider.overrideWithValue(
          () => 'key-${++keys}',
        ),
      ],
    );
    addTearDown(c.dispose);
  });

  ContributionController ctrl() => c.read(contributionProvider.notifier);
  ContributionState state() => c.read(contributionProvider);

  test(
    'ключ создаётся при подтверждении, один раз; отмена не создаёт ключ',
    () async {
      when(() => repo.contribute(any(), any(), any()))
          .thenAnswer((_) async => okResult());
      ctrl().requestConfirm(amount);
      expect(state(), isA<ContributionConfirming>());
      ctrl().cancelConfirm();
      expect(state(), isA<ContributionIdle>());
      expect(keys, 0);

      ctrl().requestConfirm(amount);
      await ctrl().confirm();
      expect(state(), isA<ContributionSucceeded>());
      verify(() => repo.contribute(portfolioId, amount, 'key-1')).called(1);
    },
  );

  test('обрыв → Uncertain; повтор — тот же ключ и сумма; затем «Добавить ещё» — новый ключ', () async {
    var attempt = 0;
    when(() => repo.contribute(any(), any(), any())).thenAnswer((_) async {
      if (attempt++ == 0) throw apiError(ApiErrorCode.timeout);
      return okResult(created: false); // сервер: 200, операция уже была
    });
    ctrl().requestConfirm(amount);
    await ctrl().confirm();
    final s = state();
    expect(s, isA<ContributionUncertain>());
    expect((s as ContributionUncertain).key, 'key-1');

    ctrl().requestConfirm(Money.fromApi('999.00')); // сумму менять нельзя
    expect(state(), isA<ContributionUncertain>());

    await ctrl().retry();
    expect(state(), isA<ContributionSucceeded>());
    expect((state() as ContributionSucceeded).result.created, isFalse);
    verify(() => repo.contribute(portfolioId, amount, 'key-1')).called(2);

    ctrl().reset();
    ctrl().requestConfirm(amount);
    await ctrl().confirm();
    verify(() => repo.contribute(portfolioId, amount, 'key-2')).called(1);
  });

  test(
    '409 — начать заново (ключ сброшен), 500 — повтор тем же ключом',
    () async {
      when(() => repo.contribute(any(), any(), any()))
          .thenThrow(apiError(ApiErrorCode.idempotencyConflict));
      ctrl().requestConfirm(amount);
      await ctrl().confirm();
      expect((state() as ContributionFailed).key, isNull);
      await ctrl().retry(); // без ключа повтор не отправляет запрос
      verify(() => repo.contribute(any(), any(), any())).called(1);

      when(() => repo.contribute(any(), any(), any()))
          .thenThrow(apiError(ApiErrorCode.internal));
      ctrl().requestConfirm(amount);
      await ctrl().confirm();
      expect((state() as ContributionFailed).key, 'key-2');
      await ctrl().retry();
      verify(() => repo.contribute(portfolioId, amount, 'key-2')).called(2);
    },
  );

  test(
    'повторное нажатие во время отправки не создаёт второй запрос',
    () async {
      final gate = Completer<ContributionResult>();
      when(() => repo.contribute(any(), any(), any()))
          .thenAnswer((_) => gate.future);
      ctrl().requestConfirm(amount);
      final first = ctrl().confirm();
      await Future<void>.delayed(Duration.zero);
      expect(state(), isA<ContributionPending>());
      await ctrl().confirm();
      await ctrl().retry();
      ctrl().reset(); // во время отправки сброс запрещён
      expect(state(), isA<ContributionPending>());
      gate.complete(okResult());
      await first;
      expect(state(), isA<ContributionSucceeded>());
      verify(() => repo.contribute(any(), any(), any())).called(1);
    },
  );

  test('422 по полю amount — снова форма с ошибкой, без ключа', () async {
    when(() => repo.contribute(any(), any(), any())).thenThrow(
      apiError(
        ApiErrorCode.validation,
        field: 'amount',
        message: 'Проверьте сумму',
      ),
    );
    ctrl().requestConfirm(amount);
    await ctrl().confirm();
    final s = state() as ContributionFailed;
    expect(s.key, isNull);
    expect(s.error.field, 'amount');
    ctrl().requestConfirm(Money.fromApi('100.00'));
    expect(state(), isA<ContributionConfirming>());
  });
}
