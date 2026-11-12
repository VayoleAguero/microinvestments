import 'package:flutter/material.dart';

import '../theme/tokens.dart';

/// Загрузка экрана: skeleton-заглушки в форме будущего содержимого (без бесконечной
/// анимации — статичные блоки), с подписью для диктора.
class LoadingView extends StatelessWidget {
  const LoadingView({super.key, this.label});

  final String? label;

  @override
  Widget build(BuildContext context) => Semantics(
    label: label ?? 'Загрузка',
    liveRegion: true,
    child: ListView(
      padding: const EdgeInsets.all(Space.screen),
      physics: const NeverScrollableScrollPhysics(),
      children: [
        if (label != null) ...[
          Text(
            label!,
            textAlign: TextAlign.center,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: Space.l),
        ],
        const SkeletonBlock(height: 140),
        const SizedBox(height: Space.m),
        const SkeletonBlock(height: 20, widthFactor: 0.6),
        const SizedBox(height: Space.s),
        const SkeletonBlock(height: 20, widthFactor: 0.85),
        const SizedBox(height: Space.m),
        const SkeletonBlock(height: 96),
      ],
    ),
  );
}

/// Прямоугольная заглушка.
class SkeletonBlock extends StatelessWidget {
  const SkeletonBlock({super.key, required this.height, this.widthFactor = 1});

  final double height;
  final double widthFactor;

  @override
  Widget build(BuildContext context) => FractionallySizedBox(
    alignment: AlignmentDirectional.centerStart,
    widthFactor: widthFactor,
    child: Container(
      height: height,
      decoration: BoxDecoration(
        color: Theme.of(context).colorScheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(Radii.field),
      ),
    ),
  );
}

/// Компактная заглушка для карточек (вместо спиннера в AsyncSection).
class SkeletonLines extends StatelessWidget {
  const SkeletonLines({super.key, this.lines = 2});

  final int lines;

  @override
  Widget build(BuildContext context) => Semantics(
    label: 'Загрузка',
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (var i = 0; i < lines; i++) ...[
          if (i > 0) const SizedBox(height: Space.s),
          SkeletonBlock(height: 16, widthFactor: i.isEven ? 0.9 : 0.6),
        ],
      ],
    ),
  );
}
