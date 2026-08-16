package httpapi

import (
	"net/http"
	"strings"

	"github.com/example/stockpile/internal/model"
	"github.com/example/stockpile/internal/service"
	"github.com/example/stockpile/internal/validator"
)

type WarehouseHandler struct {
	svc     *service.WarehouseService
	maxBody int64
}

func NewWarehouseHandler(svc *service.WarehouseService, maxBody int64) *WarehouseHandler {
	return &WarehouseHandler{svc: svc, maxBody: maxBody}
}

func (h *WarehouseHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req validator.CreateWarehouseRequest
	if err := decodeJSON(w, r, &req, h.maxBody); err != nil {
		writeError(w, err)
		return
	}
	if ve := req.Validate(); ve.HasErrors() {
		writeValidationErrors(w, ve)
		return
	}
	nb := &model.Warehouse{Name: req.Name, Location: req.Location, Description: req.Description}
	if req.Capacity != nil {
		nb.Capacity = *req.Capacity
	}
	created, err := h.svc.Create(r.Context(), nb)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *WarehouseHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := pathSegment(r.URL.Path, 4)
	nb, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nb)
}

func (h *WarehouseHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := pathSegment(r.URL.Path, 4)
	var req service.UpdateWarehouseRequest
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

func (h *WarehouseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := pathSegment(r.URL.Path, 4)
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *WarehouseHandler) List(w http.ResponseWriter, r *http.Request) {
	f := model.WarehouseFilter{}
	if v := r.URL.Query().Get("active"); v == "true" {
		b := true
		f.Active = &b
	} else if v == "false" {
		b := false
		f.Active = &b
	}
	if v := r.URL.Query().Get("q"); v != "" {
		f.Query = v
	}
	list, err := h.svc.List(r.Context(), f)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func pathSegment(path string, index int) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if index < 1 || index > len(parts) {
		return ""
	}
	return parts[index-1]
}
