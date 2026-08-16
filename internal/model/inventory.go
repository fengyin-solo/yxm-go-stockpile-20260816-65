// Package model defines the domain entities for the stockpile inventory service.
package model

import (
	"strings"
	"time"
)

// Warehouse represents a physical storage location.
type Warehouse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Location    string    `json:"location,omitempty"`
	Capacity    int       `json:"capacity,omitempty"` // 0 = unlimited
	Description string    `json:"description,omitempty"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Clone returns a deep copy of the warehouse.
func (w *Warehouse) Clone() *Warehouse {
	if w == nil {
		return nil
	}
	cp := *w
	return &cp
}

// Normalize trims whitespace from name and location.
func (w *Warehouse) Normalize() {
	w.Name = strings.TrimSpace(w.Name)
	w.Location = strings.TrimSpace(w.Location)
	w.Description = strings.TrimSpace(w.Description)
}

// Product represents a tradeable item in the inventory.
type Product struct {
	ID          string    `json:"id"`
	SKU         string    `json:"sku"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Category    string    `json:"category,omitempty"`
	Unit        string    `json:"unit"` // e.g. "pcs", "kg", "boxes"
	MinStock    int       `json:"min_stock,omitempty"` // low-stock alert threshold
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Clone returns a deep copy of the product.
func (p *Product) Clone() *Product {
	if p == nil {
		return nil
	}
	cp := *p
	return &cp
}

// Normalize trims whitespace and uppercases the SKU.
func (p *Product) Normalize() {
	p.SKU = strings.ToUpper(strings.TrimSpace(p.SKU))
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	p.Category = strings.TrimSpace(p.Category)
	p.Unit = strings.TrimSpace(p.Unit)
}

// StockLevel records the current quantity of a product at a warehouse.
type StockLevel struct {
	ID          string    `json:"id"`
	WarehouseID string    `json:"warehouse_id"`
	ProductID   string    `json:"product_id"`
	Quantity    int       `json:"quantity"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Clone returns a deep copy of the stock level.
func (s *StockLevel) Clone() *StockLevel {
	if s == nil {
		return nil
	}
	cp := *s
	return &cp
}

// IsLowStock reports whether the stock level is at or below the product's minimum.
func (s *StockLevel) IsLowStock(minStock int) bool {
	return s.Quantity <= minStock
}

// Movement records an inventory change (in or out).
type Movement struct {
	ID            string    `json:"id"`
	WarehouseID   string    `json:"warehouse_id"`
	ProductID     string    `json:"product_id"`
	Type          string    `json:"type"` // "in" | "out" | "transfer_in" | "transfer_out"
	Quantity      int       `json:"quantity"`
	Reference     string    `json:"reference,omitempty"` // PO number, order ID, etc.
	Notes         string    `json:"notes,omitempty"`
	ToWarehouseID string    `json:"to_warehouse_id,omitempty"` // for transfers
	CreatedAt     time.Time `json:"created_at"`
}

// Clone returns a deep copy of the movement.
func (m *Movement) Clone() *Movement {
	if m == nil {
		return nil
	}
	cp := *m
	return &cp
}

// IsPositive reports whether this movement increases stock.
func (m *Movement) IsPositive() bool {
	return m.Type == "in" || m.Type == "transfer_in"
}

// WarehouseFilter constrains warehouse listing queries.
type WarehouseFilter struct {
	Active   *bool
	Query    string
}

// Matches reports whether the warehouse satisfies the filter.
func (f *WarehouseFilter) Matches(w *Warehouse) bool {
	if f.Active != nil && w.Active != *f.Active {
		return false
	}
	if f.Query != "" {
		q := strings.ToLower(f.Query)
		if !strings.Contains(strings.ToLower(w.Name), q) &&
			!strings.Contains(strings.ToLower(w.Location), q) {
			return false
		}
	}
	return true
}

// ProductFilter constrains product listing queries.
type ProductFilter struct {
	Active   *bool
	Category string
	SKU      string
	Query    string
}

// Matches reports whether the product satisfies the filter.
func (f *ProductFilter) Matches(p *Product) bool {
	if f.Active != nil && p.Active != *f.Active {
		return false
	}
	if f.Category != "" && !strings.EqualFold(p.Category, f.Category) {
		return false
	}
	if f.SKU != "" && !strings.EqualFold(p.SKU, f.SKU) {
		return false
	}
	if f.Query != "" {
		q := strings.ToLower(f.Query)
		if !strings.Contains(strings.ToLower(p.Name), q) &&
			!strings.Contains(strings.ToLower(p.SKU), q) &&
			!strings.Contains(strings.ToLower(p.Description), q) {
			return false
		}
	}
	return true
}

// StockLevelFilter constrains stock level listing queries.
type StockLevelFilter struct {
	WarehouseID string
	ProductID   string
	LowStock    bool // only show items at or below min stock
}

// Matches reports whether the stock level satisfies the filter.
func (f *StockLevelFilter) Matches(s *StockLevel, minStock int) bool {
	if f.WarehouseID != "" && s.WarehouseID != f.WarehouseID {
		return false
	}
	if f.ProductID != "" && s.ProductID != f.ProductID {
		return false
	}
	if f.LowStock && !s.IsLowStock(minStock) {
		return false
	}
	return true
}
