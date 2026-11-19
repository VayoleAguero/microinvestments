import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/money/money.dart';
import '../../../core/network/api_client.dart';
import '../../../core/network/json.dart';
import '../../../core/providers.dart';
import '../../auth/application/session.dart';
import '../../goals/data/goals_repository.dart';

/// Риск-профиль (`RiskProfile` в OpenAPI).
enum RiskProfile {
  conservative('Спокойный', 'Минимум колебаний'),
  balanced('Умеренный', 'Баланс роста и риска'),
  aggressive('Смелый', 'Больше акций ради роста');

  const RiskProfile(this.label, this.hint);
  final String label;
  final String hint;

  static RiskProfile parse(String s) => RiskProfile.values.firstWhere(
    (r) => r.name == s,
    orElse: () => throw FormatException('risk_profile: $s'),
  );
}

/// Доля модельного плана (`IdeaAllocation`).
class IdeaAllocation {
  const IdeaAllocation({
    required this.code,
    required this.title,
    required this.sharePercent,
    required this.monthlyAmount,
    required this.expectedRate,
    required this.rateRange,
    required this.riskLevel,
    required this.liquidity,
    required this.why,
    required this.howToBuy,
  });

  factory IdeaAllocation.fromJson(Json j) {
    final monthly = readStringOrNull(j, 'monthly_amount');
    return IdeaAllocation(
      code: readString(j, 'code'),
      title: readString(j, 'title'),
      sharePercent: readInt(j, 'share_percent'),
      monthlyAmount: monthly == null ? null : Money.fromApi(monthly),
      expectedRate: readString(j, 'expected_rate_percent'),
      rateRange: readString(j, 'rate_range'),
      riskLevel: readString(j, 'risk_level'),
      liquidity: readString(j, 'liquidity'),
      why: readString(j, 'why'),
      howToBuy: _strings(j, 'how_to_buy'),
    );
  }

  final String code;
  final String title;
  final int sharePercent;
  final Money? monthlyAmount;
  final String expectedRate;
  final String rateRange;
  final String riskLevel;
  final String liquidity;
  final String why;
  final List<String> howToBuy;
}

class MarketSource {
  const MarketSource(this.title, this.url);
  factory MarketSource.fromJson(Json j) =>
      MarketSource(readString(j, 'title'), readString(j, 'url'));
  final String title;
  final String url;
}

/// Модельный план (`InvestmentIdeasResponse`).
class InvestmentPlan {
  const InvestmentPlan({
    required this.goalId,
    required this.goalTitle,
    required this.risk,
    required this.horizonMonths,
    required this.horizonLabel,
    required this.horizonNote,
    required this.monthlyContribution,
    required this.expectedRate,
    required this.allocations,
    required this.steps,
    required this.warnings,
    required this.asOf,
    required this.keyRate,
    required this.marketSummary,
    required this.sources,
    required this.learnCourseSlug,
    required this.disclaimer,
  });

  factory InvestmentPlan.fromJson(Json j) {
    final goal = j['goal'] == null ? null : readObject(j, 'goal');
    final monthly = readStringOrNull(j, 'monthly_contribution');
    final market = readObject(j, 'market');
    final plan = InvestmentPlan(
      goalId: goal == null ? null : readString(goal, 'id'),
      goalTitle: goal == null ? null : readString(goal, 'title'),
      risk: RiskProfile.parse(readString(j, 'risk_profile')),
      horizonMonths: readInt(j, 'horizon_months'),
      horizonLabel: readString(j, 'horizon_label'),
      horizonNote: readString(j, 'horizon_note'),
      monthlyContribution: monthly == null ? null : Money.fromApi(monthly),
      expectedRate: readString(j, 'expected_annual_rate_percent'),
      allocations: readList(j, 'allocations', IdeaAllocation.fromJson),
      steps: _strings(j, 'steps'),
      warnings: _strings(j, 'warnings'),
      asOf: readString(market, 'as_of'),
      keyRate: readString(market, 'key_rate_percent'),
      marketSummary: readString(market, 'summary'),
      sources: readList(market, 'sources', MarketSource.fromJson),
      learnCourseSlug: readString(j, 'learn_course_slug'),
      disclaimer: readString(j, 'disclaimer'),
    );
    final total = plan.allocations.fold<int>(0, (s, a) => s + a.sharePercent);
    if (total != 100) throw const FormatException('allocations: sum != 100');
    return plan;
  }

  final String? goalId;
  final String? goalTitle;
  final RiskProfile risk;
  final int horizonMonths;
  final String horizonLabel;
  final String horizonNote;
  final Money? monthlyContribution;
  final String expectedRate;
  final List<IdeaAllocation> allocations;
  final List<String> steps;
  final List<String> warnings;
  final String asOf;
  final String keyRate;
  final String marketSummary;
  final List<MarketSource> sources;
  final String learnCourseSlug;
  final String disclaimer;
}

/// Одна покупка подбора (`PurchaseOrder`).
class PurchaseOrder {
  const PurchaseOrder({
    required this.classCode,
    required this.classTitle,
    required this.kind,
    required this.secid,
    required this.name,
    required this.lots,
    required this.lotSize,
    required this.lotPrice,
    required this.cost,
    required this.yieldPercent,
    required this.maturity,
    required this.sector,
    required this.reason,
  });

  factory PurchaseOrder.fromJson(Json j) {
    final lotPrice = readStringOrNull(j, 'lot_price');
    return PurchaseOrder(
      classCode: readString(j, 'class'),
      classTitle: readString(j, 'class_title'),
      kind: readString(j, 'kind'),
      secid: readStringOrNull(j, 'secid'),
      name: readString(j, 'name'),
      lots: readInt(j, 'lots'),
      lotSize: readInt(j, 'lot_size'),
      lotPrice: lotPrice == null ? null : Money.fromApi(lotPrice),
      cost: Money.fromApi(readString(j, 'cost')),
      yieldPercent: readStringOrNull(j, 'yield_percent'),
      maturity: readStringOrNull(j, 'maturity_date'),
      sector: readStringOrNull(j, 'sector'),
      reason: readString(j, 'reason'),
    );
  }

  final String classCode;
  final String classTitle;
  final String kind; // deposit, fund, share, bond
  final String? secid;
  final String name;
  final int lots;
  final int lotSize;
  final Money? lotPrice;
  final Money cost;
  final String? yieldPercent;
  final String? maturity;
  final String? sector;
  final String reason;
}

class PurchaseClass {
  const PurchaseClass({
    required this.code,
    required this.title,
    required this.targetPercent,
    required this.target,
    required this.actual,
  });

  factory PurchaseClass.fromJson(Json j) => PurchaseClass(
    code: readString(j, 'class'),
    title: readString(j, 'title'),
    targetPercent: readInt(j, 'target_percent'),
    target: Money.fromApi(readString(j, 'target_amount')),
    actual: Money.fromApi(readString(j, 'actual_amount')),
  );

  final String code;
  final String title;
  final int targetPercent;
  final Money target;
  final Money actual;
}

/// Подбор бумаг на сумму (`InvestmentPurchaseResponse`).
class PurchasePlan {
  const PurchasePlan({
    required this.amount,
    required this.amountFromPortfolio,
    required this.orders,
    required this.classes,
    required this.invested,
    required this.cashLeft,
    required this.notes,
    required this.sourceName,
    required this.fetchedAt,
    required this.stale,
    required this.disclaimer,
  });

  factory PurchasePlan.fromJson(Json j) {
    final source = readObject(j, 'source');
    final fetched = readString(source, 'fetched_at');
    return PurchasePlan(
      amount: Money.fromApi(readString(j, 'amount')),
      amountFromPortfolio: readString(j, 'amount_source') == 'portfolio',
      orders: readList(j, 'orders', PurchaseOrder.fromJson),
      classes: readList(j, 'classes', PurchaseClass.fromJson),
      invested: Money.fromApi(readString(j, 'invested')),
      cashLeft: Money.fromApi(readString(j, 'cash_left')),
      notes: _strings(j, 'notes'),
      sourceName: readString(source, 'name'),
      fetchedAt: fetched.isEmpty ? null : DateTime.tryParse(fetched),
      stale: readBool(source, 'stale'),
      disclaimer: readString(j, 'disclaimer'),
    );
  }

  final Money amount;
  final bool amountFromPortfolio;
  final List<PurchaseOrder> orders;
  final List<PurchaseClass> classes;
  final Money invested;
  final Money cashLeft;
  final List<String> notes;
  final String sourceName;
  final DateTime? fetchedAt;
  final bool stale;
  final String disclaimer;
}

List<String> _strings(Json j, String key) {
  final v = j[key];
  if (v is! List) throw FormatException('$key: expected array');
  return [
    for (final e in v)
      if (e is String) e else throw FormatException('$key: expected strings'),
  ];
}

/// Параметры подсказки: цель (или срок по умолчанию) и риск-профиль.
class InvestQuery {
  const InvestQuery({this.goalId, this.risk = RiskProfile.balanced});

  final String? goalId;
  final RiskProfile risk;

  Map<String, Object?> toQuery() => {'goal_id': ?goalId, 'risk': risk.name};

  @override
  bool operator ==(Object other) =>
      other is InvestQuery && other.goalId == goalId && other.risk == risk;

  @override
  int get hashCode => Object.hash(goalId, risk);
}

class InvestRepository {
  const InvestRepository(this._api);
  final ApiClient _api;

  Future<InvestmentPlan> plan(InvestQuery q) async => InvestmentPlan.fromJson(
    await _api.get('/investment-ideas', query: q.toQuery()),
  );

  Future<PurchasePlan> purchase(InvestQuery q) async => PurchasePlan.fromJson(
    await _api.get('/investment-ideas/purchase', query: q.toQuery()),
  );
}

final investRepositoryProvider = Provider<InvestRepository>(
  (ref) => InvestRepository(ref.watch(apiClientProvider)),
);

/// Выбор на экране «Куда вложить»: цель и профиль. По умолчанию — первая цель, умеренный профиль.
class InvestSelection extends Notifier<InvestQuery?> {
  @override
  InvestQuery? build() {
    ref.watch(currentUserIdProvider);
    return null; // null — ещё не выбирали: берётся первая цель
  }

  void setGoal(String? goalId) => state = InvestQuery(
    goalId: goalId,
    risk: state?.risk ?? RiskProfile.balanced,
  );

  void setRisk(RiskProfile risk, {String? currentGoalId}) =>
      state = InvestQuery(goalId: state?.goalId ?? currentGoalId, risk: risk);
}

final investSelectionProvider = NotifierProvider<InvestSelection, InvestQuery?>(
  InvestSelection.new,
);

/// Итоговый запрос: явный выбор или первая цель пользователя.
final investQueryProvider = FutureProvider.autoDispose<InvestQuery>((
  ref,
) async {
  final selected = ref.watch(investSelectionProvider);
  if (selected != null) return selected;
  final goals = await ref.watch(goalsProvider.future);
  return InvestQuery(goalId: goals.firstOrNull?.id);
});

final investPlanProvider = FutureProvider.autoDispose<InvestmentPlan>((
  ref,
) async {
  ref.watch(currentUserIdProvider);
  final q = await ref.watch(investQueryProvider.future);
  return ref.watch(investRepositoryProvider).plan(q);
});

final investPurchaseProvider = FutureProvider.autoDispose<PurchasePlan>((
  ref,
) async {
  ref.watch(currentUserIdProvider);
  final q = await ref.watch(investQueryProvider.future);
  return ref.watch(investRepositoryProvider).purchase(q);
});
