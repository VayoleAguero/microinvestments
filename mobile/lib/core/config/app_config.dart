import 'package:flutter/foundation.dart';

/// Конфигурация клиента. Адрес API задаётся только при сборке:
/// `--dart-define=API_BASE_URL=http://10.0.2.2:8080` (эмулятор) или `https://…` (release).
/// В исходниках нет ни адреса по умолчанию, ни секретов.
class AppConfig {
  const AppConfig(this.apiBaseUrl);

  /// Нормализованный базовый адрес API без завершающего `/`.
  final Uri apiBaseUrl;

  static const _rawBaseUrl = String.fromEnvironment('API_BASE_URL');

  /// Конфигурация из `--dart-define`. Бросает [StateError], если адрес не задан
  /// или release-сборка получила не-HTTPS адрес (мастер-план §12).
  static AppConfig fromEnvironment() =>
      AppConfig(parseBaseUrl(_rawBaseUrl, release: kReleaseMode));

  /// Проверяет и нормализует адрес API. Вынесено отдельно для unit-тестов.
  static Uri parseBaseUrl(String raw, {required bool release}) {
    final value = raw.trim();
    if (value.isEmpty) {
      throw StateError('API_BASE_URL is not set (--dart-define)');
    }
    final uri = Uri.tryParse(value);
    if (uri == null ||
        !(uri.isScheme('http') || uri.isScheme('https')) ||
        uri.host.isEmpty ||
        uri.hasQuery ||
        uri.hasFragment ||
        uri.userInfo.isNotEmpty) {
      throw StateError('API_BASE_URL must be an absolute http(s) URL');
    }
    if (release && !uri.isScheme('https')) {
      throw StateError('Release build requires HTTPS API_BASE_URL');
    }
    final path = uri.path.endsWith('/')
        ? uri.path.substring(0, uri.path.length - 1)
        : uri.path;
    return uri.replace(path: path);
  }
}
