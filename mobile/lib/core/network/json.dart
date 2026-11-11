/// Типизированное чтение JSON-ответов API. Несоответствие контракту — [FormatException]
/// (клиент показывает «Что-то пошло не так», а не падает на приведении типов).
typedef Json = Map<String, dynamic>;

Json asJson(Object? value, [String what = 'response']) {
  if (value is Map<String, dynamic>) return value;
  throw FormatException('$what: expected JSON object');
}

String readString(Json json, String key) {
  final v = json[key];
  if (v is String) return v;
  throw FormatException('$key: expected string');
}

String? readStringOrNull(Json json, String key) {
  final v = json[key];
  if (v == null || v is String) return v as String?;
  throw FormatException('$key: expected string or null');
}

int readInt(Json json, String key) {
  final v = json[key];
  if (v is int) return v;
  throw FormatException('$key: expected integer');
}

bool readBool(Json json, String key) {
  final v = json[key];
  if (v is bool) return v;
  throw FormatException('$key: expected boolean');
}

Json readObject(Json json, String key) => asJson(json[key], key);

List<T> readList<T>(Json json, String key, T Function(Json) item) {
  final v = json[key];
  if (v is! List) throw FormatException('$key: expected array');
  return [for (final e in v) item(asJson(e, key))];
}

DateTime readTime(Json json, String key) {
  final t = DateTime.tryParse(readString(json, key));
  if (t == null) throw FormatException('$key: expected RFC 3339 timestamp');
  return t;
}

DateTime? readTimeOrNull(Json json, String key) =>
    json[key] == null ? null : readTime(json, key);

/// Страница коллекции `{items, limit, offset, has_more}` (OpenAPI `Page`).
class ApiPage<T> {
  const ApiPage({
    required this.items,
    required this.limit,
    required this.offset,
    required this.hasMore,
  });

  factory ApiPage.fromJson(Json json, T Function(Json) item) => ApiPage(
    items: readList(json, 'items', item),
    limit: readInt(json, 'limit'),
    offset: readInt(json, 'offset'),
    hasMore: readBool(json, 'has_more'),
  );

  final List<T> items;
  final int limit;
  final int offset;
  final bool hasMore;
}
