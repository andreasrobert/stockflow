# StockFlow

A small inventory module: products, stock adjustments, and sales orders (PostgreSQL + Go API + React).


## Prerequisites

- Docker (with Docker Compose)
- Go 1.27+

## How to run

**1. Create the env files** (default example work as-is):

```bash
cp .env.example .env                    # used by docker compose
cp backend/.env.example backend/.env    # used by the Go server
```

**2. Start Postgres, run migrations and seed data:**

```bash
docker compose up -d
```

**3. Start the API** (run from `backend/` so it picks up `backend/.env`):

```bash
cd backend
go run ./cmd/app
```


## API

### `GET /api/products`

Lists products, with optional search and pagination.


```bash
curl 'localhost:8080/api/products'
curl 'localhost:8080/api/products?search=mouse'
curl 'localhost:8080/api/products?page=2&limit=5'
```

Response for `?search=mouse` (trimmed to the first item):

```json
{
  "data": [
    {
      "id": 1,
      "sku": "SKU-001",
      "name": "Wireless Mouse",
      "price": 300000,
      "stock": 50,
      "is_active": true,
      "created_at": "2026-12-08T13:37:19.496872+07:00",
      "last_movement_at": null
    }
  ],
  "page": 1,
  "limit": 20,
  "total": 3
}
```

`total` is the number of matches across all pages, not just this page. `data` is `[]` (never `null`) when nothing matches.

Errors use one envelope: `{"error": {"code": "...", "message": "..."}}`.




## Development notes

After adding a new migration, check that it parses correctly:

```bash
cd backend/migrations
goose -v validate
```