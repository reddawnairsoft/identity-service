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

| Переменная | Назначение |
|---|---|
| `GRPC_PORT` | порт gRPC-сервера |
| `DATABASE_DSN` | строка подключения к PostgreSQL |
| `CREATOR_ID` | Telegram ID владельца, корень доверия |

## Команды

```bash
make sqlc       # генерация кода доступа к данным
make goose-up   # применение миграций
make run        # запуск сервиса
make lint test  # линт и тесты
```
