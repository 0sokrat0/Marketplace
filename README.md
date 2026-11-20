# Marketplace

Учебный маркетплейс: база данных в третьей нормальной форме, REST API на Go
и десктопное приложение на WPF (C#).

## Состав

В корне две независимые папки: `api` на Go и `client` на C#.

| Папка | Назначение |
|---|---|
| `api` | REST API, база SQLite, миграции, тесты и всё, что нужно Go (`go.mod`, `Makefile`, `Dockerfile`) |
| `client` | WPF-приложение `Marketplace.Client` и DTO `Marketplace.Contracts` на C#, решение `Marketplace.sln` |

Устройство `api`:

| Каталог | Назначение |
|---|---|
| `cmd/app`, `config`, `internal/app` | точка входа, настройки из окружения, сборка зависимостей |
| `internal/entity` | домен: по файлу на сущность, правила заказа, ошибки-константы |
| `internal/usecase` | интерфейсы слоя логики (`contracts.go`) и реализации по доменам: `user`, `catalog`, `review`, `cart`, `order` |
| `internal/repo` | интерфейсы хранилища (`contracts.go`) и реализации на SQLite в `persistent/<домен>` |
| `internal/controller/restapi` | HTTP-маршруты `/api/...`, DTO `request` и `response`, middleware |
| `migrations` | SQL-миграции `*.up.sql` и `*.down.sql` |
| `pkg` | `sqlite`, `jwt`, `password`, `logger`, `httpserver` без знаний о домене |
| `integration-test` | сквозные сценарии на временной базе SQLite |

Слои и стиль повторяют go-clean-template: контракты и моки `mockgen`, ошибки `entity.Err*`, обёртка ошибок
«слой - метод - вызов», линтер `api/.golangci.yml` из шаблона (без `gomodguard_v2`, его нет в установленной версии).

## Документация

- [База данных и схема](docs/database.md)
- [REST API](docs/api.md)

## Тесты

```bash
cd api
make test
make integration-test
```

## Работа в команде

Каждая часть делается в своей ветке `feature/*` и вливается в `main` через merge.

## Запуск API

```bash
cd api
make run
```

Настройки берутся из `api/.env.example` (`HTTP_PORT`, `DB_PATH`, `MIGRATIONS_DIR`, `JWT_SECRET`, `JWT_TOKEN_EXPIRY`). Миграции
применяются при запуске и создают схему и демо-данные в `marketplace.db`.

Тестовые учетные записи:

| Логин | Пароль | Роль |
|---|---|---|
| admin | admin123 | Администратор |
| user | user123 | Пользователь |

## Быстрый запуск через Docker

```bash
cd api
make up      # собрать образ и запустить API на http://localhost:5081
make logs    # журнал API
make down    # остановить
make clean   # остановить и стереть базу
```

База лежит в томе `marketplace-data`. Без Docker: `make run` и `make test`.

## Запуск клиента

WPF-приложение запускается только на Windows. Сначала запустите API, затем:

```bash
cd client
dotnet run --project Marketplace.Client
```

Адрес API по умолчанию `http://localhost:5081/`, его можно задать переменной окружения `MARKETPLACE_API`.

Устройство клиента:

- паттерн MVVM на `CommunityToolkit.Mvvm`, зависимости собирает `Microsoft.Extensions.DependencyInjection`;
- `Services/ApiClient.cs` единственное место, где клиент обращается к API, ошибки сервера приходят как `ApiException`;
- левое меню зависит от роли: гость видит каталог, пользователь корзину, избранное и заказы, администратор разделы
  управления товарами, категориями, пунктами выдачи, заказами и отзывами;
- изображения товаров лежат в `Marketplace.Client/Assets/Images`, в базе хранится только имя файла, для неизвестного
  имени показывается `placeholder.png`.
