# identity-service

Владелец фактов авторизации: участники, роли, бронь, привязанный чат.
gRPC-only сервис, схема БД `identity`.

Контракт — [api-proto](https://github.com/reddawnairsoft/api-proto),
пакет `identity.v1`.

## Требования

- Go 1.26+
- Docker (PostgreSQL и goose поднимаются контейнерами)
- [sqlc](https://sqlc.dev), [golangci-lint](https://golangci-lint.run)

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

Локальные значения берутся из `.env`, который не версионируется:

```bash
cp .env.example .env   # затем подставить свой CREATOR_ID
make run
```

`Makefile` подхватывает `.env` сам. Переменная, уже заданная в окружении,
перебивает файл — удобно для разовых проверок:

```bash
DATABASE_DSN="postgres://...:9999/nope" make run
```

## Команды

```bash
make db-up      # поднять локальный PostgreSQL и накатить миграции
make db-down    # остановить БД, данные сохранить
make db-reset   # снести БД вместе с данными и поднять заново

make goose-up      # накатить миграции
make goose-down    # откатить последнюю
make goose-status  # что применено
make goose-create NAME=add_something  # создать миграцию

make sqlc       # генерация кода доступа к данным
make run        # запуск сервиса
make all        # линт, тесты, сборка
```

goose и PostgreSQL запускаются в Docker — локально устанавливать их не нужно.
Требуется только работающий Docker.

