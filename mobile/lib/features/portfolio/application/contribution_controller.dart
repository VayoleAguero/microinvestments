import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:uuid/uuid.dart';

import '../../../core/money/money.dart';
import '../../../core/network/api_error.dart';
import '../../auth/application/session.dart';
import '../data/portfolio_repository.dart';
import 'history_controller.dart';

/// Конечный автомат виртуального взноса (инструкция P7 §8).
sealed class ContributionState {
  const ContributionState();
}

class ContributionIdle extends ContributionState {
  const ContributionIdle();
}

class ContributionConfirming extends ContributionState {
  const ContributionConfirming(this.amount);
  final Money amount;
}

class ContributionPending extends ContributionState {
  const ContributionPending(this.amount, this.key);
  final Money amount;
  final String key;
}

class ContributionSucceeded extends ContributionState {
  const ContributionSucceeded(this.result);
  final ContributionResult result;
}

/// Ответ не получен (тайм-аут/обрыв): взнос мог сохраниться. Повтор — с тем же ключом
/// и той же суммой; сумму изменить нельзя.
class ContributionUncertain extends ContributionState {
  const ContributionUncertain(this.amount, this.key);
  final Money amount;
  final String key;
}

/// Ошибка. [key] не `null`, если повтор с тем же ключом безопасен и уместен (5xx);
/// иначе (422, 409, 404) — исправить ввод или начать заново.
class ContributionFailed extends ContributionState {
  const ContributionFailed(this.error, this.amount, this.key);
  final ApiError error;
  final Money amount;
  final String? key;
}

typedef KeyGenerator = String Function();

/// Генератор ключей идемпотентности (подменяется в тестах).
final idempotencyKeyGeneratorProvider = Provider<KeyGenerator>(
  (ref) =>
      () => const Uuid().v4(),
);

/// Состояние взноса живёт в провайдере (не в виджете): ключ переживает пересоздание
/// экрана и уход с него. Сбрасывается при смене пользователя.
final contributionProvider =
    NotifierProvider<ContributionController, ContributionState>(
      ContributionController.new,
    );

class ContributionController extends Notifier<ContributionState> {
  @override
  ContributionState build() {
    ref.watch(currentUserIdProvider);
    return const ContributionIdle();
  }

  bool get _editable =>
      state is ContributionIdle ||
      state is ContributionConfirming ||
      (state is ContributionFailed &&
          (state as ContributionFailed).key == null);

  /// Пользователь ввёл сумму и нажал «Добавить» — показать подтверждение.
  void requestConfirm(Money amount) {
    if (_editable) state = ContributionConfirming(amount);
  }

  void cancelConfirm() {
    if (state is ContributionConfirming) state = const ContributionIdle();
  }

  /// «Подтвердить» в диалоге: ключ создаётся здесь, ровно один раз на операцию.
  Future<void> confirm() async {
    final s = state;
    if (s is! ContributionConfirming) return;
    await _send(s.amount, ref.read(idempotencyKeyGeneratorProvider)());
  }

  /// «Повторить отправку»: тот же ключ и та же сумма.
  Future<void> retry() async {
    switch (state) {
      case ContributionUncertain(:final amount, :final key):
      case ContributionFailed(:final amount, key: final String key):
        await _send(amount, key);
      default:
        return;
    }
  }

  /// «Добавить ещё» / «Отменить» / «Начать заново»: ключ сбрасывается.
  void reset() {
    if (state is! ContributionPending) state = const ContributionIdle();
  }

  Future<void> _send(Money amount, String key) async {
    state = ContributionPending(amount, key);
    try {
      final portfolio = await ref.read(portfolioProvider.future);
      final result = await ref
          .read(portfolioRepositoryProvider)
          .contribute(portfolio.id, amount, key);
      state = ContributionSucceeded(result);
      ref
        ..invalidate(portfolioProvider)
        ..invalidate(historyProvider);
    } on ApiError catch (e) {
      state = switch (e.code) {
        _ when e.outcomeUnknown => ContributionUncertain(amount, key),
        ApiErrorCode.internal ||
        ApiErrorCode.badGateway ||
        ApiErrorCode.calculationUnavailable ||
        ApiErrorCode.unknown => ContributionFailed(e, amount, key),
        _ => ContributionFailed(e, amount, null),
      };
    } on Object {
      state = ContributionFailed(
        const ApiError(code: ApiErrorCode.unknown),
        amount,
        key,
      );
    }
  }
}
