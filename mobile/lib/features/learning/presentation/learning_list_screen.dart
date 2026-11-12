import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/async_section.dart';
import '../../../core/widgets/lesson_node.dart';
import '../../../core/widgets/progress_ring.dart';
import '../../../core/widgets/streak_widgets.dart';
import '../../streak/data/streak_repository.dart';
import '../data/learning_repository.dart';

/// Путь курса: прогресс и серия сверху, разделы — плашками, уроки — узлами «змейкой».
class LearningListScreen extends ConsumerWidget {
  const LearningListScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final course = ref.watch(courseProvider);
    final progress = ref.watch(progressProvider).value;
    final streak = ref.watch(streakProvider).value;
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    return Scaffold(
      appBar: AppBar(
        title: const Text('Обучение'),
        actions: [
          IconButton(
            tooltip: 'Достижения',
            icon: const Icon(Icons.emoji_events_rounded),
            onPressed: () => context.push('/achievements'),
          ),
        ],
      ),
      body: AsyncSection(
        value: course,
        onRetry: () => ref.invalidate(courseProvider),
        data: (c) => RefreshIndicator(
          onRefresh: () async {
            ref
              ..invalidate(progressProvider)
              ..invalidate(courseProvider)
              ..invalidate(streakProvider);
            try {
              await ref.read(courseProvider.future);
            } on Object {
              // ошибка покажется на экране
            }
          },
          child: ListView(
            padding: const EdgeInsets.fromLTRB(
              Space.screen,
              Space.xs,
              Space.screen,
              Space.xxl,
            ),
            children: [
              if (progress != null)
                AppCard(
                  child: Row(
                    children: [
                      ProgressRing(
                        value: progress.total == 0
                            ? 0
                            : progress.passed / progress.total,
                        semanticsLabel: 'Прогресс курса',
                        size: 64,
                        center: Text(
                          '${progress.percent}%',
                          style: text.labelMedium,
                        ),
                      ),
                      const SizedBox(width: Space.l),
                      Expanded(
                        child: Text(
                          'Пройдено ${progress.passed} из ${progress.total} '
                          '(${progress.percent} %)',
                          key: const Key('learning-progress-header'),
                          style: text.titleMedium,
                        ),
                      ),
                      if (streak != null) StreakBadge(days: streak.current),
                    ],
                  ),
                ),
              if (c.units.isEmpty)
                const EmptyState(
                  icon: Icons.menu_book_rounded,
                  title: 'Уроков пока нет',
                )
              else
                for (final (ui, u) in c.units.indexed) ...[
                  const SizedBox(height: Space.l),
                  Container(
                    padding: const EdgeInsets.all(Space.l),
                    decoration: BoxDecoration(
                      color: scheme.primaryContainer,
                      borderRadius: BorderRadius.circular(Radii.card),
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Semantics(
                          header: true,
                          child: Text(
                            'Раздел ${ui + 1}. ${u.title}',
                            key: Key('unit-${u.id}'),
                            style: text.titleMedium?.copyWith(
                              color: scheme.onPrimaryContainer,
                            ),
                          ),
                        ),
                        const SizedBox(height: Space.xs),
                        Text(
                          '${u.description} · пройдено ${u.passedModules} из '
                          '${u.modules.length}',
                          style: text.bodySmall?.copyWith(
                            color: scheme.onPrimaryContainer,
                          ),
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: Space.l),
                  for (final (mi, m) in u.modules.indexed)
                    _PathItem(module: m, index: mi),
                ],
            ],
          ),
        ),
      ),
    );
  }
}

class _PathItem extends StatelessWidget {
  const _PathItem({required this.module, required this.index});

  final ModuleSummary module;
  final int index;

  @override
  Widget build(BuildContext context) {
    final m = module;
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final (state, status) = switch (m.status) {
      ModuleStatus.passed => (LessonNodeState.passed, 'Тест пройден'),
      ModuleStatus.notStarted => (LessonNodeState.available, 'Доступен'),
      ModuleStatus.locked => (LessonNodeState.locked, 'Закрыт'),
    };
    void open() => context.push('/learning/${m.id}');
    return Padding(
      padding: const EdgeInsets.only(bottom: lessonNodeGap),
      child: Align(
        alignment: Alignment(snakeOffset(index) * 2, 0),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 220),
          child: InkWell(
            key: Key('module-${m.id}'),
            borderRadius: BorderRadius.circular(Radii.card),
            onTap: open,
            child: Padding(
              padding: const EdgeInsets.all(Space.xs),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  LessonNode(
                    state: state,
                    number: m.order,
                    semanticsLabel: 'Урок ${m.order}, ${m.title}, $status',
                    onTap: open,
                  ),
                  const SizedBox(height: Space.s),
                  ExcludeSemantics(
                    child: Column(
                      children: [
                        Text(
                          m.title,
                          textAlign: TextAlign.center,
                          style: text.titleSmall?.copyWith(
                            color: m.locked
                                ? scheme.onSurfaceVariant
                                : scheme.onSurface,
                          ),
                        ),
                        Text(
                          '$status · ${m.minutes} мин',
                          textAlign: TextAlign.center,
                          style: text.bodySmall?.copyWith(
                            color: scheme.onSurfaceVariant,
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
