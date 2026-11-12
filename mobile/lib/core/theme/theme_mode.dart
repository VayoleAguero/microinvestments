import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Выбор темы хранится только на устройстве (не секрет и не персональные данные;
/// используется уже подключённый flutter_secure_storage, чтобы не добавлять зависимость).
abstract interface class ThemeModeStore {
  Future<ThemeMode> read();
  Future<void> write(ThemeMode mode);
}

class SecureThemeModeStore implements ThemeModeStore {
  SecureThemeModeStore([FlutterSecureStorage? storage])
    : _storage = storage ?? const FlutterSecureStorage();

  static const _key = 'theme_mode';
  final FlutterSecureStorage _storage;

  @override
  Future<ThemeMode> read() async {
    try {
      final v = await _storage.read(key: _key);
      return ThemeMode.values.firstWhere(
        (m) => m.name == v,
        orElse: () => ThemeMode.system,
      );
    } on Object {
      return ThemeMode.system; // хранилище недоступно — системная тема
    }
  }

  @override
  Future<void> write(ThemeMode mode) =>
      _storage.write(key: _key, value: mode.name);
}

/// В памяти — для тестов.
class MemoryThemeModeStore implements ThemeModeStore {
  MemoryThemeModeStore([this.mode = ThemeMode.system]);

  ThemeMode mode;

  @override
  Future<ThemeMode> read() async => mode;

  @override
  Future<void> write(ThemeMode mode) async => this.mode = mode;
}

final themeModeStoreProvider = Provider<ThemeModeStore>(
  (ref) => SecureThemeModeStore(),
);

/// Текущая тема: системная, пока не прочитан сохранённый выбор.
final themeModeProvider = NotifierProvider<ThemeModeNotifier, ThemeMode>(
  ThemeModeNotifier.new,
);

class ThemeModeNotifier extends Notifier<ThemeMode> {
  @override
  ThemeMode build() {
    ref.read(themeModeStoreProvider).read().then((m) {
      if (ref.mounted && !_changed) state = m;
    });
    return ThemeMode.system;
  }

  bool _changed = false;

  Future<void> set(ThemeMode mode) async {
    _changed = true;
    state = mode;
    await ref.read(themeModeStoreProvider).write(mode);
  }
}
