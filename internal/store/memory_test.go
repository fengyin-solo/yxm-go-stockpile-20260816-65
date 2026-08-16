package store

import (
	"context"
	"testing"
	"time"

	"github.com/example/stockpile/internal/model"
)

func TestWarehouseStore(t *testing.T) {
	s, _ := NewMemoryWarehouseStore("", nil, 30*time.Second)
	defer s.Close()

	w := &model.Warehouse{ID: "wh1", Name: "Main Warehouse", Location: "Zone A", Active: true}
	if err := s.Create(context.Background(), w); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := s.GetByID(context.Background(), "wh1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "Main Warehouse" {
		t.Errorf("Name = %q", got.Name)
	}
	// Clone independence
	got.Name = "Changed"
	if orig, _ := s.GetByID(context.Background(), "wh1"); orig.Name != "Main Warehouse" {
		t.Error("clone leaked name")
	}
	list, _ := s.List(context.Background(), model.WarehouseFilter{})
	if len(list) != 1 {
		t.Errorf("List len = %d", len(list))
	}
	if err := s.Delete(context.Background(), "wh1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.GetByID(context.Background(), "wh1"); err != model.ErrNotFound {
		t.Errorf("after delete: err = %v", err)
	}
}

func TestProductStore(t *testing.T) {
	s, _ := NewMemoryProductStore("", nil, 30*time.Second)
	defer s.Close()

	p := &model.Product{ID: "p1", SKU: "SKU-001", Name: "Widget", Category: "electronics", Unit: "pcs", Active: true}
	if err := s.Create(context.Background(), p); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := s.GetByID(context.Background(), "p1")
	if err != nil || got.SKU != "SKU-001" {
		t.Errorf("GetByID: err=%v, sku=%q", err, got.SKU)
	}
	gotSku, err := s.GetBySKU(context.Background(), "sku-001") // case-insensitive
	if err != nil || gotSku.ID != "p1" {
		t.Errorf("GetBySKU: err=%v", err)
	}
	// Duplicate SKU
	if err := s.Create(context.Background(), &model.Product{ID: "p2", SKU: "sku-001", Name: "Duplicate"}); err != model.ErrAlreadyExists {
		t.Errorf("duplicate SKU: err=%v", err)
	}
	// Filter
	list, _ := s.List(context.Background(), model.ProductFilter{Category: "electronics"})
	// All items pass empty category filter
	if len(list) != 1 {
		t.Errorf("List len = %d", len(list))
	}
}

func TestStockLevelStore(t *testing.T) {
	s, _ := NewMemoryStockLevelStore(nil)
	defer s.Close()

	// Add product to cache
	s.SetProductCache([]*model.Product{{ID: "p1", MinStock: 5}})

	sl := &model.StockLevel{ID: "sl1", WarehouseID: "wh1", ProductID: "p1", Quantity: 10}
	if err := s.Upsert(context.Background(), sl); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	got, err := s.GetByKey(context.Background(), "wh1", "p1")
	if err != nil || got.Quantity != 10 {
		t.Errorf("GetByKey: err=%v, qty=%d", err, got.Quantity)
	}
	// Low stock filter
	list, _ := s.List(context.Background(), model.StockLevelFilter{LowStock: true})
	if len(list) != 0 {
		t.Errorf("should have 0 low-stock items, got %d", len(list))
	}
	// Update quantity to low
	s.Upsert(context.Background(), &model.StockLevel{ID: "sl1", WarehouseID: "wh1", ProductID: "p1", Quantity: 3})
	list, _ = s.List(context.Background(), model.StockLevelFilter{LowStock: true})
	if len(list) != 1 {
		t.Errorf("should have 1 low-stock item, got %d", len(list))
	}
}

func TestMovementStore(t *testing.T) {
	s, _ := NewMemoryMovementStore(nil)
	defer s.Close()

	m := &model.Movement{ID: "m1", WarehouseID: "wh1", ProductID: "p1", Type: "in", Quantity: 50, CreatedAt: time.Now().UTC()}
	if err := s.Create(context.Background(), m); err != nil {
		t.Fatalf("Create: %v", err)
	}
	list, _ := s.ListByProduct(context.Background(), "p1", 10)
	if len(list) != 1 {
		t.Errorf("ListByProduct len = %d", len(list))
	}
	list, _ = s.ListByWarehouse(context.Background(), "wh1", 10)
	if len(list) != 1 {
		t.Errorf("ListByWarehouse len = %d", len(list))
	}
}

func ptrBool(b bool) *bool { return &b }
