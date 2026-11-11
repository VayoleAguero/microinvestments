import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/widgets/async_section.dart';
import '../application/quiz_controller.dart';
import '../data/learning_repository.dart';

/// Тест: ответы на все вопросы обязательны; после отправки — экран результата.
class QuizScreen extends ConsumerWidget {
  const QuizScreen({super.key, required this.id});

  final String id;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final module = ref.watch(moduleProvider(id));
    final quiz = ref.watch(quizProvider(id));
    final c = ref.read(quizProvider(id).notifier);

    ref.listen(quizProvider(id), (prev, next) {
      if (prev?.result == null && next.result != null) {
        context.pushReplacement('/learning/$id/result');
      }
    });

    return Scaffold(
      appBar: AppBar(title: const Text('Тест')),
      body: AsyncSection(
        value: module,
        onRetry: () => ref.invalidate(moduleProvider(id)),
        data: (m) {
          final complete = quiz.answers.length == m.questions.length;
          return ListView(
            padding: const EdgeInsets.all(16),
            children: [
              Text(m.title, style: Theme.of(context).textTheme.titleLarge),
              const SizedBox(height: 8),
              Text('Отвечено ${quiz.answers.length} из ${m.questions.length}'),
              for (final (i, q) in m.questions.indexed)
                Card(
                  margin: const EdgeInsets.only(top: 16),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    child: RadioGroup<String>(
                      groupValue: quiz.answers[q.id],
                      onChanged: (v) {
                        if (v != null) c.select(q.id, v);
                      },
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Padding(
                            padding: const EdgeInsets.symmetric(horizontal: 16),
                            child: Text(
                              '${i + 1}. ${q.prompt}',
                              style: Theme.of(context).textTheme.titleMedium,
                            ),
                          ),
                          for (final o in q.options)
                            RadioListTile<String>(
                              key: Key('option-${o.id}'),
                              value: o.id,
                              enabled: !quiz.submitting,
                              title: Text(o.label),
                            ),
                        ],
                      ),
                    ),
                  ),
                ),
              if (quiz.error != null) ...[
                const SizedBox(height: 16),
                Text(
                  quiz.error!.userMessage,
                  key: const Key('quiz-error'),
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ],
              const SizedBox(height: 24),
              FilledButton(
                key: const Key('submit-quiz'),
                onPressed: complete && !quiz.submitting ? c.submit : null,
                child: quiz.submitting
                    ? const SizedBox.square(
                        dimension: 20,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : Text(
                        complete
                            ? (quiz.error != null
                                  ? 'Повторить отправку'
                                  : 'Отправить ответы')
                            : 'Ответьте на все вопросы',
                      ),
              ),
            ],
          );
        },
      ),
    );
  }
}
