import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../../../core/network/json.dart';
import '../../../core/providers.dart';
import '../../auth/application/session.dart';

/// Достижение со статусом пользователя (`Achievement`). Награды — только за обучение.
class Achievement {
  const Achievement({
    required this.code,
    required this.title,
    required this.description,
    required this.unlocked,
    this.earnedAt,
  });

  factory Achievement.fromJson(Json json) => Achievement(
    code: readString(json, 'code'),
    title: readString(json, 'title'),
    description: readString(json, 'description'),
    unlocked: readBool(json, 'unlocked'),
    earnedAt: readTimeOrNull(json, 'earned_at'),
  );

  final String code;
  final String title;
  final String description;
  final bool unlocked;
  final DateTime? earnedAt;
}

class AchievementsRepository {
  const AchievementsRepository(this._api);
  final ApiClient _api;

  Future<List<Achievement>> list() async => ApiPage.fromJson(
    await _api.get('/achievements', query: {'limit': 100}),
    Achievement.fromJson,
  ).items;
}

final achievementsRepositoryProvider = Provider<AchievementsRepository>(
  (ref) => AchievementsRepository(ref.watch(apiClientProvider)),
);

final achievementsProvider = FutureProvider.autoDispose<List<Achievement>>((
  ref,
) async {
  ref.watch(currentUserIdProvider);
  return ref.watch(achievementsRepositoryProvider).list();
});
