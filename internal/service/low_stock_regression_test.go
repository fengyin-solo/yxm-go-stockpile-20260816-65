package service_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"

	"github.com/example/stockpile/internal/httpapi"
	"github.com/example/stockpile/internal/model"
	"github.com/example/stockpile/internal/service"
	"github.com/example/stockpile/internal/store"
)

func newLowStockHarness(t *testing.T) (*service.ProductService, *service.InventoryService, *httpapi.InventoryHandler) {
	t.Helper()
	prodStore, err := store.NewMemoryProductStore("", nil, time.Second)
	if err != nil {
		t.Fatalf("product store: %v", err)
	}
	stockStore, err := store.NewMemoryStockLevelStore(nil)
	if err != nil {
		t.Fatalf("stock store: %v", err)
	}
	moveStore, err := store.NewMemoryMovementStore(nil)
	if err != nil {
		t.Fatalf("movement store: %v", err)
	}
	t.Cleanup(func() {
		prodStore.Close()
		stockStore.Close()
		moveStore.Close()
	})
	prodSvc := service.NewProductService(prodStore)
	invSvc := service.NewInventoryService(stockStore, moveStore, prodStore)
	return prodSvc, invSvc, httpapi.NewInventoryHandler(invSvc, 1<<20)
}

func seedLowStockData(t *testing.T, prodSvc *service.ProductService, invSvc *service.InventoryService) (string, string) {
	t.Helper()
	ctx := context.Background()
	activeLow, err := prodSvc.Create(ctx, &model.Product{SKU: "eq-5", Name: "Equal threshold", Unit: "pcs", MinStock: 5})
	if err != nil {
		t.Fatalf("create active low product: %v", err)
	}
	inactiveLow, err := prodSvc.Create(ctx, &model.Product{SKU: "legacy-10", Name: "Legacy threshold", Unit: "pcs", MinStock: 10})
	if err != nil {
		t.Fatalf("create inactive low product: %v", err)
	}
	inactive := false
	if _, err := prodSvc.Update(ctx, inactiveLow.ID, &service.UpdateProductRequest{Active: &inactive}); err != nil {
		t.Fatalf("deactivate product: %v", err)
	}
	high, err := prodSvc.Create(ctx, &model.Product{SKU: "high-5", Name: "Healthy stock", Unit: "pcs", MinStock: 5})
	if err != nil {
		t.Fatalf("create high product: %v", err)
	}
	movements := []*model.Movement{
		{WarehouseID: "wh-a", ProductID: activeLow.ID, Type: "in", Quantity: 5},
		{WarehouseID: "wh-a", ProductID: inactiveLow.ID, Type: "in", Quantity: 1},
		{WarehouseID: "wh-a", ProductID: high.ID, Type: "in", Quantity: 25},
	}
	for _, m := range movements {
		if err := invSvc.RecordMovement(ctx, m); err != nil {
			t.Fatalf("record movement for %s: %v", m.ProductID, err)
		}
	}
	return activeLow.ID, inactiveLow.ID
}

func stockIDs(levels []*model.StockLevel) []string {
	ids := make([]string, 0, len(levels))
	for _, sl := range levels {
		ids = append(ids, sl.ProductID)
	}
	sort.Strings(ids)
	return ids
}

func TestLowStockFilterUsesProductThresholdsAndHTTPFlag(t *testing.T) {
	prodSvc, invSvc, handler := newLowStockHarness(t)
	activeLowID, inactiveLowID := seedLowStockData(t, prodSvc, invSvc)
	want := []string{activeLowID, inactiveLowID}
	sort.Strings(want)

	levels, err := invSvc.ListStockLevels(context.Background(), model.StockLevelFilter{LowStock: true})
	if err != nil {
		t.Fatalf("service low stock list: %v", err)
	}
	if got := stockIDs(levels); len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("service low-stock product ids = %v, want %v", got, want)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/stock?low_stock=true", nil)
	rr := httptest.NewRecorder()
	handler.ListStockLevels(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("HTTP status = %d body=%s", rr.Code, rr.Body.String())
	}
	var fromHTTP []*model.StockLevel
	if err := json.Unmarshal(rr.Body.Bytes(), &fromHTTP); err != nil {
		t.Fatalf("decode HTTP response: %v", err)
	}
	if got := stockIDs(fromHTTP); len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("HTTP low-stock product ids = %v, want %v", got, want)
	}
}
