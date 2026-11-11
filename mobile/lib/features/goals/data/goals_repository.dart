import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/money/money.dart';
import '../../../core/network/api_client.dart';
import '../../../core/network/json.dart';
import '../../../core/providers.dart';
import '../../auth/application/session.dart';

/// Цель накопления (`Goal` в OpenAPI). Суммы — [Money] на строках.
class Goal {
  const Goal({
    required this.id,
    required this.title,
    required this.targetAmount,
    required this.contributionAmount,
    required this.periodMonths,
    required this.createdAt,
    required this.updatedAt,
  });

  factory Goal.fromJson(Json json) => Goal(
    id: readString(json, 'id'),
    title: readString(json, 'title'),
    targetAmount: Money.fromApi(readString(json, 'target_amount')),
    contributionAmount: Money.fromApi(readString(json, 'contribution_amount')),
    periodMonths: readInt(json, 'period_months'),
    createdAt: readTime(json, 'created_at'),
    updatedAt: readTime(json, 'updated_at'),
  );

  final String id;
  final String title;
  final Money targetAmount;
  final Money contributionAmount;
  final int periodMonths;
  final DateTime createdAt;
  final DateTime updatedAt;
}

/// Данные формы цели (`GoalCreate`).
class GoalInput {
  const GoalInput({
    required this.title,
    required this.targetAmount,
    required this.contributionAmount,
    required this.periodMonths,
  });

  final String title;
  final Money targetAmount;
  final Money contributionAmount;
  final int periodMonths;

  Json toJson() => {
    'title': title,
    'target_amount': targetAmount.value,
    'contribution_amount': contributionAmount.value,
    'period_months': periodMonths,
  };

  /// Только изменённые поля для PATCH (`GoalPatch`, minProperties: 1).
  Json patchFrom(Goal g) => {
    if (title != g.title) 'title': title,
    if (targetAmount != g.targetAmount) 'target_amount': targetAmount.value,
    if (contributionAmount != g.contributionAmount)
      'contribution_amount': contributionAmount.value,
    if (periodMonths != g.periodMonths) 'period_months': periodMonths,
  };
}

class GoalsRepository {
  const GoalsRepository(this._api);
  final ApiClient _api;

  Future<ApiPage<Goal>> list({int limit = 100, int offset = 0}) async =>
      ApiPage.fromJson(
        await _api.get('/goals', query: {'limit': limit, 'offset': offset}),
        Goal.fromJson,
      );

  Future<Goal> get(String id) async =>
      Goal.fromJson(await _api.get('/goals/$id'));

  Future<Goal> create(GoalInput input) async =>
      Goal.fromJson((await _api.post('/goals', body: input.toJson())).body);

  Future<Goal> update(String id, Json patch) async =>
      Goal.fromJson(await _api.patch('/goals/$id', body: patch));
}

final goalsRepositoryProvider = Provider<GoalsRepository>(
  (ref) => GoalsRepository(ref.watch(apiClientProvider)),
);

/// Цели текущего пользователя (первые 100 — в MVP целей единицы).
final goalsProvider = FutureProvider.autoDispose<List<Goal>>((ref) async {
  ref.watch(currentUserIdProvider);
  return (await ref.watch(goalsRepositoryProvider).list()).items;
});

final goalProvider = FutureProvider.autoDispose.family<Goal, String>((
  ref,
  id,
) async {
  ref.watch(currentUserIdProvider);
  return ref.watch(goalsRepositoryProvider).get(id);
});
