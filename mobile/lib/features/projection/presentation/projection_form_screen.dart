import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/money/money.dart';
import '../../../core/network/api_error.dart';
import '../../../core/widgets/disclaimer_banner.dart';
import '../../../core/widgets/money_field.dart';
import '../../goals/data/goals_repository.dart';
import '../application/projection_controller.dart';
import '../data/projection_repository.dart';

final _maxInitial = Money.fromApi('1000000000.00');
final _maxPeriodic = Money.fromApi('1000000.00');

class ProjectionFormScreen extends ConsumerStatefulWidget {
  const ProjectionFormScreen({
    super.key,
    this.initialRate,
    this.initialGoalId,
    this.initialAmount,
  });

  /// Подстановка из «Куда вложить» (E8): ставка плана, цель и текущие накопления.
  final String? initialRate;
  final String? initialGoalId;
  final String? initialAmount;

  @override
  ConsumerState<ProjectionFormScreen> createState() =>
      _ProjectionFormScreenState();
}

class _ProjectionFormScreenState extends ConsumerState<ProjectionFormScreen> {
  final _form = GlobalKey<FormState>();
  final _initial = TextEditingController(text: '0');
  final _periodic = TextEditingController();
  final _months = TextEditingController(text: '12');
  final _rate = TextEditingController(text: '6');
  String? _goalId;
  bool _goalPrefilled = false;

  @override
  void initState() {
    super.initState();
    final rate = Rate.tryParseInput(widget.initialRate ?? '');
    if (rate != null) _rate.text = widget.initialRate!.replaceFirst('.', ',');
    final initial = Money.tryParseInput(widget.initialAmount ?? '');
    if (initial != null) _initial.text = initial.value;
  }

  @override
  void dispose() {
    for (final c in [_initial, _periodic, _months, _rate]) {
      c.dispose();
    }
    super.dispose();
  }

  void _applyGoal(Goal? g) {
    setState(() => _goalId = g?.id);
    if (g == null) return;
    _periodic.text = g.contributionAmount.value;
    _months.text = g.periodMonths.toString();
  }

  Future<void> _submit() async {
    if (!_form.currentState!.validate()) return;
    final input = ProjectionInput(
      initialAmount: Money.tryParseInput(_initial.text)!,
      periodicContribution: Money.tryParseInput(_periodic.text)!,
      months: int.parse(_months.text),
      rate: Rate.tryParseInput(_rate.text)!,
      goalId: _goalId,
    );
    final ok = await ref.read(projectionProvider.notifier).calculate(input);
    if (ok && mounted) await context.push('/projection/result');
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(projectionProvider);
    final loading = state.result?.isLoading ?? false;
    final error = state.result?.error;
    final apiError = error is ApiError ? error : null;
    String? fieldError(String f) =>
        apiError?.code == ApiErrorCode.validation && apiError?.field == f
        ? apiError!.userMessage
        : null;
    final goals = ref.watch(goalsProvider).value ?? const <Goal>[];
    if (!_goalPrefilled && widget.initialGoalId != null && goals.isNotEmpty) {
      _goalPrefilled = true;
      final g = goals.where((g) => g.id == widget.initialGoalId).firstOrNull;
      if (g != null) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (mounted) _applyGoal(g);
        });
      }
    }

    return Scaffold(
      appBar: AppBar(title: const Text('Расчётный сценарий')),
      body: SafeArea(
        child: Form(
          key: _form,
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              const DisclaimerBanner(Disclaimers.projection),
              const SizedBox(height: 16),
              if (goals.isNotEmpty) ...[
                DropdownButtonFormField<String?>(
                  key: ValueKey('projection-goal-$_goalId'),
                  isExpanded: true,
                  initialValue: _goalId,
                  decoration: const InputDecoration(
                    labelText: 'Заполнить по цели (необязательно)',
                  ),
                  items: [
                    const DropdownMenuItem(
                      value: null,
                      child: Text('Без цели'),
                    ),
                    for (final g in goals)
                      DropdownMenuItem(
                        value: g.id,
                        child: Text(g.title, overflow: TextOverflow.ellipsis),
                      ),
                  ],
                  onChanged: loading
                      ? null
                      : (id) => _applyGoal(
                          goals.where((g) => g.id == id).firstOrNull,
                        ),
                ),
                const SizedBox(height: 16),
              ],
              MoneyField(
                key: const Key('projection-initial'),
                controller: _initial,
                enabled: !loading,
                label: 'Начальная сумма',
                min: Money.zero,
                max: _maxInitial,
                errorText: fieldError('initial_amount'),
              ),
              const SizedBox(height: 16),
              MoneyField(
                key: const Key('projection-periodic'),
                controller: _periodic,
                enabled: !loading,
                label: 'Взнос в конце каждого месяца',
                min: Money.zero,
                max: _maxPeriodic,
                errorText: fieldError('periodic_contribution'),
              ),
              const SizedBox(height: 16),
              TextFormField(
                key: const Key('projection-months'),
                controller: _months,
                enabled: !loading,
                keyboardType: TextInputType.number,
                inputFormatters: [
                  FilteringTextInputFormatter.digitsOnly,
                  LengthLimitingTextInputFormatter(3),
                ],
                decoration: InputDecoration(
                  labelText: 'Срок, месяцев',
                  errorText: fieldError('months'),
                ),
                validator: (v) {
                  final n = int.tryParse(v ?? '');
                  return n == null || n < 1 || n > 600
                      ? 'От 1 до 600 месяцев'
                      : null;
                },
              ),
              const SizedBox(height: 16),
              TextFormField(
                key: const Key('projection-rate'),
                controller: _rate,
                enabled: !loading,
                keyboardType: const TextInputType.numberWithOptions(
                  decimal: true,
                  signed: true,
                ),
                inputFormatters: [
                  FilteringTextInputFormatter.allow(RegExp('[-0-9.,]')),
                ],
                decoration: InputDecoration(
                  labelText: 'Условная годовая ставка',
                  suffixText: '%',
                  helperText: 'От -50 до 50, например 6 или -2,5',
                  errorText: fieldError('annual_rate_percent'),
                ),
                validator: (v) => Rate.tryParseInput(v ?? '') == null
                    ? 'От -50 до 50 %, не более 4 знаков после запятой'
                    : null,
              ),
              if (apiError != null &&
                  fieldError(apiError.field ?? '') == null) ...[
                const SizedBox(height: 16),
                Card(
                  key: const Key('projection-error'),
                  child: ListTile(
                    leading: const Icon(Icons.cloud_off_outlined),
                    title: Text(apiError.userMessage),
                    subtitle:
                        apiError.code == ApiErrorCode.calculationUnavailable
                        ? const Text(
                            'Цели и взносы при этом работают. Попробуйте позже.',
                          )
                        : null,
                  ),
                ),
              ],
              const SizedBox(height: 24),
              FilledButton(
                key: const Key('projection-submit'),
                onPressed: loading ? null : _submit,
                child: loading
                    ? const SizedBox.square(
                        dimension: 20,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : Text(apiError == null ? 'Рассчитать' : 'Повторить'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
