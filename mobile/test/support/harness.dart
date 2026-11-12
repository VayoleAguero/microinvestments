import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_riverpod/misc.dart' show Override;
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:microinvest_edu/core/theme/theme_mode.dart';
import 'package:microinvest_edu/app.dart';
import 'package:microinvest_edu/core/config/app_config.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/core/providers.dart';
import 'package:microinvest_edu/core/storage/token_storage.dart';
import 'package:microinvest_edu/features/auth/data/auth_repository.dart';
import 'package:mocktail/mocktail.dart';

/// Тестовые дублёры репозиториев (не fake backend внутри приложения):
/// подменяются через ProviderScope.overrides.
class MockAuthRepository extends Mock implements AuthRepository {}

const testUser = User(
  id: '5b8f0c1e-2d3a-4b5c-8d9e-0f1a2b3c4d5e',
  email: 'student@example.org',
  timeZone: 'Europe/Moscow',
);

ApiError apiError(
  ApiErrorCode code, {
  String? message,
  String? field,
  int? retryAfter,
}) => ApiError(
  code: code,
  serverMessage: message,
  field: field,
  requestId: 'rid-test',
  retryAfter: retryAfter == null ? null : Duration(seconds: retryAfter),
);

/// Запускает приложение целиком (роутер, redirect, тема) с подменёнными зависимостями.
Future<void> pumpApp(
  WidgetTester tester, {
  required List<Override> overrides,
  TokenStorage? tokens,
  Size size = const Size(400, 800),
  double textScale = 1.0,
  ThemeMode themeMode = ThemeMode.system,
}) async {
  await tester.binding.setSurfaceSize(size);
  tester.platformDispatcher.textScaleFactorTestValue = textScale;
  addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
  addTearDown(() => tester.binding.setSurfaceSize(null));
  await tester.pumpWidget(
    ProviderScope(
      retry: (_, _) => null,
      overrides: [
        appConfigProvider.overrideWithValue(
          AppConfig(Uri.parse('http://test.invalid')),
        ),
        tokenStorageProvider.overrideWithValue(tokens ?? MemoryTokenStorage()),
        themeModeStoreProvider.overrideWithValue(
          MemoryThemeModeStore(themeMode),
        ),
        ...overrides,
      ],
      child: const MicroInvestApp(),
    ),
  );
  await tester.pumpAndSettle();
}

/// Переход по маршруту внутри запущенного приложения.
Future<void> goTo(WidgetTester tester, String location) async {
  final context = tester.element(find.byType(Navigator).first);
  context.go(location);
  await tester.pumpAndSettle();
}
