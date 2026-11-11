import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/money/money.dart';
import '../../../core/network/api_client.dart';
import '../../../core/network/json.dart';
import '../../../core/providers.dart';
import '../../auth/application/session.dart';

/// Учебный портфель (`Portfolio`). Все суммы виртуальные.
class Portfolio {
  const Portfolio({
    required this.id,
    required this.title,
    required this.totalContributed,
    required this.transactionCount,
    required this.disclaimer,
  });

  factory Portfolio.fromJson(Json json) => Portfolio(
    id: readString(json, 'id'),
    title: readString(json, 'title'),
    totalContributed: Money.fromApi(readString(json, 'total_contributed')),
    transactionCount: readInt(json, 'transaction_count'),
    disclaimer: readString(json, 'disclaimer'),
  );

  final String id;
  final String title;
  final Money totalContributed;
  final int transactionCount;
  final String disclaimer;
}

/// Виртуальная операция (`Transaction`).
class VirtualTransaction {
  const VirtualTransaction({
    required this.id,
    required this.amount,
    required this.createdAt,
  });

  factory VirtualTransaction.fromJson(Json json) => VirtualTransaction(
    id: readString(json, 'id'),
    amount: Money.fromApi(readString(json, 'amount')),
    createdAt: readTime(json, 'created_at'),
  );

  final String id;
  final Money amount;
  final DateTime createdAt;
}

/// Результат взноса: 201 — новая операция, 200 — идемпотентный повтор.
class ContributionResult {
  const ContributionResult({
    required this.transaction,
    required this.currentTotal,
    required this.created,
  });

  final VirtualTransaction transaction;
  final Money currentTotal;
  final bool created;
}

class PortfolioRepository {
  const PortfolioRepository(this._api);
  final ApiClient _api;

  /// У пользователя ровно один учебный портфель, создаваемый при регистрации.
  Future<Portfolio> primary() async {
    final page = ApiPage.fromJson(
      await _api.get('/portfolios', query: {'limit': 1}),
      Portfolio.fromJson,
    );
    if (page.items.isEmpty) throw const FormatException('no portfolio');
    return get(page.items.first.id);
  }

  Future<Portfolio> get(String id) async =>
      Portfolio.fromJson(await _api.get('/portfolios/$id'));

  Future<ApiPage<VirtualTransaction>> transactions(
    String portfolioId, {
    int limit = 20,
    int offset = 0,
  }) async => ApiPage.fromJson(
    await _api.get(
      '/portfolios/$portfolioId/transactions',
      query: {'limit': limit, 'offset': offset},
    ),
    VirtualTransaction.fromJson,
  );

  /// Виртуальный взнос. [idempotencyKey] создаётся один раз на операцию и
  /// переиспользуется при повторе — сервер вернёт 200 с той же операцией.
  Future<ContributionResult> contribute(
    String portfolioId,
    Money amount,
    String idempotencyKey,
  ) async {
    final r = await _api.post(
      '/portfolios/$portfolioId/transactions',
      body: {'amount': amount.value, 'operation_type': 'CONTRIBUTION'},
      idempotencyKey: idempotencyKey,
    );
    return ContributionResult(
      transaction: VirtualTransaction.fromJson(
        readObject(r.body, 'transaction'),
      ),
      currentTotal: Money.fromApi(
        readString(r.body, 'current_total_contributed'),
      ),
      created: r.status == 201,
    );
  }
}

final portfolioRepositoryProvider = Provider<PortfolioRepository>(
  (ref) => PortfolioRepository(ref.watch(apiClientProvider)),
);

/// Учебный портфель текущего пользователя с суммой взносов. Не autoDispose: последнее
/// значение остаётся в памяти и показывается без сети в режиме только для чтения.
final portfolioProvider = FutureProvider<Portfolio>((ref) async {
  ref.watch(currentUserIdProvider);
  return ref.watch(portfolioRepositoryProvider).primary();
});
