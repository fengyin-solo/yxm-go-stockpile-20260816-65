# Stockpile

Inventory management microservice — track warehouse stock levels, products, and inventory movements.

## Features

- **Warehouses** — create, update, list, and delete storage locations with capacity limits
- **Products** — manage product catalog with SKU, category, unit, and low-stock thresholds
- **Stock Levels** — real-time quantity per warehouse/product, low-stock alerts
- **Movements** — record stock in/out/transfer transactions with full audit trail

## Architecture

```
cmd/stockpile/
internal/
  model/        — Warehouse, Product, StockLevel, Movement entities with Clone/Normalize
  config/       — STOCKPILE_* env var configuration
  logger/       — leveled structured logger with child loggers
  auth/         — bearer-token authenticator with rotating keys
  middleware/   — request ID, structured logging, panic recovery, auth, timeout, rate-limit
  store/        — in-memory stores with atomic JSON-file persistence (write-ahead temp + rename)
  service/      — WarehouseService, ProductService, InventoryService (business logic)
  validator/    — request payload validation
  httpapi/      — REST handler layer, JSON responses, path-segment routing
```

## Building

```bash
go build ./cmd/stockpile
```

## Testing

```bash
go test -race ./...
go vet ./...
```

## Configuration

| Variable | Default | Description |
|---|---|---|
| `STOCKPILE_ADDR` | `:8080` | HTTP listen address |
| `STOCKPILE_DATA_DIR` | `""` | Directory for JSON persistence (empty = in-memory only) |
| `STOCKPILE_AUTH_TOKEN` | `""` | Bearer token for authentication (required for non-read endpoints) |
| `STOCKPILE_MAX_BODY` | `4096` | Max request body bytes |
| `STOCKPILE_TIMEOUT` | `10s` | request timeout |
| `STOCKPILE_RATE_LIMIT` | `100` | requests per window per IP |
| `STOCKPILE_RATE_WINDOW` | `1m` | rate-limit sliding window |

## API Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/warehouses` | List warehouses |
| `POST` | `/api/v1/warehouses` | Create warehouse |
| `GET` | `/api/v1/warehouses/{id}` | Get warehouse |
| `PUT` | `/api/v1/warehouses/{id}` | Update warehouse |
| `DELETE` | `/api/v1/warehouses/{id}` | Delete warehouse |
| `GET` | `/api/v1/products` | List products |
| `POST` | `/api/v1/products` | Create product |
| `GET` | `/api/v1/products/{id}` | Get product |
| `PUT` | `/api/v1/products/{id}` | Update product |
| `DELETE` | `/api/v1/products/{id}` | Delete product |
| `GET` | `/api/v1/inventory/stock` | List stock levels |
| `GET` | `/api/v1/inventory/stock/{warehouseID}/{productID}` | Get stock level |
| `POST` | `/api/v1/inventory/movements` | Record movement |
| `GET` | `/api/v1/inventory/movements` | List movements |

## Data Model

- **Warehouse** — id, name, location, capacity, description, active, timestamps
- **Product** — id, sku, name, description, category, unit, minStock, active, timestamps
- **StockLevel** — id, warehouseID, productID, quantity, updatedAt
- **Movement** — id, warehouseID, productID, type (in/out/transfer_in/transfer_out), quantity, reference, notes, toWarehouseID, createdAt

## Persistence

Stores write atomically to temp files then rename, safe for concurrent use. Set `STOCKPILE_DATA_DIR` to enable.
