/// Клиентские проверки полей входа/регистрации — подсказка пользователю; окончательно
/// проверяет сервер (Credentials в OpenAPI: email ≤ 254, пароль 10..128 символов).
abstract final class AuthValidators {
  static final _email = RegExp(r'^[^\s@]+@[^\s@]+\.[^\s@]+$');

  static String? email(String? value) {
    final v = (value ?? '').trim();
    if (v.isEmpty) return 'Введите email';
    if (v.length > 254 || !_email.hasMatch(v)) return 'Проверьте формат email';
    return null;
  }

  /// Пароль при регистрации: 10..128 символов (по кодовым точкам), не только пробелы.
  static String? newPassword(String? value) {
    final v = value ?? '';
    final n = v.runes.length;
    if (n < 10 || n > 128) {
      return 'Пароль должен содержать от 10 до 128 символов';
    }
    if (v.trim().isEmpty) return 'Пароль не может состоять только из пробелов';
    return null;
  }

  /// Пароль при входе: только непустой (длину не раскрываем подсказками).
  static String? password(String? value) =>
      (value ?? '').isEmpty ? 'Введите пароль' : null;
}
