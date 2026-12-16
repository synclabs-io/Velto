# Velto server

Go API с роутингом chi, PostgreSQL, Redis и Argon2id.

## Локальный запуск

Команды выполняются из папки `server`. Локальный `.env` содержит настройки Go и Docker Compose. Если файла ещё нет, скопируй `.env.example` в `.env` и замени пароли. Используй URL-безопасные пароли для PostgreSQL, например случайные hex-строки: пароль подставляется в `POSTGRES_URL`.

Экспортируй окружение, подними PostgreSQL и Redis, выполни миграции и запусти Go:

```bash
set -a
source .env
set +a
docker compose --env-file .env up -d --wait
goose -dir db/schemas postgres "$POSTGRES_URL" up
go run ./cmd/server
```

Приложение автоматически загружает `.env` из текущей рабочей папки через `godotenv`, затем `caarlos0/env` собирает и проверяет структуру конфига. Переменные процесса имеют приоритет над `.env`. Отсутствие файла допустимо, если окружение уже задано извне; ошибки чтения или синтаксиса останавливают запуск. Обязателен `POSTGRES_URL`, остальные настройки имеют значения по умолчанию. Все доступные переменные перечислены в `.env.example`. `sslmode=disable` в примере предназначен для локального PostgreSQL.

После запуска контейнеров и применения миграций Go можно запускать из `server` командой `task run` или `go run ./cmd/server` без ручного `source .env`. Экспорт в примере выше нужен для передачи `POSTGRES_URL` утилите Goose.

Docker Compose использует `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` и адреса/порты из того же файла. `POSTGRES_URL` и `REDIS_ADDR` собираются из этих значений при чтении `.env` через Compose или `source`. Уже экспортированные переменные имеют приоритет при подстановке Compose; после изменения `.env` выполни `source` повторно.

В Compose используются PostgreSQL 18 и Redis 8 с проверками готовности и именованными томами. По умолчанию порты доступны только на `127.0.0.1`. Для Redis включены пароль и AOF. Переменные инициализации PostgreSQL применяются при создании пустого тома; изменение пароля в `.env` не меняет пароль уже существующей БД.

Проверка конфигурации и остановка контейнеров с сохранением данных:

```bash
docker compose --env-file .env config --quiet
docker compose --env-file .env ps
docker compose --env-file .env down
```

По умолчанию сервер слушает `127.0.0.1:8080`. Для доступа извне или контейнера задай `HTTP_ADDR=0.0.0.0:8080`. HTTPS можно завершать на reverse proxy; текущий IP middleware использует адрес непосредственного подключения, без доверия к forwarded-заголовкам.

## Маршруты

- `GET /health` — проверка работы HTTP-процесса; PostgreSQL и Redis проверяются при старте.
- `POST /api/v1/auth/register` — существующий обработчик регистрации с IP middleware и ограничением тела запроса.

```bash
curl -i http://127.0.0.1:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"example_user","password":"example long password"}'
```

При успешной регистрации API возвращает `{success: true, session: "<токен>", user: {id, username, created_at, updated_at}}`. В Redis сессия сохраняется по SHA-256 хешу токена, а клиент получает исходный токен. По умолчанию TTL составляет 168 часов. Авторизация последующих запросов, проверка и отзыв сессий ещё не реализованы. Миграции автоматически при запуске не выполняются.

Для локального desktop и браузерного клиента разрешены origins Vite и Tauri. Список задаётся через `HTTP_ALLOWED_ORIGINS` в `.env.example`; изменения конфигурации требуют перезапуска Go-сервера.

## Проверки

```bash
go test ./...
go vet ./...
go build -o bin/velto-server ./cmd/server
```

При запуске приложение собирает зависимости, проверяет соединения с PostgreSQL и Redis, затем открывает HTTP-порт. На SIGINT/SIGTERM сервер ожидает завершения активных HTTP-запросов в пределах `HTTP_SHUTDOWN_TIMEOUT`, после чего закрывает подключения.
