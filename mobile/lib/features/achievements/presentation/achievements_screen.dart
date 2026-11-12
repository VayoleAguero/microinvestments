import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../../../core/theme/tokens.dart';
import '../../../core/widgets/async_section.dart';
import '../data/achievements_repository.dart';

/// Достижения за обучение: полученные и ещё закрытые. Никаких денежных наград.
class AchievementsScreen extends ConsumerWidget {
  const AchievementsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final value = ref.watch(achievementsProvider);
    final date = DateFormat('d MMMM y', 'ru');
    return Scaffold(
      appBar: AppBar(title: const Text('Достижения')),
      body: AsyncSection(
        value: value,
        onRetry: () => ref.invalidate(achievementsProvider),
        data: (list) {
          if (list.isEmpty) {
            return const Center(
              key: Key('achievements-empty'),
              child: Padding(
                padding: EdgeInsets.all(24),
                child: Text(
                  'Достижений пока нет. Проходите уроки — награды даются '
                  'только за обучение.',
                  textAlign: TextAlign.center,
                ),
              ),
            );
          }
          final unlocked = list.where((a) => a.unlocked).length;
          return LayoutBuilder(
            builder: (context, box) {
              final columns = box.maxWidth >= 600 ? 3 : 2;
              return CustomScrollView(
                slivers: [
                  SliverPadding(
                    padding: const EdgeInsets.fromLTRB(
                      Space.screen,
                      Space.xs,
                      Space.screen,
                      Space.m,
                    ),
                    sliver: SliverToBoxAdapter(
                      child: Text(
                        'Получено $unlocked из ${list.length}',
                        key: const Key('achievements-count'),
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                    ),
                  ),
                  SliverPadding(
                    padding: const EdgeInsets.fromLTRB(
                      Space.screen,
                      0,
                      Space.screen,
                      Space.xl,
                    ),
                    sliver: SliverGrid.builder(
                      itemCount: list.length,
                      gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                        crossAxisCount: columns,
                        mainAxisSpacing: Space.m,
                        crossAxisSpacing: Space.m,
                        // Высота растёт с масштабом текста, чтобы описание не обрезалось.
                        mainAxisExtent:
                            MediaQuery.textScalerOf(context).scale(1) * 190,
                      ),
                      itemBuilder: (context, i) =>
                          _Badge(achievement: list[i], date: date),
                    ),
                  ),
                ],
              );
            },
          );
        },
      ),
    );
  }
}

/// Значок достижения: полученный — цветной кубок и дата, закрытый — монохромный замок
/// и условие получения.
class _Badge extends StatelessWidget {
  const _Badge({required this.achievement, required this.date});

  final Achievement achievement;
  final DateFormat date;

  @override
  Widget build(BuildContext context) {
    final a = achievement;
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Container(
      key: Key('achievement-${a.code}'),
      padding: const EdgeInsets.all(Space.m),
      decoration: BoxDecoration(
        color: a.unlocked ? scheme.primaryContainer : scheme.surfaceContainer,
        borderRadius: BorderRadius.circular(Radii.card),
        border: Border.all(
          color: a.unlocked ? scheme.primaryContainer : scheme.outlineVariant,
        ),
      ),
      child: Column(
        children: [
          Container(
            width: 52,
            height: 52,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              color: a.unlocked ? scheme.primary : scheme.surfaceContainerHigh,
            ),
            child: Icon(
              a.unlocked ? Icons.emoji_events : Icons.lock_outline,
              color: a.unlocked ? scheme.onPrimary : scheme.outline,
              semanticLabel: a.unlocked ? 'Получено' : 'Закрыто',
            ),
          ),
          const SizedBox(height: Space.s),
          Text(
            a.title,
            textAlign: TextAlign.center,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: text.titleSmall,
          ),
          const SizedBox(height: Space.xs),
          Expanded(
            child: Text(
              a.unlocked && a.earnedAt != null
                  ? 'Получено ${date.format(a.earnedAt!.toLocal())}'
                  : a.description,
              textAlign: TextAlign.center,
              overflow: TextOverflow.fade,
              style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
            ),
          ),
        ],
      ),
    );
  }
}
