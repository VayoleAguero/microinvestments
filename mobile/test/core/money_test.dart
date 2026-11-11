import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/core/money/money.dart';

void main() {
  group('tryParseInput', () {
    final ok = {
      '1500': '1500.00',
      '1500,5': '1500.50',
      '1500.5': '1500.50',
      '1500.05': '1500.05',
      ' 15 ': '15.00',
      '0': '0.00',
      '0,01': '0.01',
      '999999999999.99': '999999999999.99',
    };
    ok.forEach((input, want) {
      test('"$input" → $want', () {
        expect(Money.tryParseInput(input)?.value, want);
      });
    });

    for (final bad in [
      '',
      '1 500',
      '0.001',
      '01',
      '-5',
      '+5',
      '1e3',
      '1500.',
      '.5',
      '1,500.00',
      '1000000000000',
      'NaN',
      '١٢',
    ]) {
      test('"$bad" отклоняется', () {
        expect(Money.tryParseInput(bad), isNull);
      });
    }
  });

  group('fromApi', () {
    test('принимает ровно 2 знака', () {
      expect(Money.fromApi('1500.00').value, '1500.00');
      expect(Money.fromApi('10000000000000.00').value, '10000000000000.00');
    });
    for (final bad in ['1500', '1500.0', '1500.000', '-1.00', '1e3', '']) {
      test('"$bad" — FormatException', () {
        expect(() => Money.fromApi(bad), throwsFormatException);
      });
    }
  });

  group('format без double', () {
    final cases = {
      '0.00': '0,00 ₽',
      '5.10': '5,10 ₽',
      '1500.00': '1 500,00 ₽',
      '119803.34': '119 803,34 ₽',
      '1000000.01': '1 000 000,01 ₽',
      // больше, чем точно представимо в double: точность не теряется
      '99999999999999.99': '99 999 999 999 999,99 ₽',
    };
    cases.forEach((v, want) {
      test(v, () => expect(Money.fromApi(v).format(), want));
    });
    test('без знака валюты', () {
      expect(Money.fromApi('1500.00').format(currency: false), '1 500,00');
    });
  });

  test('копейки, сравнение и доля', () {
    final a = Money.fromApi('1500.00'), b = Money.fromApi('120000.00');
    expect(a.kopecks, BigInt.from(150000));
    expect(a.compareTo(b), lessThan(0));
    expect(a.percentOf(b), 1);
    expect(b.percentOf(a), 100);
    expect(a.percentOf(Money.zero), 0);
    expect(Money.tryParseInput('1500'), Money.fromApi('1500.00'));
    expect(Money.zero.isZero, isTrue);
  });
}
