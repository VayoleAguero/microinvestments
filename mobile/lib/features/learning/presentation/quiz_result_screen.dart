import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../application/quiz_controller.dart';

/// Результат попытки. Правильные ответы не показываются (их не знает и клиент).
class QuizResultScreen extends ConsumerWidget {
  const QuizResultScreen({super.key, required this.id});

  final String id;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final result = ref.watch(quizProvider(id)).result;
    final text = Theme.of(context).textTheme;
    if (result == null) {
      return Scaffold(
        appBar: AppBar(title: const Text('Результат')),
        body: Center(
          child: TextButton(
            onPressed: () => context.go('/learning'),
            child: const Text('К урокам'),
          ),
        ),
      );
    }
    return Scaffold(
      appBar: AppBar(title: const Text('Результат теста')),
      body: ListView(
        padding: const EdgeInsets.all(24),
        children: [
          Icon(
            result.passed ? Icons.school : Icons.menu_book_outlined,
            size: 64,
            color: Theme.of(context).colorScheme.primary,
          ),
          const SizedBox(height: 16),
          Text(
            result.passed ? 'Тест пройден' : 'Тест пока не пройден',
            key: const Key('quiz-verdict'),
            style: text.headlineSmall,
            textAlign: TextAlign.center,
          ),
          const SizedBox(height: 8),
          Text(
            'Верных ответов: ${result.score} из ${result.total}',
            key: const Key('quiz-score'),
            textAlign: TextAlign.center,
          ),
          if (!result.passed) ...[
            const SizedBox(height: 8),
            const Text(
              'Для прохождения нужно не менее 60 % верных ответов. '
              'Перечитайте урок и попробуйте ещё раз.',
              textAlign: TextAlign.center,
            ),
          ],
          if (result.newAchievements.isNotEmpty) ...[
            const SizedBox(height: 24),
            Text('Новые достижения', style: text.titleMedium),
            for (final a in result.newAchievements)
              ListTile(
                key: Key('new-achievement-${a.code}'),
                leading: const Icon(Icons.emoji_events_outlined),
                title: Text(a.title),
                subtitle: Text(a.description),
              ),
          ],
          const SizedBox(height: 24),
          if (!result.passed)
            FilledButton(
              onPressed: () {
                ref.read(quizProvider(id).notifier).restart();
                context.pushReplacement('/learning/$id');
              },
              child: const Text('Перечитать урок'),
            ),
          if (result.newAchievements.isNotEmpty)
            OutlinedButton(
              onPressed: () => context.push('/achievements'),
              child: const Text('Все достижения'),
            ),
          TextButton(
            key: const Key('back-to-lessons'),
            onPressed: () => context.go('/learning'),
            child: const Text('К урокам'),
          ),
        ],
      ),
    );
  }
}
