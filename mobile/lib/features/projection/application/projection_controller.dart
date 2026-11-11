import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../auth/application/session.dart';
import '../data/projection_repository.dart';

/// Последний расчёт: `null` — ещё не считали. Расчёт не меняет данных на сервере,
/// поэтому «Повторить» после 503 безопасно отправляет тот же запрос.
class ProjectionState {
  const ProjectionState({this.input, this.result});
  final ProjectionInput? input;
  final AsyncValue<Projection>? result;
}

final projectionProvider =
    NotifierProvider<ProjectionController, ProjectionState>(
      ProjectionController.new,
    );

class ProjectionController extends Notifier<ProjectionState> {
  @override
  ProjectionState build() {
    ref.watch(currentUserIdProvider);
    return const ProjectionState();
  }

  /// Возвращает `true` при успешном расчёте.
  Future<bool> calculate(ProjectionInput input) async {
    if (state.result?.isLoading ?? false) return false;
    state = ProjectionState(input: input, result: const AsyncLoading());
    final result = await AsyncValue.guard(
      () => ref.read(projectionRepositoryProvider).calculate(input),
    );
    if (!ref.mounted) return false;
    state = ProjectionState(input: input, result: result);
    return result.hasValue;
  }
}
