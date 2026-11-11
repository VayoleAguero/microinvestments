import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_error.dart';
import '../../auth/application/session.dart';
import '../data/portfolio_repository.dart';

/// История операций с подгрузкой страниц по `has_more`.
class HistoryState {
  const HistoryState({
    this.items = const [],
    this.hasMore = true,
    this.loading = false,
    this.error,
  });

  final List<VirtualTransaction> items;
  final bool hasMore;
  final bool loading;
  final Object? error;

  bool get initialLoading => loading && items.isEmpty;
}

final historyProvider =
    NotifierProvider.autoDispose<HistoryController, HistoryState>(
      HistoryController.new,
    );

class HistoryController extends Notifier<HistoryState> {
  static const pageSize = 20;

  @override
  HistoryState build() {
    ref.watch(currentUserIdProvider);
    Future.microtask(loadMore);
    return const HistoryState(loading: true);
  }

  bool _inFlight = false;

  Future<void> loadMore() async {
    if (_inFlight || !state.hasMore) return;
    _inFlight = true;
    state = HistoryState(
      items: state.items,
      hasMore: state.hasMore,
      loading: true,
    );
    try {
      final portfolio = await ref.read(portfolioProvider.future);
      final page = await ref
          .read(portfolioRepositoryProvider)
          .transactions(
            portfolio.id,
            limit: pageSize,
            offset: state.items.length,
          );
      if (!ref.mounted) return;
      state = HistoryState(
        items: [...state.items, ...page.items],
        hasMore: page.hasMore,
      );
    } on Object catch (e) {
      if (!ref.mounted) return;
      state = HistoryState(
        items: state.items,
        hasMore: state.hasMore,
        error: e is ApiError ? e : const ApiError(code: ApiErrorCode.unknown),
      );
    } finally {
      _inFlight = false;
    }
  }
}
