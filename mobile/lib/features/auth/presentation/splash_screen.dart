import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/widgets/error_view.dart';
import '../../../core/widgets/loading_view.dart';
import '../application/session.dart';

/// Splash: проверка сессии (secure storage → `GET /me`). Переход выполняет redirect роутера.
class SplashScreen extends ConsumerWidget {
  const SplashScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final session = ref.watch(sessionProvider);
    return Scaffold(
      body: SafeArea(
        child: session.hasError
            ? ErrorView(
                error: session.error!,
                onRetry: ref.read(sessionProvider.notifier).retry,
              )
            : const LoadingView(label: 'MicroInvest Edu'),
      ),
    );
  }
}
