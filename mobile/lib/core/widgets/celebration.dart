import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../theme/app_colors.dart';

/// «Празднование» сданного теста: один разлёт кружков и ромбов из центра (≈ 1,2 s), затем
/// статичная россыпь. Без внешних ассетов; при disableAnimations сразу финальный кадр.
class Celebration extends StatefulWidget {
  const Celebration({super.key, required this.child, this.size = 160});

  final Widget child;
  final double size;

  @override
  State<Celebration> createState() => _CelebrationState();
}

class _CelebrationState extends State<Celebration>
    with SingleTickerProviderStateMixin {
  late final AnimationController _c = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 1200),
  );

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (MediaQuery.of(context).disableAnimations) {
      _c.value = 1;
    } else if (_c.value == 0 && !_c.isAnimating) {
      _c.forward();
    }
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final colors = [
      scheme.primary,
      scheme.secondary,
      AppColors.of(context).streak,
      scheme.primaryContainer,
    ];
    return ExcludeSemantics(
      excluding: false,
      child: SizedBox.square(
        dimension: widget.size,
        child: AnimatedBuilder(
          animation: _c,
          builder: (context, child) => CustomPaint(
            painter: _BurstPainter(
              Curves.easeOutCubic.transform(_c.value),
              colors,
            ),
            child: child,
          ),
          child: Center(child: widget.child),
        ),
      ),
    );
  }
}

class _BurstPainter extends CustomPainter {
  _BurstPainter(this.t, this.colors);

  final double t;
  final List<Color> colors;

  static const _count = 18;

  @override
  void paint(Canvas canvas, Size size) {
    final center = size.center(Offset.zero);
    final maxR = size.shortestSide / 2;
    final paint = Paint();
    for (var i = 0; i < _count; i++) {
      // Детерминированный разброс: одинаковая картинка в каждом запуске.
      final angle = i * (math.pi * 2 / _count) + (i.isEven ? 0.12 : -0.08);
      final dist = maxR * (0.55 + 0.4 * ((i * 7) % 5) / 4) * t;
      final p = center + Offset(math.cos(angle), math.sin(angle)) * dist;
      paint.color = colors[i % colors.length].withValues(
        alpha: (0.35 + 0.65 * t).clamp(0, 1),
      );
      final r = 3.0 + (i % 3) * 1.5;
      if (i % 3 == 0) {
        canvas.save();
        canvas.translate(p.dx, p.dy);
        canvas.rotate(math.pi / 4 + t);
        canvas.drawRect(
          Rect.fromCenter(center: Offset.zero, width: r * 2, height: r * 2),
          paint,
        );
        canvas.restore();
      } else {
        canvas.drawCircle(p, r, paint);
      }
    }
  }

  @override
  bool shouldRepaint(_BurstPainter old) => old.t != t || old.colors != colors;
}
