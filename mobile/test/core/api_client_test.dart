import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/network/api_client.dart';
import 'package:microinvest_edu/core/network/api_error.dart';
import 'package:microinvest_edu/core/storage/token_storage.dart';

/// Подменный транспорт Dio: записывает запросы и отвечает заданным образом.
class FakeAdapter implements HttpClientAdapter {
  FakeAdapter(this.respond);

  final Future<ResponseBody> Function(RequestOptions) respond;
  final requests = <RequestOptions>[];

  @override
  Future<ResponseBody> fetch(
    RequestOptions options,
    Stream<Uint8List>? requestStream,
    Future<void>? cancelFuture,
  ) {
    requests.add(options);
    return respond(options);
  }

  @override
  void close({bool force = false}) {}
}

ResponseBody jsonBody(int status, Object body) => ResponseBody.fromString(
  jsonEncode(body),
  status,
  headers: {
    Headers.contentTypeHeader: [Headers.jsonContentType],
  },
);

void main() {
  late FakeAdapter adapter;
  late MemoryTokenStorage tokens;
  late int unauthorized;

  ApiClient client(Future<ResponseBody> Function(RequestOptions) respond) {
    adapter = FakeAdapter(respond);
    final dio = Dio()..httpClientAdapter = adapter;
    return ApiClient(
      baseUrl: Uri.parse('http://10.0.2.2:8080'),
      tokens: tokens,
      onUnauthorized: () => unauthorized++,
      dio: dio,
    );
  }

  setUp(() {
    tokens = MemoryTokenStorage('tkn');
    unauthorized = 0;
  });

  test(
    'заголовки: Bearer, X-Request-ID на каждый запрос, Idempotency-Key',
    () async {
      final api = client((_) async => jsonBody(201, {'ok': true}));
      final r = await api.post('/x', body: {'a': 1}, idempotencyKey: 'key-1');
      await api.get('/y', query: {'limit': 20});
      expect(r.status, 201);
      final first = adapter.requests[0], second = adapter.requests[1];
      expect(first.uri.toString(), 'http://10.0.2.2:8080/api/v1/x');
      expect(first.headers['Authorization'], 'Bearer tkn');
      expect(first.headers['Idempotency-Key'], 'key-1');
      expect(second.uri.query, 'limit=20');
      expect(second.headers.containsKey('Idempotency-Key'), isFalse);
      final ids = adapter.requests
          .map((o) => o.headers['X-Request-ID'])
          .toSet();
      expect(ids.length, 2, reason: 'новый X-Request-ID на каждый запрос');
    },
  );

  test('auth:false не отправляет токен', () async {
    final api = client((_) async => jsonBody(200, {}));
    await api.post('/auth/login', body: {}, auth: false);
    expect(
      adapter.requests.single.headers.containsKey('Authorization'),
      isFalse,
    );
  });

  test('401 с токеном вызывает onUnauthorized, без токена — нет', () async {
    final body = {
      'error': {'code': 'UNAUTHENTICATED', 'message': 'm', 'request_id': 'r'},
    };
    final api = client((_) async => jsonBody(401, body));
    await expectLater(api.get('/me'), throwsA(isA<ApiError>()));
    expect(unauthorized, 1);
    await expectLater(
      api.post('/auth/login', body: {}, auth: false),
      throwsA(
        isA<ApiError>().having(
          (e) => e.code,
          'code',
          ApiErrorCode.unauthenticated,
        ),
      ),
    );
    expect(
      unauthorized,
      1,
      reason: 'неверный пароль при входе — не истечение сессии',
    );
  });

  test('нет автоповторов POST при сбое сети', () async {
    final api = client((_) async => throw const SocketException('reset'));
    await expectLater(
      api.post('/portfolios/p/transactions', body: {}, idempotencyKey: 'k'),
      throwsA(
        isA<ApiError>().having((e) => e.outcomeUnknown, 'unknown', isTrue),
      ),
    );
    expect(adapter.requests.length, 1);
  });

  test('ответ не-объект → ApiError.unknown', () async {
    final api = client((_) async => jsonBody(200, [1, 2]));
    await expectLater(
      api.get('/x'),
      throwsA(
        isA<ApiError>().having((e) => e.code, 'code', ApiErrorCode.unknown),
      ),
    );
  });
}
