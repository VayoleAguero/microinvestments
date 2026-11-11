import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../../../core/network/json.dart';
import '../../../core/providers.dart';
import '../../auth/application/session.dart';

/// Модуль в списке. Правильные ответы API не возвращает и клиент их не знает.
class ModuleSummary {
  const ModuleSummary({
    required this.id,
    required this.title,
    required this.order,
    required this.passed,
  });

  factory ModuleSummary.fromJson(Json json) => ModuleSummary(
    id: readString(json, 'id'),
    title: readString(json, 'title'),
    order: readInt(json, 'display_order'),
    passed: readString(json, 'status') == 'passed',
  );

  final String id;
  final String title;
  final int order;
  final bool passed;
}

class QuizOption {
  const QuizOption(this.id, this.label);
  factory QuizOption.fromJson(Json j) =>
      QuizOption(readString(j, 'id'), readString(j, 'label'));
  final String id;
  final String label;
}

class QuizQuestion {
  const QuizQuestion(this.id, this.prompt, this.options);
  factory QuizQuestion.fromJson(Json j) => QuizQuestion(
    readString(j, 'id'),
    readString(j, 'prompt'),
    readList(j, 'options', QuizOption.fromJson),
  );
  final String id;
  final String prompt;
  final List<QuizOption> options;
}

class ModuleDetail {
  const ModuleDetail({
    required this.id,
    required this.title,
    required this.body,
    required this.passed,
    required this.questions,
  });

  factory ModuleDetail.fromJson(Json json) => ModuleDetail(
    id: readString(json, 'id'),
    title: readString(json, 'title'),
    body: readString(json, 'body'),
    passed: readString(json, 'status') == 'passed',
    questions: readList(json, 'questions', QuizQuestion.fromJson),
  );

  final String id;
  final String title;
  final String body;
  final bool passed;
  final List<QuizQuestion> questions;
}

/// Достижение, выданное попыткой (`EarnedAchievement`).
class EarnedAchievement {
  const EarnedAchievement(this.code, this.title, this.description);
  factory EarnedAchievement.fromJson(Json j) => EarnedAchievement(
    readString(j, 'code'),
    readString(j, 'title'),
    readString(j, 'description'),
  );
  final String code;
  final String title;
  final String description;
}

/// Результат попытки — оценку выполнил сервер.
class AttemptResult {
  const AttemptResult({
    required this.attemptId,
    required this.score,
    required this.total,
    required this.passed,
    required this.newAchievements,
  });

  factory AttemptResult.fromJson(Json json) => AttemptResult(
    attemptId: readString(json, 'attempt_id'),
    score: readInt(json, 'score'),
    total: readInt(json, 'total'),
    passed: readBool(json, 'passed'),
    newAchievements: readList(
      json,
      'new_achievements',
      EarnedAchievement.fromJson,
    ),
  );

  final String attemptId;
  final int score;
  final int total;
  final bool passed;
  final List<EarnedAchievement> newAchievements;
}

class LearningProgress {
  const LearningProgress(this.total, this.passed, this.percent);
  factory LearningProgress.fromJson(Json j) => LearningProgress(
    readInt(j, 'total_modules'),
    readInt(j, 'passed_modules'),
    readInt(j, 'progress_percent'),
  );
  final int total;
  final int passed;
  final int percent;
}

class LearningRepository {
  const LearningRepository(this._api);
  final ApiClient _api;

  Future<List<ModuleSummary>> modules() async => ApiPage.fromJson(
    await _api.get('/learning/modules', query: {'limit': 100}),
    ModuleSummary.fromJson,
  ).items;

  Future<ModuleDetail> module(String id) async =>
      ModuleDetail.fromJson(await _api.get('/learning/modules/$id'));

  /// [answers] — question_id → option_id. Ключ попытки создаётся один раз на отправку.
  Future<AttemptResult> submit(
    String moduleId,
    Map<String, String> answers,
    String idempotencyKey,
  ) async {
    final r = await _api.post(
      '/learning/modules/$moduleId/attempts',
      body: {
        'answers': [
          for (final e in answers.entries)
            {'question_id': e.key, 'option_id': e.value},
        ],
      },
      idempotencyKey: idempotencyKey,
    );
    return AttemptResult.fromJson(r.body);
  }

  Future<LearningProgress> progress() async =>
      LearningProgress.fromJson(await _api.get('/learning/progress'));
}

final learningRepositoryProvider = Provider<LearningRepository>(
  (ref) => LearningRepository(ref.watch(apiClientProvider)),
);

final modulesProvider = FutureProvider.autoDispose<List<ModuleSummary>>((
  ref,
) async {
  ref.watch(currentUserIdProvider);
  return ref.watch(learningRepositoryProvider).modules();
});

final moduleProvider = FutureProvider.autoDispose.family<ModuleDetail, String>((
  ref,
  id,
) async {
  ref.watch(currentUserIdProvider);
  return ref.watch(learningRepositoryProvider).module(id);
});

final progressProvider = FutureProvider.autoDispose<LearningProgress>((
  ref,
) async {
  ref.watch(currentUserIdProvider);
  return ref.watch(learningRepositoryProvider).progress();
});
