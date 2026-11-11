import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../features/auth/presentation/auth_form_screen.dart';
import '../../features/auth/presentation/onboarding_screen.dart';
import '../../features/auth/presentation/splash_screen.dart';

/// Маршруты приложения (§9.1). Экраны подключаются по мере реализации фич.
final List<RouteBase> appRoutes = [
  GoRoute(path: '/', builder: (_, _) => const SplashScreen()),
  GoRoute(path: '/onboarding', builder: (_, _) => const OnboardingScreen()),
  GoRoute(
    path: '/login',
    builder: (_, _) => const AuthFormScreen(mode: AuthMode.login),
  ),
  GoRoute(
    path: '/register',
    builder: (_, _) => const AuthFormScreen(mode: AuthMode.register),
  ),
  for (final path in const ['/home'])
    GoRoute(path: path, builder: (_, _) => _Pending(path)),
];

/// Временный экран для ещё не реализованных маршрутов (заменяется в P7.6+).
class _Pending extends StatelessWidget {
  const _Pending(this.path);
  final String path;

  @override
  Widget build(BuildContext context) =>
      Scaffold(body: Center(child: Text(path)));
}
