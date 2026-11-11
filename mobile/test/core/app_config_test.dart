import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/config/app_config.dart';

void main() {
  group('AppConfig.parseBaseUrl', () {
    test('debug принимает http для эмулятора и убирает завершающий /', () {
      final uri = AppConfig.parseBaseUrl(
        'http://10.0.2.2:8080/',
        release: false,
      );
      expect(uri.toString(), 'http://10.0.2.2:8080');
    });

    test('release принимает https', () {
      final uri = AppConfig.parseBaseUrl(
        'https://api.example.org',
        release: true,
      );
      expect(uri.scheme, 'https');
      expect(uri.host, 'api.example.org');
    });

    test('release отказывается от http', () {
      expect(
        () => AppConfig.parseBaseUrl('http://10.0.2.2:8080', release: true),
        throwsA(isA<StateError>()),
      );
    });

    for (final bad in [
      '',
      '   ',
      '10.0.2.2:8080',
      'ftp://host',
      'http://',
      'http://h/?x=1',
      'https://user:pw@host',
    ]) {
      test('отклоняет "$bad"', () {
        expect(
          () => AppConfig.parseBaseUrl(bad, release: false),
          throwsA(isA<StateError>()),
        );
      });
    }
  });
}
