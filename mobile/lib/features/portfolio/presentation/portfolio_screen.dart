import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/widgets/disclaimer_banner.dart';
import '../../../core/widgets/error_view.dart';
import '../../../core/widgets/loading_view.dart';
import '../data/portfolio_repository.dart';

/// Учебный портфель. Без сети показываются последние полученные данные только для чтения.
class PortfolioScreen extends ConsumerWidget {
  const PortfolioScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final portfolio = ref.watch(portfolioProvider);
    final text = Theme.of(context).textTheme;
    final p = portfolio.value;
    final offline = portfolio.hasError && p != null;

    return Scaffold(
      appBar: AppBar(title: const Text('Портфель')),
      body: p == null
          ? (portfolio.hasError
                ? ErrorView(
                    error: portfolio.error!,
                    onRetry: () => ref.invalidate(portfolioProvider),
                  )
                : const LoadingView())
          : RefreshIndicator(
              onRefresh: () async {
                ref.invalidate(portfolioProvider);
                try {
                  await ref.read(portfolioProvider.future);
                } on Object {
                  // показывается плашка «Нет связи»
                }
              },
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  if (offline) ...[
                    MaterialBanner(
                      key: const Key('offline-banner'),
                      content: Text(
                        '${errorMessage(portfolio.error!)}. '
                        'Показаны последние полученные данные.',
                      ),
                      actions: [
                        TextButton(
                          onPressed: () => ref.invalidate(portfolioProvider),
                          child: const Text('Повторить'),
                        ),
                      ],
                    ),
                    const SizedBox(height: 12),
                  ],
                  DisclaimerBanner(p.disclaimer),
                  const SizedBox(height: 16),
                  Text(p.title, style: text.titleLarge),
                  const SizedBox(height: 8),
                  Text('Сумма виртуальных взносов', style: text.labelLarge),
                  Text(
                    p.totalContributed.format(),
                    key: const Key('portfolio-total'),
                    style: text.headlineMedium,
                  ),
                  Text('Операций: ${p.transactionCount}'),
                  const SizedBox(height: 24),
                  FilledButton.icon(
                    key: const Key('open-contribute'),
                    onPressed: offline
                        ? null
                        : () => context.push('/portfolio/contribute'),
                    icon: const Icon(Icons.add),
                    label: const Text('Добавить виртуальный взнос'),
                  ),
                  const SizedBox(height: 8),
                  OutlinedButton.icon(
                    onPressed: () => context.push('/portfolio/history'),
                    icon: const Icon(Icons.history),
                    label: const Text('История операций'),
                  ),
                ],
              ),
            ),
    );
  }
}
