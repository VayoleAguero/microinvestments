import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/widgets/async_section.dart';
import '../data/learning_repository.dart';

class LearningListScreen extends ConsumerWidget {
  const LearningListScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final modules = ref.watch(modulesProvider);
    final progress = ref.watch(progressProvider).value;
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
        value: modules,
        onRetry: () => ref.invalidate(modulesProvider),
        data: (list) => RefreshIndicator(
          onRefresh: () async {
            ref.invalidate(progressProvider);
            ref.invalidate(modulesProvider);
            try {
              await ref.read(modulesProvider.future);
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
                const SizedBox(height: 16),
              ],
              if (list.isEmpty)
                const Text('Уроков пока нет.')
              else
                for (final m in list)
                  Card(
                    child: ListTile(
                      key: Key('module-${m.id}'),
                      leading: CircleAvatar(child: Text('${m.order}')),
                      title: Text(m.title),
                      subtitle: Text(m.passed ? 'Тест пройден' : 'Не начат'),
                      trailing: Icon(
                        m.passed
                            ? Icons.check_circle_outline
                            : Icons.chevron_right,
                      ),
                      onTap: () => context.push('/learning/${m.id}'),
                    ),
                  ),
            ],
          ),
        ),
      ),
    );
  }
}
