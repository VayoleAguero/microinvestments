import 'package:flutter/material.dart';

import 'tokens.dart';

/// Свои цветовые роли поверх ColorScheme: стрик, успех и цвета карточек урока по `kind`.
@immutable
class AppColors extends ThemeExtension<AppColors> {
  const AppColors({
    required this.accent,
    required this.accentContainer,
    required this.onAccentContainer,
    required this.success,
    required this.cardText,
    required this.cardExample,
    required this.cardTip,
    required this.cardTerm,
    required this.cardWarning,
    required this.onCardWarning,
  });

  static const light = AppColors(
    accent: Palette.accent,
    accentContainer: Palette.accentContainer,
    onAccentContainer: Palette.onAccentContainer,
    success: Palette.primary,
    cardText: Palette.surfaceContainer,
    cardExample: Palette.secondaryContainer,
    cardTip: Palette.primaryContainer,
    cardTerm: Palette.surfaceContainerHigh,
    cardWarning: Palette.accentContainer,
    onCardWarning: Palette.onAccentContainer,
  );

  static const dark = AppColors(
    accent: Palette.accentDark,
    accentContainer: Palette.accentContainerDark,
    onAccentContainer: Palette.onAccentContainerDark,
    success: Palette.primaryDark,
    cardText: Palette.surfaceContainerDark,
    cardExample: Palette.secondaryContainerDark,
    cardTip: Palette.primaryContainerDark,
    cardTerm: Palette.surfaceContainerHighDark,
    cardWarning: Palette.accentContainerDark,
    onCardWarning: Palette.onAccentContainerDark,
  );

  /// Огонёк и акцент стрика (крупные иконки/текст: контраст ≥ 3:1).
  final Color accent;
  final Color accentContainer;
  final Color onAccentContainer;
  final Color success;
  final Color cardText;
  final Color cardExample;
  final Color cardTip;
  final Color cardTerm;
  final Color cardWarning;
  final Color onCardWarning;

  static AppColors of(BuildContext context) =>
      Theme.of(context).extension<AppColors>() ?? light;

  @override
  AppColors copyWith({
    Color? accent,
    Color? accentContainer,
    Color? onAccentContainer,
    Color? success,
    Color? cardText,
    Color? cardExample,
    Color? cardTip,
    Color? cardTerm,
    Color? cardWarning,
    Color? onCardWarning,
  }) => AppColors(
    accent: accent ?? this.accent,
    accentContainer: accentContainer ?? this.accentContainer,
    onAccentContainer: onAccentContainer ?? this.onAccentContainer,
    success: success ?? this.success,
    cardText: cardText ?? this.cardText,
    cardExample: cardExample ?? this.cardExample,
    cardTip: cardTip ?? this.cardTip,
    cardTerm: cardTerm ?? this.cardTerm,
    cardWarning: cardWarning ?? this.cardWarning,
    onCardWarning: onCardWarning ?? this.onCardWarning,
  );

  @override
  AppColors lerp(AppColors? other, double t) {
    if (other == null) return this;
    Color l(Color a, Color b) => Color.lerp(a, b, t)!;
    return AppColors(
      accent: l(accent, other.accent),
      accentContainer: l(accentContainer, other.accentContainer),
      onAccentContainer: l(onAccentContainer, other.onAccentContainer),
      success: l(success, other.success),
      cardText: l(cardText, other.cardText),
      cardExample: l(cardExample, other.cardExample),
      cardTip: l(cardTip, other.cardTip),
      cardTerm: l(cardTerm, other.cardTerm),
      cardWarning: l(cardWarning, other.cardWarning),
      onCardWarning: l(onCardWarning, other.onCardWarning),
    );
  }
}
