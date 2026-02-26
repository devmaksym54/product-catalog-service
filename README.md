# Product Catalog Service

**EN:** Product catalog service with DDD, Clean Architecture, CQRS, and transactional outbox. Stack: Go 1.21+, Google Cloud Spanner, gRPC, Protocol Buffers.

**UA:** Сервіс каталогу продуктів з DDD, Clean Architecture, CQRS та транзакційним outbox. Стек: Go 1.21+, Google Cloud Spanner, gRPC, Protocol Buffers.

---

## Українською (UA)

## Вимоги

- Go 1.21+
- Docker (для Spanner Emulator)
- (Опційно) gcloud CLI для міграцій

## Швидкий старт

### 1. Запуск Spanner Emulator

```bash
docker-compose up -d
```

Емулятор слухає порти 9010 та 9020.

### 2. Міграції

Створіть інстанс та базу в емуляторі та застосуйте DDL:

```bash
export SPANNER_EMULATOR_HOST=localhost:9010

# Створення інстансу та БД (приклад через gcloud)
gcloud spanner instances create test-instance \
  --config=emulator-config \
  --description="Test" \
  --project=test-project

gcloud spanner databases create test-db \
  --instance=test-instance \
  --project=test-project

gcloud spanner databases ddl update test-db \
  --instance=test-instance \
  --project=test-project \
  --ddl-file=migrations/001_initial_schema.sql
```

Файл схеми: `migrations/001_initial_schema.sql`.

### 3. Запуск тестів

```bash
# Юніт-тести (без емулятора)
make test

# E2E (потрібен запущений емулятор і застосовані міграції)
export SPANNER_EMULATOR_HOST=localhost:9010
make test-e2e
```

### 4. Запуск gRPC-сервера

```bash
export SPANNER_EMULATOR_HOST=localhost:9010
make run
```

Сервіс слухає порт **8080**. Для продакшену вкажіть реальний connection string замість `test-project/test-instance/test-db` у `cmd/server/main.go`.

## Структура проєкту

- **cmd/server** — точка входу, gRPC-сервер.
- **internal/app/product** — домен продукту: aggregate, value objects, use cases, queries, contracts, repo.
- **internal/models** — моделі БД (m_product, m_outbox).
- **internal/transport/grpc/product** — gRPC-хендлери та маппінг.
- **internal/services** — DI (options).
- **commitplan** — абстракція плану коміту; **commitplan/drivers/spanner** — застосування мутацій у одній транзакції Spanner.
- **pkg/clock, pkg/committer** — абстракції часу та комітера.
- **proto/product/v1** — визначення gRPC API.
- **migrations** — DDL для Spanner.
- **tests/e2e** — E2E-тести (Spanner emulator).

## Патерни

- **Domain purity**: домен без context, БД, proto; гроші через `*big.Rat`; доменні події як прості struct.
- **Golden Mutation**: write = завантажити/створити aggregate → викликати домен → зібрати plan (repo повертає mutations, не застосовує) → додати outbox → **usecase** викликає `committer.Apply(ctx, plan)`.
- **CQRS**: команди через aggregate та commit plan; запити через ReadModel і DTO.
- **Transactional Outbox**: події з aggregate пишуться в таблицю outbox у тій самій транзакції (Spanner Apply), без фонового публішування в завданні.

## Рішення та обмеження

- **CommitPlan**: власна реалізація в `commitplan` та `commitplan/drivers/spanner`; один виклик `Apply` = один `client.Apply` з усіма мутаціями.
- **Гроші**: зберігання як numerator/denominator (INT64), розрахунки через `math/big.Rat` у доменному сервісі PricingCalculator.
- **Proto**: у репо є спрощені Go-стаби в `gen/proto/product/v1` для збірки без protoc; для повноцінного gRPC можна згенерувати код через `protoc`/buf.
- **Outbox**: лише запис у таблицю; процесор подій (публікація в Pub/Sub тощо) не реалізований за умовами завдання.

## API (gRPC)

- **CreateProduct**, **UpdateProduct**, **ActivateProduct**, **DeactivateProduct**, **ApplyDiscount**, **RemoveDiscount** — команди.
- **GetProduct**, **ListProducts** — запити (з effective price та фільтрами).

Визначення: `proto/product/v1/product_service.proto`.

---

## English (EN)

### Requirements

- Go 1.21+
- Docker (for Spanner Emulator)
- (Optional) gcloud CLI for migrations

### Quick start

**1. Start Spanner Emulator**

```bash
docker-compose up -d
```

Emulator listens on ports 9010 and 9020.

**2. Migrations**

Create instance and database in the emulator, then apply DDL:

```bash
export SPANNER_EMULATOR_HOST=localhost:9010

# Create instance and DB (example via gcloud)
gcloud spanner instances create test-instance \
  --config=emulator-config \
  --description="Test" \
  --project=test-project

gcloud spanner databases create test-db \
  --instance=test-instance \
  --project=test-project

gcloud spanner databases ddl update test-db \
  --instance=test-instance \
  --project=test-project \
  --ddl-file=migrations/001_initial_schema.sql
```

Schema file: `migrations/001_initial_schema.sql`.

**3. Run tests**

```bash
# Unit tests (no emulator)
make test

# E2E (requires running emulator and applied migrations)
export SPANNER_EMULATOR_HOST=localhost:9010
make test-e2e
```

**4. Start gRPC server**

```bash
export SPANNER_EMULATOR_HOST=localhost:9010
make run
```

Service listens on port **8080**. For production, set the real connection string instead of `test-project/test-instance/test-db` in `cmd/server/main.go`.

### Project structure

- **cmd/server** — entry point, gRPC server.
- **internal/app/product** — product domain: aggregate, value objects, use cases, queries, contracts, repo.
- **internal/models** — DB models (m_product, m_outbox).
- **internal/transport/grpc/product** — gRPC handlers and mapping.
- **internal/services** — DI (options).
- **commitplan** — commit plan abstraction; **commitplan/drivers/spanner** — apply mutations in a single Spanner transaction.
- **pkg/clock, pkg/committer** — time and committer abstractions.
- **proto/product/v1** — gRPC API definition.
- **migrations** — Spanner DDL.
- **tests/e2e** — E2E tests (Spanner emulator).

### Patterns

- **Domain purity:** no context, DB, or proto in domain; money via `*big.Rat`; domain events as simple structs.
- **Golden Mutation:** write = load/create aggregate → call domain → build plan (repo returns mutations, does not apply) → add outbox → **usecase** calls `committer.Apply(ctx, plan)`.
- **CQRS:** commands via aggregate and commit plan; queries via ReadModel and DTOs.
- **Transactional Outbox:** events from aggregate are written to the outbox table in the same transaction (Spanner Apply); no background publisher in this task.

### Decisions and limitations

- **CommitPlan:** custom implementation in `commitplan` and `commitplan/drivers/spanner`; one `Apply` call = one `client.Apply` with all mutations.
- **Money:** stored as numerator/denominator (INT64), calculations via `math/big.Rat` in the PricingCalculator domain service.
- **Proto:** repo contains simplified Go stubs in `gen/proto/product/v1` for building without protoc; for full gRPC you can generate code via `protoc`/buf.
- **Outbox:** only writing to the table; event processor (publishing to Pub/Sub etc.) is not implemented per task requirements.

### API (gRPC)

- **CreateProduct**, **UpdateProduct**, **ActivateProduct**, **DeactivateProduct**, **ApplyDiscount**, **RemoveDiscount** — commands.
- **GetProduct**, **ListProducts** — queries (with effective price and filters).

Definition: `proto/product/v1/product_service.proto`.
