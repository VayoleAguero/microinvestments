import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:uuid/uuid.dart';

import '../storage/token_storage.dart';
import 'api_error.dart';
import 'json.dart';

/// Ответ API: код статуса (201 — новая операция, 200 — идемпотентный повтор) и тело.
class ApiResponse {
  const ApiResponse(this.status, this.body);
  final int status;
  final Json body;
}

/// Клиент Go API. Единственная точка сетевого доступа приложения (Flutter → только Go API).
///
/// - таймауты: connect 5 s, send/receive 10 s;
/// - `Authorization: Bearer` из [TokenStorage], `X-Request-ID` — новый UUID на запрос;
/// - на 401 по запросу с токеном вызывается [onUnauthorized] (сброс сессии → экран входа);
/// - **автоповторов нет**: повтор POST — только явным действием пользователя;
/// - в debug пишется только метод, путь, статус и request id — без заголовков и тел.
class ApiClient {
  ApiClient({
    required Uri baseUrl,
    required TokenStorage tokens,
    void Function()? onUnauthorized,
    Dio? dio,
  }) : _tokens = tokens, // ignore: prefer_initializing_formals
       _dio = dio ?? Dio() {
    _dio.options
      ..baseUrl = '$baseUrl/api/v1'
      ..connectTimeout = const Duration(seconds: 5)
      ..sendTimeout = const Duration(seconds: 10)
      ..receiveTimeout = const Duration(seconds: 10)
      ..responseType = ResponseType.json
      ..contentType = Headers.jsonContentType
      ..validateStatus = (s) => s != null && s >= 200 && s < 300;
    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) async {
          options.headers['X-Request-ID'] = _uuid.v4();
          final token = await _tokens.read();
          if (token != null && options.extra['auth'] != false) {
            options.headers['Authorization'] = 'Bearer $token';
          }
          handler.next(options);
        },
        onError: (e, handler) {
          _log(e.requestOptions, e.response?.statusCode);
          final hadToken = e.requestOptions.headers.containsKey(
            'Authorization',
          );
          if (e.response?.statusCode == 401 && hadToken) {
            onUnauthorized?.call();
          }
          handler.next(e);
        },
        onResponse: (r, handler) {
          _log(r.requestOptions, r.statusCode);
          handler.next(r);
        },
      ),
    );
  }

  static const _uuid = Uuid();
  final Dio _dio;
  final TokenStorage _tokens;

  Future<Json> get(String path, {Map<String, Object?>? query}) async =>
      (await _send('GET', path, query: query)).body;

  Future<ApiResponse> post(
    String path, {
    Object? body,
    String? idempotencyKey,
    bool auth = true,
  }) => _send(
    'POST',
    path,
    body: body,
    headers: {'Idempotency-Key': ?idempotencyKey},
    auth: auth,
  );

  Future<Json> patch(String path, {required Object body}) async =>
      (await _send('PATCH', path, body: body)).body;

  Future<ApiResponse> _send(
    String method,
    String path, {
    Object? body,
    Map<String, Object?>? query,
    Map<String, String>? headers,
    bool auth = true,
  }) async {
    try {
      final r = await _dio.request<dynamic>(
        path,
        data: body,
        queryParameters: query,
        options: Options(
          method: method,
          headers: headers,
          extra: {'auth': auth},
        ),
      );
      return ApiResponse(r.statusCode!, asJson(r.data));
    } on DioException catch (e) {
      throw ApiError.fromDio(e);
    } on FormatException {
      throw const ApiError(code: ApiErrorCode.unknown);
    }
  }

  static void _log(RequestOptions o, int? status) {
    if (kDebugMode) {
      debugPrint(
        'api ${o.method} ${o.path} → ${status ?? '-'} '
        'rid=${o.headers['X-Request-ID']}',
      );
    }
  }
}
