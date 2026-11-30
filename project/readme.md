# Финансовый Микросервис (Gateway & Ledger)

Проект представляет собой модульное приложение на Go, разделенное на два ключевых сервиса: **API Gateway** (HTTP-сервер) и **Ledger** (сервис учета транзакций с собственным хранилищем в памяти).

## 📁 Структура проекта

```text
project/
│
├── docker-compose.yaml             # Конфигурация запуска инфраструктуры
├── README.md                       # Документация проекта
│
├── api-gateway/                    # HTTP API Gateway
│   ├── Dockerfile                  # Сборка Docker-образа Gateway
│   ├── go.mod                      # Зависимости Gateway
│   ├── go.sum
│   ├── main.go                     # Точка входа HTTP-сервера
│   ├── routes.go                   # Регистрация HTTP-маршрутов
│   ├── handlers.go                 # Обработчики HTTP-запросов
│   ├── middleware.go               # HTTP middleware (логирование, таймаут)
│   ├── response.go                 # Формирование HTTP-ответов
│   ├── handlers_test.go            # Тесты HTTP API
│   │
│   ├── internal/
│   │   ├── api/                    # HTTP DTO и модели запросов/ответов
│   │   │   ├── budget.go
│   │   │   ├── import_csv.go
│   │   │   ├── report.go
│   │   │   └── transaction.go
│   │   │
│   │   ├── grpc/                   # gRPC-клиент для взаимодействия с Ledger
│   │   │   └── client.go
│   │   │
│   │   └── ledger/                 # Интерфейсы и модели Ledger на стороне Gateway
│   │       └── client.go
│   │
│   ├── proto/                      # Protocol Buffers — описание gRPC API
│   │   └── ledger/
│   │       └── v1/
│   │           └── ledger.proto
│   │
│   ├── gen/                        # Сгенерированный Go-код Protocol Buffers
│   │   └── ledger/
│   │       └── v1/
│   │           ├── ledger.pb.go
│   │           └── ledger_grpc.pb.go
│   │
│   └── cover                         # Файл отчёта покрытия тестами
│
└── ledger/                         # Сервис учёта финансовых операций
    ├── Dockerfile                  # Сборка Docker-образа Ledger
    ├── go.mod                      # Зависимости Ledger
    ├── go.sum
    ├── main.go                     # Точка входа gRPC-сервера
    ├── budgets.json                # Данные бюджетов в JSON
    │
    ├── db/
    │   └── db.go                   # Подключение к PostgreSQL
    │
    ├── migrations/                 # SQL-миграции базы данных
    │   └── 001_init.sql
    │
    ├── internal/
    │   ├── app/                     # Инициализация приложения и зависимостей
    │   │   └── factory.go
    │   │
    │   ├── cache/                   # Работа с Redis
    │   │   └── redis.go
    │   │
    │   ├── domain/                  # Доменные модели, ошибки и интерфейсы
    │   │   ├── budget.go
    │   │   ├── budget_test.go
    │   │   ├── errors.go
    │   │   ├── import_csv.go
    │   │   ├── redis.go
    │   │   ├── report.go
    │   │   ├── repository.go
    │   │   ├── transaction.go
    │   │   ├── transaction_test.go
    │   │   └── validatable.go
    │   │
    │   ├── repository/
    │   │   └── postgres/            # Реализация репозиториев PostgreSQL
    │   │       └── storage.go
    │   │
    │   ├── service/                 # Бизнес-логика Ledger
    │   │   ├── ledger_service.go
    │   │   └── service.go
    │   │
    │   └── transport/
    │       └── grpc/                # gRPC-сервер и обработчики RPC
    │           └── server.go
    │
    ├── proto/                       # Protocol Buffers — описание gRPC API
    │   └── ledger/
    │       └── v1/
    │           └── ledger.proto
    │
    ├── gen/                         # Сгенерированный Go-код Protocol Buffers
    │   └── ledger/
    │       └── v1/
    │           ├── ledger.pb.go
    │           └── ledger_grpc.pb.go
    │
    └── cover                         # Файл отчёта покрытия тестами

Назначение основных компонентов

Компонент

Ответственность

api-gateway

Приём HTTP-запросов и взаимодействие с клиентами

internal/api

HTTP-модели запросов и ответов

internal/grpc

Вызовы Ledger через gRPC

internal/ledger

Контракт взаимодействия Gateway с Ledger

ledger/internal/domain

Доменные сущности и интерфейсы

ledger/internal/service

Бизнес-правила и обработка операций

ledger/internal/repository/postgres

Доступ к PostgreSQL

ledger/internal/cache

Интеграция с Redis

ledger/internal/transport/grpc

Обработка входящих gRPC-запросов

ledger/internal/app

Сборка компонентов приложения

proto

Контракты взаимодействия сервисов

gen

Сгенерированные protobuf/gRPC-файлы

migrations

SQL-миграции базы данных

Архитектурный принцип: Gateway отвечает за HTTP API и преобразование запросов, Ledger — за бизнес-логику и работу с данными. Взаимодействие между сервисами осуществляется через gRPC.



## Основные возможности

### Управление транзакциями

- Создание финансовых транзакций.
- Получение списка транзакций.
- Валидация входных данных.
- Проверка бюджетных ограничений перед сохранением.

### Управление бюджетами

- Создание и обновление бюджета категории.
- Получение списка бюджетов.
- Проверка превышения бюджетного лимита при добавлении транзакций.

Бюджет задаётся для категории и учитывает расходы этой категории за всю историю. Отдельный период действия бюджета не задаётся.

### Массовый импорт транзакций (Bulk Import)

Поддерживается массовое добавление транзакций с использованием пула рабочих горутин (Worker Pool).

Особенности реализации:

- Транзакции передаются в канал `jobs`.
- Несколько workers параллельно обрабатывают поступившие задачи.
- Каждый worker выполняет валидацию и проверку бюджетных ограничений через сервис Ledger.
- Результаты обработки передаются в канал `results`.
- Отдельная горутина собирает итоговую статистику.
- Для каждой отклонённой транзакции сохраняется её исходный индекс и описание ошибки.
- Поддерживается отмена обработки через `context.Context`.

Результат импорта содержит:
- `accepted` — количество успешно добавленных транзакций;
- `rejected` — количество отклонённых транзакций;
- `errors` — список ошибок с индексами исходных записей.

Отклонение одной транзакции не прерывает обработку остальных.

Для синхронизации операций с одной категорией используется блокировка на уровне сервиса Ledger.

### Отчёты

Поддерживается формирование сводного отчёта по расходам за указанный период.

Отчёт содержит:
- категории расходов;
- бюджетный лимит каждой категории;
- фактические расходы;
- процент использования бюджета;
- общую сумму расходов за период.

## Технологии

- Go
- HTTP (`net/http`)
- gRPC
- Protocol Buffers
- PostgreSQL
- `context.Context`
- Goroutines и Channels
- `sync.Mutex` и `sync.Map`
- JSON API
- Go testing и Race Detector

---

# API Gateway

HTTP-сервер по умолчанию доступен по адресу:

```text
http://localhost:8080
```

Общий таймаут обработки HTTP-запроса — **10 секунд**.

## HTTP Endpoints

| Метод | Endpoint | Описание | Успешный статус |
|---|---|---|---|
| GET | `/ping` | Проверка доступности Gateway | 200 OK |
| POST | `/api/transactions` | Создание транзакции | 201 Created |
| GET | `/api/transactions` | Получение списка транзакций | 200 OK |
| POST | `/api/transactions/bulk` | Массовый импорт транзакций | 200 OK |
| POST | `/api/budgets` | Создание или обновление бюджета | 201 Created |
| GET | `/api/budgets` | Получение списка бюджетов | 200 OK |
| GET | `/api/reports/summary` | Сводный отчёт по расходам | 200 OK |

## Примеры запросов

### 1. Проверка доступности

```bash
curl -i http://localhost:8080/ping
```

Ожидаемый ответ:

```text
HTTP/1.1 200 OK

pong
```

### 2. Создание транзакции

```bash
curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 450,
    "category": "еда",
    "description": "ланч",
    "date": "2026-11-30T12:00:00Z"
  }'
```

Ожидаемый статус: `201 Created`.

### 3. Получение списка транзакций

```bash
curl -i http://localhost:8080/api/transactions
```

Ожидаемый статус: `200 OK`.

Если транзакций нет, возвращается пустой массив:

```json
[]
```

### 4. Создание бюджета

```bash
curl -i -X POST http://localhost:8080/api/budgets \
  -H "Content-Type: application/json" \
  -d '{
    "category": "еда",
    "limit": 5000
  }'
```

Ожидаемый статус: `201 Created`.

Если бюджет для указанной категории уже существует, он обновляется.

### 5. Получение списка бюджетов

```bash
curl -i http://localhost:8080/api/budgets
```

Ожидаемый статус: `200 OK`.

### 6. Массовый импорт транзакций

Endpoint:

```text
POST /api/transactions/bulk
```

Пример запроса:

```bash
curl -i -X POST http://localhost:8080/api/transactions/bulk \
  -H "Content-Type: application/json" \
  -d '{
    "workers": 3,
    "transactions": [
      {
        "amount": 100,
        "category": "еда",
        "description": "Продукты",
        "date": "2026-11-30T12:00:00Z"
      },
      {
        "amount": 200,
        "category": "транспорт",
        "description": "Такси",
        "date": "2026-11-30T13:00:00Z"
      },
      {
        "amount": 150,
        "category": "развлечения",
        "description": "Кино",
        "date": "2026-11-30T14:00:00Z"
      }
    ]
  }'
```

Параметры запроса:

| Поле | Тип | Описание |
|---|---|---|
| `workers` | integer | Количество workers |
| `transactions` | array | Массив транзакций для импорта |

Пример успешного ответа:

```json
{
  "accepted": 3,
  "rejected": 0,
  "errors": []
}
```

Пример частичного успеха:

```json
{
  "accepted": 2,
  "rejected": 1,
  "errors": [
    {
      "index": 1,
      "message": "budget exceeded"
    }
  ]
}
```

Индексация ошибок начинается с нуля.

HTTP-статус при частичном успехе — `200 OK`. Информация об отклонённых записях содержится в поле `errors`.

### 7. Получение сводного отчёта

Endpoint:

```text
GET /api/reports/summary
```

Параметры:

| Параметр | Формат | Описание |
|---|---|---|
| `from` | `YYYY-MM-DD` | Начало отчётного периода |
| `to` | `YYYY-MM-DD` | Конец отчётного периода |

Пример:

```bash
curl -i "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"
```

Пример ответа:

```json
{
  "categories": [
    {
      "category": "еда",
      "budget_limit": 5000,
      "spent": 1500,
      "budget_usage": 30
    },
    {
      "category": "транспорт",
      "budget_limit": 2000,
      "spent": 500,
      "budget_usage": 25
    }
  ],
  "total_expenses": 2000
}
```

Значения в примере условные.

---

# Обработка ошибок

Ошибки Gateway возвращаются в JSON:

```json
{
  "error": "описание ошибки"
}
```

Основные HTTP-статусы:

| Статус | Описание |
|---|---|
| `400 Bad Request` | Некорректный JSON или ошибка валидации |
| `404 Not Found` | Запрашиваемый ресурс не найден |
| `405 Method Not Allowed` | HTTP-метод не поддерживается |
| `409 Conflict` | Превышен бюджет |
| `500 Internal Server Error` | Внутренняя ошибка сервера |
| `504 Gateway Timeout` | Истёк таймаут или запрос был отменён |

Все JSON-ответы используют заголовок:

```text
Content-Type: application/json; charset=utf-8
```

---

# Запуск проекта

Для запуска необходимы Go, доступная база PostgreSQL и настроенное подключение Ledger к базе данных.

Также необходимо настроить адрес gRPC-сервиса Ledger для Gateway согласно конфигурации проекта.

### 1. Запуск Ledger

Открой отдельный терминал:

```bash
cd ledger
go run .
```

Ledger запускает gRPC-сервер и использует PostgreSQL для хранения данных.

### 2. Запуск API Gateway

Открой второй терминал:

```bash
cd api-gateway
go run .
```

После запуска Gateway будет доступен по адресу:

```text
http://localhost:8080
```

### 3. Проверка Gateway

```bash
curl http://localhost:8080/ping
```

Ожидаемый ответ:

```text
pong
```

---

# Тестирование

Для запуска тестов перейдите в директорию соответствующего сервиса.

### Запуск всех тестов

В Ledger:

```bash
cd ledger
go test ./...
```

В API Gateway:

```bash
cd api-gateway
go test ./...
```

### Проверка на гонки данных

В обоих проектах:

```bash
go test -race ./...
```

Race Detector позволяет обнаруживать небезопасный конкурентный доступ к памяти Go.

Для работы Race Detector в Windows необходим включённый CGO и установленный C-компилятор.

### Измерение покрытия тестами

```bash
go test ./... -cover -coverprofile=cover
```

Просмотр покрытия по функциям:

```bash
go tool cover -func=cover
```

Создание HTML-отчёта:

```bash
go tool cover -html=cover
```

## Проверяемые сценарии

В проекте проверяются следующие сценарии:

1. Создание транзакции.
2. Получение списка транзакций.
3. Создание и обновление бюджета.
4. Получение списка бюджетов.
5. Отклонение транзакции при превышении бюджета.
6. Массовый импорт нескольких транзакций.
7. Частичный успех bulk import.
8. Возврат индексов и описаний ошибок.
9. Формирование сводного отчёта за период.
10. Проверка некорректных HTTP-запросов.
11. Проверка конкурентной безопасности с помощью Race Detector.

---

# Логирование

Gateway использует HTTP middleware для логирования запросов.

Для каждого запроса фиксируются:

- HTTP-метод;
- путь;
- длительность обработки.

Пример:

```text
POST /api/transactions duration=1.234ms
GET /api/budgets duration=0.876ms
POST /api/transactions/bulk duration=15.234ms
```

---

# Итог

Проект демонстрирует взаимодействие двух Go-микросервисов через gRPC, разделение HTTP API и бизнес-логики, работу с PostgreSQL, конкурентную обработку задач через Worker Pool, контроль бюджетных ограничений и формирование аналитических отчётов.