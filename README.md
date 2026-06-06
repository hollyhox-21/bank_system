# bank_system

REST API банковского сервиса на Go.

## Локальный запуск

1. Скопируйте пример переменных окружения:

```bash
cp .env.example .env
```

2. Запустите инфраструктуру и приложение:

```bash
docker compose up -d --build
```

3. Примените миграции:

```bash
make migrate-up
```

4. Проверьте доступность:

```bash
curl http://localhost:8080/healthz
```

Основные адреса:

- React-фронт: http://localhost:8080
- API: http://localhost:8080
- Admin-порт: http://localhost:8081
- Swagger: http://localhost:8081/docs
- pprof UI: http://localhost:8081/pprof
- Mailpit: http://localhost:8025
- Grafana: http://localhost:3000, логин `admin`, пароль `admin`
- Prometheus: http://localhost:9090
- Jaeger: http://localhost:16686

Если меняете `HTTP_ADDR`, Swagger автоматически подставит актуальный API-порт при старте admin-сервера.

## Запуск без Docker

Поднимите внешнюю инфраструктуру:

```bash
docker compose up -d postgres jaeger prometheus grafana smtp
```

Затем запустите приложение:

```bash
go run ./cmd
```

Для проверки тестов:

```bash
make go-test   # или: go test ./...
```

Для генерации Swagger:

```bash
make docs
```

Для применения миграций:

```bash
make migrate-up
```

Для отката на одну миграцию:

```bash
make migrate-down
```

Для создания новой SQL-миграции в `migrations`:

```bash
make migrate-create name=add_table
```

## Переменные окружения

Основные настройки находятся в `.env.example`.

- `HTTP_ADDR` — адрес API-сервера, по умолчанию `:8080`.
- `ADMIN_ADDR` — адрес admin-сервера, по умолчанию `:8081`.
- `DATABASE_DSN` — подключение к PostgreSQL.
- `JWT_SECRET` — секрет подписи JWT.
- `PGP_KEY` — симметричный ключ для `pgcrypto`, используется для шифрования данных карты.
- `HMAC_SECRET` — секрет для HMAC целостности данных карты.
- `CBR_URL` — SOAP endpoint ЦБ РФ.
- `PAYMENT_INTERVAL` — период автосписания кредитных платежей.
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM` — настройки SMTP.
- `OTEL_EXPORTER_OTLP_ENDPOINT` — endpoint для отправки trace в Jaeger.
- `GRAFANA_URL` — ссылка на dashboard Go-метрик.
- `MAILPIT_URL` — ссылка на Mailpit.
- `PROMETHEUS_URL` — ссылка на Prometheus.
- `JAEGER_URL` — ссылка на Jaeger.

В Docker Compose приложение использует контейнерные DNS-имена: `postgres`, `jaeger`, `smtp`.

## Структура проекта

- `cmd` — точка входа: загрузка конфига и запуск приложения.
- `internal/app` — сборка зависимостей (composition root) и жизненный цикл приложения.
- `internal/app/api` — HTTP handlers, routing, DTO.
- `internal/app/admin` — admin-сервер: Swagger, pprof, ссылки на Grafana.
- `internal/config` — конфиг и парсинг `.env`.
- `internal/usecases` — бизнес-правила.
- `internal/usecases/mocks` — сгенерированные mockery моки интерфейсов usecases (для тестов).
- `internal/services/repository` — работа с PostgreSQL.
- `internal/services/cbr` — SOAP-интеграция с ЦБ РФ.
- `internal/services/email` — SMTP-интеграция.
- `internal/services/scheduler` — фоновое автосписание кредитных платежей.
- `internal/middlewares` — JWT, logging, tracing middleware.
- `internal/metrics` — OpenTelemetry metrics и tracing.
- `frontend` — React-фронт, отдаваемый backend-сервером из корня `/`.
- `api/docs` — сгенерированная Swagger-документация.
- `migrations` — SQL-инициализация БД.
- `pkg/closer` — закрытие ресурсов при graceful shutdown.

## Реализованные требования

### Пользователи

Реализованы регистрация и аутентификация:

- `POST /register`
- `POST /login`

Email и username уникальны на уровне БД. Пароли хешируются через `bcrypt`. После логина возвращается JWT сроком на 24 часа.

Код:

- `internal/usecases/auth.go`
- `internal/app/api/auth_handlers.go`
- `internal/services/repository/users.go`

### JWT и middleware

Защищенные ручки требуют заголовок:

```text
Authorization: Bearer <token>
```

Middleware проверяет JWT и кладет `user_id` в context.

Код:

- `internal/middlewares/auth.go`
- `internal/usecases/security.go`

### Банковские счета

Реализовано:

- создание счета;
- список счетов;
- пополнение счета;
- прогноз баланса.

Ручки:

- `POST /accounts`
- `GET /accounts`
- `POST /accounts/{accountId}/deposit`
- `GET /accounts/{accountId}/predict?days=30`

Поддерживается только RUB. В прогнозе есть ограничение до 365 дней.

### Переводы

Реализованы переводы между счетами:

- `POST /transfer`

Проверяется владелец счета списания и достаточность средств. Операция выполняется в транзакции.

### Карты

Реализовано:

- выпуск виртуальной карты;
- список карт пользователя;
- оплата картой.

Ручки:

- `POST /cards`
- `GET /cards`
- `POST /cards/{cardId}/pay`

Номер карты генерируется по алгоритму Луна. Номер и срок карты шифруются через PostgreSQL `pgcrypto`. CVV хешируется через `bcrypt`. HMAC используется для контроля целостности номера и срока.

### Кредиты

Реализовано:

- оформление кредита;
- расчет аннуитетного платежа;
- график платежей;
- ручное погашение ближайшего платежа;
- автоматическое списание платежей шедулером;
- штраф `+10%` при нехватке средств.

Ручки:

- `POST /credits`
- `GET /credits/{creditId}/schedule`
- `POST /credits/{creditId}/payments`

Кредитная ставка берется из ЦБ РФ. Если ЦБ недоступен, используется fallback-ставка `16%`.

### Аналитика

Реализована финансовая аналитика:

- доходы за месяц;
- расходы за месяц;
- кредитная нагрузка;
- количество активных кредитов.

Ручка:

- `GET /analytics?month=2026-06`

### Интеграция с ЦБ РФ

Ключевая ставка получается через SOAP-операцию `KeyRateXML`.

Ручка для проверки:

- `GET /cbr/key-rate`

Код:

- `internal/services/cbr`
- `internal/usecases/info.go`

### Email-уведомления

SMTP-интеграция реализована через `gomail`.

Письма отправляются на email, указанный при регистрации, после событий:

- пополнение счета;
- перевод;
- оплата картой;
- оформление кредита;
- успешное списание кредитного платежа;
- просрочка и начисление штрафа.

Локально письма доступны в Mailpit: http://localhost:8025.

### Транзакции

Операции, которые изменяют несколько сущностей, выполняются через `go-transaction-manager` и `pgxv5`.

В транзакциях выполняются:

- пополнение;
- перевод;
- оплата картой;
- оформление кредита;
- ручное погашение кредита;
- автоматическое списание кредитных платежей.

Код:

- `internal/services/repository/tx.go`
- `internal/usecases/bank.go`

### Graceful shutdown

Приложение корректно завершает:

- API server;
- ADMIN server;
- PostgreSQL pool;
- CBR client;
- metrics provider;
- tracing provider.

Для закрытия ресурсов используется `pkg/closer`.

### Метрики

Метрики реализованы через OpenTelemetry и Prometheus endpoint:

- `GET /metrics`

Prometheus настроен на scrape приложения. Grafana автоматически получает datasource и dashboard Go runtime/process метрик.

Файлы:

- `internal/metrics`
- `deploy/prometheus.yml`
- `deploy/grafana/dashboards/go-runtime.json`

### Трассировка

Реализована OpenTelemetry-трассировка:

- root span в HTTP middleware;
- spans на уровне handlers;
- spans на уровне usecases;
- spans на уровне repository;
- spans для CBR и SMTP.

Trace экспортируется в Jaeger через OTLP gRPC.

Endpoint `/metrics` исключен из tracing, чтобы не засорять Jaeger.

### Admin-порт

Admin-сервер вынесен на отдельный порт `ADMIN_ADDR`.

Он отдает:

- `/` — простая HTML-страница со ссылками;
- `/docs` — Swagger;
- `/pprof` — HTML-интерфейс профилировщика;
- ссылки на Mailpit, Grafana, Prometheus, Jaeger.

В `/pprof` есть кнопки снятия:

- CPU profile;
- trace;
- heap;
- goroutine;
- allocs;
- mutex;
- block;
- threadcreate.

### Frontend

React-фронт находится в `frontend` и отдается backend-сервером по:

- `GET /`

Фронт позволяет:

- регистрироваться;
- логиниться;
- создавать счета;
- пополнять счета;
- выпускать карты;
- оплачивать картой;
- делать переводы;
- оформлять кредиты;
- смотреть график платежей;
- вручную гасить ближайший платеж по кредиту;
- смотреть аналитику;
- получать ключевую ставку ЦБ.

Денежные поля вводятся в рублях и копейках, например `1 500,50`, а в API отправляются в копейках.

## База данных

Схема создается из:

- `migrations/001_init.sql`

Миграции управляются через `goose`.

Команды:

- `make migrate-up` — применить все новые миграции;
- `make migrate-down` — откатить одну последнюю миграцию;
- `make migrate-create name=add_table` — создать новую SQL-миграцию в `/migrations`.

Таблицы:

- `users`
- `accounts`
- `cards`
- `transactions`
- `credits`
- `payment_schedules`

Используется PostgreSQL 17 и расширение `pgcrypto`.

## Docker Compose

В `docker-compose.yml` поднимаются:

- `app` — Go-приложение;
- `postgres` — PostgreSQL 17;
- `jaeger` — трассировка;
- `prometheus` — метрики;
- `grafana` — дашборды;
- `smtp` — Mailpit для локальной отправки писем.

## Swagger

Swagger генерируется командой:

```bash
make docs
```

Сгенерированные файлы лежат в:

- `api/docs/docs.go`
- `api/docs/swagger.json`
- `api/docs/swagger.yaml`

Swagger UI доступен на admin-порту:

- http://localhost:8081/docs

## Тесты

Слой `internal/usecases` покрыт unit-тестами на [testify](https://github.com/stretchr/testify)
с моками зависимостей. Моки генерируются [mockery](https://github.com/vektra/mockery) v3
по конфигу `.mockery.yml` в пакет `internal/usecases/mocks` (шаблон `testify`, тип `Mock<Interface>`
с типобезопасным `EXPECT()`). Покрытие `usecases` — ~86%.

Также есть тесты:

- выдачи frontend;
- admin-страницы;
- pprof-страницы;
- динамического host для Swagger.

Генерация моков (после изменения интерфейсов в `internal/usecases`):

```bash
make mocks
```

Запуск тестов:

```bash
make go-test     # тесты internal/... с покрытием (печатает Total coverage)
make test        # go test ./...
go test ./...    # напрямую
```

Просмотр HTML-отчёта о покрытии (после `make go-test`):

```bash
make go-cover
```
