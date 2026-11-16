import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/async_section.dart';
import '../../../core/widgets/lesson_node.dart';
import '../../../core/widgets/progress_ring.dart';
import '../data/learning_repository.dart';

/// Путь курса: выбор курса и прогресс сверху, разделы — плашками, уроки — узлами «змейкой».
class LearningListScreen extends ConsumerWidget {
  const LearningListScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final course = ref.watch(courseProvider);
    final courses = ref.watch(coursesProvider).value ?? const [];
    final selected = ref.watch(selectedCourseProvider);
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
        data: (c) {
          final passed = c.modules.where((m) => m.passed).length;
          final percent = c.modules.isEmpty
              ? 0
              : passed * 100 ~/ c.modules.length;
          return RefreshIndicator(
            onRefresh: () async {
              ref
                ..invalidate(progressProvider)
                ..invalidate(coursesProvider)
                ..invalidate(courseProvider);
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
                if (courses.length > 1) ...[
                  _CoursePicker(
                    courses: courses,
                    selectedId:
                        selected ?? (c.id.isEmpty ? courses.first.id : c.id),
                    onSelected: (id) =>
                        ref.read(selectedCourseProvider.notifier).select(id),
                  ),
                  const SizedBox(height: Space.m),
                ],
                if (c.title.isNotEmpty) ...[
                  Semantics(
                    header: true,
                    child: Text(
                      c.title,
                      key: const Key('course-title'),
                      style: text.titleLarge,
                    ),
                  ),
                  if (c.description.isNotEmpty)
                    Text(
                      c.description,
                      style: text.bodyMedium?.copyWith(
                        color: scheme.onSurfaceVariant,
                      ),
                    ),
                  const SizedBox(height: Space.m),
                ],
                if (c.modules.isNotEmpty)
                  AppCard(
                    child: Row(
                      children: [
                        ProgressRing(
                          value: passed / c.modules.length,
                          semanticsLabel: 'Прогресс курса',
                          size: 64,
                          center: Text('$percent%', style: text.labelMedium),
                        ),
                        const SizedBox(width: Space.l),
                        Expanded(
                          child: Text(
                            'Пройдено $passed из ${c.modules.length} '
                            '($percent %)',
                            key: const Key('learning-progress-header'),
                            style: text.titleMedium,
                          ),
                        ),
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
                      _PathItem(module: m, index: mi, number: c.numberOf(m.id)),
                  ],
              ],
            ),
          );
        },
      ),
    );
  }
}

class _PathItem extends StatelessWidget {
  const _PathItem({
    required this.module,
    required this.index,
    required this.number,
  });

  final ModuleSummary module;
  final int index;

  /// Номер урока внутри курса.
  final int number;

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
                    number: number,
                    semanticsLabel: 'Урок $number, ${m.title}, $status',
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

/// Выбор курса. Чипы, а не сегменты: длинные названия переносятся и при 200 %.
class _CoursePicker extends StatelessWidget {
  const _CoursePicker({
    required this.courses,
    required this.selectedId,
    required this.onSelected,
  });

  final List<CourseSummary> courses;
  final String selectedId;
  final ValueChanged<String> onSelected;

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: Space.s,
    runSpacing: Space.s,
    children: [
      for (final c in courses)
        ChoiceChip(
          key: Key('course-${c.slug.isEmpty ? c.id : c.slug}'),
          label: Text(
            '${c.title} · ${c.passedModules}/${c.totalModules}',
            softWrap: true,
          ),
          selected: c.id == selectedId,
          onSelected: (_) => onSelected(c.id),
        ),
    ],
  );
}
