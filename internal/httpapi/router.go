package httpapi

import (
	"net/http"
	"strings"
)

// Router dispatches HTTP requests to the appropriate handlers.
type Router struct {
	warehouses *WarehouseHandler
	products   *ProductHandler
	inventory  *InventoryHandler
}

func NewRouter(warehouses *WarehouseHandler, products *ProductHandler, inventory *InventoryHandler) *Router {
	return &Router{warehouses: warehouses, products: products, inventory: inventory}
}

func (rt *Router) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", rt.healthz)
	mux.HandleFunc("/api/v1/warehouses", rt.dispatchWarehouses)
	mux.HandleFunc("/api/v1/warehouses/", rt.dispatchWarehouseItem)
	mux.HandleFunc("/api/v1/products", rt.dispatchProducts)
	mux.HandleFunc("/api/v1/products/", rt.dispatchProductItem)
	mux.HandleFunc("/api/v1/inventory/movements", rt.dispatchMovements)
	mux.HandleFunc("/api/v1/stock", rt.dispatchStock)
	mux.HandleFunc("/api/v1/stock/", rt.dispatchStockItem)
	return mux
}

func (rt *Router) healthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (rt *Router) dispatchWarehouses(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rt.warehouses.List(w, r)
	case http.MethodPost:
		rt.warehouses.Create(w, r)
	default:
		methodNotAllowed(w)
	}
}

func (rt *Router) dispatchWarehouseItem(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/warehouses/")
	rest = strings.Trim(rest, "/")
	if rest == "" {
		rt.dispatchWarehouses(w, r)
		return
	}
	parts := strings.Split(rest, "/")
	switch {
	case len(parts) == 1:
		switch r.Method {
		case http.MethodGet:
			rt.warehouses.Get(w, r)
		case http.MethodPut:
			rt.warehouses.Update(w, r)
		case http.MethodDelete:
			rt.warehouses.Delete(w, r)
		default:
			methodNotAllowed(w)
		}
	default:
		notFound(w)
	}
}

func (rt *Router) dispatchProducts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rt.products.List(w, r)
	case http.MethodPost:
		rt.products.Create(w, r)
	default:
		methodNotAllowed(w)
	}
}

func (rt *Router) dispatchProductItem(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/products/")
	rest = strings.Trim(rest, "/")
	if rest == "" {
		rt.dispatchProducts(w, r)
		return
	}
	parts := strings.Split(rest, "/")
	switch {
	case len(parts) == 1:
		switch r.Method {
		case http.MethodGet:
			rt.products.Get(w, r)
		case http.MethodPut:
			rt.products.Update(w, r)
		case http.MethodDelete:
			rt.products.Delete(w, r)
		default:
			methodNotAllowed(w)
		}
	default:
		notFound(w)
	}
}

func (rt *Router) dispatchMovements(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rt.inventory.ListMovements(w, r)
	case http.MethodPost:
		rt.inventory.RecordMovement(w, r)
	default:
		methodNotAllowed(w)
	}
}

func (rt *Router) dispatchStock(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rt.inventory.ListStockLevels(w, r)
	} else {
		methodNotAllowed(w)
	}
}

func (rt *Router) dispatchStockItem(w http.ResponseWriter, r *http.Request) {
	// /api/v1/stock/{warehouse_id}/{product_id}
	if r.Method == http.MethodGet {
		rt.inventory.GetStockLevel(w, r)
	} else {
		methodNotAllowed(w)
	}
}

func methodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
}

func notFound(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotFound, apiError{Error: "not found"})
}
