import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/date_symbol_data_local.dart';

import 'app.dart';
import 'core/config/app_config.dart';
import 'core/providers.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  // В приложении только иконки и иллюстрации-рисунки: кэш картинок на 100 МБ по умолчанию не нужен,
  // 16 МБ хватает и бережёт память телефонов с 1 ГБ RAM.
  PaintingBinding.instance.imageCache.maximumSizeBytes = 16 << 20;
  await initializeDateFormatting('ru');
  final AppConfig config;
  try {
    config = AppConfig.fromEnvironment();
  } on StateError catch (e) {
    runApp(ConfigErrorApp(e.message));
    return;
  }
  runApp(
    ProviderScope(
      // Автоповторы провайдеров Riverpod отключены: повтор — только по действию пользователя.
      retry: (_, _) => null,
      overrides: [appConfigProvider.overrideWithValue(config)],
      child: const MicroInvestApp(),
    ),
  );
}
