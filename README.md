# identity-service

Владелец фактов авторизации: участники, роли, бронь, привязанный чат.
gRPC-only сервис, схема БД `identity`.

Контракт — [api-proto](https://github.com/reddawnairsoft/api-proto),
пакет `identity.v1`.

## Требования

- Go 1.26+
- PostgreSQL
- [sqlc](https://sqlc.dev), [goose](https://github.com/pressly/goose),
  [golangci-lint](https://golangci-lint.run)

## Конфигурация (env)

| Переменная | Назначение | По умолчанию |
|---|---|---|
| `SERVICE_NAME` | имя сервиса в логах и health-проверке | `identity-service` |
| `ENV` | окружение | `local` |
| `LOG_LEVEL` | `debug` / `info` / `warn` / `error` | `info` |
| `GRPC_PORT` | адрес gRPC-сервера | `:50051` |
| `DATABASE_DSN` | строка подключения к PostgreSQL | обязательна |
| `CREATOR_ID` | Telegram ID владельца, корень доверия | обязательна |

Обязательные переменные проверяются на старте — без них процесс падает сразу.
Образец: [`.env.example`](.env.example).

## Команды

```bash
make sqlc       # генерация кода доступа к данным
make goose-up   # применение миграций
make run        # запуск сервиса
make lint test  # линт и тесты
```
