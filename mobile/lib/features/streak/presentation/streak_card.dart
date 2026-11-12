import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../data/streak_repository.dart';

/// Серия дней обучения на главной: число дней, 7 последних дней и подсказка.
class StreakCard extends ConsumerWidget {
  const StreakCard({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    // Синхронизация пояса устройства с сервером — фоном, без влияния на экран.
    ref.watch(timeZoneSyncProvider);
    final streak = ref.watch(streakProvider);
    return Card(
      key: const Key('streak-card'),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: streak.when(
          data: (s) => _StreakBody(streak: s),
          loading: () => const SizedBox(
            height: 72,
            child: Center(child: CircularProgressIndicator()),
          ),
          error: (_, _) => Row(
            children: [
              const Expanded(child: Text('Серия занятий сейчас недоступна')),
              TextButton(
                onPressed: () => ref.invalidate(streakProvider),
                child: const Text('Повторить'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _StreakBody extends StatelessWidget {
  const _StreakBody({required this.streak});
  final Streak streak;

  @override
  Widget build(BuildContext context) {
    final s = streak;
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final active = s.current > 0;
    final hint = s.todayCompleted
        ? 'Сегодня занятие выполнено'
        : (s.atRisk
              ? 'Серия: ${daysLabel(s.current)} подряд. Пройдите урок '
                    'сегодня, чтобы её сохранить'
              : 'Пройдите урок, чтобы начать серию');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Icon(
              Icons.local_fire_department,
              size: 36,
              color: active ? scheme.tertiary : scheme.outline,
              semanticLabel: 'Серия занятий',
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    daysLabel(s.current),
                    key: const Key('streak-current'),
                    style: text.headlineSmall,
                  ),
                  Text('подряд с занятиями', style: text.bodySmall),
                ],
              ),
            ),
          ],
        ),
        const SizedBox(height: 12),
        _WeekRow(week: s.week),
        const SizedBox(height: 8),
        Text(hint, key: const Key('streak-hint')),
      ],
    );
  }
}

class _WeekRow extends StatelessWidget {
  const _WeekRow({required this.week});
  final List<StreakDay> week;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final weekday = DateFormat.E('ru');
    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: [
        for (final (i, d) in week.indexed)
          Semantics(
            label:
                '${DateFormat.MMMMd('ru').format(d.date)}: '
                '${d.completed ? 'занятие было' : 'занятия не было'}',
            excludeSemantics: true,
            child: Column(
              children: [
                Text(weekday.format(d.date), style: text.labelSmall),
                const SizedBox(height: 4),
                Container(
                  key: Key('streak-day-$i'),
                  width: 28,
                  height: 28,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: d.completed
                        ? scheme.primary
                        : scheme.surfaceContainerHighest,
                    border: i == week.length - 1
                        ? Border.all(color: scheme.primary, width: 2)
                        : null,
                  ),
                  child: d.completed
                      ? Icon(Icons.check, size: 18, color: scheme.onPrimary)
                      : null,
                ),
              ],
            ),
          ),
      ],
    );
  }
}
