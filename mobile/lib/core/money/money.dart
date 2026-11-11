/// Денежная сумма в рублях — **только строка**, без `double` (мастер-план §4.2, §9).
///
/// [value] — каноническая десятичная строка с двумя знаками («1500.00»): именно она
/// уходит в API и приходит из него. Арифметика, если нужна, — в копейках ([BigInt]).
class Money implements Comparable<Money> {
  const Money._(this.value);

  /// Пользовательский ввод (`Money` в OpenAPI): до 12 цифр целой части, до 2 знаков,
  /// разделитель «.» или «,». Пробелы внутри числа, знак, экспонента — отклоняются.
  static final _input = RegExp(r'^(0|[1-9][0-9]{0,11})([.,]([0-9]{1,2}))?$');

  /// Значение из API: ровно 2 знака (`MoneyOut`); целая часть агрегатов может быть длиннее.
  static final _api = RegExp(r'^(0|[1-9][0-9]{0,13})\.[0-9]{2}$');

  static const zero = Money._('0.00');

  final String value;

  /// Разбор ввода: trim, «,» → «.», дополнение до двух знаков. Некорректный ввод → `null`.
  static Money? tryParseInput(String input) {
    final m = _input.firstMatch(input.trim());
    if (m == null) return null;
    final frac = (m.group(3) ?? '').padRight(2, '0');
    return Money._('${m.group(1)}.$frac');
  }

  /// Значение из ответа API. Нарушение контракта — [FormatException].
  factory Money.fromApi(String s) {
    if (!_api.hasMatch(s)) throw FormatException('invalid money: $s');
    return Money._(s);
  }

  /// Сумма в копейках — для сравнения и долей без потери точности.
  BigInt get kopecks => BigInt.parse(value.replaceFirst('.', ''));

  bool get isZero => kopecks == BigInt.zero;

  /// «1 500,00 ₽»: группы по 3 цифры через неразрывный пробел, запятая — разделитель (ru).
  String format({bool currency = true}) {
    final dot = value.indexOf('.');
    final intPart = value.substring(0, dot);
    final frac = value.substring(dot + 1);
    final buf = StringBuffer();
    for (var i = 0; i < intPart.length; i++) {
      if (i > 0 && (intPart.length - i) % 3 == 0) buf.write(' ');
      buf.write(intPart[i]);
    }
    return currency ? '$buf,$frac ₽' : '$buf,$frac';
  }

  /// Доля `this / of` в целых процентах (округление вниз), ограничена 0..100.
  int percentOf(Money of) {
    if (of.isZero) return 0;
    final p = (kopecks * BigInt.from(100)) ~/ of.kopecks;
    return p > BigInt.from(100) ? 100 : p.toInt();
  }

  @override
  int compareTo(Money other) => kopecks.compareTo(other.kopecks);

  @override
  bool operator ==(Object other) => other is Money && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => value;
}
