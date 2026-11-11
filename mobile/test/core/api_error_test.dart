import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/network/api_error.dart';

Response<dynamic> _response(
  int status,
  Object? data, {
  Map<String, List<String>> headers = const {},
}) => Response<dynamic>(
  requestOptions: RequestOptions(path: '/x'),
  statusCode: status,
  data: data,
  headers: Headers.fromMap(headers),
);

DioException _bad(Response<dynamic> r) => DioException(
  requestOptions: r.requestOptions,
  response: r,
  type: DioExceptionType.badResponse,
);

void main() {
  test('разбор VALIDATION_ERROR с полем и request_id', () {
    final e = ApiError.fromDio(
      _bad(
        _response(422, {
          'error': {
            'code': 'VALIDATION_ERROR',
            'message': 'Проверьте введённые данные',
            'details': {'field': 'contribution_amount'},
            'request_id': '00000000-0000-4000-8000-000000000001',
          },
        }),
      ),
    );
    expect(e.code, ApiErrorCode.validation);
    expect(e.status, 422);
    expect(e.field, 'contribution_amount');
    expect(e.requestId, '00000000-0000-4000-8000-000000000001');
    expect(e.userMessage, 'Проверьте введённые данные');
    expect(e.outcomeUnknown, isFalse);
  });

  test('429 читает Retry-After', () {
    final e = ApiError.fromResponse(
      _response(
        429,
        {
          'error': {
            'code': 'RATE_LIMITED',
            'message': 'Слишком много попыток',
            'request_id': 'r',
          },
        },
        headers: {
          'retry-after': ['42'],
        },
      ),
    );
    expect(e.code, ApiErrorCode.rateLimited);
    expect(e.retryAfter, const Duration(seconds: 42));
    expect(e.userMessage, contains('42 с'));
  });

  test('коды контракта сопоставляются', () {
    for (final (code, kind) in [
      ('UNAUTHENTICATED', ApiErrorCode.unauthenticated),
      ('NOT_FOUND', ApiErrorCode.notFound),
      ('CONFLICT', ApiErrorCode.conflict),
      ('IDEMPOTENCY_CONFLICT', ApiErrorCode.idempotencyConflict),
      ('CALCULATION_UNAVAILABLE', ApiErrorCode.calculationUnavailable),
      ('OUT_OF_RANGE', ApiErrorCode.outOfRange),
      ('BAD_GATEWAY', ApiErrorCode.badGateway),
      ('INTERNAL_ERROR', ApiErrorCode.internal),
    ]) {
      final e = ApiError.fromResponse(
        _response(400, {
          'error': {'code': code, 'message': 'm', 'request_id': 'r'},
        }),
      );
      expect(e.code, kind, reason: code);
    }
  });

  test('503 прогноза — понятный текст без деталей сервера', () {
    final e = ApiError.fromResponse(
      _response(503, {
        'error': {
          'code': 'CALCULATION_UNAVAILABLE',
          'message': 'x',
          'request_id': 'r',
        },
      }),
    );
    expect(e.userMessage, 'Расчёт временно недоступен');
  });

  test('500 без JSON-тела — по статусу, с request id из заголовка', () {
    final e = ApiError.fromResponse(
      _response(
        500,
        '<html>oops</html>',
        headers: {
          'x-request-id': ['rid-1'],
        },
      ),
    );
    expect(e.code, ApiErrorCode.internal);
    expect(e.userMessage, 'Что-то пошло не так. Код запроса: rid-1');
  });

  test('сетевые сбои и тайм-ауты — исход неизвестен', () {
    final ro = RequestOptions(path: '/x');
    for (final type in [
      DioExceptionType.connectionTimeout,
      DioExceptionType.sendTimeout,
      DioExceptionType.receiveTimeout,
    ]) {
      final e = ApiError.fromDio(DioException(requestOptions: ro, type: type));
      expect(e.code, ApiErrorCode.timeout);
      expect(e.outcomeUnknown, isTrue);
      expect(e.userMessage, 'Нет связи с сервером');
    }
    final refused = ApiError.fromDio(
      DioException(
        requestOptions: ro,
        type: DioExceptionType.connectionError,
        error: const SocketException('refused'),
      ),
    );
    expect(refused.code, ApiErrorCode.network);
    final unknownSocket = ApiError.fromDio(
      DioException(requestOptions: ro, error: const SocketException('reset')),
    );
    expect(unknownSocket.code, ApiErrorCode.network);
  });
}
