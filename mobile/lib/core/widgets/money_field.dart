import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../money/money.dart';

/// Поле ввода суммы: цифровая клавиатура, только цифры и разделитель, разбор — [Money]
/// (без `double`). Диапазон проверяется в копейках.
class MoneyField extends StatelessWidget {
  const MoneyField({
    super.key,
    required this.controller,
    required this.label,
    required this.min,
    required this.max,
    this.errorText,
    this.enabled = true,
    this.allowZero = false,
    this.onChanged,
  });

  final TextEditingController controller;
  final String label;
  final Money min;
  final Money max;
  final String? errorText;
  final bool enabled;
  final bool allowZero;
  final ValueChanged<String>? onChanged;

  String? _validate(String? v) {
    final m = Money.tryParseInput(v ?? '');
    if (m == null) return 'Введите сумму, например 1500 или 1500,50';
    if (m.compareTo(min) < 0 || m.compareTo(max) > 0) {
      return 'От ${min.format()} до ${max.format()}';
    }
    return null;
  }

  @override
  Widget build(BuildContext context) => TextFormField(
    controller: controller,
    enabled: enabled,
    keyboardType: const TextInputType.numberWithOptions(decimal: true),
    inputFormatters: [
      FilteringTextInputFormatter.allow(RegExp('[0-9.,]')),
      LengthLimitingTextInputFormatter(15),
    ],
    decoration: InputDecoration(
      labelText: label,
      suffixText: '₽',
      errorText: errorText,
    ),
    validator: _validate,
    onChanged: onChanged,
  );
}
