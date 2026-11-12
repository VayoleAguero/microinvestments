import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../application/quiz_controller.dart';
import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/celebration.dart';
import '../../../core/widgets/progress_ring.dart';
import '../../../core/widgets/streak_widgets.dart';
import '../../streak/data/streak_repository.dart' show daysLabel;
import '../data/learning_repository.dart';

/// Результат попытки и разбор: по каждому вопросу ваш ответ, правильный и пояснение.
/// Правильные ответы клиент узнаёт только из ответа сервера на уже отправленную попытку.
class QuizResultScreen extends ConsumerWidget {
  const QuizResultScreen({super.key, required this.id});

  final String id;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final result = ref.watch(quizProvider(id)).result;
    final text = Theme.of(context).textTheme;
    final questions = {
      for (final q
          in ref.watch(moduleProvider(id)).value?.questions ??
              const <QuizQuestion>[])
        q.id: q,
    };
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
        padding: const EdgeInsets.all(Space.xl),
        children: [
          Center(
            child: result.passed
                ? Celebration(child: _ScoreRing(result: result))
                : Padding(
                    padding: const EdgeInsets.all(Space.l),
                    child: _ScoreRing(result: result),
                  ),
          ),
          const SizedBox(height: Space.l),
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
          if (result.streak case final s? when s.current > 0) ...[
            const SizedBox(height: 12),
            Row(
              key: const Key('quiz-streak'),
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                StreakBadge(days: s.current),
                const SizedBox(width: Space.s),
                Flexible(
                  child: Text(
                    s.extendedToday
                        ? 'Серия: ${daysLabel(s.current)} подряд'
                        : 'Серия: ${daysLabel(s.current)}, сегодня уже засчитано',
                    style: text.titleMedium,
                  ),
                ),
              ],
            ),
          ],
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
            const SizedBox(height: Space.s),
            for (final a in result.newAchievements)
              AppCard(
                key: Key('new-achievement-${a.code}'),
                color: Theme.of(context).colorScheme.primaryContainer,
                borderColor: Theme.of(context).colorScheme.primaryContainer,
                child: Row(
                  children: [
                    Icon(
                      Icons.emoji_events_rounded,
                      size: 36,
                      color: Theme.of(context).colorScheme.primary,
                    ),
                    const SizedBox(width: Space.m),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(a.title, style: text.titleMedium),
                          Text(a.description, style: text.bodyMedium),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
          ],
          if (result.results.isNotEmpty) ...[
            const SizedBox(height: 24),
            Text('Разбор ответов', style: text.titleMedium),
            const SizedBox(height: 8),
            for (final (i, r) in result.results.indexed)
              _Review(index: i, result: r, question: questions[r.questionId]),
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

class _Review extends StatelessWidget {
  const _Review({
    required this.index,
    required this.result,
    required this.question,
  });

  final int index;
  final QuestionResult result;
  final QuizQuestion? question;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final q = question;
    final ok = result.correct;
    return Card(
      key: Key('review-${result.questionId}'),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(
                  ok ? Icons.check_circle : Icons.cancel_outlined,
                  color: ok ? scheme.primary : scheme.error,
                  semanticLabel: ok ? 'Верно' : 'Неверно',
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    '${index + 1}. ${q?.prompt ?? 'Вопрос'}',
                    style: text.titleSmall,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            if (q != null) ...[
              Text('Ваш ответ: ${q.labelOf(result.selectedOptionId)}'),
              if (!ok)
                Text(
                  'Верный ответ: ${q.labelOf(result.correctOptionId)}',
                  style: TextStyle(color: scheme.primary),
                ),
            ],
            if (result.explanation.isNotEmpty) ...[
              const SizedBox(height: 8),
              Text(result.explanation, style: text.bodyMedium),
            ],
          ],
        ),
      ),
    );
  }
}

/// Счёт крупно: кольцо доли верных ответов, внутри «N/M».
class _ScoreRing extends StatelessWidget {
  const _ScoreRing({required this.result});

  final AttemptResult result;

  @override
  Widget build(BuildContext context) => ProgressRing(
    value: result.total == 0 ? 0 : result.score / result.total,
    size: 112,
    stroke: 10,
    semanticsLabel: 'Верных ответов',
    center: Text(
      '${result.score}/${result.total}',
      style: Theme.of(context).textTheme.headlineSmall,
    ),
  );
}
