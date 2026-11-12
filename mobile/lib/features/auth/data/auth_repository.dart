import '../../../core/network/api_client.dart';
import '../../../core/network/json.dart';

/// Пользователь (`User`/`AuthUser` в OpenAPI).
class User {
  const User({
    required this.id,
    required this.email,
    this.createdAt,
    this.timeZone,
  });

  factory User.fromJson(Json json) => User(
    id: readString(json, 'id'),
    email: readString(json, 'email'),
    createdAt: json.containsKey('created_at')
        ? readTime(json, 'created_at')
        : null,
    timeZone: readStringOrNull(json, 'time_zone'),
  );

  final String id;
  final String email;
  final DateTime? createdAt;

  /// Часовой пояс IANA (есть в `GET /me`, нет в ответе входа).
  final String? timeZone;
}

/// Результат входа/регистрации.
class AuthResult {
  const AuthResult({required this.user, required this.accessToken});

  factory AuthResult.fromJson(Json json) => AuthResult(
    user: User.fromJson(readObject(json, 'user')),
    accessToken: readString(json, 'access_token'),
  );

  final User user;
  final String accessToken;
}

class AuthRepository {
  const AuthRepository(this._api);
  final ApiClient _api;

  Future<AuthResult> register(String email, String password) async {
    final r = await _api.post(
      '/auth/register',
      body: {'email': email, 'password': password},
      auth: false,
    );
    return AuthResult.fromJson(r.body);
  }

  Future<AuthResult> login(String email, String password) async {
    final r = await _api.post(
      '/auth/login',
      body: {'email': email, 'password': password},
      auth: false,
    );
    return AuthResult.fromJson(r.body);
  }

  Future<User> me() async => User.fromJson(await _api.get('/me'));
}
