import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/widgets/async_section.dart';
import '../data/learning_repository.dart';

/// Курс: разделы по порядку, в каждом — уроки со статусом (пройден / доступен / замок).
class LearningListScreen extends ConsumerWidget {
  const LearningListScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final course = ref.watch(courseProvider);
    final progress = ref.watch(progressProvider).value;
    final text = Theme.of(context).textTheme;
    return Scaffold(
      appBar: AppBar(
        title: const Text('Обучение'),
        actions: [
          IconButton(
            tooltip: 'Достижения',
            icon: const Icon(Icons.emoji_events_outlined),
            onPressed: () => context.push('/achievements'),
          ),
        ],
      ),
      body: AsyncSection(
        value: course,
        onRetry: () => ref.invalidate(courseProvider),
        data: (c) => RefreshIndicator(
          onRefresh: () async {
            ref.invalidate(progressProvider);
            ref.invalidate(courseProvider);
            try {
              await ref.read(courseProvider.future);
            } on Object {
              // ошибка покажется на экране
            }
          },
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              if (progress != null) ...[
                Text(
                  'Пройдено ${progress.passed} из ${progress.total} '
                  '(${progress.percent} %)',
                  key: const Key('learning-progress-header'),
                ),
                const SizedBox(height: 8),
                LinearProgressIndicator(value: progress.percent / 100),
                const SizedBox(height: 8),
              ],
              if (c.units.isEmpty)
                const Text('Уроков пока нет.')
              else
                for (final (ui, u) in c.units.indexed) ...[
                  const SizedBox(height: 16),
                  Semantics(
                    header: true,
                    child: Text(
                      'Раздел ${ui + 1}. ${u.title}',
                      key: Key('unit-${u.id}'),
                      style: text.titleMedium,
                    ),
                  ),
                  const SizedBox(height: 4),
                  Text(
                    '${u.description} · пройдено ${u.passedModules} из '
                    '${u.modules.length}',
                    style: text.bodySmall,
                  ),
                  const SizedBox(height: 8),
                  for (final m in u.modules) _ModuleTile(module: m),
                ],
            ],
          ),
        ),
      ),
    );
  }
}

class _ModuleTile extends StatelessWidget {
  const _ModuleTile({required this.module});

  final ModuleSummary module;

  @override
  Widget build(BuildContext context) {
    final m = module;
    final scheme = Theme.of(context).colorScheme;
    final (icon, status) = switch (m.status) {
      ModuleStatus.passed => (Icons.check_circle, 'Тест пройден'),
      ModuleStatus.notStarted => (Icons.play_circle_outline, 'Доступен'),
      ModuleStatus.locked => (Icons.lock_outline, 'Закрыт'),
    };
    return Card(
      child: ListTile(
        key: Key('module-${m.id}'),
        leading: CircleAvatar(child: Text('${m.order}')),
        title: Text(
          m.title,
          style: m.locked ? TextStyle(color: scheme.onSurfaceVariant) : null,
        ),
        subtitle: Text('$status · ${m.minutes} мин'),
        trailing: Icon(
          icon,
          semanticLabel: status,
          color: m.passed ? scheme.primary : scheme.onSurfaceVariant,
        ),
        onTap: () => context.push('/learning/${m.id}'),
      ),
    );
  }
}
