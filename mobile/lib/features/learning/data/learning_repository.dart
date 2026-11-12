import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../../../core/network/json.dart';
import '../../../core/providers.dart';
import '../../auth/application/session.dart';

/// Статус урока для пользователя (`ModuleStatus`). Урок открывается после
/// прохождения предыдущего; заблокированный можно прочитать, но не сдать.
enum ModuleStatus {
  notStarted,
  passed,
  locked;

  static ModuleStatus parse(String s) => switch (s) {
    'passed' => ModuleStatus.passed,
    'locked' => ModuleStatus.locked,
    _ => ModuleStatus.notStarted,
  };
}

/// Урок в списке. Правильные ответы API не возвращает и клиент их не знает.
class ModuleSummary {
  const ModuleSummary({
    required this.id,
    required this.title,
    required this.order,
    this.status = ModuleStatus.notStarted,
    this.unitId = '',
    this.summary = '',
    this.minutes = 3,
  });

  factory ModuleSummary.fromJson(Json json) => ModuleSummary(
    id: readString(json, 'id'),
    title: readString(json, 'title'),
    order: readInt(json, 'display_order'),
    status: ModuleStatus.parse(readString(json, 'status')),
    unitId: readString(json, 'unit_id'),
    summary: readString(json, 'summary'),
    minutes: readInt(json, 'estimated_minutes'),
  );

  final String id;
  final String title;
  final int order;
  final ModuleStatus status;
  final String unitId;
  final String summary;
  final int minutes;

  bool get passed => status == ModuleStatus.passed;
  bool get locked => status == ModuleStatus.locked;
}

/// Вид карточки урока (`LessonCard.kind`).
enum CardKind {
  text,
  example,
  tip,
  term,
  warning;

  static CardKind parse(String s) =>
      CardKind.values.firstWhere((k) => k.name == s, orElse: () => text);
}

class LessonCard {
  const LessonCard(this.kind, this.title, this.body);
  factory LessonCard.fromJson(Json j) => LessonCard(
    CardKind.parse(readString(j, 'kind')),
    readString(j, 'title'),
    readString(j, 'body'),
  );
  final CardKind kind;
  final String title;
  final String body;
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

  String labelOf(String optionId) => options
      .firstWhere(
        (o) => o.id == optionId,
        orElse: () => const QuizOption('', '—'),
      )
      .label;
}

class ModuleDetail {
  const ModuleDetail({
    required this.id,
    required this.title,
    required this.body,
    required this.questions,
    this.status = ModuleStatus.notStarted,
    this.summary = '',
    this.minutes = 3,
    this.cards = const [],
  });

  factory ModuleDetail.fromJson(Json json) => ModuleDetail(
    id: readString(json, 'id'),
    title: readString(json, 'title'),
    body: readString(json, 'body'),
    status: ModuleStatus.parse(readString(json, 'status')),
    summary: readString(json, 'summary'),
    minutes: readInt(json, 'estimated_minutes'),
    cards: readList(json, 'cards', LessonCard.fromJson),
    questions: readList(json, 'questions', QuizQuestion.fromJson),
  );

  final String id;
  final String title;
  final String body;
  final ModuleStatus status;
  final String summary;
  final int minutes;
  final List<LessonCard> cards;
  final List<QuizQuestion> questions;

  bool get passed => status == ModuleStatus.passed;
  bool get locked => status == ModuleStatus.locked;
}

/// Раздел курса.
class CourseUnit {
  const CourseUnit({
    required this.id,
    required this.title,
    required this.description,
    required this.modules,
  });

  factory CourseUnit.fromJson(Json j) => CourseUnit(
    id: readString(j, 'id'),
    title: readString(j, 'title'),
    description: readString(j, 'description'),
    modules: readList(j, 'modules', ModuleSummary.fromJson),
  );

  final String id;
  final String title;
  final String description;
  final List<ModuleSummary> modules;

  int get passedModules => modules.where((m) => m.passed).length;
}

class Course {
  const Course(this.units);
  factory Course.fromJson(Json j) =>
      Course(readList(j, 'units', CourseUnit.fromJson));
  final List<CourseUnit> units;

  List<ModuleSummary> get modules => [for (final u in units) ...u.modules];

  /// Урок, который нужно пройти перед [moduleId] (для сообщения о блокировке).
  ModuleSummary? previousOf(String moduleId) {
    final all = modules;
    final i = all.indexWhere((m) => m.id == moduleId);
    return i > 0 ? all[i - 1] : null;
  }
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

/// Разбор одного вопроса уже отправленной попытки (`QuestionResult`).
/// Правильный вариант и пояснение сервер отдаёт только здесь — после сдачи.
class QuestionResult {
  const QuestionResult({
    required this.questionId,
    required this.selectedOptionId,
    required this.correct,
    required this.correctOptionId,
    required this.explanation,
  });

  factory QuestionResult.fromJson(Json j) => QuestionResult(
    questionId: readString(j, 'question_id'),
    selectedOptionId: readString(j, 'selected_option_id'),
    correct: readBool(j, 'correct'),
    correctOptionId: readString(j, 'correct_option_id'),
    explanation: readString(j, 'explanation'),
  );

  final String questionId;
  final String selectedOptionId;
  final bool correct;
  final String correctOptionId;
  final String explanation;
}

/// Результат попытки — оценку выполнил сервер.
class AttemptResult {
  const AttemptResult({
    required this.attemptId,
    required this.score,
    required this.total,
    required this.passed,
    required this.newAchievements,
    this.results = const [],
    this.streak,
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
    results: readList(json, 'results', QuestionResult.fromJson),
    streak: json['streak'] is Map<String, dynamic>
        ? AttemptStreak.fromJson(json['streak'] as Json)
        : null,
  );

  final String attemptId;
  final int score;
  final int total;
  final bool passed;
  final List<EarnedAchievement> newAchievements;
  final List<QuestionResult> results;

  /// Серия дней после попытки (`AttemptStreak`).
  final AttemptStreak? streak;
}

/// Серия в ответе на попытку.
class AttemptStreak {
  const AttemptStreak(this.current, this.extendedToday);
  factory AttemptStreak.fromJson(Json j) => AttemptStreak(
    readInt(j, 'current_streak'),
    readBool(j, 'extended_today'),
  );
  final int current;
  final bool extendedToday;
}

class LearningProgress {
  const LearningProgress(
    this.total,
    this.passed,
    this.percent, [
    this.totalUnits = 0,
    this.passedUnits = 0,
  ]);
  factory LearningProgress.fromJson(Json j) => LearningProgress(
    readInt(j, 'total_modules'),
    readInt(j, 'passed_modules'),
    readInt(j, 'progress_percent'),
    readInt(j, 'total_units'),
    readInt(j, 'passed_units'),
  );
  final int total;
  final int passed;
  final int percent;
  final int totalUnits;
  final int passedUnits;
}

class LearningRepository {
  const LearningRepository(this._api);
  final ApiClient _api;

  Future<List<ModuleSummary>> modules() async => ApiPage.fromJson(
    await _api.get('/learning/modules', query: {'limit': 100}),
    ModuleSummary.fromJson,
  ).items;

  Future<Course> course() async =>
      Course.fromJson(await _api.get('/learning/course'));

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

final courseProvider = FutureProvider.autoDispose<Course>((ref) async {
  ref.watch(currentUserIdProvider);
  return ref.watch(learningRepositoryProvider).course();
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
