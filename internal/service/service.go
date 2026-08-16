package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/example/stockpile/internal/model"
	"github.com/example/stockpile/internal/store"
)

// WarehouseService handles warehouse business logic.
type WarehouseService struct {
	store store.WarehouseStore
	now   func() time.Time
}

// NewWarehouseService creates a new WarehouseService.
func NewWarehouseService(store store.WarehouseStore) *WarehouseService {
	return &WarehouseService{store: store, now: time.Now}
}

// Create creates a new warehouse.
func (s *WarehouseService) Create(ctx context.Context, w *model.Warehouse) (*model.Warehouse, error) {
	w.Normalize()
	if w.Name == "" {
		return nil, fmt.Errorf("%w: name is required", model.ErrInvalidInput)
	}
	w.ID = newID()
	w.Active = true
	w.CreatedAt = s.now().UTC()
	w.UpdatedAt = w.CreatedAt
	if err := s.store.Create(ctx, w); err != nil {
		return nil, err
	}
	return w.Clone(), nil
}

// GetByID returns a warehouse by ID.
func (s *WarehouseService) GetByID(ctx context.Context, id string) (*model.Warehouse, error) {
	return s.store.GetByID(ctx, id)
}

// Update updates an existing warehouse.
func (s *WarehouseService) Update(ctx context.Context, id string, req *UpdateWarehouseRequest) (*model.Warehouse, error) {
	w, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	req.Apply(w)
	w.Normalize()
	if w.Name == "" {
		return nil, fmt.Errorf("%w: name is required", model.ErrInvalidInput)
	}
	w.UpdatedAt = s.now().UTC()
	if err := s.store.Update(ctx, w); err != nil {
		return nil, err
	}
	return w.Clone(), nil
}

// Delete deletes a warehouse.
func (s *WarehouseService) Delete(ctx context.Context, id string) error {
	return s.store.Delete(ctx, id)
}

// List returns warehouses matching the filter.
func (s *WarehouseService) List(ctx context.Context, filter model.WarehouseFilter) ([]*model.Warehouse, error) {
	return s.store.List(ctx, filter)
}

// UpdateWarehouseRequest describes fields that can be updated on a warehouse.
type UpdateWarehouseRequest struct {
	Name        *string `json:"name"`
	Location    *string `json:"location"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
	Active      *bool   `json:"active"`
}

func (r *UpdateWarehouseRequest) Apply(w *model.Warehouse) {
	if r.Name != nil {
		w.Name = *r.Name
	}
	if r.Location != nil {
		w.Location = *r.Location
	}
	if r.Description != nil {
		w.Description = *r.Description
	}
	if r.Capacity != nil {
		w.Capacity = *r.Capacity
	}
	if r.Active != nil {
		w.Active = *r.Active
	}
}

// ProductService handles product business logic.
type ProductService struct {
	store store.ProductStore
	now   func() time.Time
}

// NewProductService creates a new ProductService.
func NewProductService(store store.ProductStore) *ProductService {
	return &ProductService{store: store, now: time.Now}
}

// Create creates a new product.
func (s *ProductService) Create(ctx context.Context, p *model.Product) (*model.Product, error) {
	p.Normalize()
	if p.SKU == "" {
		return nil, fmt.Errorf("%w: SKU is required", model.ErrInvalidInput)
	}
	if p.Name == "" {
		return nil, fmt.Errorf("%w: name is required", model.ErrInvalidInput)
	}
	if p.Unit == "" {
		p.Unit = "pcs"
	}
	p.ID = newID()
	p.Active = true
	p.CreatedAt = s.now().UTC()
	p.UpdatedAt = p.CreatedAt
	if err := s.store.Create(ctx, p); err != nil {
		return nil, err
	}
	return p.Clone(), nil
}

// GetByID returns a product by ID.
func (s *ProductService) GetByID(ctx context.Context, id string) (*model.Product, error) {
	return s.store.GetByID(ctx, id)
}

// Update updates an existing product.
func (s *ProductService) Update(ctx context.Context, id string, req *UpdateProductRequest) (*model.Product, error) {
	p, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	req.Apply(p)
	p.Normalize()
	if p.SKU == "" {
		return nil, fmt.Errorf("%w: SKU is required", model.ErrInvalidInput)
	}
	if p.Name == "" {
		return nil, fmt.Errorf("%w: name is required", model.ErrInvalidInput)
	}
	p.UpdatedAt = s.now().UTC()
	if err := s.store.Update(ctx, p); err != nil {
		return nil, err
	}
	return p.Clone(), nil
}

// Delete deletes a product.
func (s *ProductService) Delete(ctx context.Context, id string) error {
	return s.store.Delete(ctx, id)
}

// List returns products matching the filter.
func (s *ProductService) List(ctx context.Context, filter model.ProductFilter) ([]*model.Product, error) {
	return s.store.List(ctx, filter)
}

// UpdateProductRequest describes fields that can be updated on a product.
type UpdateProductRequest struct {
	SKU         *string `json:"sku"`
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Category    *string `json:"category"`
	Unit        *string `json:"unit"`
	MinStock    *int    `json:"min_stock"`
	Active      *bool   `json:"active"`
}

func (r *UpdateProductRequest) Apply(p *model.Product) {
	if r.SKU != nil {
		p.SKU = *r.SKU
	}
	if r.Name != nil {
		p.Name = *r.Name
	}
	if r.Description != nil {
		p.Description = *r.Description
	}
	if r.Category != nil {
		p.Category = *r.Category
	}
	if r.Unit != nil {
		p.Unit = *r.Unit
	}
	if r.MinStock != nil {
		p.MinStock = *r.MinStock
	}
	if r.Active != nil {
		p.Active = *r.Active
	}
}

// InventoryService handles stock level and movement business logic.
type InventoryService struct {
	stockStore   store.StockLevelStore
	movementStore store.MovementStore
	productStore store.ProductStore
	now          func() time.Time
}

// NewInventoryService creates a new InventoryService.
func NewInventoryService(stockStore store.StockLevelStore, movementStore store.MovementStore, productStore store.ProductStore) *InventoryService {
	return &InventoryService{
		stockStore:   stockStore,
		movementStore: movementStore,
		productStore: productStore,
		now:          time.Now,
	}
}

// RecordMovement records an inventory movement and updates stock levels accordingly.
func (s *InventoryService) RecordMovement(ctx context.Context, m *model.Movement) error {
	if m.Quantity <= 0 {
		return fmt.Errorf("%w: quantity must be positive", model.ErrInvalidInput)
	}
	validTypes := map[string]bool{"in": true, "out": true, "transfer_in": true, "transfer_out": true}
	if !validTypes[m.Type] {
		return fmt.Errorf("%w: type must be in, out, transfer_in, or transfer_out", model.ErrInvalidInput)
	}

	// Get or create stock level for source warehouse
	sl, err := s.stockStore.GetByKey(ctx, m.WarehouseID, m.ProductID)
	if err == model.ErrNotFound {
		if m.Type == "out" || m.Type == "transfer_out" {
			return fmt.Errorf("%w: insufficient stock", model.ErrInvalidInput)
		}
		sl = &model.StockLevel{
			ID:          newID(),
			WarehouseID: m.WarehouseID,
			ProductID:   m.ProductID,
			Quantity:    0,
		}
	} else if err != nil {
		return err
	}

	// Check stock for out movements
	if m.Type == "out" || m.Type == "transfer_out" {
		if sl.Quantity < m.Quantity {
			return fmt.Errorf("%w: insufficient stock (have %d, need %d)", model.ErrInvalidInput, sl.Quantity, m.Quantity)
		}
		sl.Quantity -= m.Quantity
	} else {
		sl.Quantity += m.Quantity
	}
	if err := s.stockStore.Upsert(ctx, sl); err != nil {
		return err
	}

	// Handle transfer: also update destination warehouse
	if m.Type == "transfer_in" && m.ToWarehouseID != "" {
		dest, err := s.stockStore.GetByKey(ctx, m.ToWarehouseID, m.ProductID)
		if err == model.ErrNotFound {
			dest = &model.StockLevel{
				ID:          newID(),
				WarehouseID: m.ToWarehouseID,
				ProductID:   m.ProductID,
				Quantity:    0,
			}
		} else if err != nil {
			return err
		}
		dest.Quantity += m.Quantity
		if err := s.stockStore.Upsert(ctx, dest); err != nil {
			return err
		}
	}

	m.ID = newID()
	m.CreatedAt = s.now().UTC()
	return s.movementStore.Create(ctx, m)
}

// GetStockLevel returns the stock level for a warehouse/product combination.
func (s *InventoryService) GetStockLevel(ctx context.Context, warehouseID, productID string) (*model.StockLevel, error) {
	return s.stockStore.GetByKey(ctx, warehouseID, productID)
}

// ListStockLevels returns stock levels matching the filter.
func (s *InventoryService) ListStockLevels(ctx context.Context, filter model.StockLevelFilter) ([]*model.StockLevel, error) {
	// Refresh product cache for minStock. Load every product (including
	// inactive ones) so low-stock alerts still fire for discontinued items
	// that still have stock on hand.
	products, _ := s.productStore.List(ctx, model.ProductFilter{})
	s.stockStore.(*store.MemoryStockLevelStore).SetProductCache(products)
	return s.stockStore.List(ctx, filter)
}

// ListMovements returns recent movements for a product or warehouse.
func (s *InventoryService) ListMovements(ctx context.Context, productID, warehouseID string, limit int) ([]*model.Movement, error) {
	if productID != "" {
		return s.movementStore.ListByProduct(ctx, productID, limit)
	}
	if warehouseID != "" {
		return s.movementStore.ListByWarehouse(ctx, warehouseID, limit)
	}
	return nil, nil
}

func newID() string {
	b := make([]byte, 16)
	rand.Read(b) // #nosec G404
	return fmt.Sprintf("%x", b)
}
