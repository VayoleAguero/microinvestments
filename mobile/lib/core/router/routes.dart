import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../features/auth/presentation/splash_screen.dart';

/// Маршруты приложения (§9.1). Экраны подключаются по мере реализации фич.
final List<RouteBase> appRoutes = [
  GoRoute(path: '/', builder: (_, _) => const SplashScreen()),
  for (final path in const ['/onboarding', '/login', '/register', '/home'])
    GoRoute(path: path, builder: (_, _) => _Pending(path)),
];

/// Временный экран для ещё не реализованных маршрутов (заменяется в P7.5+).
class _Pending extends StatelessWidget {
  const _Pending(this.path);
  final String path;

  @override
  Widget build(BuildContext context) =>
      Scaffold(body: Center(child: Text(path)));
}
