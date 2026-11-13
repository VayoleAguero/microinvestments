import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/disclaimer_banner.dart';
import '../application/projection_controller.dart';
import '../data/projection_repository.dart';

/// Результат расчёта. Все подписи и таблица — из строк API; `double` используется только
/// для координат точек графика.
class ProjectionResultScreen extends ConsumerWidget {
  const ProjectionResultScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = ref.watch(projectionProvider).result?.value;
    if (p == null) {
      return Scaffold(
        appBar: AppBar(title: const Text('Результат')),
        body: Center(
          child: TextButton(
            onPressed: () => context.go('/projection'),
            child: const Text('Рассчитать сценарий'),
          ),
        ),
      );
    }
    final text = Theme.of(context).textTheme;
    final scenario = switch (p.rate.tenThousandths) {
      0 => 'Сценарий без доходности: итог равен сумме взносов.',
      > 0 =>
        'Сценарий с условной положительной ставкой ${p.rate.format()} годовых.',
      _ =>
        'Сценарий с условной отрицательной ставкой ${p.rate.format()} годовых: '
            'стоимость может оказаться меньше внесённого.',
    };
    final rows = [
      for (final pt in p.points)
        if (pt.month % 12 == 0 || pt.month == p.months) pt,
    ];
    return Scaffold(
      appBar: AppBar(title: const Text('Результат расчёта')),
      // Дисклеймер закреплён под содержимым и виден всегда, при любой прокрутке.
      bottomNavigationBar: SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(
            Space.screen,
            Space.s,
            Space.screen,
            Space.m,
          ),
          child: DisclaimerBanner('${Disclaimers.projection} ${p.disclaimer}.'),
        ),
      ),
      body: ListView(
        padding: const EdgeInsets.all(Space.screen),
        children: [
          Text(scenario, key: const Key('projection-scenario')),
          const SizedBox(height: 16),
          Row(
            children: [
              Expanded(
                child: _Figure(
                  label: 'Будет внесено',
                  value: p.totalContributed.format(),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: _Figure(
                  key: const Key('projection-final'),
                  label: 'Расчётная стоимость',
                  value: p.estimatedFinalValue.format(),
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
          Text('Срок: ${p.months} мес.', style: text.bodyMedium),
          const SizedBox(height: 16),
          AppCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(
                  height: 180,
                  child: Semantics(
                    label: 'График: сумма взносов и расчётная стоимость по месяцам',
                    child: CustomPaint(
                      painter: _ChartPainter(p, Theme.of(context).colorScheme),
                      size: Size.infinite,
                    ),
                  ),
                ),
                const SizedBox(height: Space.s),
                const _Legend(),
              ],
            ),
          ),
          const SizedBox(height: 16),
          Table(
            columnWidths: const {0: IntrinsicColumnWidth()},
            children: [
              TableRow(
                children: [
                  _cell('Месяц', bold: true),
                  _cell('Внесено', bold: true),
                  _cell('Стоимость', bold: true),
                ],
              ),
              for (final pt in rows)
                TableRow(
                  children: [
                    _cell('${pt.month}'),
                    _cell(pt.totalContributed.format()),
                    _cell(pt.estimatedValue.format()),
                  ],
                ),
            ],
          ),
        ],
      ),
    );
  }

  static Widget _cell(String s, {bool bold = false}) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 6, horizontal: 4),
    child: Text(
      s,
      style: bold ? const TextStyle(fontWeight: FontWeight.w600) : null,
    ),
  );
}

class _Figure extends StatelessWidget {
  const _Figure({super.key, required this.label, required this.value});
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) => AppCard(
    child: Padding(
      padding: EdgeInsets.zero,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(label, style: Theme.of(context).textTheme.labelLarge),
          const SizedBox(height: 4),
          FittedBox(
            fit: BoxFit.scaleDown,
            alignment: Alignment.centerLeft,
            child: Text(value, style: Theme.of(context).textTheme.titleLarge),
          ),
        ],
      ),
    ),
  );
}

class _Legend extends StatelessWidget {
  const _Legend();

  @override
  Widget build(BuildContext context) {
    final s = Theme.of(context).colorScheme;
    Widget item(Color c, String t) => Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(width: 16, height: 3, color: c),
        const SizedBox(width: 6),
        Flexible(child: Text(t)),
      ],
    );
    return Wrap(
      spacing: 16,
      children: [
        item(s.primary, 'Внесено'),
        item(s.secondary, 'Расчётная стоимость'),
      ],
    );
  }
}

class _ChartPainter extends CustomPainter {
  _ChartPainter(this.p, this.colors);
  final Projection p;
  final ColorScheme colors;

  @override
  void paint(Canvas canvas, Size size) {
    // double — только для координат на экране; значения в подписях — строки API.
    double y(String money) => double.parse(money);
    var maxV = 0.0;
    for (final pt in p.points) {
      for (final v in [
        y(pt.totalContributed.value),
        y(pt.estimatedValue.value),
      ]) {
        if (v > maxV) maxV = v;
      }
    }
    if (maxV == 0) maxV = 1;
    final n = p.points.length - 1;
    Offset at(int i, String v) => Offset(
      n == 0 ? 0 : size.width * i / n,
      size.height - size.height * y(v) / maxV,
    );
    void line(Color c, String Function(ProjectionPoint) pick) {
      final path = Path();
      for (var i = 0; i < p.points.length; i++) {
        final o = at(i, pick(p.points[i]));
        i == 0 ? path.moveTo(o.dx, o.dy) : path.lineTo(o.dx, o.dy);
      }
      canvas.drawPath(
        path,
        Paint()
          ..color = c
          ..style = PaintingStyle.stroke
          ..strokeWidth = 3
          ..strokeCap = StrokeCap.round,
      );
    }

    canvas.drawLine(
      Offset(0, size.height),
      Offset(size.width, size.height),
      Paint()..color = colors.outlineVariant,
    );
    line(colors.primary, (pt) => pt.totalContributed.value);
    line(colors.secondary, (pt) => pt.estimatedValue.value);
  }

  @override
  bool shouldRepaint(_ChartPainter old) => old.p != p;
}
