# MicroInvest Edu — мобильный клиент (Flutter)

Учебный симулятор: все суммы виртуальные. Клиент работает только с Go API (`/api/v1`).

```bash
flutter pub get
flutter run -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080   # стенд: make up в корне
flutter test                                                                   # unit и widget
flutter test integration_test/app_flow_test.dart -d emulator-5554 \
  --dart-define=API_BASE_URL=http://10.0.2.2:8080                              # полный сценарий против стенда
```

- Структура: `lib/core` (конфигурация, API-клиент, тема, общие виджеты), `lib/features/<раздел>/{data,presentation}`.
- Дизайн-система — [`../docs/DESIGN.md`](../docs/DESIGN.md); запуск, APK и проблемы — [`../docs/RUNBOOK.md`](../docs/RUNBOOK.md) §4–5.
