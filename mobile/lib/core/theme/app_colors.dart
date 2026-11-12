import 'package:flutter/material.dart';

import 'tokens.dart';

/// Свои цветовые роли поверх ColorScheme: стрик, успех и цвета карточек урока по `kind`.
@immutable
class AppColors extends ThemeExtension<AppColors> {
  const AppColors({
    required this.streak,
    required this.streakContainer,
    required this.onStreakContainer,
    required this.success,
    required this.cardText,
    required this.cardExample,
    required this.cardTip,
    required this.cardTerm,
    required this.cardWarning,
    required this.onCardWarning,
  });

  static const light = AppColors(
    streak: Palette.streak,
    streakContainer: Palette.streakContainer,
    onStreakContainer: Palette.onStreakContainer,
    success: Palette.primary,
    cardText: Palette.surfaceContainer,
    cardExample: Palette.secondaryContainer,
    cardTip: Palette.primaryContainer,
    cardTerm: Palette.surfaceContainerHigh,
    cardWarning: Palette.streakContainer,
    onCardWarning: Palette.onStreakContainer,
  );

  static const dark = AppColors(
    streak: Palette.streakDark,
    streakContainer: Palette.streakContainerDark,
    onStreakContainer: Palette.onStreakContainerDark,
    success: Palette.primaryDark,
    cardText: Palette.surfaceContainerDark,
    cardExample: Palette.secondaryContainerDark,
    cardTip: Palette.primaryContainerDark,
    cardTerm: Palette.surfaceContainerHighDark,
    cardWarning: Palette.streakContainerDark,
    onCardWarning: Palette.onStreakContainerDark,
  );

  /// Огонёк и акцент стрика (крупные иконки/текст: контраст ≥ 3:1).
  final Color streak;
  final Color streakContainer;
  final Color onStreakContainer;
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
    Color? streak,
    Color? streakContainer,
    Color? onStreakContainer,
    Color? success,
    Color? cardText,
    Color? cardExample,
    Color? cardTip,
    Color? cardTerm,
    Color? cardWarning,
    Color? onCardWarning,
  }) => AppColors(
    streak: streak ?? this.streak,
    streakContainer: streakContainer ?? this.streakContainer,
    onStreakContainer: onStreakContainer ?? this.onStreakContainer,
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
      streak: l(streak, other.streak),
      streakContainer: l(streakContainer, other.streakContainer),
      onStreakContainer: l(onStreakContainer, other.onStreakContainer),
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
