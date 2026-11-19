import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../../core/theme/app_colors.dart';
import '../../../core/theme/tokens.dart';
import '../../../core/widgets/disclaimer_banner.dart';

/// Онбординг: 3 слайда с собственными иллюстрациями (CustomPainter в палитре темы).
/// Дисклеймер «учебный симулятор» — на первом слайде; кнопки видны на всех слайдах.
class OnboardingScreen extends StatefulWidget {
  const OnboardingScreen({super.key});

  @override
  State<OnboardingScreen> createState() => _OnboardingScreenState();
}

class _OnboardingScreenState extends State<OnboardingScreen> {
  final _pages = PageController();
  int _page = 0;

  static const _slides = [
    (
      art: _Art.savings,
      title: 'MicroInvest Edu',
      body:
          'Учитесь планировать накопления: ставьте цели, делайте виртуальные '
          'взносы, смотрите расчётные сценарии и проходите короткие уроки.',
      disclaimer: true,
    ),
    (
      art: _Art.goal,
      title: 'Накопления должны работать',
      body:
          'Поставьте цель — приложение подскажет, как разложить деньги между '
          'облигациями, фондами, акциями и золотом по живым ценам Мосбиржи.',
      disclaimer: false,
    ),
    (
      art: _Art.path,
      title: 'Учитесь инвестировать',
      body:
          'Три курса: финансовая грамотность, уроки великих инвесторов и '
          'практика — счёт и ИИС, ОФЗ, фонды, акции, налоги, ребалансировка.',
      disclaimer: false,
    ),
  ];

  @override
  void dispose() {
    _pages.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 480),
            child: Column(
              children: [
                Expanded(
                  child: PageView(
                    key: const Key('onboarding-pages'),
                    controller: _pages,
                    onPageChanged: (p) => setState(() => _page = p),
                    children: [
                      for (final s in _slides)
                        SingleChildScrollView(
                          padding: const EdgeInsets.fromLTRB(
                            Space.xl,
                            Space.xl,
                            Space.xl,
                            Space.s,
                          ),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              ExcludeSemantics(
                                child: SizedBox(
                                  height: 200,
                                  child: CustomPaint(
                                    painter: _ArtPainter(
                                      s.art,
                                      scheme,
                                      AppColors.of(context),
                                    ),
                                  ),
                                ),
                              ),
                              const SizedBox(height: Space.xl),
                              Text(
                                s.title,
                                style: text.headlineSmall,
                                textAlign: TextAlign.center,
                              ),
                              const SizedBox(height: Space.s),
                              Text(
                                s.body,
                                style: text.bodyLarge,
                                textAlign: TextAlign.center,
                              ),
                              if (s.disclaimer) ...[
                                const SizedBox(height: Space.xl),
                                const DisclaimerBanner(Disclaimers.onboarding),
                              ],
                            ],
                          ),
                        ),
                    ],
                  ),
                ),
                Semantics(
                  label: 'Слайд ${_page + 1} из ${_slides.length}',
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      for (var i = 0; i < _slides.length; i++)
                        AnimatedContainer(
                          duration: MediaQuery.of(context).disableAnimations
                              ? Duration.zero
                              : Motion.medium,
                          curve: Motion.curve,
                          margin: const EdgeInsets.symmetric(horizontal: 4),
                          width: i == _page ? 24 : 8,
                          height: 8,
                          decoration: BoxDecoration(
                            color: i == _page
                                ? scheme.primary
                                : scheme.outlineVariant,
                            borderRadius: BorderRadius.circular(Radii.chip),
                          ),
                        ),
                    ],
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.all(Space.xl),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      FilledButton(
                        onPressed: () => context.go('/register'),
                        child: const Text('Продолжить'),
                      ),
                      const SizedBox(height: Space.s),
                      TextButton(
                        onPressed: () => context.go('/login'),
                        child: const Text('Уже есть аккаунт — войти'),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

enum _Art { savings, goal, path }

/// Простые векторные формы: круги, скруглённые столбики, линии. Нарисовано в проекте.
class _ArtPainter extends CustomPainter {
  _ArtPainter(this.art, this.scheme, this.app);

  final _Art art;
  final ColorScheme scheme;
  final AppColors app;

  @override
  void paint(Canvas canvas, Size size) {
    final c = size.center(Offset.zero);
    final r = math.min(size.width, size.height) / 2;
    final fill = Paint()..style = PaintingStyle.fill;
    // Фоновый круг.
    canvas.drawCircle(c, r, fill..color = scheme.primaryContainer);
    switch (art) {
      case _Art.savings:
        _savings(canvas, c, r, fill);
      case _Art.goal:
        _goal(canvas, c, r, fill);
      case _Art.path:
        _path(canvas, c, r, fill);
    }
  }

  // Растущие столбики и монеты.
  void _savings(Canvas canvas, Offset c, double r, Paint fill) {
    final base = c.dy + r * 0.45;
    final w = r * 0.22;
    for (var i = 0; i < 4; i++) {
      final h = r * (0.3 + 0.18 * i);
      final x = c.dx - r * 0.6 + i * (w + r * 0.08);
      canvas.drawRRect(
        RRect.fromRectAndRadius(
          Rect.fromLTWH(x, base - h, w, h),
          Radius.circular(w / 3),
        ),
        fill..color = i == 3 ? scheme.primary : scheme.secondary,
      );
    }
    for (var i = 0; i < 3; i++) {
      final o = Offset(c.dx + r * 0.55, c.dy - r * 0.45 + i * r * 0.16);
      canvas.drawOval(
        Rect.fromCenter(center: o, width: r * 0.42, height: r * 0.16),
        fill..color = i.isEven ? app.accent : scheme.tertiaryContainer,
      );
    }
  }

  // Мишень с флажком.
  void _goal(Canvas canvas, Offset c, double r, Paint fill) {
    for (final (k, color) in [
      (0.62, scheme.surface),
      (0.45, scheme.primary),
      (0.28, scheme.surface),
      (0.12, scheme.primary),
    ]) {
      canvas.drawCircle(c, r * k, fill..color = color);
    }
    final stroke = Paint()
      ..color = scheme.onSurface
      ..strokeWidth = r * 0.04
      ..strokeCap = StrokeCap.round;
    final top = Offset(c.dx + r * 0.35, c.dy - r * 0.75);
    canvas.drawLine(c, top, stroke);
    final flag = Path()
      ..moveTo(top.dx, top.dy)
      ..lineTo(top.dx + r * 0.4, top.dy + r * 0.12)
      ..lineTo(top.dx, top.dy + r * 0.24)
      ..close();
    canvas.drawPath(flag, fill..color = app.accent);
  }

  // Дорожка из узлов-кружков «змейкой».
  void _path(Canvas canvas, Offset c, double r, Paint fill) {
    final pts = [
      Offset(c.dx - r * 0.1, c.dy + r * 0.6),
      Offset(c.dx + r * 0.35, c.dy + r * 0.2),
      Offset(c.dx - r * 0.25, c.dy - r * 0.15),
      Offset(c.dx + r * 0.15, c.dy - r * 0.55),
    ];
    final line = Paint()
      ..color = scheme.outline
      ..strokeWidth = r * 0.05
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round;
    final p = Path()..moveTo(pts.first.dx, pts.first.dy);
    for (final o in pts.skip(1)) {
      p.lineTo(o.dx, o.dy);
    }
    canvas.drawPath(p, line);
    for (final (i, o) in pts.indexed) {
      canvas.drawCircle(
        o,
        r * 0.15,
        fill
          ..color = i < 2
              ? scheme.primary
              : (i == 2 ? scheme.surface : scheme.surfaceContainerHigh),
      );
      if (i == 2) {
        canvas.drawCircle(
          o,
          r * 0.15,
          Paint()
            ..color = scheme.primary
            ..style = PaintingStyle.stroke
            ..strokeWidth = r * 0.04,
        );
      }
    }
  }

  @override
  bool shouldRepaint(_ArtPainter old) =>
      old.art != art || old.scheme != scheme || old.app != app;
}
