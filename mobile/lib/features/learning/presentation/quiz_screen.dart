import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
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
    final text = Theme.of(context).textTheme;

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
            padding: const EdgeInsets.all(Space.screen),
            children: [
              Text(m.title, style: text.titleLarge),
              const SizedBox(height: Space.s),
              Text('Отвечено ${quiz.answers.length} из ${m.questions.length}'),
              const SizedBox(height: Space.l),
              for (final (i, q) in m.questions.indexed)
                AppCard(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Text('${i + 1}. ${q.prompt}', style: text.titleMedium),
                      const SizedBox(height: Space.m),
                      for (final o in q.options)
                        _OptionCard(
                          key: Key('option-${o.id}'),
                          label: o.label,
                          selected: quiz.answers[q.id] == o.id,
                          onTap: quiz.submitting
                              ? null
                              : () => c.select(q.id, o.id),
                        ),
                    ],
                  ),
                ),
              if (quiz.error != null) ...[
                const SizedBox(height: Space.l),
                Text(
                  quiz.error!.userMessage,
                  key: const Key('quiz-error'),
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ],
              const SizedBox(height: Space.xl),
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

/// Вариант ответа — крупная карточка-кнопка; выбранный — обводка primary и отметка
/// (выбор виден не только цветом).
class _OptionCard extends StatelessWidget {
  const _OptionCard({
    super.key,
    required this.label,
    required this.selected,
    required this.onTap,
  });

  final String label;
  final bool selected;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final radius = BorderRadius.circular(Radii.field);
    return Padding(
      padding: const EdgeInsets.only(bottom: Space.s),
      child: Semantics(
        inMutuallyExclusiveGroup: true,
        checked: selected,
        button: true,
        enabled: onTap != null,
        label: label,
        excludeSemantics: true,
        child: Material(
          color: selected ? scheme.primaryContainer : scheme.surfaceContainer,
          shape: RoundedRectangleBorder(
            borderRadius: radius,
            side: BorderSide(
              color: selected ? scheme.primary : scheme.outlineVariant,
              width: selected ? 2 : 1,
            ),
          ),
          child: InkWell(
            borderRadius: radius,
            onTap: onTap,
            child: ConstrainedBox(
              constraints: const BoxConstraints(minHeight: 56),
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: Space.l,
                  vertical: Space.m,
                ),
                child: Row(
                  children: [
                    Icon(
                      selected
                          ? Icons.radio_button_checked_rounded
                          : Icons.radio_button_unchecked_rounded,
                      color: selected ? scheme.primary : scheme.outline,
                    ),
                    const SizedBox(width: Space.m),
                    Expanded(
                      child: Text(
                        label,
                        style: Theme.of(context).textTheme.bodyLarge,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
