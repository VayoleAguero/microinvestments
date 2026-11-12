import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_error.dart';
import '../../../core/network/idempotency.dart';
import '../../achievements/data/achievements_repository.dart';
import '../../auth/application/session.dart';
import '../../streak/data/streak_repository.dart';
import '../data/learning_repository.dart';

/// Состояние прохождения теста модуля. Оценку выполняет сервер; клиент знает только
/// выбранные варианты, но не правильные ответы.
class QuizState {
  const QuizState({
    this.answers = const {},
    this.key,
    this.submitting = false,
    this.error,
    this.result,
  });

  /// question_id → option_id.
  final Map<String, String> answers;

  /// Ключ идемпотентности текущей отправки: создаётся при первой отправке набора
  /// ответов и переиспользуется при повторе после сбоя сети.
  final String? key;
  final bool submitting;
  final ApiError? error;
  final AttemptResult? result;

  QuizState copyWith({
    Map<String, String>? answers,
    String? key,
    bool clearKey = false,
    bool? submitting,
    ApiError? error,
    bool clearError = false,
    AttemptResult? result,
  }) => QuizState(
    answers: answers ?? this.answers,
    key: clearKey ? null : (key ?? this.key),
    submitting: submitting ?? this.submitting,
    error: clearError ? null : (error ?? this.error),
    result: result ?? this.result,
  );
}

final quizProvider = NotifierProvider.family<QuizController, QuizState, String>(
  QuizController.new,
);

class QuizController extends Notifier<QuizState> {
  QuizController(this.moduleId);

  final String moduleId;

  @override
  QuizState build() {
    ref.watch(currentUserIdProvider);
    return const QuizState();
  }

  /// Выбор варианта. Изменение ответов — новая попытка: прежний ключ сбрасывается.
  void select(String questionId, String optionId) {
    if (state.submitting || state.result != null) return;
    if (state.answers[questionId] == optionId) return;
    state = state.copyWith(
      answers: {...state.answers, questionId: optionId},
      clearKey: true,
      clearError: true,
    );
  }

  bool isComplete(int questions) => state.answers.length == questions;

  Future<void> submit() async {
    if (state.submitting || state.result != null) return;
    final key = state.key ?? ref.read(idempotencyKeyGeneratorProvider)();
    state = state.copyWith(key: key, submitting: true, clearError: true);
    try {
      final result = await ref
          .read(learningRepositoryProvider)
          .submit(moduleId, state.answers, key);
      if (!ref.mounted) return;
      state = state.copyWith(submitting: false, result: result);
      ref
        ..invalidate(courseProvider)
        ..invalidate(moduleProvider(moduleId))
        ..invalidate(progressProvider)
        ..invalidate(achievementsProvider)
        ..invalidate(streakProvider);
    } on ApiError catch (e) {
      if (!ref.mounted) return;
      // Ключ сохраняется только если исход неизвестен или ошибка сервера —
      // повтор с ним безопасен. Иначе следующая отправка получит новый ключ.
      final keep =
          e.outcomeUnknown ||
          e.code == ApiErrorCode.internal ||
          e.code == ApiErrorCode.badGateway;
      state = state.copyWith(submitting: false, error: e, clearKey: !keep);
    }
  }

  /// «Пройти ещё раз»: новая попытка с чистыми ответами и новым ключом.
  void restart() => state = const QuizState();
}
