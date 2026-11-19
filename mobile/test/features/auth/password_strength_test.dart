import 'package:flutter_test/flutter_test.dart';
import 'package:microinvest_edu/features/auth/presentation/auth_form_screen.dart';

void main() {
  test('надёжность пароля: короткий → 0, длинный → 1, буквы и цифры → 2, ещё и символы → 3', () {
    expect(PasswordStrength.score('short1'), 0);
    expect(PasswordStrength.score('onlyletters'), 1);
    expect(PasswordStrength.score('letters1234'), 2);
    expect(PasswordStrength.score('Letters1234!'), 3);
    expect(PasswordStrength.score('пароль-на-русском-2026'), 3);
  });
}
