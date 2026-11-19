import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

/// Экран для неизвестного адреса (`errorBuilder` роутера) — вместо английской заглушки go_router.
/// Попасть сюда из интерфейса нельзя (все переходы проверяет `test/core/routes_test.dart`),
/// но адрес может прийти извне: параметр `from` после входа, будущие ссылки.
class NotFoundScreen extends StatelessWidget {
  const NotFoundScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Scaffold(
      appBar: AppBar(title: const Text('Страница не найдена')),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                Icons.explore_off_rounded,
                size: 56,
                color: scheme.onSurfaceVariant,
              ),
              const SizedBox(height: 16),
              Text(
                'Такого раздела нет',
                textAlign: TextAlign.center,
                style: Theme.of(context).textTheme.bodyLarge,
              ),
              const SizedBox(height: 16),
              FilledButton(
                key: const Key('not-found-home'),
                onPressed: () => context.go('/home'),
                child: const Text('На главную'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
