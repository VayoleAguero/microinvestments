import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/theme/app_colors.dart';
import 'package:microinvest_edu/core/theme/app_theme.dart';

/// Относительная яркость WCAG 2.x.
double luminance(Color c) {
  double ch(double v) =>
      v <= 0.04045 ? v / 12.92 : math.pow((v + 0.055) / 1.055, 2.4).toDouble();
  return 0.2126 * ch(c.r) + 0.7152 * ch(c.g) + 0.0722 * ch(c.b);
}

double contrast(Color a, Color b) {
  final la = luminance(a), lb = luminance(b);
  final hi = math.max(la, lb), lo = math.min(la, lb);
  return (hi + 0.05) / (lo + 0.05);
}

void main() {
  test('формула: белый/чёрный = 21:1, одинаковые = 1:1', () {
    expect(contrast(Colors.white, Colors.black), closeTo(21, 0.01));
    expect(contrast(Colors.white, Colors.white), closeTo(1, 0.001));
  });

  for (final brightness in Brightness.values) {
    final theme = buildTheme(brightness);
    final s = theme.colorScheme;
    final app = theme.extension<AppColors>()!;
    group('${brightness.name} тема', () {
      // Текст: ≥ 4,5:1.
      final text = <String, (Color, Color)>{
        'onPrimary/primary': (s.onPrimary, s.primary),
        'onSecondary/secondary': (s.onSecondary, s.secondary),
        'onSurface/surface': (s.onSurface, s.surface),
        'onSurface/surfaceContainer': (s.onSurface, s.surfaceContainer),
        'onSurfaceVariant/surface': (s.onSurfaceVariant, s.surface),
        'onSurfaceVariant/surfaceContainer': (
          s.onSurfaceVariant,
          s.surfaceContainer,
        ),
        'onPrimaryContainer/primaryContainer': (
          s.onPrimaryContainer,
          s.primaryContainer,
        ),
        'onSecondaryContainer/secondaryContainer': (
          s.onSecondaryContainer,
          s.secondaryContainer,
        ),
        'onAccentContainer/accentContainer': (
          app.onAccentContainer,
          app.accentContainer,
        ),
        'primary/surface (ссылки, текст кнопок)': (s.primary, s.surface),
        'onBrand/brand (главные кнопки)': (app.onBrand, app.brand),
        'onBrand/brandEnd (градиент)': (app.onBrand, app.brandEnd),
        'onBrand/brandDeep (градиент)': (app.onBrand, app.brandDeep),
        'primary/surfaceContainer': (s.primary, s.surfaceContainer),
        'error/surface': (s.error, s.surface),
        'onSurface/cardExample': (s.onSurface, app.cardExample),
        'onSurface/cardTip': (s.onSurface, app.cardTip),
        'onSurface/cardTerm': (s.onSurface, app.cardTerm),
        'onCardWarning/cardWarning': (app.onCardWarning, app.cardWarning),
      };
      for (final MapEntry(:key, value: (fg, bg)) in text.entries) {
        test('текст $key ≥ 4.5', () {
          expect(contrast(fg, bg), greaterThanOrEqualTo(4.5), reason: key);
        });
      }
      // Иконки, крупный текст, обводки активных элементов: ≥ 3:1.
      final large = <String, (Color, Color)>{
        'accent/surface': (app.accent, s.surface),
        'accent/surfaceContainer': (app.accent, s.surfaceContainer),
        'secondary/surface': (s.secondary, s.surface),
        'outline/surface': (s.outline, s.surface),
      };
      for (final MapEntry(:key, value: (fg, bg)) in large.entries) {
        test('крупное $key ≥ 3', () {
          expect(contrast(fg, bg), greaterThanOrEqualTo(3), reason: key);
        });
      }
    });
  }
}
