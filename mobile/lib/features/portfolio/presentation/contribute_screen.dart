import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/money/money.dart';
import '../../../core/network/api_error.dart';
import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/disclaimer_banner.dart';
import '../../../core/widgets/money_field.dart';
import '../application/contribution_controller.dart';

final _min = Money.fromApi('0.01');
final _max = Money.fromApi('1000000.00');

/// Виртуальный взнос: подтверждение → отправка с Idempotency-Key → успех / неизвестный
/// исход (повтор тем же ключом) / ошибка. Неподтверждённый взнос не показывается как выполненный.
class ContributeScreen extends ConsumerStatefulWidget {
  const ContributeScreen({super.key});

  @override
  ConsumerState<ContributeScreen> createState() => _ContributeScreenState();
}

class _ContributeScreenState extends ConsumerState<ContributeScreen> {
  final _form = GlobalKey<FormState>();
  final _amount = TextEditingController();

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  Future<void> _askConfirm() async {
    if (!_form.currentState!.validate()) return;
    final amount = Money.tryParseInput(_amount.text)!;
    final c = ref.read(contributionProvider.notifier)..requestConfirm(amount);
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Подтвердите взнос'),
        content: Text('Добавить виртуальный взнос ${amount.format()}?'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Отмена'),
          ),
          FilledButton(
            key: const Key('confirm-contribution'),
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Подтвердить'),
          ),
        ],
      ),
    );
    if (ok ?? false) {
      await c.confirm();
    } else {
      c.cancelConfirm();
    }
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(contributionProvider);
    final c = ref.read(contributionProvider.notifier);
    return Scaffold(
      appBar: AppBar(title: const Text('Виртуальный взнос')),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.all(Space.screen),
          children: [
            const DisclaimerBanner(Disclaimers.virtualMoney),
            const SizedBox(height: 16),
            ...switch (state) {
              ContributionIdle() ||
              ContributionConfirming() => _formSection(null, false),
              ContributionFailed(:final error, key: null) => _formSection(
                error,
                false,
              ),
              ContributionPending(:final amount) => [
                _Status(
                  key: const Key('contribution-pending'),
                  icon: const SizedBox.square(
                    dimension: 32,
                    child: CircularProgressIndicator(),
                  ),
                  title: 'Отправляем взнос ${amount.format()}…',
                  text: 'Не закрывайте экран.',
                ),
                const SizedBox(height: 16),
                const FilledButton(
                  key: Key('contribution-submit'),
                  onPressed: null,
                  child: Text('Отправка…'),
                ),
              ],
              ContributionSucceeded(:final result) => [
                _Status(
                  key: const Key('contribution-success'),
                  icon: const Icon(Icons.check_circle_outline, size: 32),
                  title: 'Взнос ${result.transaction.amount.format()} добавлен',
                  text:
                      'Всего внесено: ${result.currentTotal.format()}'
                      '${result.created ? '' : '\nОперация уже была сохранена ранее — повтор не задвоил её.'}',
                ),
                const SizedBox(height: 16),
                FilledButton(
                  onPressed: () {
                    _amount.clear();
                    c.reset();
                  },
                  child: const Text('Добавить ещё'),
                ),
                TextButton(
                  onPressed: () {
                    c.reset();
                    context.pop();
                  },
                  child: const Text('Готово'),
                ),
              ],
              ContributionUncertain(:final amount) => [
                _Status(
                  key: const Key('contribution-uncertain'),
                  icon: const Icon(Icons.cloud_off_outlined, size: 32),
                  title: 'Не удалось получить ответ сервера',
                  text:
                      'Взнос ${amount.format()} мог быть сохранён. Повторите '
                      'отправку — операция не задвоится: используется тот же ключ.',
                ),
                const SizedBox(height: 16),
                FilledButton(
                  key: const Key('contribution-retry'),
                  onPressed: c.retry,
                  child: const Text('Повторить отправку'),
                ),
                TextButton(
                  onPressed: c.reset,
                  child: const Text('Отменить и проверить историю'),
                ),
              ],
              ContributionFailed(:final error, :final amount) => [
                _Status(
                  key: const Key('contribution-failed'),
                  icon: const Icon(Icons.error_outline, size: 32),
                  title: 'Взнос ${amount.format()} не выполнен',
                  text: error.userMessage,
                ),
                const SizedBox(height: 16),
                FilledButton(
                  key: const Key('contribution-retry'),
                  onPressed: c.retry,
                  child: const Text('Повторить'),
                ),
                TextButton(onPressed: c.reset, child: const Text('Отменить')),
              ],
            },
          ],
        ),
      ),
    );
  }

  List<Widget> _formSection(ApiError? error, bool busy) {
    final fieldError =
        error?.code == ApiErrorCode.validation && error?.field == 'amount'
        ? error!.userMessage
        : null;
    final restart = error?.code == ApiErrorCode.idempotencyConflict;
    return [
      Form(
        key: _form,
        child: MoneyField(
          key: const Key('contribution-amount'),
          controller: _amount,
          label: 'Сумма взноса',
          min: _min,
          max: _max,
          errorText: fieldError,
        ),
      ),
      const SizedBox(height: Space.m),
      // Быстрые суммы только подставляют значение в поле; отправка — как обычно, с подтверждением.
      Wrap(
        spacing: Space.s,
        runSpacing: Space.s,
        children: [
          for (final v in const ['100', '500', '1000'])
            ActionChip(
              key: Key('quick-amount-$v'),
              label: Text('$v ₽'),
              onPressed: busy
                  ? null
                  : () => setState(() {
                      _amount.text = v;
                      _amount.selection = TextSelection.collapsed(
                        offset: v.length,
                      );
                    }),
            ),
        ],
      ),
      if (error != null && fieldError == null) ...[
        const SizedBox(height: 12),
        Text(
          restart
              ? '${error.userMessage}. Начните операцию заново.'
              : error.userMessage,
          key: const Key('contribution-error'),
          style: TextStyle(color: Theme.of(context).colorScheme.error),
        ),
      ],
      const SizedBox(height: 16),
      FilledButton(
        key: const Key('contribution-submit'),
        onPressed: busy ? null : _askConfirm,
        child: const Text('Добавить'),
      ),
    ];
  }
}

class _Status extends StatelessWidget {
  const _Status({
    super.key,
    required this.icon,
    required this.title,
    required this.text,
  });

  final Widget icon;
  final String title;
  final String text;

  @override
  Widget build(BuildContext context) => AppCard(
    child: Padding(
      padding: EdgeInsets.zero,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          icon,
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(title, style: Theme.of(context).textTheme.titleMedium),
                const SizedBox(height: 4),
                Text(text),
              ],
            ),
          ),
        ],
      ),
    ),
  );
}
