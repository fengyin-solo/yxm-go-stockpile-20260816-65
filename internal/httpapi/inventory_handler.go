package httpapi

import (
	"net/http"
	"strings"

	"github.com/example/stockpile/internal/model"
	"github.com/example/stockpile/internal/service"
)

type InventoryHandler struct {
	svc     *service.InventoryService
	maxBody int64
}

func NewInventoryHandler(svc *service.InventoryService, maxBody int64) *InventoryHandler {
	return &InventoryHandler{svc: svc, maxBody: maxBody}
}

func (h *InventoryHandler) RecordMovement(w http.ResponseWriter, r *http.Request) {
	var m model.Movement
	if err := decodeJSON(w, r, &m, h.maxBody); err != nil {
		writeError(w, err)
		return
	}
	if err := h.svc.RecordMovement(r.Context(), &m); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (h *InventoryHandler) GetStockLevel(w http.ResponseWriter, r *http.Request) {
	// Path: /api/v1/stock/{warehouse_id}/{product_id}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeError(w, model.ErrInvalidInput)
		return
	}
	warehouseID := parts[2]
	productID := parts[3]
	sl, err := h.svc.GetStockLevel(r.Context(), warehouseID, productID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sl)
}

func (h *InventoryHandler) ListStockLevels(w http.ResponseWriter, r *http.Request) {
	f := model.StockLevelFilter{}
	q := r.URL.Query()
	f.WarehouseID = q.Get("warehouse_id")
	f.ProductID = q.Get("product_id")
	if v := q.Get("low_stock"); v == "true" || v == "1" {
		f.LowStock = true
	}
	list, err := h.svc.ListStockLevels(r.Context(), f)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *InventoryHandler) ListMovements(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	productID := q.Get("product_id")
	warehouseID := q.Get("warehouse_id")
	limit := 50
	list, err := h.svc.ListMovements(r.Context(), productID, warehouseID, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}
