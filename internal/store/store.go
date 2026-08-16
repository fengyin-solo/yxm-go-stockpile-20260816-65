package store

import (
	"context"

	"github.com/example/stockpile/internal/model"
)

// WarehouseStore manages warehouses in the backing store.
type WarehouseStore interface {
	Create(ctx context.Context, w *model.Warehouse) error
	GetByID(ctx context.Context, id string) (*model.Warehouse, error)
	Update(ctx context.Context, w *model.Warehouse) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter model.WarehouseFilter) ([]*model.Warehouse, error)
	Close() error
}

// ProductStore manages products in the backing store.
type ProductStore interface {
	Create(ctx context.Context, p *model.Product) error
	GetByID(ctx context.Context, id string) (*model.Product, error)
	GetBySKU(ctx context.Context, sku string) (*model.Product, error)
	Update(ctx context.Context, p *model.Product) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter model.ProductFilter) ([]*model.Product, error)
	Close() error
}

// StockLevelStore manages stock levels in the backing store.
type StockLevelStore interface {
	GetByKey(ctx context.Context, warehouseID, productID string) (*model.StockLevel, error)
	Upsert(ctx context.Context, sl *model.StockLevel) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter model.StockLevelFilter) ([]*model.StockLevel, error)
	Close() error
}

// MovementStore manages inventory movements in the backing store.
type MovementStore interface {
	Create(ctx context.Context, m *model.Movement) error
	ListByProduct(ctx context.Context, productID string, limit int) ([]*model.Movement, error)
	ListByWarehouse(ctx context.Context, warehouseID string, limit int) ([]*model.Movement, error)
	Close() error
}
