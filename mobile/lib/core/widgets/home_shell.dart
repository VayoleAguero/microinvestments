import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

/// Нижняя навигация между основными разделами.
class HomeShell extends StatelessWidget {
  const HomeShell({super.key, required this.location, required this.child});

  final String location;
  final Widget child;

  static const tabs = [
    (path: '/home', icon: Icons.home_outlined, label: 'Главная'),
    (
      path: '/portfolio',
      icon: Icons.account_balance_wallet_outlined,
      label: 'Портфель',
    ),
    (path: '/learning', icon: Icons.school_outlined, label: 'Обучение'),
    (path: '/profile', icon: Icons.person_outline, label: 'Профиль'),
  ];

  @override
  Widget build(BuildContext context) {
    final index = tabs.indexWhere((t) => location.startsWith(t.path));
    return Scaffold(
      body: child,
      bottomNavigationBar: NavigationBar(
        selectedIndex: index < 0 ? 0 : index,
        onDestinationSelected: (i) => context.go(tabs[i].path),
        destinations: [
          for (final t in tabs)
            NavigationDestination(icon: Icon(t.icon), label: t.label),
        ],
      ),
    );
  }
}
