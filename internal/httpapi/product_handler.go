package httpapi

import (
	"net/http"

	"github.com/example/stockpile/internal/model"
	"github.com/example/stockpile/internal/service"
)

type ProductHandler struct {
	svc     *service.ProductService
	maxBody int64
}

func NewProductHandler(svc *service.ProductService, maxBody int64) *ProductHandler {
	return &ProductHandler{svc: svc, maxBody: maxBody}
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var p model.Product
	if err := decodeJSON(w, r, &p, h.maxBody); err != nil {
		writeError(w, err)
		return
	}
	created, err := h.svc.Create(r.Context(), &p)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := pathSegment(r.URL.Path, 4)
	p, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := pathSegment(r.URL.Path, 4)
	var req service.UpdateProductRequest
	if err := decodeJSON(w, r, &req, h.maxBody); err != nil {
		writeError(w, err)
		return
	}
	updated, err := h.svc.Update(r.Context(), id, &req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := pathSegment(r.URL.Path, 4)
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	f := model.ProductFilter{}
	q := r.URL.Query()
	if v := q.Get("active"); v == "true" {
		b := true
		f.Active = &b
	} else if v == "false" {
		b := false
		f.Active = &b
	}
	f.Category = q.Get("category")
	f.SKU = q.Get("sku")
	f.Query = q.Get("q")
	list, err := h.svc.List(r.Context(), f)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}
