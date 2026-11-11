import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/router/router.dart';
import 'package:microinvest_edu/features/auth/data/auth_repository.dart';

void main() {
  const user = User(id: 'u1', email: 'a@example.org');
  String? go(AsyncValue<User?> s, String loc) =>
      sessionRedirect(s, Uri.parse(loc));

  test('пока сессия проверяется — Splash', () {
    expect(go(const AsyncLoading(), '/'), isNull);
    expect(go(const AsyncLoading(), '/home'), '/');
  });

  test('ошибка проверки — Splash с повтором', () {
    expect(go(AsyncError(Exception(), StackTrace.empty), '/goals'), '/');
  });

  test('не вошёл: онбординг и вход по закрытым маршрутам', () {
    const out = AsyncData<User?>(null);
    expect(go(out, '/'), '/onboarding');
    expect(go(out, '/login'), isNull);
    expect(go(out, '/register'), isNull);
    expect(go(out, '/onboarding'), isNull);
    expect(go(out, '/portfolio/history'), '/login?from=%2Fportfolio%2Fhistory');
  });

  test('вошёл: публичные маршруты → from или /home', () {
    const inn = AsyncData<User?>(user);
    expect(go(inn, '/'), '/home');
    expect(go(inn, '/login'), '/home');
    expect(go(inn, '/login?from=%2Fgoals'), '/goals');
    expect(go(inn, '/goals'), isNull);
  });

  test('from принимает только внутренние пути', () {
    expect(safeFrom('/goals/1'), '/goals/1');
    expect(safeFrom('//evil.example'), isNull);
    expect(safeFrom('https://evil.example'), isNull);
    expect(safeFrom('/login'), isNull);
    expect(safeFrom(null), isNull);
  });
}
