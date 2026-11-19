# Скриншоты интерфейса (E8, 2026-11-19)

Экраны настоящие: приложение целиком (роутер, тема, шрифт Manrope, иконки Material) на телефоне 393×852 при плотности 2,5. Данные — ответы Go API тестового стенда для демо-пользователя: 3 цели, 187 500 ₽ виртуальных взносов, 4 пройденных урока. Подбор бумаг сделан по ценам MOEX ISS на 2026-11-19. Эмулятор не нужен.

```bash
bash scripts/local.sh up test                 # стенд 127.0.0.1:18080
bash mobile/tool/screenshot_data.sh           # ответы API → mobile/test/screenshots/data
bash scripts/local.sh down test
cd mobile && SCREENSHOTS=1 flutter test test/screenshots --update-goldens
```

| Раздел | Файлы |
|---|---|
| Онбординг, вход, регистрация | `01_onboarding`, `02_login`, `03_register` |
| Главная: накопления, виджет «Куда вложить», обучение и цели | `04_home`, `05_home_invest_widget`, `06_home_learning_goals` |
| Цели: список, карточка, создание | `07_goals`, `08_goal_detail`, `09_goal_form` |
| Портфель, взнос, история | `10_portfolio`, `11_contribute`, `12_history` |
| «Куда вложить»: план, подбор бумаг Мосбиржи, как купить, рынок и источники, смелый профиль | `13`–`19` |
| Расчёт роста по ставке плана | `20_projection_form`, `21_projection_result` |
| Обучение: 3 курса, урок, тест, результат | `22`–`28` |
| Достижения, профиль | `29_achievements`, `30_profile` |
| Тёмная тема | `31`–`36` |

Скриншоты в `docs/screenshots/*.png` (01–18) — прежний интеграционный прогон на эмуляторе (P7/E3), до E8.
