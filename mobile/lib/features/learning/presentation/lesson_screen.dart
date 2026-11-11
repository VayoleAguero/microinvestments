import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/widgets/async_section.dart';
import '../application/quiz_controller.dart';
import '../data/learning_repository.dart';

class LessonScreen extends ConsumerWidget {
  const LessonScreen({super.key, required this.id});

  final String id;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final module = ref.watch(moduleProvider(id));
    return Scaffold(
      appBar: AppBar(title: Text(module.value?.title ?? 'Урок')),
      body: AsyncSection(
        value: module,
        onRetry: () => ref.invalidate(moduleProvider(id)),
        data: (m) => ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Text(m.title, style: Theme.of(context).textTheme.headlineSmall),
            const SizedBox(height: 16),
            SelectableText(
              m.body,
              style: Theme.of(context).textTheme.bodyLarge,
            ),
            const SizedBox(height: 24),
            if (m.passed)
              const ListTile(
                contentPadding: EdgeInsets.zero,
                leading: Icon(Icons.check_circle_outline),
                title: Text('Тест этого урока уже пройден'),
              ),
            FilledButton(
              key: const Key('start-quiz'),
              onPressed: () {
                ref.read(quizProvider(id).notifier).restart();
                context.push('/learning/$id/quiz');
              },
              child: Text(m.passed ? 'Пройти тест ещё раз' : 'Пройти тест'),
            ),
          ],
        ),
      ),
    );
  }
}
