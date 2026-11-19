import 'package:flutter/material.dart';

import '../../../core/theme/tokens.dart';

/// Доля для полосы распределения.
class AllocationSlice {
  const AllocationSlice(this.code, this.title, this.percent, {this.amount});

  final String code;
  final String title;
  final int percent;

  /// Подпись суммы («600,00 ₽»), если известна.
  final String? amount;
}

/// Горизонтальная полоса распределения по классам активов и легенда.
/// Смысл передаётся текстом (название и процент), цвет — дополнительная подсказка.
class AllocationBar extends StatelessWidget {
  const AllocationBar({super.key, required this.slices, this.legend = true});

  final List<AllocationSlice> slices;
  final bool legend;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final visible = slices.where((s) => s.percent > 0).toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Semantics(
          label:
              'Распределение: ${visible.map((s) => '${s.title} ${s.percent} %').join(', ')}',
          excludeSemantics: true,
          child: ClipRRect(
            borderRadius: BorderRadius.circular(Radii.chip),
            child: SizedBox(
              height: 14,
              // stretch обязателен: без него ColoredBox без потомка получает высоту 0 и полоса
              // не видна (найдено на скриншотах E8).
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final (i, s) in visible.indexed) ...[
                    if (i > 0) const SizedBox(width: 2),
                    Expanded(
                      flex: s.percent,
                      child: ColoredBox(color: AssetColors.of(s.code)),
                    ),
                  ],
                ],
              ),
            ),
          ),
        ),
        if (legend) ...[
          const SizedBox(height: Space.m),
          for (final s in visible)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 3),
              child: Row(
                children: [
                  Container(
                    width: 12,
                    height: 12,
                    decoration: BoxDecoration(
                      color: AssetColors.of(s.code),
                      borderRadius: BorderRadius.circular(4),
                    ),
                  ),
                  const SizedBox(width: Space.s),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(s.title, style: text.bodyMedium),
                        if (s.amount != null)
                          Text(
                            s.amount!,
                            style: text.bodySmall?.copyWith(
                              color: scheme.onSurfaceVariant,
                            ),
                          ),
                      ],
                    ),
                  ),
                  const SizedBox(width: Space.s),
                  ConstrainedBox(
                    constraints: const BoxConstraints(minWidth: 44),
                    child: Text(
                      '${s.percent} %',
                      textAlign: TextAlign.end,
                      style: text.labelLarge,
                    ),
                  ),
                ],
              ),
            ),
        ],
      ],
    );
  }
}
