import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/network/api_error.dart';
import '../../../core/theme/app_colors.dart';
import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/async_section.dart';
import '../../../core/widgets/disclaimer_banner.dart';
import '../../goals/data/goals_repository.dart';
import '../../learning/data/learning_repository.dart';
import '../../portfolio/data/portfolio_repository.dart';
import '../data/invest_repository.dart';
import 'allocation_bar.dart';

/// «Куда вложить» (E8): модельный план по сроку цели и профилю, подбор конкретных бумаг
/// Мосбиржи на текущие накопления, шаги покупки, рыночный контекст и источники.
class InvestScreen extends ConsumerWidget {
  const InvestScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final plan = ref.watch(investPlanProvider);
    final purchase = ref.watch(investPurchaseProvider);

    Future<void> refresh() async {
      ref
        ..invalidate(goalsProvider)
        ..invalidate(investPlanProvider)
        ..invalidate(investPurchaseProvider);
      try {
        await ref.read(investPlanProvider.future);
      } on Object {
        // ошибка покажется в секции
      }
    }

    return Scaffold(
      appBar: AppBar(title: const Text('Куда вложить')),
      body: RefreshIndicator(
        onRefresh: refresh,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(
            Space.screen,
            Space.xs,
            Space.screen,
            Space.xxl,
          ),
          children: [
            const _Controls(),
            const SizedBox(height: Space.m),
            AsyncSection(
              value: plan,
              onRetry: () => ref.invalidate(investPlanProvider),
              data: (p) => _PlanCard(plan: p),
            ),
            const SectionHeader(
              'Что купить на ваши накопления',
              subtitle: 'Живые цены Московской биржи',
            ),
            AsyncSection(
              value: purchase,
              onRetry: () => ref.invalidate(investPurchaseProvider),
              data: (p) => _PurchaseSection(purchase: p),
            ),
            if (plan.value case final p?) ...[
              const SectionHeader('Как купить самостоятельно'),
              _HowToBuy(plan: p),
              const SectionHeader('Рынок сейчас'),
              _MarketCard(plan: p),
              const SizedBox(height: Space.s),
              _LearnCard(slug: p.learnCourseSlug),
              const SizedBox(height: Space.s),
              DisclaimerBanner(p.disclaimer),
            ],
          ],
        ),
      ),
    );
  }
}

/// Выбор цели и риск-профиля.
class _Controls extends ConsumerWidget {
  const _Controls();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final goals = ref.watch(goalsProvider).value ?? const <Goal>[];
    final query = ref.watch(investQueryProvider).value;
    final notifier = ref.read(investSelectionProvider.notifier);
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (goals.isNotEmpty) ...[
          Text('Цель', style: text.labelLarge),
          const SizedBox(height: Space.s),
          Wrap(
            spacing: Space.s,
            runSpacing: Space.s,
            children: [
              for (final g in goals)
                ChoiceChip(
                  key: Key('invest-goal-${g.id}'),
                  label: Text(g.title),
                  selected: query?.goalId == g.id,
                  onSelected: (_) => notifier.setGoal(g.id),
                ),
              ChoiceChip(
                key: const Key('invest-goal-none'),
                label: const Text('Без цели, 3 года'),
                selected: query != null && query.goalId == null,
                onSelected: (_) => notifier.setGoal(null),
              ),
            ],
          ),
          const SizedBox(height: Space.l),
        ],
        Text('Риск-профиль', style: text.labelLarge),
        const SizedBox(height: Space.s),
        SegmentedButton<RiskProfile>(
          key: const Key('invest-risk'),
          showSelectedIcon: false,
          segments: [
            for (final r in RiskProfile.values)
              ButtonSegment(
                value: r,
                label: Text(r.label, overflow: TextOverflow.ellipsis),
              ),
          ],
          selected: {query?.risk ?? RiskProfile.balanced},
          onSelectionChanged: (s) =>
              notifier.setRisk(s.first, currentGoalId: query?.goalId),
        ),
        const SizedBox(height: Space.xs),
        Text(
          (query?.risk ?? RiskProfile.balanced).hint,
          style: text.bodySmall?.copyWith(
            color: Theme.of(context).colorScheme.onSurfaceVariant,
          ),
        ),
      ],
    );
  }
}

/// Модельный план: срок, ожидаемая ставка, доли и переход в расчёт.
class _PlanCard extends ConsumerWidget {
  const _PlanCard({required this.plan});

  final InvestmentPlan plan;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final savings = ref.watch(portfolioProvider).value?.totalContributed;
    final app = AppColors.of(context);
    final text = Theme.of(context).textTheme;
    final rate = plan.expectedRate.replaceFirst('.', ',');
    return Container(
      margin: const EdgeInsets.only(bottom: Space.m),
      decoration: BoxDecoration(
        gradient: app.brandGradient,
        borderRadius: BorderRadius.circular(Radii.card),
      ),
      padding: const EdgeInsets.all(Space.xl),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            plan.goalTitle == null
                ? 'План на ${plan.horizonLabel}'
                : 'План для цели «${plan.goalTitle}»',
            style: text.titleMedium?.copyWith(color: app.onBrand),
          ),
          const SizedBox(height: Space.xs),
          Text(
            'Срок: ${plan.horizonLabel} · профиль: ${plan.risk.label.toLowerCase()}',
            style: text.bodyMedium?.copyWith(color: app.onBrand),
          ),
          const SizedBox(height: Space.l),
          Text(
            'Ориентир доходности',
            style: text.labelLarge?.copyWith(color: app.onBrand),
          ),
          Text(
            '≈ $rate % годовых',
            key: const Key('invest-rate'),
            style: text.displaySmall?.copyWith(color: app.onBrand),
          ),
          const SizedBox(height: Space.l),
          Container(
            padding: const EdgeInsets.all(Space.l),
            decoration: BoxDecoration(
              color: Theme.of(context).colorScheme.surfaceContainer,
              borderRadius: BorderRadius.circular(Radii.field),
            ),
            child: AllocationBar(
              slices: [
                for (final a in plan.allocations)
                  AllocationSlice(
                    a.code,
                    a.title,
                    a.sharePercent,
                    amount: a.monthlyAmount == null
                        ? null
                        : '${a.monthlyAmount!.format()} в месяц',
                  ),
              ],
            ),
          ),
          const SizedBox(height: Space.m),
          Text(
            plan.horizonNote,
            style: text.bodyMedium?.copyWith(color: app.onBrand),
          ),
          const SizedBox(height: Space.l),
          FilledButton.icon(
            key: const Key('invest-project'),
            style: FilledButton.styleFrom(
              backgroundColor: app.onBrand,
              foregroundColor: app.brandEnd,
            ),
            icon: const Icon(Icons.show_chart_rounded),
            label: const Text('Рассчитать рост по этой ставке'),
            onPressed: () => context.push(
              Uri(
                path: '/projection',
                queryParameters: {
                  'rate': plan.expectedRate,
                  'goal': ?plan.goalId,
                  if (savings != null && !savings.isZero)
                    'initial': savings.value,
                },
              ).toString(),
            ),
          ),
        ],
      ),
    );
  }
}

/// Подбор бумаг: итог, распределение факта и список покупок по классам.
class _PurchaseSection extends StatelessWidget {
  const _PurchaseSection({required this.purchase});

  final PurchasePlan purchase;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    if (purchase.orders.isEmpty) {
      return AppCard(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            for (final n in purchase.notes) Text(n),
            const SizedBox(height: Space.m),
            FilledButton.icon(
              icon: const Icon(Icons.add_rounded),
              onPressed: () => context.push('/portfolio/contribute'),
              label: const Text('Добавить взнос'),
            ),
          ],
        ),
      );
    }
    final investedTotal = purchase.invested.kopecks;
    final byClass = <String, List<PurchaseOrder>>{};
    for (final o in purchase.orders) {
      byClass.putIfAbsent(o.classCode, () => []).add(o);
    }
    final fetched = purchase.fetchedAt?.toLocal();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                purchase.amountFromPortfolio
                    ? 'Ваши накопления'
                    : 'Сумма подбора',
                style: text.labelLarge,
              ),
              Text(
                purchase.amount.format(),
                key: const Key('invest-amount'),
                style: text.headlineSmall,
              ),
              const SizedBox(height: Space.xs),
              Text(
                'Бумаг в подборе: ${purchase.orders.length} · '
                'вложено ${purchase.invested.format()} · '
                'остаток ${purchase.cashLeft.format()}',
                style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
              ),
              const SizedBox(height: Space.l),
              AllocationBar(
                slices: [
                  for (final c in purchase.classes)
                    AllocationSlice(
                      c.code,
                      c.title,
                      investedTotal == BigInt.zero
                          ? 0
                          : (c.actual.kopecks *
                                    BigInt.from(100) ~/
                                    investedTotal)
                                .toInt(),
                      amount: c.actual.format(),
                    ),
                ],
              ),
            ],
          ),
        ),
        for (final entry in byClass.entries) ...[
          Padding(
            padding: const EdgeInsets.fromLTRB(
              Space.xs,
              Space.m,
              Space.xs,
              Space.s,
            ),
            child: Row(
              children: [
                Container(
                  width: 10,
                  height: 10,
                  decoration: BoxDecoration(
                    color: AssetColors.of(entry.key),
                    shape: BoxShape.circle,
                  ),
                ),
                const SizedBox(width: Space.s),
                Expanded(
                  child: Text(
                    entry.value.first.classTitle,
                    style: text.titleSmall,
                  ),
                ),
              ],
            ),
          ),
          for (final o in entry.value) _OrderTile(order: o),
        ],
        for (final n in purchase.notes)
          Padding(
            padding: const EdgeInsets.only(top: Space.s),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(
                  Icons.info_outline_rounded,
                  size: 18,
                  color: scheme.onSurfaceVariant,
                ),
                const SizedBox(width: Space.s),
                Expanded(child: Text(n, style: text.bodySmall)),
              ],
            ),
          ),
        const SizedBox(height: Space.s),
        Text(
          '${purchase.sourceName}'
          '${fetched == null ? '' : ' · данные на ${_hhmm(fetched)}'}'
          '${purchase.stale ? ' (последние доступные)' : ''}',
          key: const Key('invest-source'),
          style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
        ),
        const SizedBox(height: Space.s),
        DisclaimerBanner(purchase.disclaimer),
      ],
    );
  }

  static String _hhmm(DateTime t) {
    String two(int v) => v.toString().padLeft(2, '0');
    return '${two(t.day)}.${two(t.month)} ${two(t.hour)}:${two(t.minute)}';
  }
}

class _OrderTile extends StatelessWidget {
  const _OrderTile({required this.order});

  final PurchaseOrder order;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final o = order;
    final details = <String>[
      if (o.kind != 'deposit' && o.lotPrice != null)
        '${o.lots} ${_lots(o.lots)} × ${o.lotPrice!.format()}',
      if (o.lotSize > 1) 'в лоте ${o.lotSize} шт.',
      if (o.maturity != null) 'погашение ${_date(o.maturity!)}',
      if (o.yieldPercent != null)
        'доходность ${o.yieldPercent!.replaceFirst('.', ',')} %',
      if (o.sector != null) o.sector!,
    ];
    return AppCard(
      key: Key('order-${o.secid ?? o.kind}'),
      padding: const EdgeInsets.all(Space.l),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(o.name, style: text.titleSmall),
                    if (o.secid != null) ...[
                      const SizedBox(height: Space.xs),
                      _Ticker(o.secid!),
                    ],
                  ],
                ),
              ),
              const SizedBox(width: Space.s),
              Text(o.cost.format(), style: text.titleSmall),
            ],
          ),
          if (details.isNotEmpty) ...[
            const SizedBox(height: Space.s),
            Text(
              details.join(' · '),
              style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
            ),
          ],
          const SizedBox(height: Space.s),
          Text(o.reason, style: text.bodySmall),
        ],
      ),
    );
  }

  static String _lots(int n) {
    final m10 = n % 10, m100 = n % 100;
    if (m10 == 1 && m100 != 11) return 'лот';
    if (m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14)) return 'лота';
    return 'лотов';
  }

  static String _date(String iso) {
    final p = iso.split('-');
    return p.length == 3 ? '${p[2]}.${p[1]}.${p[0]}' : iso;
  }
}

class _Ticker extends StatelessWidget {
  const _Ticker(this.secid);

  final String secid;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: scheme.primaryContainer,
        borderRadius: BorderRadius.circular(6),
      ),
      child: Text(
        secid,
        style: Theme.of(context).textTheme.labelSmall?.copyWith(
          color: scheme.onPrimaryContainer,
          fontWeight: FontWeight.w800,
          letterSpacing: 0.5,
        ),
      ),
    );
  }
}

/// Пошаговая инструкция покупки по классам плана.
class _HowToBuy extends StatelessWidget {
  const _HowToBuy({required this.plan});

  final InvestmentPlan plan;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (final (i, s) in plan.steps.indexed)
                Padding(
                  padding: const EdgeInsets.symmetric(vertical: Space.xs),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      CircleAvatar(
                        radius: 12,
                        child: Text('${i + 1}', style: text.labelSmall),
                      ),
                      const SizedBox(width: Space.m),
                      Expanded(child: Text(s)),
                    ],
                  ),
                ),
            ],
          ),
        ),
        for (final a in plan.allocations)
          AppCard(
            padding: EdgeInsets.zero,
            child: ExpansionTile(
              key: Key('howto-${a.code}'),
              shape: const Border(),
              collapsedShape: const Border(),
              leading: CircleAvatar(
                radius: 8,
                backgroundColor: AssetColors.of(a.code),
              ),
              title: Text(a.title, style: text.titleSmall),
              subtitle: Text('${a.sharePercent} % · ${a.rateRange}'),
              childrenPadding: const EdgeInsets.fromLTRB(
                Space.l,
                0,
                Space.l,
                Space.l,
              ),
              expandedCrossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(a.why),
                const SizedBox(height: Space.s),
                Text('Ликвидность: ${a.liquidity}', style: text.bodySmall),
                const SizedBox(height: Space.s),
                for (final s in a.howToBuy)
                  Padding(
                    padding: const EdgeInsets.symmetric(vertical: 2),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const Text('•  '),
                        Expanded(child: Text(s)),
                      ],
                    ),
                  ),
              ],
            ),
          ),
      ],
    );
  }
}

class _MarketCard extends StatelessWidget {
  const _MarketCard({required this.plan});

  final InvestmentPlan plan;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final app = AppColors.of(context);
    final p = plan.asOf.split('-');
    final asOf = p.length == 3 ? '${p[2]}.${p[1]}.${p[0]}' : plan.asOf;
    return AppCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(Icons.account_balance_rounded, color: scheme.primary),
              const SizedBox(width: Space.s),
              Expanded(
                child: Text(
                  'Ключевая ставка ${plan.keyRate.replaceFirst('.', ',')} %',
                  style: text.titleSmall,
                ),
              ),
            ],
          ),
          const SizedBox(height: Space.s),
          Text(plan.marketSummary),
          const SizedBox(height: Space.m),
          for (final w in plan.warnings)
            Container(
              margin: const EdgeInsets.only(bottom: Space.s),
              padding: const EdgeInsets.all(Space.m),
              decoration: BoxDecoration(
                color: app.cardWarning,
                borderRadius: BorderRadius.circular(Radii.field),
              ),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Icon(
                    Icons.warning_amber_rounded,
                    size: 18,
                    color: app.onCardWarning,
                  ),
                  const SizedBox(width: Space.s),
                  Expanded(
                    child: Text(
                      w,
                      style: text.bodySmall?.copyWith(color: app.onCardWarning),
                    ),
                  ),
                ],
              ),
            ),
          Text('Справочные данные на $asOf. Источники:', style: text.bodySmall),
          for (final s in plan.sources)
            Padding(
              padding: const EdgeInsets.only(top: 2),
              child: SelectableText(
                '${s.title} — ${s.url}',
                style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
              ),
            ),
        ],
      ),
    );
  }
}

/// Переход в курс «Практика инвестирования».
class _LearnCard extends ConsumerWidget {
  const _LearnCard({required this.slug});

  final String slug;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    Future<void> open() async {
      try {
        final courses = await ref.read(coursesProvider.future);
        final c = courses.where((c) => c.slug == slug).firstOrNull;
        if (c != null) ref.read(selectedCourseProvider.notifier).select(c.id);
      } on ApiError {
        // откроем список курсов как есть
      }
      if (context.mounted) context.go('/learning');
    }

    final text = Theme.of(context).textTheme;
    return AppCard(
      key: const Key('invest-learn'),
      onTap: open,
      child: Row(
        children: [
          Icon(
            Icons.school_rounded,
            color: Theme.of(context).colorScheme.primary,
          ),
          const SizedBox(width: Space.m),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('Разобраться в инструментах', style: text.titleSmall),
                Text(
                  'Курс «Практика инвестирования»: ИИС, ОФЗ, фонды, акции, налоги',
                  style: text.bodySmall,
                ),
              ],
            ),
          ),
          const Icon(Icons.chevron_right_rounded),
        ],
      ),
    );
  }
}
