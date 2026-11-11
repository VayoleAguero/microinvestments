import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/widgets/async_section.dart';
import '../data/goals_repository.dart';

class GoalsListScreen extends ConsumerWidget {
  const GoalsListScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final goals = ref.watch(goalsProvider);
    return Scaffold(
      appBar: AppBar(title: const Text('Цели')),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: () => context.push('/goals/new'),
        icon: const Icon(Icons.add),
        label: const Text('Новая цель'),
      ),
      body: AsyncSection(
        value: goals,
        onRetry: () => ref.invalidate(goalsProvider),
        data: (list) => list.isEmpty
            ? const Center(
                child: Padding(
                  padding: EdgeInsets.all(24),
                  child: Text(
                    'Целей пока нет.\nНажмите «Новая цель», чтобы начать планировать.',
                    textAlign: TextAlign.center,
                  ),
                ),
              )
            : RefreshIndicator(
                onRefresh: () => ref.refresh(goalsProvider.future),
                child: ListView.separated(
                  padding: const EdgeInsets.only(bottom: 96),
                  itemCount: list.length,
                  separatorBuilder: (_, _) => const Divider(height: 1),
                  itemBuilder: (_, i) {
                    final g = list[i];
                    return ListTile(
                      title: Text(g.title),
                      subtitle: Text(
                        '${g.targetAmount.format()} · '
                        '${g.contributionAmount.format()} в месяц · '
                        '${g.periodMonths} мес.',
                      ),
                      trailing: const Icon(Icons.chevron_right),
                      onTap: () => context.push('/goals/${g.id}'),
                    );
                  },
                ),
              ),
      ),
    );
  }
}
