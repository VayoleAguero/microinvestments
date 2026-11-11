import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../features/auth/presentation/auth_form_screen.dart';
import '../../features/auth/presentation/onboarding_screen.dart';
import '../../features/auth/presentation/splash_screen.dart';
import '../../features/dashboard/presentation/dashboard_screen.dart';
import '../../features/goals/presentation/goal_form_screen.dart';
import '../../features/goals/presentation/goals_list_screen.dart';
import '../../features/learning/presentation/learning_list_screen.dart';
import '../../features/learning/presentation/lesson_screen.dart';
import '../../features/learning/presentation/quiz_result_screen.dart';
import '../../features/learning/presentation/quiz_screen.dart';
import '../../features/portfolio/presentation/contribute_screen.dart';
import '../../features/portfolio/presentation/history_screen.dart';
import '../../features/portfolio/presentation/portfolio_screen.dart';
import '../../features/projection/presentation/projection_form_screen.dart';
import '../../features/projection/presentation/projection_result_screen.dart';
import '../widgets/home_shell.dart';

/// Маршруты приложения (§9.1). Разделы с нижней навигацией — в [ShellRoute],
/// остальные экраны открываются поверх (`context.push`) с кнопкой «Назад».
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
  ShellRoute(
    builder: (_, state, child) =>
        HomeShell(location: state.uri.path, child: child),
    routes: [
      GoRoute(path: '/home', builder: (_, _) => const DashboardScreen()),
      GoRoute(path: '/portfolio', builder: (_, _) => const PortfolioScreen()),
      GoRoute(path: '/learning', builder: (_, _) => const LearningListScreen()),
      for (final path in const ['/profile'])
        GoRoute(path: path, builder: (_, _) => _Pending(path)),
    ],
  ),
  GoRoute(path: '/goals', builder: (_, _) => const GoalsListScreen()),
  GoRoute(path: '/portfolio/history', builder: (_, _) => const HistoryScreen()),
  GoRoute(
    path: '/portfolio/contribute',
    builder: (_, _) => const ContributeScreen(),
  ),
  GoRoute(path: '/projection', builder: (_, _) => const ProjectionFormScreen()),
  GoRoute(
    path: '/projection/result',
    builder: (_, _) => const ProjectionResultScreen(),
  ),
  GoRoute(path: '/goals/new', builder: (_, _) => const GoalFormScreen()),
  GoRoute(
    path: '/goals/:id',
    builder: (_, s) => GoalFormScreen(id: s.pathParameters['id']),
  ),
  GoRoute(
    path: '/learning/:id',
    builder: (_, s) => LessonScreen(id: s.pathParameters['id']!),
  ),
  GoRoute(
    path: '/learning/:id/quiz',
    builder: (_, s) => QuizScreen(id: s.pathParameters['id']!),
  ),
  GoRoute(
    path: '/learning/:id/result',
    builder: (_, s) => QuizResultScreen(id: s.pathParameters['id']!),
  ),
  for (final path in const ['/achievements'])
    GoRoute(path: path, builder: (_, _) => _Pending(path)),
];

/// Временный экран для ещё не реализованных маршрутов (заменяется в P7.7+).
class _Pending extends StatelessWidget {
  const _Pending(this.path);
  final String path;

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(),
    body: Center(child: Text(path)),
  );
}
