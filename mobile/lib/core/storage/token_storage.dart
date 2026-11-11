import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Хранилище access-токена. Токен хранится только в `flutter_secure_storage`
/// (Android Keystore), никогда — в SharedPreferences, логах или файлах (§4.4).
abstract interface class TokenStorage {
  Future<String?> read();
  Future<void> write(String token);
  Future<void> delete();
}

class SecureTokenStorage implements TokenStorage {
  SecureTokenStorage([FlutterSecureStorage? storage])
    : _storage = storage ?? const FlutterSecureStorage();

  static const _key = 'access_token';
  final FlutterSecureStorage _storage;

  // Кэш в памяти, чтобы не обращаться к Keystore на каждый запрос.
  String? _cached;
  bool _loaded = false;

  @override
  Future<String?> read() async {
    if (!_loaded) {
      _cached = await _storage.read(key: _key);
      _loaded = true;
    }
    return _cached;
  }

  @override
  Future<void> write(String token) async {
    await _storage.write(key: _key, value: token);
    _cached = token;
    _loaded = true;
  }

  @override
  Future<void> delete() async {
    _cached = null;
    _loaded = true;
    await _storage.delete(key: _key);
  }
}

/// Хранилище в памяти — для тестов.
class MemoryTokenStorage implements TokenStorage {
  MemoryTokenStorage([this.token]);

  String? token;

  @override
  Future<String?> read() async => token;

  @override
  Future<void> write(String token) async => this.token = token;

  @override
  Future<void> delete() async => token = null;
}
