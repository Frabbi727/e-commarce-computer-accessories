# E-Commerce Computer Accessories & ERP - Agent Rules

This workspace follows a Modular Monolith architecture based on Domain-Driven Design (DDD) and Clean Architecture principles.

## Core Architectural Principles
- **Modular Monolith**: Code is organized into independent, encapsulated business modules.
- **Domain-Driven Design (DDD)**: Business logic resides within the `domain` layer of each module.
- **Clean Architecture**: Strong boundary isolation. Outer layers depend on inner layers, never the reverse.
  - **Dependency Flow**: Presentation ➔ Application ➔ Domain ➔ Infrastructure (Domain has no outward dependencies).
- **API First**: Expose all APIs under `/api/v1` with consistent success/error response formats.
- **AI Friendly**: Clean code, descriptive naming, explicit types, and minimal magic.

## Project Structure
All Go backend code is structured in the `backend/` directory:
- `backend/cmd/api/`: API entry point.
- `backend/cmd/worker/`: Background worker/job handler.
- `backend/internal/modules/`: Business modules.
- `backend/internal/shared/`: Shared utilities, middleware, and common models.
- `backend/pkg/`: Reusable packages that can be exported.
- `backend/configs/`: Configuration files and loaders.
- `backend/migrations/`: Database migration scripts.

## Module Folder Structure
Each module under `backend/internal/modules/<module_name>/` contains:
- `domain/`: Business entities, value objects, domain events, and repository interfaces. (No SQL, HTTP, Redis, etc.)
- `application/`: Use cases, DTOs, commands, queries, and application services.
- `infrastructure/`: Database access (sqlc repositories, queries), cache (Redis), message queues (Asynq), external services.
- `presentation/`: API handlers, routing, request/response models, middleware.
- `tests/`: Module-specific unit and integration tests.

## Stack & Libraries
- **Language**: Go (v1.26+)
- **HTTP**: Gin
- **Database**: PostgreSQL (sqlc for query layer, golang-migrate for schema)
- **Cache**: Redis
- **Queue**: Asynq (Redis-backed)
- **Logging**: Zap (Structured logging with fields: `request_id`, `user_id`, `duration`, `status`)
- **Authentication**: JWT (JSON Web Tokens) with RBAC

## Critical Business Rules

### 1. Inventory Management
- **Never** add a `stock` column to `products`.
- **Always** track stock via `stock_transactions` table with:
  - `warehouse_id` (UUID)
  - `product_id` (UUID)
  - `quantity` (int)
  - `movement_type` (`IN` / `OUT`)
  - `reference` (order_id, purchase_id, etc.)
- Current stock is dynamically computed as: `SUM(IN) - SUM(OUT)`.

### 2. Accounting (Double-Entry Ledger)
- Double-entry ledger is required.
- Required tables: `accounts`, `journals`, `journal_entries`.
- **Rule**: `Debit == Credit` must be validated on every transaction.
- **Never** store account balances directly. Dynamically calculate balance.

### 3. Events
- Modules must be decoupled.
- Communication between modules must be event-driven (e.g., `OrderPaid` ➔ `ReduceInventory` ➔ `CreateJournal` ➔ `SendNotification`).
- No direct synchronous module calls across boundaries.

## API Response Formats

### Success
```json
{
  "success": true,
  "data": {}
}
```

### Error
```json
{
  "success": false,
  "code": "ERROR_CODE",
  "message": "Human readable message"
}
```
