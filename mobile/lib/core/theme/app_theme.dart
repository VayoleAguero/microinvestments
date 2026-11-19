import 'package:flutter/cupertino.dart' show CupertinoPageTransitionsBuilder;
import 'package:flutter/material.dart';

import 'app_colors.dart';
import 'tokens.dart';

/// Зелёная тема Material 3 (E3, E8): основа — fromSeed(primary), роли из docs/DESIGN.md.
/// Главные кнопки — яркий брендовый зелёный с тёмным текстом.
ThemeData buildTheme(Brightness brightness) {
  final dark = brightness == Brightness.dark;
  final scheme =
      ColorScheme.fromSeed(
        seedColor: Palette.primary,
        brightness: brightness,
      ).copyWith(
        primary: dark ? Palette.primaryDark : Palette.primary,
        onPrimary: dark ? Palette.onPrimaryDark : Palette.onPrimary,
        primaryContainer: dark
            ? Palette.primaryContainerDark
            : Palette.primaryContainer,
        onPrimaryContainer: dark
            ? Palette.onPrimaryContainerDark
            : Palette.onPrimaryContainer,
        secondary: dark ? Palette.secondaryDark : Palette.secondary,
        onSecondary: dark ? Palette.onSecondaryDark : Palette.onSecondary,
        secondaryContainer: dark
            ? Palette.secondaryContainerDark
            : Palette.secondaryContainer,
        onSecondaryContainer: dark
            ? Palette.onSecondaryContainerDark
            : Palette.onSecondaryContainer,
        tertiary: dark ? Palette.accentDark : Palette.accent,
        tertiaryContainer: dark
            ? Palette.accentContainerDark
            : Palette.accentContainer,
        onTertiaryContainer: dark
            ? Palette.onAccentContainerDark
            : Palette.onAccentContainer,
        surface: dark ? Palette.surfaceDark : Palette.surface,
        onSurface: dark ? Palette.onSurfaceDark : Palette.onSurface,
        onSurfaceVariant: dark
            ? Palette.onSurfaceVariantDark
            : Palette.onSurfaceVariant,
        surfaceContainerLowest: dark
            ? Palette.surfaceDark
            : Palette.surfaceContainer,
        surfaceContainerLow: dark
            ? Palette.surfaceContainerDark
            : Palette.surfaceContainer,
        surfaceContainer: dark
            ? Palette.surfaceContainerDark
            : Palette.surfaceContainer,
        surfaceContainerHigh: dark
            ? Palette.surfaceContainerHighDark
            : Palette.surfaceContainerHigh,
        surfaceContainerHighest: dark
            ? Palette.surfaceContainerHighDark
            : Palette.surfaceContainerHigh,
        outline: dark ? Palette.outlineDark : Palette.outline,
        outlineVariant: dark
            ? Palette.outlineVariantDark
            : Palette.outlineVariant,
        error: dark ? Palette.errorDark : Palette.error,
      );

  final app = dark ? AppColors.dark : AppColors.light;
  final base = ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    fontFamily: fontFamily,
  );
  final t = base.textTheme;
  const tabular = [FontFeature.tabularFigures()];
  final text = t.copyWith(
    displaySmall: t.displaySmall?.copyWith(
      fontSize: 34,
      fontWeight: FontWeight.w800,
      fontFeatures: tabular,
      letterSpacing: -0.5,
    ),
    headlineSmall: t.headlineSmall?.copyWith(
      fontSize: 24,
      fontWeight: FontWeight.w700,
    ),
    titleLarge: t.titleLarge?.copyWith(fontWeight: FontWeight.w700),
    titleMedium: t.titleMedium?.copyWith(
      fontSize: 17,
      fontWeight: FontWeight.w700,
    ),
    bodyLarge: t.bodyLarge?.copyWith(fontSize: 16, height: 1.45),
    bodyMedium: t.bodyMedium?.copyWith(height: 1.4),
    labelLarge: t.labelLarge?.copyWith(
      fontSize: 15,
      fontWeight: FontWeight.w700,
    ),
  );

  final buttonShape = RoundedRectangleBorder(
    borderRadius: BorderRadius.circular(Radii.button),
  );
  const buttonSize = Size(64, 52);
  final fieldBorder = OutlineInputBorder(
    borderRadius: BorderRadius.circular(Radii.field),
    borderSide: BorderSide(color: scheme.outlineVariant),
  );

  return base.copyWith(
    textTheme: text,
    scaffoldBackgroundColor: scheme.surface,
    extensions: [app],
    // Самый дешёвый переход Android (сдвиг + прозрачность, без масштабирования двух экранов
    // и снимков слоёв), чтобы слабые телефоны не теряли кадры при навигации.
    pageTransitionsTheme: const PageTransitionsTheme(
      builders: {
        TargetPlatform.android: FadeUpwardsPageTransitionsBuilder(),
        TargetPlatform.iOS: CupertinoPageTransitionsBuilder(),
      },
    ),
    splashFactory: InkRipple.splashFactory,
    appBarTheme: AppBarTheme(
      backgroundColor: scheme.surface,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      scrolledUnderElevation: 0,
      centerTitle: false,
      titleTextStyle: text.titleLarge?.copyWith(color: scheme.onSurface),
    ),
    cardTheme: CardThemeData(
      color: scheme.surfaceContainer,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      margin: const EdgeInsets.only(bottom: Space.m),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(Radii.card),
        side: BorderSide(color: scheme.outlineVariant),
      ),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: app.brand,
        foregroundColor: app.onBrand,
        disabledBackgroundColor: scheme.onSurface.withValues(alpha: 0.12),
        disabledForegroundColor: scheme.onSurface.withValues(alpha: 0.38),
        minimumSize: buttonSize,
        shape: buttonShape,
        textStyle: text.labelLarge,
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        minimumSize: buttonSize,
        shape: buttonShape,
        textStyle: text.labelLarge,
        side: BorderSide(color: scheme.outlineVariant),
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        minimumSize: const Size(48, 48),
        shape: buttonShape,
        textStyle: text.labelLarge,
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: scheme.surfaceContainer,
      border: fieldBorder,
      enabledBorder: fieldBorder,
      focusedBorder: fieldBorder.copyWith(
        borderSide: BorderSide(color: scheme.primary, width: 2),
      ),
      errorBorder: fieldBorder.copyWith(
        borderSide: BorderSide(color: scheme.error),
      ),
      contentPadding: const EdgeInsets.symmetric(
        horizontal: Space.l,
        vertical: Space.l,
      ),
    ),
    chipTheme: ChipThemeData(
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(Radii.chip),
      ),
      side: BorderSide(color: scheme.outlineVariant),
    ),
    navigationBarTheme: NavigationBarThemeData(
      backgroundColor: scheme.surfaceContainer,
      surfaceTintColor: Colors.transparent,
      indicatorColor: scheme.primaryContainer,
      elevation: 0,
      labelTextStyle: WidgetStatePropertyAll(text.labelMedium),
    ),
    navigationRailTheme: NavigationRailThemeData(
      backgroundColor: scheme.surfaceContainer,
      indicatorColor: scheme.primaryContainer,
    ),
    progressIndicatorTheme: ProgressIndicatorThemeData(
      color: scheme.primary,
      linearTrackColor: scheme.primaryContainer,
      circularTrackColor: scheme.primaryContainer,
    ),
    dividerTheme: DividerThemeData(color: scheme.outlineVariant, space: 1),
    listTileTheme: const ListTileThemeData(minVerticalPadding: Space.m),
    snackBarTheme: const SnackBarThemeData(behavior: SnackBarBehavior.floating),
  );
}
