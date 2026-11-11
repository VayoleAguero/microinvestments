import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../../../core/widgets/error_view.dart';
import '../../../core/widgets/loading_view.dart';
import '../application/history_controller.dart';

/// История виртуальных операций с подгрузкой при прокрутке (`has_more`).
class HistoryScreen extends ConsumerStatefulWidget {
  const HistoryScreen({super.key});

  @override
  ConsumerState<HistoryScreen> createState() => _HistoryScreenState();
}

class _HistoryScreenState extends ConsumerState<HistoryScreen> {
  final _scroll = ScrollController();
  static final _date = DateFormat('d MMMM y, HH:mm', 'ru');

  @override
  void initState() {
    super.initState();
    _scroll.addListener(() {
      if (_scroll.position.extentAfter < 300) {
        ref.read(historyProvider.notifier).loadMore();
      }
    });
  }

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final s = ref.watch(historyProvider);
    final controller = ref.read(historyProvider.notifier);
    Widget body;
    if (s.initialLoading) {
      body = const LoadingView();
    } else if (s.items.isEmpty && s.error != null) {
      body = ErrorView(error: s.error!, onRetry: controller.loadMore);
    } else if (s.items.isEmpty) {
      body = const Center(
        child: Padding(
          padding: EdgeInsets.all(24),
          child: Text(
            'Операций пока нет.\nДобавьте первый виртуальный взнос.',
            textAlign: TextAlign.center,
          ),
        ),
      );
    } else {
      body = ListView.builder(
        controller: _scroll,
        itemCount: s.items.length + 1,
        itemBuilder: (context, i) {
          if (i == s.items.length) {
            if (s.loading) {
              return const Padding(
                padding: EdgeInsets.all(16),
                child: Center(child: CircularProgressIndicator()),
              );
            }
            if (s.error != null) {
              return ListTile(
                title: Text(errorMessage(s.error!)),
                trailing: TextButton(
                  onPressed: controller.loadMore,
                  child: const Text('Повторить'),
                ),
              );
            }
            return const SizedBox(height: 16);
          }
          final t = s.items[i];
          return ListTile(
            leading: const Icon(Icons.add_circle_outline),
            title: Text('Виртуальный взнос ${t.amount.format()}'),
            subtitle: Text(_date.format(t.createdAt.toLocal())),
          );
        },
      );
    }
    return Scaffold(
      appBar: AppBar(title: const Text('История операций')),
      body: body,
    );
  }
}
