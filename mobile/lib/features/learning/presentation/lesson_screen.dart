import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/theme/app_colors.dart';
import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/async_section.dart';
import '../../../core/widgets/progress_ring.dart';
import '../application/quiz_controller.dart';
import '../data/learning_repository.dart';

/// Урок: вводный текст и карточки по одной (свайп или «Далее»), затем тест.
/// Заблокированный урок можно прочитать, но тест откроется после предыдущего урока.
class LessonScreen extends ConsumerStatefulWidget {
  const LessonScreen({super.key, required this.id});

  final String id;

  @override
  ConsumerState<LessonScreen> createState() => _LessonScreenState();
}

class _LessonScreenState extends ConsumerState<LessonScreen> {
  final _pages = PageController();
  int _page = 0;

  @override
  void dispose() {
    _pages.dispose();
    super.dispose();
  }

  void _go(int page) => MediaQuery.of(context).disableAnimations
      ? _pages.jumpToPage(page)
      : _pages.animateToPage(
          page,
          duration: Motion.medium,
          curve: Motion.curve,
        );

  @override
  Widget build(BuildContext context) {
    final module = ref.watch(moduleProvider(widget.id));
    return Scaffold(
      appBar: AppBar(title: Text(module.value?.title ?? 'Урок')),
      body: AsyncSection(
        value: module,
        onRetry: () => ref.invalidate(moduleProvider(widget.id)),
        data: (m) {
          // Страница 0 — вводный текст, далее карточки, последняя — переход к тесту.
          final pages = <Widget>[
            _IntroPage(module: m),
            for (final c in m.cards) _CardPage(card: c),
            _QuizPage(module: m),
          ];
          final last = pages.length - 1;
          return Column(
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(
                  Space.screen,
                  Space.s,
                  Space.screen,
                  0,
                ),
                child: SegmentedProgress(
                  key: const Key('lesson-progress'),
                  total: pages.length,
                  current: _page + 1,
                ),
              ),
              Expanded(
                child: PageView(
                  key: const Key('lesson-pages'),
                  controller: _pages,
                  onPageChanged: (p) => setState(() => _page = p),
                  children: pages,
                ),
              ),
              SafeArea(
                top: false,
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
                  child: Row(
                    children: [
                      if (_page > 0)
                        TextButton(
                          key: const Key('lesson-back'),
                          onPressed: () => _go(_page - 1),
                          child: const Text('Назад'),
                        ),
                      const Spacer(),
                      Text('${_page + 1} / ${pages.length}'),
                      const Spacer(),
                      if (_page < last)
                        FilledButton(
                          key: const Key('lesson-next'),
                          onPressed: () => _go(_page + 1),
                          child: const Text('Далее'),
                        ),
                    ],
                  ),
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _Scrollable extends StatelessWidget {
  const _Scrollable({required this.children});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) =>
      ListView(padding: const EdgeInsets.all(Space.screen), children: children);
}

class _IntroPage extends StatelessWidget {
  const _IntroPage({required this.module});
  final ModuleDetail module;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return _Scrollable(
      children: [
        Text(module.title, style: text.headlineSmall),
        const SizedBox(height: 4),
        Text(
          '${module.minutes} мин · ${module.cards.length} карточек · '
          '${module.questions.length} вопросов',
          style: text.bodySmall,
        ),
        const SizedBox(height: 16),
        Text(module.body, style: text.bodyLarge),
      ],
    );
  }
}

/// Иконка и подпись вида карточки.
(IconData, String) cardKindStyle(CardKind kind) => switch (kind) {
  CardKind.text => (Icons.article_rounded, 'Главное'),
  CardKind.example => (Icons.calculate_rounded, 'Пример'),
  CardKind.tip => (Icons.lightbulb_rounded, 'Совет'),
  CardKind.term => (Icons.menu_book_rounded, 'Термин'),
  CardKind.warning => (Icons.warning_amber_rounded, 'Осторожно'),
};

class _CardPage extends StatelessWidget {
  const _CardPage({required this.card});
  final LessonCard card;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final (icon, label) = cardKindStyle(card.kind);
    final app = AppColors.of(context);
    final (bg, fg, accent) = switch (card.kind) {
      CardKind.text => (app.cardText, scheme.onSurface, scheme.primary),
      CardKind.example => (app.cardExample, scheme.onSurface, scheme.secondary),
      CardKind.tip => (app.cardTip, scheme.onSurface, scheme.primary),
      CardKind.term => (app.cardTerm, scheme.onSurface, scheme.primary),
      CardKind.warning => (
        app.cardWarning,
        app.onCardWarning,
        app.onCardWarning,
      ),
    };
    return _Scrollable(
      children: [
        AppCard(
          color: bg,
          padding: const EdgeInsets.all(Space.xl),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Icon(icon, color: accent),
                  const SizedBox(width: Space.s),
                  Text(label, style: text.labelLarge?.copyWith(color: accent)),
                ],
              ),
              const SizedBox(height: 12),
              Text(
                card.title,
                style: text.titleLarge?.copyWith(
                  color: card.kind == CardKind.term ? accent : fg,
                  fontWeight: FontWeight.w800,
                ),
              ),
              const SizedBox(height: 12),
              Text(card.body, style: text.bodyLarge?.copyWith(color: fg)),
            ],
          ),
        ),
      ],
    );
  }
}

class _QuizPage extends ConsumerWidget {
  const _QuizPage({required this.module});
  final ModuleDetail module;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final m = module;
    final text = Theme.of(context).textTheme;
    final previous = ref.watch(courseProvider).value?.previousOf(m.id);
    return _Scrollable(
      children: [
        Text('Проверьте себя', style: text.headlineSmall),
        const SizedBox(height: 8),
        Text(
          '${m.questions.length} вопросов. Для прохождения нужно не менее '
          '60 % верных ответов. После отправки вы увидите разбор.',
        ),
        const SizedBox(height: 24),
        if (m.passed)
          const ListTile(
            contentPadding: EdgeInsets.zero,
            leading: Icon(Icons.check_circle_outline),
            title: Text('Тест этого урока уже пройден'),
          ),
        if (m.locked)
          ListTile(
            key: const Key('lesson-locked'),
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.lock_outline),
            title: Text(
              previous == null
                  ? 'Сначала пройдите предыдущий урок'
                  : 'Сначала пройдите урок «${previous.title}»',
            ),
          )
        else
          FilledButton(
            key: const Key('start-quiz'),
            onPressed: () {
              ref.read(quizProvider(m.id).notifier).restart();
              context.push('/learning/${m.id}/quiz');
            },
            child: Text(m.passed ? 'Пройти тест ещё раз' : 'Пройти тест'),
          ),
      ],
    );
  }
}
