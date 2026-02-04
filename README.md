# Тестовое задание для Иртеи

Сервис на Go + PostgreSQL, построенный с использованием гексагональной архитектуры: API → Service → Repository.

## Архитектура

Для данного сервиса я решил выбрать REST API, т.к. в рамках этого тестового задания и временных рамок мне проще его тестировать, отлаживать и взаимодействовать с ним;
проект специально организован так, чтобы в нем потенциально можно было перейти на gRPC при необходимости. В связи с потенциальной масштабируемостью так же был выбран GORM вместо pgx.

- **API layer** (`internal/api/`) – HTTP хэндлеры (chi), DTO для запросов. Получает реквесты, переводит в данные service layer, возвращает JSON.
- **Service layer** (`internal/service/`) – Бизнес - логика (в нашем случае возраст >= 18, пароль ≥ 8 символов, без товаров не на складе). Переводит в данные Port layer.
- **Repository layer** (`internal/repository/`) – Доступ к данным; имплементирует `port.*Repository` и использует **GORM** для PostgreSQL (модели находятся в `internal/repository/postgres/models.go`, схема применяется через AutoMigrate).
- **Domain** (`internal/domain/`) – Основные сущности (User, Product, Order, OrderItem) и ошибки.
- **Port** (`internal/port/`) – Интерфейсы для репозиториев.

Пайплайн: **HTTP → DTO → Service (domain input) → Port (repository interface) → Postgres**. У каждого слоя свои типы; маппинг происходит на пересечении слоев.

Middleware: **Logging** (с использованием request context/ID), **Recovery** (panic → 500). 

**Graceful shutdown** на SIGINT/SIGTERM. 

**Errors** обернуты через `%w` на repository и service слоях, чтобы в хэндлерах можно было использовать `errors.Is()`.

## Сущности

| Сущность | Поля                                                                                         |
|----------|----------------------------------------------------------------------------------------------|
| User     | id, firstname, lastname, fullname (firstname + lastname), age, is_married, password (hashed) |
| Product  | id, description, tags, quantity, price                                                       |
| Order    | id, user_id, created_at, items (with historical product snapshot)                            |

## Требования по задаче

- Регистрация пользователя (возраст >= 18, password >= 8 characters).
- Пользователь может заказать продукт; у пользователя может быть несколько заказов; заказ может содержать (один) продукт.
- Продукты не в наличии заказать нельзя.
- История заказов и продуктов сохраняется в таблице `order_items` (unit_price, product_description_snapshot, product_tags_snapshot).

## Требования для запуска локально

- Go 1.22+
- Развернутый PostgreSQL (необходимо сначала создать DB, по умолчанию имя DB irteya)
- Docker (для запуска через docker-compose)

## Запуск локально

1. Создайте DB: `createdb irteya` или укажите созданную вами базу. Схема создается в базе при первом запуске с помощью **GORM AutoMigrate**.

2. Запустите приложение:

   ```bash
   go run ./cmd/api
   ```

   Порт и путь до DB можно указать через следующие переменные среды: `HTTP_ADDR`, `DATABASE_URL` (значения по умолчанию `:8080`, `postgres://localhost/irteya?sslmode=disable`).

3. **Swagger UI**: откройте [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html) для работы с интерактивной документацией.

## Запуск через докер

   ```bash
   docker-compose up -d
   ```

Для завершения:

   ```bash
   docker-compose down -v
   ```

## Инструменты для разработки

```bash
golangci-lint run
```

Установка: `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`

## Тесты

```bash
go test ./...
```

Тестами покрыты: `UserService.Register` и `OrderService.PlaceOrder`.

## REST API

Полный список эндпоинтов можно увидеть в **Swagger**: `/swagger/index.html`.

| Method | Path | Description                                                                             |
|--------|------|-----------------------------------------------------------------------------------------|
| POST   | /users/register | Регистрация пользователя (тело запроса: firstname, lastname, age, is_married, password) |
| GET    | /users/{id} | Получение информации о пользователе                                                     |
| POST   | /products | Создание продукта (тело запроса: description, tags, quantity, price)                    |
| GET    | /products | Получение списка продуктов                                                              |
| GET    | /products/{id} | Получение информации о продукте                                                         |
| POST   | /users/{user_id}/orders | Создание заказа (тело запроса: product_id, quantity)                                    |
| GET    | /users/{user_id}/orders | Получение списка заказов пользователя                                                   |
| GET    | /orders/{id} | Получение информации о заказе                                                           |
