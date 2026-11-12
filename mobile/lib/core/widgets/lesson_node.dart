import 'package:flutter/material.dart';

import '../theme/tokens.dart';

/// Состояние узла на пути курса.
enum LessonNodeState { passed, available, locked }

/// Узел урока на пути курса: круг 64 px (зона касания ≥ 48). Пройден — ✓ на primary,
/// доступен — пульсирующая обводка (несколько циклов, затем статично), заблокирован — замок.
class LessonNode extends StatefulWidget {
  const LessonNode({
    super.key,
    required this.state,
    required this.number,
    required this.semanticsLabel,
    this.onTap,
  });

  final LessonNodeState state;
  final int number;
  final String semanticsLabel;
  final VoidCallback? onTap;

  @override
  State<LessonNode> createState() => _LessonNodeState();
}

class _LessonNodeState extends State<LessonNode>
    with SingleTickerProviderStateMixin {
  late final AnimationController _pulse = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 1200),
  );

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _syncPulse();
  }

  @override
  void didUpdateWidget(LessonNode old) {
    super.didUpdateWidget(old);
    if (old.state != widget.state) _syncPulse();
  }

  // Конечное число циклов: бесконечная анимация мешает тестам (pumpAndSettle) и батарее.
  void _syncPulse() {
    final still = MediaQuery.of(context).disableAnimations;
    if (widget.state == LessonNodeState.available && !still) {
      if (!_pulse.isAnimating) {
        _pulse.repeat(reverse: true, count: 3).whenComplete(() {
          if (mounted) _pulse.value = 0;
        });
      }
    } else {
      _pulse
        ..stop()
        ..value = 0;
    }
  }

  @override
  void dispose() {
    _pulse.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final (bg, fg, icon) = switch (widget.state) {
      LessonNodeState.passed => (
        scheme.primary,
        scheme.onPrimary,
        Icons.check_rounded,
      ),
      LessonNodeState.available => (
        scheme.primaryContainer,
        scheme.onPrimaryContainer,
        null,
      ),
      LessonNodeState.locked => (
        scheme.surfaceContainerHigh,
        scheme.outline,
        Icons.lock_rounded,
      ),
    };
    return Semantics(
      button: widget.onTap != null,
      label: widget.semanticsLabel,
      excludeSemantics: true,
      child: AnimatedBuilder(
        animation: _pulse,
        builder: (context, child) {
          final ring = widget.state == LessonNodeState.available
              ? 3.0 + 4.0 * _pulse.value
              : 0.0;
          return Container(
            width: 64 + ring * 2,
            height: 64 + ring * 2,
            alignment: Alignment.center,
            decoration: ring > 0
                ? BoxDecoration(
                    shape: BoxShape.circle,
                    border: Border.all(
                      color: scheme.primary.withValues(
                        alpha: 1 - 0.6 * _pulse.value,
                      ),
                      width: 3,
                    ),
                  )
                : null,
            child: child,
          );
        },
        child: Material(
          color: bg,
          shape: CircleBorder(
            side: widget.state == LessonNodeState.locked
                ? BorderSide(color: scheme.outlineVariant, width: 2)
                : BorderSide.none,
          ),
          clipBehavior: Clip.antiAlias,
          child: InkWell(
            onTap: widget.onTap,
            child: SizedBox.square(
              dimension: 64,
              child: Center(
                child: icon != null
                    ? Icon(icon, color: fg, size: 30)
                    : Text(
                        '${widget.number}',
                        style: text.titleLarge?.copyWith(
                          color: fg,
                          fontWeight: FontWeight.w800,
                        ),
                      ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Горизонтальный сдвиг узла «змейкой»: 0, +, 0, −, … (доля от доступной ширины).
double snakeOffset(int index) => const [0.0, 0.28, 0.0, -0.28][index % 4];

/// Межузловой отступ пути курса.
const lessonNodeGap = Space.xl;
