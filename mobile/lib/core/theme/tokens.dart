import 'package:flutter/animation.dart';

/// Дизайн-токены (E3, docs/DESIGN.md). Литералы цветов допустимы только в `core/theme/`.
abstract final class Palette {
  // Светлая тема.
  static const primary = Color(
    0xFF007A37,
  ); // чистый зелёный без бирюзы (E8): текст и ссылки, контраст ≥ 4,5:1
  static const onPrimary = Color(0xFFFFFFFF);
  static const primaryContainer = Color(0xFFB9F6CA); // яркая мята
  static const onPrimaryContainer = Color(0xFF00210E);
  static const secondary = Color(0xFF0F766E); // бирюзовый 700
  static const onSecondary = Color(0xFFFFFFFF);
  static const secondaryContainer = Color(0xFFCCFBF1);
  static const onSecondaryContainer = Color(0xFF042F2E);
  static const accent = Color(
    0xFFD97706,
  ); // янтарный акцент: предупреждения и праздничные элементы
  static const accentContainer = Color(0xFFFEF3C7);
  static const onAccentContainer = Color(0xFF451A03);
  static const surface = Color(0xFFF4FBF6);
  static const surfaceContainer = Color(0xFFFFFFFF);
  static const surfaceContainerHigh = Color(0xFFE6F6EB);
  static const onSurface = Color(0xFF0F1D15);
  static const onSurfaceVariant = Color(0xFF4A5A51);
  static const outline = Color(0xFF6F8077);
  static const outlineVariant = Color(0xFFD2E9DA);
  static const error = Color(0xFFB3261E);

  // Яркий брендовый зелёный (E8): заливки, градиенты, главные кнопки — с тёмным текстом.
  static const brand = Color(0xFF00C853);
  static const brandEnd = Color(0xFF00E676);
  static const brandDeep = Color(0xFF00A844);
  static const onBrand = Color(0xFF002411);

  // Тёмная тема.
  static const primaryDark = Color(0xFF4AE68A);
  static const onPrimaryDark = Color(0xFF003918);
  static const primaryContainerDark = Color(0xFF00532A);
  static const onPrimaryContainerDark = Color(0xFFB9F6CA);
  static const secondaryDark = Color(0xFF5EEAD4);
  static const onSecondaryDark = Color(0xFF003731);
  static const secondaryContainerDark = Color(0xFF134E4A);
  static const onSecondaryContainerDark = Color(0xFFCCFBF1);
  static const accentDark = Color(0xFFFBBF24);
  static const accentContainerDark = Color(0xFF4A3305);
  static const onAccentContainerDark = Color(0xFFFEF3C7);
  static const surfaceDark = Color(0xFF0E1512);
  static const surfaceContainerDark = Color(0xFF16201B);
  static const surfaceContainerHighDark = Color(0xFF1E2A24);
  static const onSurfaceDark = Color(0xFFE2ECE6);
  static const onSurfaceVariantDark = Color(0xFFA9BAB0);
  static const outlineDark = Color(0xFF7D8F85);
  static const outlineVariantDark = Color(0xFF2A3A32);
  static const errorDark = Color(0xFFF2B8B5);
  static const brandDark = Color(0xFF00E676);
  static const brandEndDark = Color(0xFF69F0AE);
  static const brandDeepDark = Color(0xFF00C853);
}

/// Отступы: шкала 4/8/12/16/24/32, экранный отступ 20.
abstract final class Space {
  static const xs = 4.0;
  static const s = 8.0;
  static const m = 12.0;
  static const l = 16.0;
  static const xl = 24.0;
  static const xxl = 32.0;
  static const screen = 20.0;
}

/// Радиусы.
abstract final class Radii {
  static const card = 20.0;
  static const button = 16.0;
  static const field = 14.0;
  static const chip = 999.0;
}

/// Движение: 150/250/400 мс, easeOutCubic.
abstract final class Motion {
  static const fast = Duration(milliseconds: 150);
  static const medium = Duration(milliseconds: 250);
  static const slow = Duration(milliseconds: 400);
  static const curve = Curves.easeOutCubic;
}

const fontFamily = 'Manrope';

/// Цвета классов активов на диаграммах распределения (E8). Различимы в обеих темах;
/// подписи всегда дублируются текстом и процентом, цвет — не единственный носитель смысла.
abstract final class AssetColors {
  static const deposit = Color(0xFF90A4AE);
  static const moneyMarket = Color(0xFF26C6DA);
  static const ofz = Color(0xFF1E88E5);
  static const corpBonds = Color(0xFF7E57C2);
  static const stocks = Color(0xFF00C853);
  static const gold = Color(0xFFFFB300);
  static const other = Color(0xFFB0BEC5);

  static Color of(String code) => switch (code) {
    'deposit' => deposit,
    'money_market' => moneyMarket,
    'ofz' => ofz,
    'corp_bonds' => corpBonds,
    'stocks' => stocks,
    'gold' => gold,
    _ => other,
  };
}
