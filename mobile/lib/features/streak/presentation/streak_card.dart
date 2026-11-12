import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/theme/app_colors.dart';
import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/loading_view.dart';
import '../../../core/widgets/streak_widgets.dart';
import '../data/streak_repository.dart';

/// Серия дней обучения на главной: число дней, 7 последних дней и подсказка.
class StreakCard extends ConsumerWidget {
  const StreakCard({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    // Синхронизация пояса устройства с сервером — фоном, без влияния на экран.
    ref.watch(timeZoneSyncProvider);
    final streak = ref.watch(streakProvider);
    return AppCard(
      key: const Key('streak-card'),
      child: streak.when(
        data: (s) => _StreakBody(streak: s),
        loading: () => const SkeletonLines(lines: 3),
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
    final app = AppColors.of(context);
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
            Container(
              width: 52,
              height: 52,
              decoration: BoxDecoration(
                color: active
                    ? app.streakContainer
                    : scheme.surfaceContainerHigh,
                shape: BoxShape.circle,
              ),
              child: Icon(
                Icons.local_fire_department_rounded,
                size: 32,
                color: active ? app.streak : scheme.outline,
                semanticLabel: 'Серия занятий',
              ),
            ),
            const SizedBox(width: Space.m),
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
        const SizedBox(height: Space.l),
        WeekStrip(
          days: [
            for (final d in s.week) (date: d.date, completed: d.completed),
          ],
        ),
        const SizedBox(height: 8),
        Text(hint, key: const Key('streak-hint')),
      ],
    );
  }
}
