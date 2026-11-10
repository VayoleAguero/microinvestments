# P7 — Flutter-клиент (Android MVP)

> **Мастер-план:** §1 (предупреждения), §4.4 (хранение токена), §9 (экраны, UX, сеть, тесты), §12 (HTTPS в release), §14 P7.
> **Зависит от:** работающего API из [P3](P3-go-auth.md)–[P6](P6-learning-achievements.md) и `contracts/openapi.yaml`
> **Следующий этап:** [P8 — E2E, безопасность, fault injection](P8-e2e-security.md)
> **Где работать:** `mobile/`.

---

## 1. Цель этапа

Android-приложение на Material 3, которое через **реальный** Go API проходит весь сценарий: регистрация → цель → виртуальный взнос → прогноз → 3 урока → 2 достижения, корректно обрабатывает 401/422/429/503/offline и не теряет точность денег.

## 2. Предусловия (Windows)

- **Путь проекта только ASCII, вне OneDrive** (см. P0): Gradle и Flutter tool ломаются на `Рабочий стол`. Если не перенесено — это блокер, записать в STATUS.
- `flutter doctor -v` без ошибок в разделах Flutter / Android toolchain; Android Studio + эмулятор API 34+.
- Зафиксировать версию Flutter (`flutter --version`) в README и CI (P9).

## 3. Создание проекта и зависимости

```bash
flutter create --org edu.microinvest --project-name microinvest_edu --platforms android mobile
cd mobile
flutter pub add flutter_riverpod dio go_router flutter_secure_storage uuid intl
flutter pub add flutter_localizations --sdk=flutter
flutter pub add --dev flutter_lints mocktail integration_test --sdk=flutter   # integration_test из SDK
# опционально для графика: flutter pub add fl_chart
```

`pubspec.lock` — коммитить. Если используете `freezed/json_serializable` — `build_runner` в dev-зависимостях и сгенерированные файлы в репозитории; иначе ручные DTO с unit-тестами `fromJson/toJson` (допустимо по §9).

## 4. Структура

```text
mobile/lib/
├── main.dart                         # ProviderScope, runApp
├── app.dart                          # MaterialApp.router, тема M3, локаль ru
├── core/
│   ├── config/app_config.dart        # API_BASE_URL, проверка https в release
│   ├── network/api_client.dart       # Dio + интерсепторы
│   ├── network/api_error.dart        # разбор {"error":{code,message,details,request_id}}
│   ├── money/money.dart              # класс Money на String
│   ├── storage/token_storage.dart    # flutter_secure_storage
│   ├── router/router.dart            # go_router + redirect по сессии
│   └── widgets/{disclaimer_banner,error_view,loading_view}.dart
└── features/
    ├── auth/        (data/ application/ presentation/)   # splash, onboarding, login, register
    ├── dashboard/
    ├── goals/                                            # list, form
    ├── portfolio/                                        # portfolio, add contribution, history
    ├── projection/                                       # form, result
    ├── learning/                                         # list, lesson, quiz, quiz result
    ├── achievements/
    └── profile/
```

## 5. Конфигурация и сеть

```dart
class AppConfig {
  static const apiBaseUrl = String.fromEnvironment('API_BASE_URL');
  static void validate() {
    if (apiBaseUrl.isEmpty) throw StateError('API_BASE_URL is not set (--dart-define)');
    if (kReleaseMode && !apiBaseUrl.startsWith('https://')) {
      throw StateError('Release build requires HTTPS API_BASE_URL');
    }
  }
}
```

Запуск: эмулятор `--dart-define=API_BASE_URL=http://10.0.2.2:8080`; телефон — `http://<IP ПК в LAN>:8080` (открыть порт в брандмауэре Windows); release — `https://...`.

**Android cleartext только в debug:**
- `android/app/src/main/AndroidManifest.xml`: `android:usesCleartextTraffic="false"` (или не указывать — по умолчанию false с API 28) + `INTERNET` permission.
- `android/app/src/debug/AndroidManifest.xml`: `android:networkSecurityConfig="@xml/network_security_config_debug"`, где разрешён cleartext только для `10.0.2.2`, `localhost` и (при необходимости) конкретного LAN-IP.
- Проверить в P9 сборкой `flutter build apk --release` и инспекцией merged manifest.

**Dio:**
- `connectTimeout 5s`, `receiveTimeout 10s`, `sendTimeout 10s`.
- Интерсептор: `Authorization: Bearer` из secure storage; `X-Request-ID` — новый UUID на запрос.
- На `401` → очистить токен, `ref.invalidate(session)`, редирект на `/login?from=<route>`.
- **Автоповторов POST нет.** Повтор — только явным действием пользователя.
- Логирование Dio только в debug и без заголовка `Authorization` и тел auth-запросов.

## 6. Деньги без `double`

```dart
class Money {
  static final _re = RegExp(r'^(0|[1-9][0-9]{0,11})([.,][0-9]{1,2})?$');
  final String value;                          // "1500.00" — то, что уходит в API
  static Money? tryParseInput(String input);   // trim, ',' → '.', доводит до 2 знаков строкой
  String format();                             // "1 500,00 ₽" — разбиение на группы строкой
}
```

- Клавиатура: `TextInputType.numberWithOptions(decimal: true)` + `FilteringTextInputFormatter`.
- Клиентская проверка — для подсказки; окончательная — сервер (422 → подсветить поле по `details.field`).
- Для графика прогноза `double.parse` допустим **только** для координат точки на графике; все надписи/таблица — из строк API.

## 7. Экраны и маршруты (§9.1)

| Маршрут | Экран | Источник данных | Обязательные состояния |
|---|---|---|---|
| `/` | Splash | secure storage → `GET /me` | loading → `/home` или `/onboarding` |
| `/onboarding` | Onboarding | локально | дисклеймер §1, «Продолжить» |
| `/register`, `/login` | Формы | `POST /auth/*` | валидация (email, 10..128), 401, 409, 429, network |
| `/home` | Dashboard | `GET /portfolios`, `/portfolios/{id}`, `/goals`, `/learning/progress` | метка «Виртуальные средства»; сумма взносов и прогноз **раздельно** |
| `/goals`, `/goals/new`, `/goals/:id` | Список/форма | `GET/POST/PATCH /goals` | empty, saving, 422 по полям |
| `/portfolio` | Портфель | `GET /portfolios/{id}` | дисклеймер, offline (кэш read-only) |
| `/portfolio/contribute` | Взнос | `POST .../transactions` | confirm-диалог, pending (кнопка disabled), success, **uncertain**, error |
| `/portfolio/history` | История | `GET .../transactions` | empty, пагинация (infinite scroll по `has_more`) |
| `/projection`, `/projection/result` | Прогноз | `POST /projections` | 422, 503 «Расчёт временно недоступен», нулевой/положительный/отрицательный сценарий, дисклеймер «Расчётный сценарий, не прогноз фактической доходности» |
| `/learning`, `/learning/:id`, `/learning/:id/quiz`, `/learning/:id/result` | Обучение | `GET modules`, `GET module`, `POST attempts` | все вопросы обязательны, saving, PASS/FAIL, новые достижения |
| `/achievements` | Достижения | `GET /achievements` | locked/unlocked |
| `/profile` | Профиль | `GET /me` | email, «Выйти» (локально; текст: токен перестанет использоваться на устройстве) |

## 8. Взнос с идемпотентностью — конечный автомат

```dart
sealed class ContributionState {}
class Idle extends ContributionState {}
class Confirming extends ContributionState { final Money amount; }
class Pending extends ContributionState { final Money amount; final String key; }
class Succeeded extends ContributionState { final Transaction tx; final Money total; }
class Uncertain extends ContributionState { final Money amount; final String key; } // timeout/обрыв
class Failed extends ContributionState { final ApiError error; final Money amount; final String? key; }
```

- Ключ `const Uuid().v4()` создаётся **один раз** при нажатии «Подтвердить» в диалоге «Добавить виртуальный взнос 1 500,00 ₽?».
- `Uncertain` → кнопка «Повторить отправку» с **тем же** ключом и той же суммой (сервер вернёт 200 при успехе в прошлый раз). Сумму редактировать нельзя — для другой суммы «Отменить» → новый взнос.
- `409` → объяснить, что ключ уже использован с другими данными; начать заново.
- «Добавить ещё» → `Idle`, ключ сброшен.
- Пока не `Succeeded`, история/баланс не показывают этот взнос.
- Ключ держать в состоянии провайдера (переживает пересоздание виджета); переживание перезапуска приложения — опционально, но если реализовано — в secure storage/`shared_preferences` без токенов.

## 9. Ошибки → понятные действия

| Код API | Текст пользователю | Действие |
|---|---|---|
| `VALIDATION_ERROR` 422 | «Проверьте поле …» | подсветка поля |
| `UNAUTHENTICATED` 401 | «Сессия истекла» | на логин |
| `RATE_LIMITED` 429 | «Слишком много попыток, попробуйте через N с» | таймер из `Retry-After` |
| `CALCULATION_UNAVAILABLE` 503 | «Расчёт временно недоступен» | «Повторить» |
| `IDEMPOTENCY_CONFLICT` 409 | «Операция с этим ключом уже была с другими данными» | «Начать заново» |
| сеть/timeout | «Нет связи с сервером» | «Повторить» |
| 500/502 | «Что-то пошло не так. Код запроса: …» | показать `request_id` |

## 10. Тесты

**Unit (`test/`):** `Money` (ввод `"1500"`, `"1500,5"`, `"1 500"`✗, `"0.001"`✗, форматирование без double), разбор `ApiError`, DTO `fromJson` (деньги — `String`), валидаторы email/пароля, автомат взноса (тот же ключ при retry, новый — после «Добавить ещё»).

**Widget:** login (ошибка 401, 429), форма цели (422 по полю), взнос (кнопка disabled в `Pending`, экран `Uncertain`), прогноз 503, достижения empty/ready. Репозитории подменяются через `ProviderScope(overrides: ...)` — это тестовые дублёры, **не** fake backend внутри приложения.

**Integration (`integration_test/app_flow_test.dart`):** против запущенного Compose и чистой БД, уникальный email:
register → dashboard (0.00) → goal → contribution 1500.00 → history → projection → 3 модуля (правильные ответы тест берёт **не** из API, а из тестового fixture, синхронизированного с `db/seeds/001_learning.sql`) → achievements (2).

```bash
flutter analyze
dart format --output=none --set-exit-if-changed .
flutter test
flutter test integration_test/app_flow_test.dart -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080
flutter build apk --debug --dart-define=API_BASE_URL=http://10.0.2.2:8080
```

Скриншоты реального приложения → `docs/screenshots/` (`adb exec-out screencap -p > docs/screenshots/01_onboarding.png`), именовать по шагам сценария §15.

## Коммиты этапа

Самый крупный этап — коммит на каждую фичу/слой. В каждом коммите `flutter analyze` без ошибок, `dart format --set-exit-if-changed .` и `flutter test` → exit 0. Сгенерированные файлы (если используется `build_runner`) — в том же коммите, что и исходники.

| # | Сообщение | Содержимое |
|---|---|---|
| 1 | `P7.1: создание Flutter-проекта и зависимостей` | `flutter create`, `pubspec.yaml`, `pubspec.lock`, `analysis_options.yaml` |
| 2 | `P7.2: конфигурация API_BASE_URL и сетевая безопасность Android` | `app_config.dart`, debug `network_security_config`, main manifest без cleartext |
| 3 | `P7.3: сетевой клиент, ошибки API, хранение токена, роутер` | `core/network/*`, `core/storage/*`, `core/router/*` + тесты разбора ошибок |
| 4 | `P7.4: тип Money на строках` | `core/money/money.dart` + unit-тесты |
| 5 | `P7.5: онбординг, регистрация, вход` | `features/auth/*`, дисклеймер + widget-тест login |
| 6 | `P7.6: главный экран и цели` | `features/dashboard`, `features/goals` + widget-тест формы цели |
| 7 | `P7.7: портфель и история операций` | `features/portfolio` (кроме взноса) |
| 8 | `P7.8: виртуальный взнос с повтором по Idempotency-Key` | автомат состояний, экран взноса + unit/widget-тесты (тот же ключ при повторе, disabled в Pending) |
| 9 | `P7.9: прогноз и результат расчёта` | `features/projection` + widget-тест 503 |
| 10 | `P7.10: уроки, тест и результат` | `features/learning` |
| 11 | `P7.11: достижения и профиль` | `features/achievements`, `features/profile` + widget-тест |
| 12 | `P7.12: локализация RU и адаптивность` | `flutter_localizations`, проверки overflow/landscape |
| 13 | `P7.13: интеграционный тест полного сценария и скриншоты` | `integration_test/app_flow_test.dart`, `docs/screenshots/*` |
| 14 | `P7: отчёт этапа` + тег `p7-done` | STATUS, TEST_REPORT |

## 11. Definition of Done

- [ ] На эмуляторе/устройстве пройден сценарий: аккаунт, цель, взнос, прогноз, 3 урока, 2 достижения; данные совпадают с API.
- [ ] `flutter analyze`, `dart format --set-exit-if-changed`, `flutter test` → exit 0.
- [ ] Integration-тест выполнен на реальном backend (или блокер записан с точной командой).
- [ ] Токен только в `flutter_secure_storage`; `grep -rn "SharedPreferences" lib/` не содержит токена; нет hard-coded паролей/токенов/URL `localhost` в `lib/`.
- [ ] Release-сборка отказывается работать с `http://` (проверено).
- [ ] Дисклеймеры на onboarding, портфеле, прогнозе; нет красно-зелёной «соревновательной» подачи.
- [ ] Все экраны §9.1 доступны; нет вечных лоадеров при 401/422/503/offline.
- [ ] Скриншоты в `docs/screenshots/`.

## 12. Чего не делать

- `double` для денег в моделях/формах.
- Повторять POST автоматически (Dio retry interceptor) или генерировать новый ключ при retry.
- Показывать неподтверждённый взнос как выполненный.
- Мок-сервер внутри приложения «для демо».
