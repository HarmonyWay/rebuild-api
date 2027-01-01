# Rebuild Web

Рабочий локальный интерфейс Rebuild в стиле Digital Identity / Digital Lime.
Регистрация и вход используют настоящий Go API и PostgreSQL. Демо доступно
отдельно: демонстрационные рекомендации не подмешиваются в личный кабинет.

## Запуск

Из корня репозитория:

```powershell
Copy-Item .env.example .env
# Укажите случайный JWT_SECRET длиной не менее 32 символов в .env.
docker compose up -d --build
cd rebuild-web
npm ci
npm run dev
```

Откройте http://127.0.0.1:5173. Vite проксирует `/api` на локальный API
http://127.0.0.1:8080. PostgreSQL доступен на localhost:5434; данные хранятся
в Docker volume. Миграции применяются API автоматически при старте.
`.env` и реальные ключи не добавляются в Git.

`PLAN_GENERATION_ENABLED=false` позволяет запустить авторизацию без ключа LLM.
Фоновые workers не запускаются, POST `/plans/generate` возвращает
503 `generation_unavailable`; чтение существующего плана остаётся доступным.
Для генерации необходимо включить флаг и заполнить настройки LLM. Анкета,
генерация из интерфейса и оплата не входят в этот этап.

Если proxy.golang.org недоступен из Docker, можно явно выбрать Go module proxy:

```powershell
$env:GOPROXY='https://goproxy.io,direct'
docker compose up -d --build
```

## Маршруты и сессия

- `/` направляет на `/login` или `/plan` в зависимости от сессии.
- `/login` и `/register` — отдельные адаптивные формы.
- `/plan` — защищённый кабинет с GET `/plans/current` и состояниями loading,
  empty, error и ready. После регистрации план отсутствует; интерфейс сообщает
  об этом и предлагает открыть пример.
- `/demo` — публичный пример с явно обозначенными демонстрационными данными.
- `?goal=skin|hair|style|habits#<goal>-recommendation` открывает раздел;
  `?view=details#chapters` — все разделы в том же Bento-интерфейсе.

При старте GET `/me` восстанавливает сессию. Только 401 считается отсутствием
авторизации; ошибки сети/сервера показывают повторную попытку. Вход и регистрация
отправляют email, пароль и часовой пояс браузера; подтверждение пароля проверяется
только на клиенте. Запросы используют `credentials: include`, токен хранится
в HttpOnly-cookie, пароли и токены не сохраняются в localStorage.
Возврат после входа разрешён только на внутренний `/plan`. Выход очищает клиентское
состояние после успешного ответа API; при ошибке аккаунт остаётся открыт и можно
повторить запрос.

Manrope и Unbounded загружаются локально через Fontsource Variable; пакет Manrope
включает кириллицу. Семантические цвета — `src/colors.css`, геометрия —
`src/geometry.css`, базовые стили и типографика — `src/base.css`. `BrandLogo` и
`RebuildLoader` переиспользуются. Существующий переключатель темы сохранён.
Старые Landing, AuthDialog, PlanPage и журнальные таблицы стилей удалены.
Локальные фотографии и данные примера сохранены.

## Проверки

```powershell
npm run build
npm run lint
npm run format:check
npm run test:e2e
```

Первый запуск Playwright: `npx playwright install chromium`.
Обычные браузерные тесты используют подмену API для ошибок и состояний;
проверки адаптивности, контраста, навигации и loader остаются независимыми от LLM.
Снимки экранов находятся в `artifacts/` и не входят в коммит.

Сквозные тесты с настоящим API запускаются отдельно. Из корня сначала соберите
основной образ, затем запустите временный стенд:

```powershell
docker compose up -d --build
docker compose -f docker-compose.test.yml up -d --wait
cd rebuild-web
$env:REBUILD_AUTH_LIVE='1'
npm run test:e2e
Remove-Item Env:REBUILD_AUTH_LIVE
cd ..
docker compose -f docker-compose.test.yml down
```

Тестовый стенд использует API :8081 и отдельную PostgreSQL в tmpfs с базой
`rebuild_auth_test`. Рабочий volume не затрагивается. Vite для теста работает
на :5174; проверяются регистрация, обновление страницы, cookie, выход,
отказ при неверном пароле, повторный вход и переход между кабинетом и демо.
Тестовые учётные записи исчезают вместе с временным контейнером PostgreSQL.

Для production-хостинга нужен fallback на index.html для клиентских маршрутов
и проксирование `/api` на API. В production API требует Secure-cookie и HTTPS.
Сценарий короткого показа описан в `../docs/local-demo.md`.
