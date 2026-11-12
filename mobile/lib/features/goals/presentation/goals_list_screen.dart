import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/async_section.dart';
import '../../portfolio/data/portfolio_repository.dart';
import '../data/goals_repository.dart';

/// Цели: карточки с прогрессом (доля виртуальных взносов от суммы цели) и сроком.
class GoalsListScreen extends ConsumerWidget {
  const GoalsListScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final goals = ref.watch(goalsProvider);
    final contributed = ref.watch(portfolioProvider).value?.totalContributed;
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    return Scaffold(
      appBar: AppBar(title: const Text('Цели')),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: () => context.push('/goals/new'),
        icon: const Icon(Icons.add_rounded),
        label: const Text('Новая цель'),
      ),
      body: AsyncSection(
        value: goals,
        onRetry: () => ref.invalidate(goalsProvider),
        data: (list) => list.isEmpty
            ? const Center(
                child: SingleChildScrollView(
                  padding: EdgeInsets.all(Space.xl),
                  child: EmptyState(
                    icon: Icons.flag_rounded,
                    title: 'Целей пока нет',
                    message:
                        'Нажмите «Новая цель», чтобы начать планировать — '
                        'например, накопить на обучение.',
                  ),
                ),
              )
            : RefreshIndicator(
                onRefresh: () => ref.refresh(goalsProvider.future),
                child: ListView(
                  padding: const EdgeInsets.fromLTRB(
                    Space.screen,
                    Space.xs,
                    Space.screen,
                    96,
                  ),
                  children: [
                    for (final g in list)
                      AppCard(
                        key: Key('goal-${g.id}'),
                        onTap: () => context.push('/goals/${g.id}'),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Expanded(
                                  child: Text(g.title, style: text.titleMedium),
                                ),
                                Icon(
                                  Icons.chevron_right_rounded,
                                  color: scheme.onSurfaceVariant,
                                ),
                              ],
                            ),
                            const SizedBox(height: Space.xs),
                            Text(
                              '${g.targetAmount.format()} · '
                              '${g.contributionAmount.format()} в месяц · '
                              '${g.periodMonths} мес.',
                              style: text.bodyMedium?.copyWith(
                                color: scheme.onSurfaceVariant,
                              ),
                            ),
                            if (contributed != null) ...[
                              const SizedBox(height: Space.m),
                              ClipRRect(
                                borderRadius: BorderRadius.circular(Radii.chip),
                                child: LinearProgressIndicator(
                                  minHeight: 8,
                                  value:
                                      contributed.percentOf(g.targetAmount) /
                                      100,
                                ),
                              ),
                              const SizedBox(height: Space.xs),
                              Text(
                                'Внесено виртуально: '
                                '${contributed.percentOf(g.targetAmount)} %',
                                style: text.bodySmall,
                              ),
                            ],
                          ],
                        ),
                      ),
                  ],
                ),
              ),
      ),
    );
  }
}
