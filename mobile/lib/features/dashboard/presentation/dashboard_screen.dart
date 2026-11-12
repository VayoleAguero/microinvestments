import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/money/money.dart';
import '../../../core/widgets/async_section.dart';
import '../../../core/widgets/disclaimer_banner.dart';
import '../../goals/data/goals_repository.dart';
import '../../learning/data/learning_repository.dart';
import '../../portfolio/data/portfolio_repository.dart';
import '../../streak/data/streak_repository.dart';
import '../../streak/presentation/streak_card.dart';

/// Главный экран: сумма виртуальных взносов и расчётный сценарий показываются раздельно.
class DashboardScreen extends ConsumerWidget {
  const DashboardScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final portfolio = ref.watch(portfolioProvider);
    final goals = ref.watch(goalsProvider);
    final progress = ref.watch(progressProvider);
    final text = Theme.of(context).textTheme;

    Future<void> refresh() async {
      ref
        ..invalidate(portfolioProvider)
        ..invalidate(goalsProvider)
        ..invalidate(progressProvider)
        ..invalidate(streakProvider);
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
          padding: const EdgeInsets.all(16),
          children: [
            _Card(
              title: 'Виртуальные средства',
              icon: Icons.account_balance_wallet_outlined,
              child: AsyncSection(
                compact: true,
                value: portfolio,
                onRetry: () => ref.invalidate(portfolioProvider),
                data: (p) => Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text('Внесено виртуально', style: text.labelLarge),
                    Text(
                      p.totalContributed.format(),
                      key: const Key('total-contributed'),
                      style: text.headlineSmall,
                    ),
                    Text('Операций: ${p.transactionCount}'),
                    const SizedBox(height: 12),
                    Wrap(
                      spacing: 8,
                      children: [
                        FilledButton.tonal(
                          onPressed: () =>
                              context.push('/portfolio/contribute'),
                          child: const Text('Добавить взнос'),
                        ),
                        TextButton(
                          onPressed: () => context.push('/portfolio/history'),
                          child: const Text('История'),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            ),
            _Card(
              title: 'Цели',
              icon: Icons.flag_outlined,
              child: AsyncSection(
                compact: true,
                value: goals,
                onRetry: () => ref.invalidate(goalsProvider),
                data: (list) => _GoalsPreview(
                  goals: list,
                  contributed: portfolio.value?.totalContributed,
                ),
              ),
            ),
            _Card(
              title: 'Расчётный сценарий',
              icon: Icons.calculate_outlined,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    'Посмотрите, как могут расти накопления при регулярных '
                    'взносах и условной ставке.',
                  ),
                  const SizedBox(height: 8),
                  Text(Disclaimers.projection, style: text.bodySmall),
                  const SizedBox(height: 12),
                  FilledButton.tonal(
                    onPressed: () => context.push('/projection'),
                    child: const Text('Рассчитать сценарий'),
                  ),
                ],
              ),
            ),
            const StreakCard(),
            _Card(
              title: 'Обучение',
              icon: Icons.school_outlined,
              child: AsyncSection(
                compact: true,
                value: progress,
                onRetry: () => ref.invalidate(progressProvider),
                data: (p) => Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Пройдено уроков: ${p.passed} из ${p.total} '
                      '(${p.percent} %)',
                      key: const Key('learning-progress'),
                    ),
                    const SizedBox(height: 8),
                    LinearProgressIndicator(value: p.percent / 100),
                    const SizedBox(height: 12),
                    Wrap(
                      spacing: 8,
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
              ),
            ),
            const SizedBox(height: 8),
            const DisclaimerBanner(Disclaimers.virtualMoney),
          ],
        ),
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
    if (goals.isEmpty) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'Целей пока нет. Поставьте первую — например, на обучение.',
          ),
          const SizedBox(height: 12),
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
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(g.title),
            subtitle: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Цель ${g.targetAmount.format()} · '
                  '${g.contributionAmount.format()} в месяц',
                ),
                if (contributed != null) ...[
                  const SizedBox(height: 4),
                  LinearProgressIndicator(
                    value: contributed!.percentOf(g.targetAmount) / 100,
                  ),
                ],
              ],
            ),
            onTap: () => context.push('/goals/${g.id}'),
          ),
        TextButton(
          onPressed: () => context.push('/goals'),
          child: const Text('Все цели'),
        ),
      ],
    );
  }
}

class _Card extends StatelessWidget {
  const _Card({required this.title, required this.icon, required this.child});

  final String title;
  final IconData icon;
  final Widget child;

  @override
  Widget build(BuildContext context) => Card(
    margin: const EdgeInsets.only(bottom: 12),
    child: Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(icon, color: Theme.of(context).colorScheme.primary),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  title,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
            ],
          ),
          const SizedBox(height: 12),
          child,
        ],
      ),
    ),
  );
}
