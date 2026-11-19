import 'package:flutter/foundation.dart' show ValueKey;
import 'package:go_router/go_router.dart';

import '../../features/achievements/presentation/achievements_screen.dart';
import '../../features/auth/presentation/auth_form_screen.dart';
import '../../features/auth/presentation/onboarding_screen.dart';
import '../../features/auth/presentation/splash_screen.dart';
import '../../features/dashboard/presentation/dashboard_screen.dart';
import '../../features/goals/presentation/goal_form_screen.dart';
import '../../features/goals/presentation/goals_list_screen.dart';
import '../../features/invest/presentation/invest_screen.dart';
import '../../features/learning/presentation/learning_list_screen.dart';
import '../../features/learning/presentation/lesson_screen.dart';
import '../../features/learning/presentation/quiz_result_screen.dart';
import '../../features/learning/presentation/quiz_screen.dart';
import '../../features/portfolio/presentation/contribute_screen.dart';
import '../../features/portfolio/presentation/history_screen.dart';
import '../../features/portfolio/presentation/portfolio_screen.dart';
import '../../features/projection/presentation/projection_form_screen.dart';
import '../../features/profile/presentation/profile_screen.dart';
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
      GoRoute(path: '/goals', builder: (_, _) => const GoalsListScreen()),
      GoRoute(path: '/learning', builder: (_, _) => const LearningListScreen()),
      GoRoute(path: '/profile', builder: (_, _) => const ProfileScreen()),
    ],
  ),
  GoRoute(path: '/portfolio', builder: (_, _) => const PortfolioScreen()),
  GoRoute(path: '/portfolio/history', builder: (_, _) => const HistoryScreen()),
  GoRoute(
    path: '/portfolio/contribute',
    builder: (_, _) => const ContributeScreen(),
  ),
  GoRoute(
    path: '/projection',
    builder: (_, s) => ProjectionFormScreen(
      initialRate: s.uri.queryParameters['rate'],
      initialGoalId: s.uri.queryParameters['goal'],
      initialAmount: s.uri.queryParameters['initial'],
    ),
  ),
  GoRoute(path: '/invest', builder: (_, _) => const InvestScreen()),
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
    builder: (_, s) => LessonScreen(
      // Ключ по id: при переходе урок → урок State не переиспользуется (страница карточек).
      key: ValueKey('lesson-${s.pathParameters['id']}'),
      id: s.pathParameters['id']!,
    ),
  ),
  GoRoute(
    path: '/learning/:id/quiz',
    builder: (_, s) => QuizScreen(id: s.pathParameters['id']!),
  ),
  GoRoute(
    path: '/learning/:id/result',
    builder: (_, s) => QuizResultScreen(id: s.pathParameters['id']!),
  ),
  GoRoute(path: '/achievements', builder: (_, _) => const AchievementsScreen()),
];
