import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_error.dart';
import '../../../core/providers.dart';
import '../data/auth_repository.dart';

/// Сессия: `null` — не вошёл. Начальное состояние — по токену из secure storage и `GET /me`.
final sessionProvider = AsyncNotifierProvider<SessionNotifier, User?>(
  SessionNotifier.new,
);

/// id текущего пользователя. Провайдеры данных следят за ним, чтобы после выхода или
/// смены пользователя не показывать чужой кэш.
final currentUserIdProvider = Provider<String?>(
  (ref) => ref.watch(sessionProvider).value?.id,
);

class SessionNotifier extends AsyncNotifier<User?> {
  @override
  Future<User?> build() async {
    final tokens = ref.read(tokenStorageProvider);
    if (await tokens.read() == null) return null;
    try {
      return await ref.read(authRepositoryProvider).me();
    } on ApiError catch (e) {
      if (e.code == ApiErrorCode.unauthenticated) {
        await tokens.delete();
        return null;
      }
      rethrow; // нет сети и т.п. — Splash покажет ошибку и «Повторить»
    }
  }

  /// Сессия завершилась из-за 401 (а не обычного выхода) — экран входа сообщит об этом.
  bool get wasExpired => _expired;
  bool _expired = false;

  /// Сохраняет токен после успешного входа/регистрации.
  Future<void> signIn(AuthResult result) async {
    await ref.read(tokenStorageProvider).write(result.accessToken);
    _expired = false;
    state = AsyncData(result.user);
  }

  /// Выход выполняется локально: токен удаляется с устройства (сервер logout не поддерживает).
  Future<void> signOut() async {
    await ref.read(tokenStorageProvider).delete();
    _expired = false;
    state = const AsyncData(null);
  }

  /// Ответ 401 на запрос с токеном: токен недействителен — сброс сессии и переход ко входу.
  void expire() {
    if (state.isLoading) return; // build сам обработает 401 от /me
    if (state.value == null) return;
    unawaited(ref.read(tokenStorageProvider).delete());
    _expired = true;
    state = const AsyncData(null);
  }

  /// Повторить начальную проверку (Splash после ошибки сети).
  void retry() => ref.invalidateSelf();
}
