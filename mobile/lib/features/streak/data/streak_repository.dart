import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_timezone/flutter_timezone.dart';

import '../../../core/network/api_client.dart';
import '../../../core/network/api_error.dart';
import '../../../core/network/json.dart';
import '../../../core/providers.dart';
import '../../auth/application/session.dart';
import '../../auth/data/auth_repository.dart';

/// День недели в серии (`StreakDay`).
class StreakDay {
  const StreakDay(this.date, this.completed);
  factory StreakDay.fromJson(Json j) => StreakDay(
    DateTime.parse(readString(j, 'date')),
    readBool(j, 'completed'),
  );
  final DateTime date;
  final bool completed;
}

/// Серия дней обучения (`Streak`). Считает сервер по своему времени и поясу пользователя;
/// клиент дату с устройства не использует.
class Streak {
  const Streak({
    required this.current,
    required this.longest,
    required this.todayCompleted,
    required this.timeZone,
    required this.week,
  });

  factory Streak.fromJson(Json j) => Streak(
    current: readInt(j, 'current_streak'),
    longest: readInt(j, 'longest_streak'),
    todayCompleted: readBool(j, 'today_completed'),
    timeZone: readString(j, 'time_zone'),
    week: readList(j, 'week', StreakDay.fromJson),
  );

  final int current;
  final int longest;
  final bool todayCompleted;
  final String timeZone;
  final List<StreakDay> week;

  /// Серия жива, но сегодня занятия ещё не было.
  bool get atRisk => current > 0 && !todayCompleted;
}

/// «N день/дня/дней».
String daysLabel(int n) {
  final mod10 = n % 10, mod100 = n % 100;
  final word = mod10 == 1 && mod100 != 11
      ? 'день'
      : (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)
            ? 'дня'
            : 'дней');
  return '$n $word';
}

class StreakRepository {
  const StreakRepository(this._api);
  final ApiClient _api;

  Future<Streak> streak() async =>
      Streak.fromJson(await _api.get('/learning/streak'));

  /// PATCH /me — смена часового пояса (не чаще раза в сутки, иначе 429).
  Future<User> setTimeZone(String timeZone) async =>
      User.fromJson(await _api.patch('/me', body: {'time_zone': timeZone}));
}

final streakRepositoryProvider = Provider<StreakRepository>(
  (ref) => StreakRepository(ref.watch(apiClientProvider)),
);

final streakProvider = FutureProvider.autoDispose<Streak>((ref) async {
  ref.watch(currentUserIdProvider);
  return ref.watch(streakRepositoryProvider).streak();
});

/// Пояс IANA устройства. В тестах подменяется.
final deviceTimeZoneProvider = Provider<Future<String> Function()>(
  (ref) =>
      () async => (await FlutterTimezone.getLocalTimezone()).identifier,
);

/// Один раз за сессию: если пояс устройства отличается от серверного — PATCH /me.
/// 429 (пояс меняли меньше суток назад) и прочие сбои молча игнорируются: серия считается
/// по серверному поясу, синхронизация повторится при следующем запуске.
final timeZoneSyncProvider = FutureProvider<void>((ref) async {
  final userId = ref.watch(currentUserIdProvider);
  if (userId == null) return;
  final user = ref.read(sessionProvider).value;
  try {
    final device = await ref.read(deviceTimeZoneProvider)();
    if (device.isEmpty || device == user?.timeZone) return;
    await ref.read(streakRepositoryProvider).setTimeZone(device);
    ref.invalidate(streakProvider);
  } on ApiError {
    return;
  } on Object {
    return; // платформа не отдала пояс
  }
});
