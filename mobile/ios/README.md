# iOS

Платформа добавлена `flutter create --platforms=ios` (E8), чтобы проект был кросс-платформенным. Основная цель MVP — Android.

Сборка возможна только на macOS с Xcode:

```bash
cd mobile
flutter build ios --release --dart-define=API_BASE_URL=https://<адрес API>
```

- Release-сборка требует HTTPS: `AppConfig` отклоняет http в release, а App Transport Security iOS по умолчанию запрещает cleartext.
- Для локального стенда используйте debug-сборку на симуляторе: `flutter run -d <симулятор> --dart-define=API_BASE_URL=http://127.0.0.1:8080`. Для этого в `Info.plist` нужно временно добавить `NSAllowsLocalNetworking`.
- Токен хранится в Keychain (`flutter_secure_storage`).

На Windows iOS-сборка НЕ ЗАПУСКАЛАСЬ: нет Xcode.
