import 'package:flutter/material.dart';

import 'tokens.dart';

/// Свои цветовые роли поверх ColorScheme: акцент, успех, яркий брендовый зелёный (E8)
/// и цвета карточек урока по `kind`.
@immutable
class AppColors extends ThemeExtension<AppColors> {
  const AppColors({
    required this.accent,
    required this.accentContainer,
    required this.onAccentContainer,
    required this.success,
    required this.brand,
    required this.brandEnd,
    required this.brandDeep,
    required this.onBrand,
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
    brand: Palette.brand,
    brandEnd: Palette.brandEnd,
    brandDeep: Palette.brandDeep,
    onBrand: Palette.onBrand,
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
    brand: Palette.brandDark,
    brandEnd: Palette.brandEndDark,
    brandDeep: Palette.brandDeepDark,
    onBrand: Palette.onBrand,
    cardText: Palette.surfaceContainerDark,
    cardExample: Palette.secondaryContainerDark,
    cardTip: Palette.primaryContainerDark,
    cardTerm: Palette.surfaceContainerHighDark,
    cardWarning: Palette.accentContainerDark,
    onCardWarning: Palette.onAccentContainerDark,
  );

  /// Акцент (крупные иконки/текст: контраст ≥ 3:1).
  final Color accent;
  final Color accentContainer;
  final Color onAccentContainer;
  final Color success;

  /// Яркий брендовый зелёный: заливки, градиенты, главные кнопки. Текст на нём — [onBrand].
  final Color brand;
  final Color brandEnd;
  final Color brandDeep;
  final Color onBrand;

  final Color cardText;
  final Color cardExample;
  final Color cardTip;
  final Color cardTerm;
  final Color cardWarning;
  final Color onCardWarning;

  /// Градиент героя (шапка входа, карточка накоплений): светлее сверху слева.
  LinearGradient get brandGradient => LinearGradient(
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
    colors: [brandEnd, brand, brandDeep],
  );

  static AppColors of(BuildContext context) =>
      Theme.of(context).extension<AppColors>() ?? light;

  @override
  AppColors copyWith({
    Color? accent,
    Color? accentContainer,
    Color? onAccentContainer,
    Color? success,
    Color? brand,
    Color? brandEnd,
    Color? brandDeep,
    Color? onBrand,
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
    brand: brand ?? this.brand,
    brandEnd: brandEnd ?? this.brandEnd,
    brandDeep: brandDeep ?? this.brandDeep,
    onBrand: onBrand ?? this.onBrand,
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
      brand: l(brand, other.brand),
      brandEnd: l(brandEnd, other.brandEnd),
      brandDeep: l(brandDeep, other.brandDeep),
      onBrand: l(onBrand, other.onBrand),
      cardText: l(cardText, other.cardText),
      cardExample: l(cardExample, other.cardExample),
      cardTip: l(cardTip, other.cardTip),
      cardTerm: l(cardTerm, other.cardTerm),
      cardWarning: l(cardWarning, other.cardWarning),
      onCardWarning: l(onCardWarning, other.onCardWarning),
    );
  }
}
