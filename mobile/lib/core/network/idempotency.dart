import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:uuid/uuid.dart';

typedef KeyGenerator = String Function();

/// Генератор ключей `Idempotency-Key` (UUID v4). Ключ создаётся один раз на операцию
/// и переиспользуется при повторе. Подменяется в тестах.
final idempotencyKeyGeneratorProvider = Provider<KeyGenerator>(
  (ref) =>
      () => const Uuid().v4(),
);
