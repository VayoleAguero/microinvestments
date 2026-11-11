import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/core/providers.dart';
import 'package:microinvest_edu/core/storage/token_storage.dart';
import 'package:microinvest_edu/features/auth/application/session.dart';
import 'package:microinvest_edu/features/auth/data/auth_repository.dart';
import 'package:mocktail/mocktail.dart';

import '../../support/fakes.dart';
import '../../support/harness.dart';

void main() {
  late MockAuthRepository auth;
  late MemoryTokenStorage tokens;
  late SignedIn data; // дублёры данных главного экрана

  setUp(() {
    auth = MockAuthRepository();
    tokens = MemoryTokenStorage();
    data = SignedIn();
  });

  Future<void> start(WidgetTester tester) => pumpApp(
    tester,
    tokens: tokens,
    overrides: [
      authRepositoryProvider.overrideWithValue(auth),
      ...data.dataOverrides,
    ],
  );

  Future<void> openLogin(WidgetTester tester) async {
    await start(tester);
    expect(find.text('Продолжить'), findsOneWidget);
    expect(find.textContaining('нет реальных денег'), findsOneWidget);
    await tester.tap(find.text('Уже есть аккаунт — войти'));
    await tester.pumpAndSettle();
  }

  Future<void> fillAndSubmit(WidgetTester tester) async {
    await tester.enterText(
      find.byKey(const Key('email')),
      ' Student@Example.org ',
    );
    await tester.enterText(
      find.byKey(const Key('password')),
      'Str0ngPassw0rd!',
    );
    await tester.tap(find.byKey(const Key('submit')));
    await tester.pump();
  }

  String passwordText(WidgetTester tester) => tester
      .widget<EditableText>(
        find.descendant(
          of: find.byKey(const Key('password')),
          matching: find.byType(EditableText),
        ),
      )
      .controller
      .text;

  testWidgets('клиентская валидация не отправляет запрос', (tester) async {
    await openLogin(tester);
    await tester.tap(find.byKey(const Key('submit')));
    await tester.pumpAndSettle();
    expect(find.text('Введите email'), findsOneWidget);
    expect(find.text('Введите пароль'), findsOneWidget);
    verifyNever(() => auth.login(any(), any()));
  });

  testWidgets('401 — сообщение сервера, пароль очищен, токена нет', (
    tester,
  ) async {
    when(() => auth.login(any(), any())).thenThrow(
      apiError(
        ApiErrorCode.unauthenticated,
        message: 'Неверный email или пароль',
      ),
    );
    await openLogin(tester);
    await fillAndSubmit(tester);
    await tester.pumpAndSettle();
    expect(find.text('Неверный email или пароль'), findsOneWidget);
    expect(passwordText(tester), isEmpty);
    expect(tokens.token, isNull);
    verify(() => auth.login('Student@Example.org', 'Str0ngPassw0rd!'))
        .called(1);
  });

  testWidgets('429 — кнопка заблокирована на время Retry-After', (
    tester,
  ) async {
    when(() => auth.login(any(), any())).thenThrow(
      apiError(
        ApiErrorCode.rateLimited,
        message: 'Слишком много попыток',
        retryAfter: 2,
      ),
    );
    await openLogin(tester);
    await fillAndSubmit(tester);
    await tester.pump();
    expect(
      find.text('Слишком много попыток, попробуйте через 2 с'),
      findsOneWidget,
    );
    final button = find.byKey(const Key('submit'));
    expect(tester.widget<FilledButton>(button).onPressed, isNull);
    await tester.pump(const Duration(seconds: 1));
    expect(
      find.text('Слишком много попыток, попробуйте через 1 с'),
      findsOneWidget,
    );
    await tester.pump(const Duration(seconds: 1));
    expect(tester.widget<FilledButton>(button).onPressed, isNotNull);
    verify(() => auth.login(any(), any())).called(1);
  });

  testWidgets('нет сети — понятный текст', (tester) async {
    when(() => auth.login(any(), any()))
        .thenThrow(apiError(ApiErrorCode.network));
    await openLogin(tester);
    await fillAndSubmit(tester);
    await tester.pumpAndSettle();
    expect(find.text('Нет связи с сервером'), findsOneWidget);
  });

  testWidgets('успешный вход сохраняет токен и уводит с экрана входа', (
    tester,
  ) async {
    when(() => auth.login(any(), any())).thenAnswer(
      (_) async => const AuthResult(user: testUser, accessToken: 'jwt-token'),
    );
    await openLogin(tester);
    await fillAndSubmit(tester);
    await tester.pumpAndSettle();
    expect(tokens.token, 'jwt-token');
    expect(find.byKey(const Key('submit')), findsNothing);
  });

  testWidgets('регистрация: правило длины пароля и 409', (tester) async {
    when(() => auth.register(any(), any())).thenThrow(
      apiError(
        ApiErrorCode.conflict,
        message: 'Пользователь с таким email уже существует',
      ),
    );
    await start(tester);
    await tester.tap(find.text('Продолжить'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('email')), 'a@example.org');
    await tester.enterText(find.byKey(const Key('password')), 'short');
    await tester.tap(find.byKey(const Key('submit')));
    await tester.pumpAndSettle();
    expect(
      find.text('Пароль должен содержать от 10 до 128 символов'),
      findsOneWidget,
    );
    verifyNever(() => auth.register(any(), any()));
    await tester.enterText(find.byKey(const Key('password')), 'LongEnough123');
    await tester.tap(find.byKey(const Key('submit')));
    await tester.pumpAndSettle();
    expect(
      find.text('Пользователь с таким email уже существует'),
      findsOneWidget,
    );
  });

  testWidgets('сохранённый токен + 401 от /me → онбординг, токен удалён', (
    tester,
  ) async {
    tokens.token = 'expired';
    when(() => auth.me()).thenThrow(apiError(ApiErrorCode.unauthenticated));
    await start(tester);
    expect(find.text('Продолжить'), findsOneWidget);
    expect(tokens.token, isNull);
  });

  testWidgets('нет сети на старте — Splash с «Повторить»', (tester) async {
    tokens.token = 'valid';
    var calls = 0;
    when(() => auth.me()).thenAnswer((_) async {
      if (calls++ == 0) throw apiError(ApiErrorCode.network);
      return testUser;
    });
    await start(tester);
    expect(find.text('Нет связи с сервером'), findsOneWidget);
    await tester.tap(find.text('Повторить'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('total-contributed')), findsOneWidget);
    expect(calls, 2);
  });

  testWidgets('401 во время работы → вход с «Сессия истекла», токен удалён', (
    tester,
  ) async {
    tokens.token = 'valid';
    when(() => auth.me()).thenAnswer((_) async => testUser);
    await start(tester);
    expect(find.byKey(const Key('submit')), findsNothing);
    final container = ProviderScope.containerOf(
      tester.element(find.byType(Navigator).first),
    );
    container.read(sessionProvider.notifier).expire();
    await tester.pumpAndSettle();
    expect(find.text('Сессия истекла — войдите снова.'), findsOneWidget);
    expect(tokens.token, isNull);
  });

  testWidgets('обычный выход — без сообщения об истечении', (tester) async {
    tokens.token = 'valid';
    when(() => auth.me()).thenAnswer((_) async => testUser);
    await start(tester);
    final container = ProviderScope.containerOf(
      tester.element(find.byType(Navigator).first),
    );
    await container.read(sessionProvider.notifier).signOut();
    await tester.pumpAndSettle();
    expect(find.text('Сессия истекла — войдите снова.'), findsNothing);
    expect(tokens.token, isNull);
  });
}
