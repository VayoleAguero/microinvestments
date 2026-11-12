import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../theme/app_colors.dart';
import '../theme/tokens.dart';

/// Огонёк серии с числом дней. Янтарный — единственный тёплый акцент, только для серии.
class StreakBadge extends StatelessWidget {
  const StreakBadge({super.key, required this.days, this.large = false});

  final int days;
  final bool large;

  @override
  Widget build(BuildContext context) {
    final app = AppColors.of(context);
    final scheme = Theme.of(context).colorScheme;
    final active = days > 0;
    final text = Theme.of(context).textTheme;
    return Semantics(
      label: 'Серия занятий: $days',
      excludeSemantics: true,
      child: Container(
        padding: EdgeInsets.symmetric(
          horizontal: large ? Space.m : 10,
          vertical: large ? Space.s : Space.xs,
        ),
        decoration: BoxDecoration(
          color: active ? app.streakContainer : scheme.surfaceContainerHigh,
          borderRadius: BorderRadius.circular(Radii.chip),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.local_fire_department_rounded,
              size: large ? 28 : 18,
              color: active ? app.streak : scheme.outline,
            ),
            const SizedBox(width: Space.xs),
            Text(
              '$days',
              style: (large ? text.titleLarge : text.labelLarge)?.copyWith(
                color: active ? app.onStreakContainer : scheme.onSurfaceVariant,
                fontFeatures: const [FontFeature.tabularFigures()],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// День для [WeekStrip].
typedef WeekDay = ({DateTime date, bool completed});

/// Полоса последних 7 дней: выполненные — зелёный круг с ✓ (статус не только цветом),
/// сегодня — с обводкой.
class WeekStrip extends StatelessWidget {
  const WeekStrip({super.key, required this.days});

  final List<WeekDay> days;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final weekday = DateFormat.E('ru');
    final long = DateFormat.MMMMd('ru');
    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: [
        for (final (i, d) in days.indexed)
          Semantics(
            label:
                '${long.format(d.date)}: '
                '${d.completed ? 'занятие было' : 'занятия не было'}',
            excludeSemantics: true,
            child: Column(
              children: [
                Text(
                  weekday.format(d.date),
                  style: text.labelSmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
                ),
                const SizedBox(height: Space.xs),
                Container(
                  key: Key('streak-day-$i'),
                  width: 32,
                  height: 32,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: d.completed
                        ? scheme.primary
                        : scheme.surfaceContainerHigh,
                    border: i == days.length - 1
                        ? Border.all(color: scheme.primary, width: 2)
                        : null,
                  ),
                  child: d.completed
                      ? Icon(
                          Icons.check_rounded,
                          size: 18,
                          color: scheme.onPrimary,
                        )
                      : null,
                ),
              ],
            ),
          ),
      ],
    );
  }
}
