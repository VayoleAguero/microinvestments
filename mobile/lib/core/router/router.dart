import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../features/auth/application/session.dart';
import '../../features/auth/data/auth_repository.dart';
import 'not_found_screen.dart';
import 'routes.dart';

/// Маршруты, доступные без входа.
const publicRoutes = {'/onboarding', '/login', '/register'};

/// Перенаправление по состоянию сессии (чистая функция — покрыта unit-тестами).
///
/// - сессия проверяется → Splash (`/`);
/// - ошибка проверки (нет сети) → Splash с кнопкой «Повторить»;
/// - не вошёл: `/` → онбординг, закрытый маршрут → `/login?from=<маршрут>`;
/// - вошёл: `/`, вход, регистрация, онбординг → `from` или `/home`.
String? sessionRedirect(AsyncValue<User?> session, Uri location) {
  final path = location.path;
  if (session.isLoading || session.hasError) {
    return path == '/' ? null : '/';
  }
  final signedIn = session.value != null;
  if (!signedIn) {
    if (path == '/') return '/onboarding';
    if (publicRoutes.contains(path)) return null;
    return Uri(
      path: '/login',
      queryParameters: {'from': location.toString()},
    ).toString();
  }
  if (path == '/' || publicRoutes.contains(path)) {
    final from = location.queryParameters['from'];
    return safeFrom(from) ?? '/home';
  }
  return null;
}

/// Принимает только внутренний путь приложения (защита от подстановки внешних адресов).
String? safeFrom(String? from) {
  if (from == null || !from.startsWith('/') || from.startsWith('//')) {
    return null;
  }
  final path = Uri.tryParse(from)?.path;
  if (path == null || path == '/' || publicRoutes.contains(path)) return null;
  return from;
}

final routerProvider = Provider<GoRouter>((ref) {
  final refresh = ValueNotifier<int>(0);
  ref.listen(sessionProvider, (_, _) => refresh.value++);
  ref.onDispose(refresh.dispose);
  return GoRouter(
    initialLocation: '/',
    refreshListenable: refresh,
    redirect: (context, state) =>
        sessionRedirect(ref.read(sessionProvider), state.uri),
    routes: appRoutes,
    errorBuilder: (_, _) => const NotFoundScreen(),
  );
});
