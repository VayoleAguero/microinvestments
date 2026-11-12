import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'error_view.dart';
import 'loading_view.dart';

/// Отрисовка [AsyncValue] без вечных лоадеров: загрузка, ошибка с «Повторить», данные.
class AsyncSection<T> extends StatelessWidget {
  const AsyncSection({
    super.key,
    required this.value,
    required this.data,
    required this.onRetry,
    this.compact = false,
  });

  final AsyncValue<T> value;
  final Widget Function(T) data;
  final VoidCallback onRetry;

  /// Компактный вид ошибки — для карточек главного экрана.
  final bool compact;

  @override
  Widget build(BuildContext context) => switch (value) {
    AsyncData(:final value) => data(value),
    AsyncError(:final error) =>
      compact
          ? Row(
              children: [
                Expanded(child: Text(errorMessage(error))),
                TextButton(onPressed: onRetry, child: const Text('Повторить')),
              ],
            )
          : ErrorView(error: error, onRetry: onRetry),
    _ => const Padding(
      padding: EdgeInsets.symmetric(vertical: 8),
      child: SkeletonLines(),
    ),
  };
}
