import 'package:flutter/material.dart';

import '../money/money.dart';

/// Сумма: табличные цифры, перенос недопустим — при нехватке места текст уменьшается.
/// Значение — строка API через [Money], без double.
class AmountText extends StatelessWidget {
  const AmountText(this.amount, {super.key, this.style, this.semanticsPrefix});

  final Money amount;
  final TextStyle? style;

  /// Например, «Виртуальный баланс» — для экранного диктора.
  final String? semanticsPrefix;

  @override
  Widget build(BuildContext context) {
    final base = style ?? Theme.of(context).textTheme.displaySmall;
    final formatted = amount.format();
    return Semantics(
      label: semanticsPrefix == null
          ? formatted
          : '$semanticsPrefix: $formatted',
      excludeSemantics: true,
      child: FittedBox(
        fit: BoxFit.scaleDown,
        alignment: AlignmentDirectional.centerStart,
        child: Text(
          formatted,
          maxLines: 1,
          style: base?.copyWith(
            fontFeatures: const [FontFeature.tabularFigures()],
          ),
        ),
      ),
    );
  }
}
