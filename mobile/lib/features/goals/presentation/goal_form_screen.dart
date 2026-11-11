import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/money/money.dart';
import '../../../core/network/api_error.dart';
import '../../../core/widgets/async_section.dart';
import '../../../core/widgets/error_view.dart';
import '../../../core/widgets/money_field.dart';
import '../data/goals_repository.dart';

final _minTarget = Money.fromApi('1.00');
final _maxTarget = Money.fromApi('1000000000.00');
final _minContribution = Money.fromApi('0.01');
final _maxContribution = Money.fromApi('1000000.00');

/// Создание (`id == null`) или изменение цели.
class GoalFormScreen extends ConsumerWidget {
  const GoalFormScreen({super.key, this.id});

  final String? id;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    if (id == null) {
      return const _GoalForm(goal: null);
    }
    final goal = ref.watch(goalProvider(id!));
    return goal.hasValue
        ? _GoalForm(goal: goal.value)
        : Scaffold(
            appBar: AppBar(title: const Text('Цель')),
            body: AsyncSection(
              value: goal,
              onRetry: () => ref.invalidate(goalProvider(id!)),
              data: (_) => const SizedBox.shrink(),
            ),
          );
  }
}

class _GoalForm extends ConsumerStatefulWidget {
  const _GoalForm({required this.goal});

  final Goal? goal;

  @override
  ConsumerState<_GoalForm> createState() => _GoalFormState();
}

class _GoalFormState extends ConsumerState<_GoalForm> {
  final _form = GlobalKey<FormState>();
  late final _title = TextEditingController(text: widget.goal?.title);
  late final _target = TextEditingController(
    text: widget.goal?.targetAmount.value,
  );
  late final _contribution = TextEditingController(
    text: widget.goal?.contributionAmount.value,
  );
  late final _months = TextEditingController(
    text: widget.goal?.periodMonths.toString(),
  );
  bool _saving = false;
  ApiError? _error;

  @override
  void dispose() {
    for (final c in [_title, _target, _contribution, _months]) {
      c.dispose();
    }
    super.dispose();
  }

  String? _serverError(String field) =>
      _error?.code == ApiErrorCode.validation && _error?.field == field
      ? _error!.userMessage
      : null;

  Future<void> _save() async {
    setState(() => _error = null);
    if (!_form.currentState!.validate()) return;
    final input = GoalInput(
      title: _title.text.trim(),
      targetAmount: Money.tryParseInput(_target.text)!,
      contributionAmount: Money.tryParseInput(_contribution.text)!,
      periodMonths: int.parse(_months.text),
    );
    final repo = ref.read(goalsRepositoryProvider);
    final goal = widget.goal;
    if (goal != null && input.patchFrom(goal).isEmpty) {
      context.canPop() ? context.pop() : context.go('/goals');
      return;
    }
    setState(() => _saving = true);
    try {
      if (goal == null) {
        await repo.create(input);
      } else {
        await repo.update(goal.id, input.patchFrom(goal));
        ref.invalidate(goalProvider(goal.id));
      }
      ref.invalidate(goalsProvider);
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(goal == null ? 'Цель создана' : 'Цель сохранена'),
        ),
      );
      context.canPop() ? context.pop() : context.go('/goals');
    } on ApiError catch (e) {
      if (mounted) setState(() => _error = e);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final fieldErrors = {
      'title',
      'target_amount',
      'contribution_amount',
      'period_months',
    };
    final generalError = _error != null && !fieldErrors.contains(_error!.field)
        ? _error
        : null;
    return Scaffold(
      appBar: AppBar(
        title: Text(widget.goal == null ? 'Новая цель' : 'Изменить цель'),
      ),
      body: SafeArea(
        child: Form(
          key: _form,
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              TextFormField(
                key: const Key('goal-title'),
                controller: _title,
                enabled: !_saving,
                maxLength: 100,
                textCapitalization: TextCapitalization.sentences,
                decoration: InputDecoration(
                  labelText: 'Название',
                  errorText: _serverError('title'),
                ),
                validator: (v) {
                  final t = (v ?? '').trim();
                  if (t.isEmpty) return 'Введите название';
                  if (t.runes.length > 100) return 'Не длиннее 100 символов';
                  return null;
                },
              ),
              const SizedBox(height: 8),
              MoneyField(
                key: const Key('goal-target'),
                controller: _target,
                enabled: !_saving,
                label: 'Целевая сумма',
                min: _minTarget,
                max: _maxTarget,
                errorText: _serverError('target_amount'),
              ),
              const SizedBox(height: 16),
              MoneyField(
                key: const Key('goal-contribution'),
                controller: _contribution,
                enabled: !_saving,
                label: 'Взнос в месяц',
                min: _minContribution,
                max: _maxContribution,
                errorText: _serverError('contribution_amount'),
              ),
              const SizedBox(height: 16),
              TextFormField(
                key: const Key('goal-months'),
                controller: _months,
                enabled: !_saving,
                keyboardType: TextInputType.number,
                inputFormatters: [
                  FilteringTextInputFormatter.digitsOnly,
                  LengthLimitingTextInputFormatter(3),
                ],
                decoration: InputDecoration(
                  labelText: 'Срок, месяцев',
                  errorText: _serverError('period_months'),
                ),
                validator: (v) {
                  final n = int.tryParse(v ?? '');
                  return n == null || n < 1 || n > 600
                      ? 'От 1 до 600 месяцев'
                      : null;
                },
              ),
              if (generalError != null) ...[
                const SizedBox(height: 16),
                Text(
                  errorMessage(generalError),
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ],
              const SizedBox(height: 24),
              FilledButton(
                key: const Key('goal-save'),
                onPressed: _saving ? null : _save,
                child: _saving
                    ? const SizedBox.square(
                        dimension: 20,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Text('Сохранить'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
