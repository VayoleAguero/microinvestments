import 'package:flutter/material.dart';

import '../theme/tokens.dart';

/// Учебные предупреждения (мастер-план §1).
abstract final class Disclaimers {
  static const virtualMoney =
      'Все суммы и операции виртуальные. Это учебный симулятор, а не брокерский счёт.';
  static const projection =
      'Расчётный сценарий, не прогноз фактической доходности.';
  static const onboarding =
      'MicroInvest Edu — учебное приложение. Здесь нет реальных денег, платежей и '
      'брокеров, а расчёты не являются инвестиционной рекомендацией.';
}

/// Нейтральная плашка с предупреждением (без красно-зелёной «соревновательной» подачи).
class DisclaimerBanner extends StatelessWidget {
  const DisclaimerBanner(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Semantics(
      container: true,
      label: 'Предупреждение',
      child: Container(
        width: double.infinity,
        padding: const EdgeInsets.all(Space.m),
        decoration: BoxDecoration(
          color: scheme.secondaryContainer,
          borderRadius: BorderRadius.circular(Radii.field),
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Icon(
              Icons.info_outline_rounded,
              color: scheme.onSecondaryContainer,
              size: 20,
            ),
            const SizedBox(width: Space.m),
            Expanded(
              child: Text(
                text,
                style: TextStyle(color: scheme.onSecondaryContainer),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
