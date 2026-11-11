import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../../../core/widgets/async_section.dart';
import '../data/achievements_repository.dart';

/// Достижения за обучение: полученные и ещё закрытые. Никаких денежных наград.
class AchievementsScreen extends ConsumerWidget {
  const AchievementsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final value = ref.watch(achievementsProvider);
    final date = DateFormat('d MMMM y', 'ru');
    return Scaffold(
      appBar: AppBar(title: const Text('Достижения')),
      body: AsyncSection(
        value: value,
        onRetry: () => ref.invalidate(achievementsProvider),
        data: (list) {
          if (list.isEmpty) {
            return const Center(
              key: Key('achievements-empty'),
              child: Padding(
                padding: EdgeInsets.all(24),
                child: Text(
                  'Достижений пока нет. Проходите уроки — награды даются '
                  'только за обучение.',
                  textAlign: TextAlign.center,
                ),
              ),
            );
          }
          final unlocked = list.where((a) => a.unlocked).length;
          return ListView(
            padding: const EdgeInsets.all(16),
            children: [
              Text(
                'Получено $unlocked из ${list.length}',
                key: const Key('achievements-count'),
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: 8),
              for (final a in list)
                Card(
                  child: ListTile(
                    key: Key('achievement-${a.code}'),
                    leading: Icon(
                      a.unlocked ? Icons.emoji_events : Icons.lock_outline,
                      color: a.unlocked
                          ? Theme.of(context).colorScheme.primary
                          : Theme.of(context).disabledColor,
                    ),
                    title: Text(a.title),
                    subtitle: Text(
                      a.unlocked && a.earnedAt != null
                          ? '${a.description}\nПолучено ${date.format(a.earnedAt!.toLocal())}'
                          : a.description,
                    ),
                    isThreeLine: a.unlocked && a.earnedAt != null,
                    trailing: Text(a.unlocked ? 'Получено' : 'Закрыто'),
                  ),
                ),
            ],
          );
        },
      ),
    );
  }
}
