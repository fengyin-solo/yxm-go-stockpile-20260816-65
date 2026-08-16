package service

import (
	"context"
	"testing"
	"time"

	"github.com/example/stockpile/internal/model"
	"github.com/example/stockpile/internal/store"
)

func stockpileTest(t *testing.T) (*WarehouseService, *ProductService, *InventoryService) {
	t.Helper()
	whStore, _ := store.NewMemoryWarehouseStore("", nil, 30*time.Second)
	prodStore, _ := store.NewMemoryProductStore("", nil, 30*time.Second)
	stockStore, _ := store.NewMemoryStockLevelStore(nil)
	movStore, _ := store.NewMemoryMovementStore(nil)
	t.Cleanup(func() {
		whStore.Close()
		prodStore.Close()
		stockStore.Close()
		movStore.Close()
	})
	whSvc := NewWarehouseService(whStore)
	prodSvc := NewProductService(prodStore)
	invSvc := NewInventoryService(stockStore, movStore, prodStore)
	return whSvc, prodSvc, invSvc
}

func TestWarehouseCreate(t *testing.T) {
	whSvc, _, _ := stockpileTest(t)
	w, err := whSvc.Create(context.Background(), &model.Warehouse{Name: "  Main Warehouse  ", Location: "  Zone A  "})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if w.Name != "Main Warehouse" {
		t.Errorf("Name = %q, want normalized", w.Name)
	}
	if w.ID == "" {
		t.Error("ID should be generated")
	}
}

func TestWarehouseCreateEmptyName(t *testing.T) {
	whSvc, _, _ := stockpileTest(t)
	if _, err := whSvc.Create(context.Background(), &model.Warehouse{Name: ""}); err == nil {
		t.Error("empty name should error")
	}
}

func TestProductCreate(t *testing.T) {
	_, prodSvc, _ := stockpileTest(t)
	p, err := prodSvc.Create(context.Background(), &model.Product{SKU: "  sku-001  ", Name: "  Widget  ", Unit: "pcs"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if p.SKU != "SKU-001" {
		t.Errorf("SKU = %q, want uppercased", p.SKU)
	}
}

func TestProductDuplicateSKU(t *testing.T) {
	_, prodSvc, _ := stockpileTest(t)
	prodSvc.Create(context.Background(), &model.Product{SKU: "SKU-001", Name: "A"})
	if _, err := prodSvc.Create(context.Background(), &model.Product{SKU: "sku-001", Name: "B"}); err != model.ErrAlreadyExists {
		t.Errorf("duplicate SKU: err=%v", err)
	}
}

func TestInventoryRecordMovement(t *testing.T) {
	_, _, invSvc := stockpileTest(t)

	// Stock in
	m := &model.Movement{WarehouseID: "wh1", ProductID: "p1", Type: "in", Quantity: 100, Reference: "PO-001"}
	if err := invSvc.RecordMovement(context.Background(), m); err != nil {
		t.Fatalf("RecordMovement in: %v", err)
	}

	// Check stock
	sl, err := invSvc.GetStockLevel(context.Background(), "wh1", "p1")
	if err != nil {
		t.Fatalf("GetStockLevel: %v", err)
	}
	if sl.Quantity != 100 {
		t.Errorf("Quantity = %d, want 100", sl.Quantity)
	}

	// Stock out
	m2 := &model.Movement{WarehouseID: "wh1", ProductID: "p1", Type: "out", Quantity: 30, Reference: "SO-001"}
	if err := invSvc.RecordMovement(context.Background(), m2); err != nil {
		t.Fatalf("RecordMovement out: %v", err)
	}
	sl, _ = invSvc.GetStockLevel(context.Background(), "wh1", "p1")
	if sl.Quantity != 70 {
		t.Errorf("after out: Quantity = %d, want 70", sl.Quantity)
	}

	// Insufficient stock
	m3 := &model.Movement{WarehouseID: "wh1", ProductID: "p1", Type: "out", Quantity: 100}
	if err := invSvc.RecordMovement(context.Background(), m3); err == nil {
		t.Error("should error on insufficient stock")
	}
}

func TestInventoryTransfer(t *testing.T) {
	_, _, invSvc := stockpileTest(t)

	// Put stock in wh1
	invSvc.RecordMovement(context.Background(), &model.Movement{WarehouseID: "wh1", ProductID: "p1", Type: "in", Quantity: 50})

	// Transfer: out from wh1, in to wh2
	m := &model.Movement{WarehouseID: "wh1", ProductID: "p1", Type: "out", Quantity: 20}
	if err := invSvc.RecordMovement(context.Background(), m); err != nil {
		t.Fatalf("out: %v", err)
	}
	m2 := &model.Movement{WarehouseID: "wh2", ProductID: "p1", Type: "transfer_in", Quantity: 20}
	if err := invSvc.RecordMovement(context.Background(), m2); err != nil {
		t.Fatalf("transfer_in: %v", err)
	}

	sl1, err := invSvc.GetStockLevel(context.Background(), "wh1", "p1")
	if err != nil {
		t.Fatalf("GetStockLevel wh1: %v", err)
	}
	sl2, err := invSvc.GetStockLevel(context.Background(), "wh2", "p1")
	if err != nil {
		t.Fatalf("GetStockLevel wh2: %v", err)
	}
	if sl1.Quantity != 30 || sl2.Quantity != 20 {
		t.Errorf("wh1=%d, wh2=%d, want 30 and 20", sl1.Quantity, sl2.Quantity)
	}
}

func TestInventoryLowStockFilter(t *testing.T) {
	_, _, invSvc := stockpileTest(t)
	prodSvc := &ProductService{store: nil}
	_ = prodSvc // Products already registered

	// Record low-stock item
	invSvc.RecordMovement(context.Background(), &model.Movement{WarehouseID: "wh1", ProductID: "p1", Type: "in", Quantity: 5})

	// Without minStock set, nothing is "low stock"
	list, _ := invSvc.ListStockLevels(context.Background(), model.StockLevelFilter{LowStock: true})
	if len(list) != 0 {
		t.Errorf("no products with minStock set, got %d", len(list))
	}
}
