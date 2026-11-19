import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/money/money.dart';
import '../../../core/theme/app_colors.dart';
import '../../../core/theme/tokens.dart';
import '../../../core/widgets/amount_text.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/async_section.dart';
import '../../../core/widgets/disclaimer_banner.dart';
import '../../../core/widgets/progress_ring.dart';
import '../../goals/data/goals_repository.dart';
import '../../invest/data/invest_repository.dart';
import '../../invest/presentation/allocation_bar.dart';
import '../../learning/data/learning_repository.dart';
import '../../portfolio/data/portfolio_repository.dart';

/// Главный экран: виртуальный баланс, продолжение курса, ближайшая цель, расчёт.
/// Сумма виртуальных взносов и расчётный сценарий показываются раздельно.
class DashboardScreen extends ConsumerWidget {
  const DashboardScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final portfolio = ref.watch(portfolioProvider);
    final goals = ref.watch(goalsProvider);
    final progress = ref.watch(progressProvider);
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;

    Future<void> refresh() async {
      ref
        ..invalidate(portfolioProvider)
        ..invalidate(goalsProvider)
        ..invalidate(progressProvider)
        ..invalidate(coursesProvider)
        ..invalidate(continueCourseProvider)
        ..invalidate(investPlanProvider);
      try {
        await ref.read(portfolioProvider.future);
      } on Object {
        // ошибка покажется в карточке с «Повторить»
      }
    }

    return Scaffold(
      appBar: AppBar(title: const Text('Главная')),
      body: RefreshIndicator(
        onRefresh: refresh,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(
            Space.screen,
            Space.xs,
            Space.screen,
            Space.xl,
          ),
          children: [
            Text('Здравствуйте!', style: text.headlineSmall),
            const SizedBox(height: Space.xs),
            Text(
              'Пусть накопления работают — учимся инвестировать без риска.',
              style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant),
            ),
            const SizedBox(height: Space.l),
            _PortfolioHero(
              child: AsyncSection(
                compact: true,
                value: portfolio,
                onRetry: () => ref.invalidate(portfolioProvider),
                data: (p) => _PortfolioBody(portfolio: p),
              ),
            ),
            const _InvestIdeasCard(),
            const _ContinueLearning(),
            AppCard(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const _CardTitle('Цели', Icons.flag_rounded),
                  AsyncSection(
                    compact: true,
                    value: goals,
                    onRetry: () => ref.invalidate(goalsProvider),
                    data: (list) => _GoalsPreview(
                      goals: list,
                      contributed: portfolio.value?.totalContributed,
                    ),
                  ),
                ],
              ),
            ),
            AppCard(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const _CardTitle(
                    'Расчётный сценарий',
                    Icons.insights_rounded,
                  ),
                  const Text(
                    'Посмотрите, как могут расти накопления при регулярных '
                    'взносах и условной ставке.',
                  ),
                  const SizedBox(height: Space.s),
                  Text(Disclaimers.projection, style: text.bodySmall),
                  const SizedBox(height: Space.m),
                  OutlinedButton.icon(
                    icon: const Icon(Icons.calculate_rounded),
                    onPressed: () => context.push('/projection'),
                    label: const Text('Рассчитать сценарий'),
                  ),
                ],
              ),
            ),
            if (progress.hasError)
              AsyncSection(
                compact: true,
                value: progress,
                onRetry: () => ref.invalidate(progressProvider),
                data: (_) => const SizedBox.shrink(),
              ),
            const SizedBox(height: Space.s),
            const DisclaimerBanner(Disclaimers.virtualMoney),
          ],
        ),
      ),
    );
  }
}

class _CardTitle extends StatelessWidget {
  const _CardTitle(this.title, this.icon);

  final String title;
  final IconData icon;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: Space.m),
    child: Row(
      children: [
        Icon(icon, color: Theme.of(context).colorScheme.primary),
        const SizedBox(width: Space.s),
        Expanded(
          child: Semantics(
            header: true,
            child: Text(title, style: Theme.of(context).textTheme.titleMedium),
          ),
        ),
      ],
    ),
  );
}

/// Крупная карточка накоплений: яркий градиент бренда, тёмный текст, бейдж «Учебный».
class _PortfolioHero extends StatelessWidget {
  const _PortfolioHero({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final app = AppColors.of(context);
    return Container(
      margin: const EdgeInsets.only(bottom: Space.m),
      padding: const EdgeInsets.all(Space.xl),
      decoration: BoxDecoration(
        gradient: app.brandGradient,
        borderRadius: BorderRadius.circular(Radii.card),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  'Мои накопления',
                  style: Theme.of(context).textTheme.titleMedium
                      ?.copyWith(color: app.onBrand),
                ),
              ),
              const EduBadge(),
            ],
          ),
          const SizedBox(height: Space.m),
          child,
        ],
      ),
    );
  }
}

class _PortfolioBody extends StatelessWidget {
  const _PortfolioBody({required this.portfolio});

  final Portfolio portfolio;

  @override
  Widget build(BuildContext context) {
    final app = AppColors.of(context);
    final text = Theme.of(context).textTheme;
    final on = app.onBrand;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('Внесено виртуально', style: text.labelLarge?.copyWith(color: on)),
        AmountText(
          portfolio.totalContributed,
          key: const Key('total-contributed'),
          semanticsPrefix: 'Внесено виртуально',
          style: text.displaySmall?.copyWith(color: on),
        ),
        Text(
          'Операций: ${portfolio.transactionCount}',
          style: text.bodyMedium?.copyWith(color: on),
        ),
        const SizedBox(height: Space.l),
        Wrap(
          spacing: Space.s,
          runSpacing: Space.s,
          children: [
            FilledButton.icon(
              style: FilledButton.styleFrom(
                backgroundColor: on,
                foregroundColor: app.brandEnd,
              ),
              icon: const Icon(Icons.add_rounded),
              onPressed: () => context.push('/portfolio/contribute'),
              label: const Text('Добавить взнос'),
            ),
            TextButton(
              style: TextButton.styleFrom(foregroundColor: on),
              onPressed: () => context.push('/portfolio'),
              child: const Text('Портфель'),
            ),
            TextButton(
              style: TextButton.styleFrom(foregroundColor: on),
              onPressed: () => context.push('/portfolio/history'),
              child: const Text('История'),
            ),
          ],
        ),
      ],
    );
  }
}

/// «Куда вложить накопления» (E8): доли модельного плана и переход к подбору бумаг.
class _InvestIdeasCard extends ConsumerWidget {
  const _InvestIdeasCard();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final plan = ref.watch(investPlanProvider);
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    return AppCard(
      key: const Key('invest-card'),
      onTap: () => context.push('/invest'),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const _CardTitle('Куда вложить накопления', Icons.pie_chart_rounded),
          AsyncSection(
            compact: true,
            value: plan,
            onRetry: () => ref.invalidate(investPlanProvider),
            data: (p) => Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  p.goalTitle == null
                      ? 'Учебный план на ${p.horizonLabel}'
                      : 'Для цели «${p.goalTitle}» · ${p.horizonLabel}',
                  style: text.bodyMedium?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
                ),
                const SizedBox(height: Space.xs),
                Text(
                  'Ориентир ≈ ${p.expectedRate.replaceFirst('.', ',')} % годовых '
                  '· профиль «${p.risk.label.toLowerCase()}»',
                  key: const Key('invest-card-rate'),
                  style: text.titleSmall,
                ),
                const SizedBox(height: Space.m),
                AllocationBar(
                  slices: [
                    for (final a in p.allocations)
                      AllocationSlice(a.code, a.title, a.sharePercent),
                  ],
                ),
              ],
            ),
          ),
          const SizedBox(height: Space.m),
          FilledButton.icon(
            key: const Key('invest-open'),
            icon: const Icon(Icons.auto_graph_rounded),
            onPressed: () => context.push('/invest'),
            label: const Text('Что купить на мои накопления'),
          ),
        ],
      ),
    );
  }
}

/// «Продолжить обучение»: следующий открытый урок и прогресс курса кольцом.
class _ContinueLearning extends ConsumerWidget {
  const _ContinueLearning();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final progress = ref.watch(progressProvider);
    final course = ref.watch(continueCourseProvider).value;
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final next = course?.next;
    // Открываем урок в контексте его курса: экран «Обучение» и подсказка
    // о блокировке покажут тот же курс.
    void open() {
      if (course != null && course.id.isNotEmpty) {
        ref.read(selectedCourseProvider.notifier).select(course.id);
      }
      next == null
          ? context.go('/learning')
          : context.push('/learning/${next.id}');
    }

    return AppCard(
      onTap: open,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const _CardTitle('Обучение', Icons.school_rounded),
          AsyncSection(
            compact: true,
            value: progress,
            onRetry: () => ref.invalidate(progressProvider),
            data: (p) => Row(
              children: [
                ProgressRing(
                  value: p.total == 0 ? 0 : p.passed / p.total,
                  semanticsLabel: 'Прогресс курса',
                  center: Text('${p.percent}%', style: text.labelLarge),
                ),
                const SizedBox(width: Space.l),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        next == null
                            ? (p.passed == p.total && p.total > 0
                                  ? 'Все курсы пройдены'
                                  : 'Продолжить обучение')
                            : 'Продолжить: ${next.title}',
                        key: const Key('continue-learning'),
                        style: text.titleMedium,
                      ),
                      const SizedBox(height: Space.xs),
                      Text(
                        'Пройдено уроков: ${p.passed} из ${p.total} '
                        '(${p.percent} %)',
                        key: const Key('learning-progress'),
                        style: text.bodyMedium?.copyWith(
                          color: scheme.onSurfaceVariant,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: Space.m),
          Wrap(
            spacing: Space.s,
            children: [
              FilledButton.tonal(
                onPressed: () => context.go('/learning'),
                child: const Text('К урокам'),
              ),
              TextButton(
                onPressed: () => context.push('/achievements'),
                child: const Text('Достижения'),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _GoalsPreview extends StatelessWidget {
  const _GoalsPreview({required this.goals, required this.contributed});

  final List<Goal> goals;
  final Money? contributed;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    if (goals.isEmpty) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'Целей пока нет. Поставьте первую — например, на обучение.',
          ),
          const SizedBox(height: Space.m),
          FilledButton.tonal(
            onPressed: () => context.push('/goals/new'),
            child: const Text('Новая цель'),
          ),
        ],
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final g in goals.take(3))
          InkWell(
            borderRadius: BorderRadius.circular(Radii.field),
            onTap: () => context.push('/goals/${g.id}'),
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: Space.s),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(g.title, style: text.titleSmall),
                  Text(
                    'Цель ${g.targetAmount.format()} · '
                    '${g.contributionAmount.format()} в месяц',
                    style: text.bodySmall,
                  ),
                  if (contributed != null) ...[
                    const SizedBox(height: Space.s),
                    ClipRRect(
                      borderRadius: BorderRadius.circular(Radii.chip),
                      child: LinearProgressIndicator(
                        minHeight: 8,
                        value: contributed!.percentOf(g.targetAmount) / 100,
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ),
        TextButton(
          onPressed: () => context.go('/goals'),
          child: const Text('Все цели'),
        ),
      ],
    );
  }
}
