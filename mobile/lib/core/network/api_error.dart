import 'dart:async';
import 'dart:io';

import 'package:dio/dio.dart';

/// Коды ошибок публичного API (OpenAPI `Error.code`) и клиентские состояния сети.
enum ApiErrorCode {
  validation,
  unauthenticated,
  forbidden,
  notFound,
  conflict,
  idempotencyConflict,
  moduleLocked,
  rateLimited,
  calculationUnavailable,

  /// Данные биржи недоступны (E8) — только у подбора покупок.
  marketUnavailable,
  outOfRange,
  payloadTooLarge,
  badGateway,
  internal,
  badRequest,

  /// Соединение не установлено или оборвалось.
  network,

  /// Сервер не ответил за отведённое время.
  timeout,

  /// Ответ не соответствует контракту.
  unknown,
}

const _codes = {
  'VALIDATION_ERROR': ApiErrorCode.validation,
  'UNAUTHENTICATED': ApiErrorCode.unauthenticated,
  'FORBIDDEN': ApiErrorCode.forbidden,
  'NOT_FOUND': ApiErrorCode.notFound,
  'CONFLICT': ApiErrorCode.conflict,
  'IDEMPOTENCY_CONFLICT': ApiErrorCode.idempotencyConflict,
  'MODULE_LOCKED': ApiErrorCode.moduleLocked,
  'RATE_LIMITED': ApiErrorCode.rateLimited,
  'CALCULATION_UNAVAILABLE': ApiErrorCode.calculationUnavailable,
  'MARKET_DATA_UNAVAILABLE': ApiErrorCode.marketUnavailable,
  'OUT_OF_RANGE': ApiErrorCode.outOfRange,
  'PAYLOAD_TOO_LARGE': ApiErrorCode.payloadTooLarge,
  'BAD_GATEWAY': ApiErrorCode.badGateway,
  'INTERNAL_ERROR': ApiErrorCode.internal,
};

/// Ошибка обращения к API в форме, удобной для экранов (§9 инструкции P7).
class ApiError implements Exception {
  const ApiError({
    required this.code,
    this.status,
    this.serverMessage,
    this.field,
    this.requestId,
    this.retryAfter,
  });

  /// Разбор `{"error":{code,message,details:{field},request_id}}` и сетевых сбоев Dio.
  factory ApiError.fromDio(DioException e) {
    switch (e.type) {
      case DioExceptionType.connectionTimeout:
      case DioExceptionType.transformTimeout:
      case DioExceptionType.sendTimeout:
      case DioExceptionType.receiveTimeout:
        return const ApiError(code: ApiErrorCode.timeout);
      case DioExceptionType.connectionError:
        return const ApiError(code: ApiErrorCode.network);
      case DioExceptionType.badResponse:
        return ApiError.fromResponse(e.response!);
      case DioExceptionType.badCertificate:
        return const ApiError(code: ApiErrorCode.network);
      case DioExceptionType.cancel:
      case DioExceptionType.unknown:
        final inner = e.error;
        if (inner is SocketException ||
            inner is HttpException ||
            inner is TimeoutException) {
          return const ApiError(code: ApiErrorCode.network);
        }
        if (e.response != null) return ApiError.fromResponse(e.response!);
        return const ApiError(code: ApiErrorCode.unknown);
    }
  }

  factory ApiError.fromResponse(Response<dynamic> r) {
    final status = r.statusCode;
    String? code;
    String? message;
    String? field;
    String? requestId = r.headers.value('x-request-id');
    final data = r.data;
    if (data is Map<String, dynamic> && data['error'] is Map<String, dynamic>) {
      final err = data['error'] as Map<String, dynamic>;
      code = err['code'] is String ? err['code'] as String : null;
      message = err['message'] is String ? err['message'] as String : null;
      if (err['request_id'] is String) requestId = err['request_id'] as String;
      final details = err['details'];
      if (details is Map<String, dynamic> && details['field'] is String) {
        field = details['field'] as String;
      }
    }
    final retry = int.tryParse(r.headers.value('retry-after') ?? '');
    return ApiError(
      code: _codes[code] ?? _byStatus(status),
      status: status,
      serverMessage: message,
      field: field,
      requestId: requestId,
      retryAfter: retry == null || retry < 0 ? null : Duration(seconds: retry),
    );
  }

  static ApiErrorCode _byStatus(int? status) => switch (status) {
    400 => ApiErrorCode.badRequest,
    401 => ApiErrorCode.unauthenticated,
    403 => ApiErrorCode.forbidden,
    404 => ApiErrorCode.notFound,
    409 => ApiErrorCode.conflict,
    413 => ApiErrorCode.payloadTooLarge,
    422 => ApiErrorCode.validation,
    429 => ApiErrorCode.rateLimited,
    502 => ApiErrorCode.badGateway,
    503 => ApiErrorCode.calculationUnavailable,
    final s? when s >= 500 => ApiErrorCode.internal,
    _ => ApiErrorCode.unknown,
  };

  final ApiErrorCode code;
  final int? status;

  /// Сообщение сервера (по контракту — на русском, без деталей реализации).
  final String? serverMessage;

  /// Поле из `details.field` для подсветки в форме.
  final String? field;
  final String? requestId;
  final Duration? retryAfter;

  /// Запрос мог дойти до сервера, но ответ не получен — исход операции неизвестен.
  bool get outcomeUnknown =>
      code == ApiErrorCode.timeout || code == ApiErrorCode.network;

  /// Текст для пользователя (таблица §9 инструкции P7).
  String get userMessage => switch (code) {
    ApiErrorCode.validation => serverMessage ?? 'Проверьте введённые данные',
    ApiErrorCode.unauthenticated =>
      serverMessage ?? 'Сессия истекла, войдите снова',
    ApiErrorCode.rateLimited =>
      'Слишком много попыток, попробуйте через ${retryAfter?.inSeconds ?? 60} с',
    ApiErrorCode.calculationUnavailable => 'Расчёт временно недоступен',
    ApiErrorCode.marketUnavailable =>
      'Данные биржи временно недоступны — попробуйте позже',
    ApiErrorCode.idempotencyConflict =>
      'Операция с этим ключом уже была с другими данными',
    ApiErrorCode.moduleLocked =>
      serverMessage ?? 'Сначала пройдите предыдущий урок',
    ApiErrorCode.network || ApiErrorCode.timeout => 'Нет связи с сервером',
    ApiErrorCode.notFound => serverMessage ?? 'Не найдено',
    ApiErrorCode.conflict => serverMessage ?? 'Такие данные уже существуют',
    ApiErrorCode.outOfRange =>
      serverMessage ?? 'Значение вне допустимого диапазона',
    ApiErrorCode.internal ||
    ApiErrorCode.badGateway ||
    ApiErrorCode.unknown ||
    ApiErrorCode.forbidden ||
    ApiErrorCode.badRequest ||
    ApiErrorCode.payloadTooLarge =>
      requestId == null
          ? 'Что-то пошло не так'
          : 'Что-то пошло не так. Код запроса: $requestId',
  };

  @override
  String toString() =>
      'ApiError(${code.name}, status: $status, field: $field, request: $requestId)';
}
