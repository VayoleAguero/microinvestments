import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/money/money.dart';
import '../../../core/network/api_client.dart';
import '../../../core/network/json.dart';
import '../../../core/providers.dart';

/// Условная годовая ставка — строка (`Percent`): до 4 знаков, диапазон -50..50.
/// Хранится нормализованной («6.0000»); сравнение — в десятитысячных долях процента.
class Rate {
  const Rate._(this.value, this.tenThousandths);

  static final _re = RegExp(r'^(-?)(0|[1-9][0-9]?)([.,]([0-9]{1,4}))?$');

  final String value;
  final int tenThousandths;

  static Rate? tryParseInput(String input) {
    final m = _re.firstMatch(input.trim());
    if (m == null) return null;
    final frac = (m.group(4) ?? '').padRight(4, '0');
    final magnitude = int.parse(m.group(2)!) * 10000 + int.parse(frac);
    if (magnitude > 500000) return null;
    final negative = m.group(1) == '-' && magnitude != 0;
    return Rate._(
      '${negative ? '-' : ''}${m.group(2)}.$frac',
      negative ? -magnitude : magnitude,
    );
  }

  /// «6,0000 %» → «6 %», «-2,5000 %» → «-2,5 %».
  String format() {
    var s = value.replaceFirst('.', ',');
    s = s.replaceFirst(RegExp(r',?0+$'), '');
    return '$s %';
  }
}

class ProjectionInput {
  const ProjectionInput({
    required this.initialAmount,
    required this.periodicContribution,
    required this.months,
    required this.rate,
    this.goalId,
  });

  final Money initialAmount;
  final Money periodicContribution;
  final int months;
  final Rate rate;
  final String? goalId;

  Json toJson() => {
    'initial_amount': initialAmount.value,
    'periodic_contribution': periodicContribution.value,
    'months': months,
    'annual_rate_percent': rate.value,
    'goal_id': ?goalId,
  };
}

class ProjectionPoint {
  const ProjectionPoint(this.month, this.totalContributed, this.estimatedValue);
  factory ProjectionPoint.fromJson(Json j) => ProjectionPoint(
    readInt(j, 'month'),
    Money.fromApi(readString(j, 'total_contributed')),
    Money.fromApi(readString(j, 'estimated_value')),
  );
  final int month;
  final Money totalContributed;
  final Money estimatedValue;
}

class Projection {
  const Projection({
    required this.months,
    required this.rate,
    required this.totalContributed,
    required this.estimatedFinalValue,
    required this.points,
    required this.disclaimer,
  });

  factory Projection.fromJson(Json json) {
    final rate = Rate.tryParseInput(readString(json, 'annual_rate_percent'));
    if (rate == null) throw const FormatException('annual_rate_percent');
    final p = Projection(
      months: readInt(json, 'months'),
      rate: rate,
      totalContributed: Money.fromApi(readString(json, 'total_contributed')),
      estimatedFinalValue: Money.fromApi(
        readString(json, 'estimated_final_value'),
      ),
      points: readList(json, 'points', ProjectionPoint.fromJson),
      disclaimer: readString(json, 'disclaimer'),
    );
    if (p.points.length != p.months + 1) {
      throw const FormatException('points: expected months+1');
    }
    return p;
  }

  final int months;
  final Rate rate;
  final Money totalContributed;
  final Money estimatedFinalValue;
  final List<ProjectionPoint> points;
  final String disclaimer;
}

class ProjectionRepository {
  const ProjectionRepository(this._api);
  final ApiClient _api;

  Future<Projection> calculate(ProjectionInput input) async =>
      Projection.fromJson(
        (await _api.post('/projections', body: input.toJson())).body,
      );
}

final projectionRepositoryProvider = Provider<ProjectionRepository>(
  (ref) => ProjectionRepository(ref.watch(apiClientProvider)),
);
