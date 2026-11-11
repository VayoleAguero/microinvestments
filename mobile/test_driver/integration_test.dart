import 'dart:io';

import 'package:integration_test/integration_test_driver_extended.dart';

/// Драйвер для `flutter drive`: сохраняет скриншоты сценария в docs/screenshots.
Future<void> main() => integrationDriver(
  onScreenshot: (name, bytes, [args]) async {
    final file = File('../docs/screenshots/$name.png');
    await file.create(recursive: true);
    await file.writeAsBytes(bytes);
    return true;
  },
);
