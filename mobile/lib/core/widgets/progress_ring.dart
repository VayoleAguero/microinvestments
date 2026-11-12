import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../theme/tokens.dart';

/// Кольцо прогресса 0..1 с подписью в центре. Заполнение анимируется (400 мс), если
/// анимации не отключены в системе.
class ProgressRing extends StatelessWidget {
  const ProgressRing({
    super.key,
    required this.value,
    required this.semanticsLabel,
    this.size = 72,
    this.stroke = 8,
    this.center,
  });

  final double value;
  final String semanticsLabel;
  final double size;
  final double stroke;
  final Widget? center;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final v = value.clamp(0.0, 1.0);
    final still = MediaQuery.of(context).disableAnimations;
    return Semantics(
      label: semanticsLabel,
      value: '${(v * 100).round()} %',
      excludeSemantics: true,
      child: SizedBox.square(
        dimension: size,
        child: TweenAnimationBuilder<double>(
          tween: Tween(begin: still ? v : 0, end: v),
          duration: still ? Duration.zero : Motion.slow,
          curve: Motion.curve,
          builder: (context, t, child) => CustomPaint(
            painter: _RingPainter(
              t,
              stroke,
              scheme.primary,
              scheme.primaryContainer,
            ),
            child: child,
          ),
          child: Center(child: center),
        ),
      ),
    );
  }
}

class _RingPainter extends CustomPainter {
  _RingPainter(this.value, this.stroke, this.color, this.track);

  final double value;
  final double stroke;
  final Color color;
  final Color track;

  @override
  void paint(Canvas canvas, Size size) {
    final rect = (Offset.zero & size).deflate(stroke / 2);
    final paint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..strokeCap = StrokeCap.round;
    canvas.drawArc(rect, 0, math.pi * 2, false, paint..color = track);
    if (value > 0) {
      canvas.drawArc(
        rect,
        -math.pi / 2,
        math.pi * 2 * value,
        false,
        paint..color = color,
      );
    }
  }

  @override
  bool shouldRepaint(_RingPainter old) =>
      old.value != value || old.color != color || old.track != track;
}

/// Сегментированный прогресс (страницы урока): N отрезков, заполнены первые [current].
class SegmentedProgress extends StatelessWidget {
  const SegmentedProgress({
    super.key,
    required this.total,
    required this.current,
  });

  final int total;
  final int current;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return ExcludeSemantics(
      child: Row(
        children: [
          for (var i = 0; i < total; i++) ...[
            if (i > 0) const SizedBox(width: Space.xs),
            Expanded(
              child: AnimatedContainer(
                duration: MediaQuery.of(context).disableAnimations
                    ? Duration.zero
                    : Motion.medium,
                curve: Motion.curve,
                height: 6,
                decoration: BoxDecoration(
                  color: i < current ? scheme.primary : scheme.primaryContainer,
                  borderRadius: BorderRadius.circular(Radii.chip),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
