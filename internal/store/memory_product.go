package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/example/stockpile/internal/logger"
	"github.com/example/stockpile/internal/model"
)

// MemoryProductStore manages products.
type MemoryProductStore struct {
	mu     sync.RWMutex
	items  map[string]*model.Product
	skuIdx map[string]string // upper(SKU) -> id
	path   string
	dirty  bool
	log    *logger.Logger
	stop   chan struct{}
	done   chan struct{}
}

func NewMemoryProductStore(path string, log *logger.Logger, interval time.Duration) (*MemoryProductStore, error) {
	if log == nil {
		log = logger.Default()
	}
	s := &MemoryProductStore{
		items:  make(map[string]*model.Product),
		skuIdx: make(map[string]string),
		path:   path,
		log:    log,
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}
	if path != "" {
		if err := s.load(); err != nil {
			log.Warn("product store load failed", "err", err.Error())
		}
		go s.saveLoop(interval)
	} else {
		close(s.done)
	}
	return s, nil
}

func (s *MemoryProductStore) Create(ctx context.Context, p *model.Product) error {
	if p == nil || p.ID == "" || p.SKU == "" {
		return model.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.items[p.ID]; exists {
		return model.ErrAlreadyExists
	}
	skuKey := strings.ToUpper(p.SKU)
	if _, used := s.skuIdx[skuKey]; used {
		return model.ErrAlreadyExists
	}
	s.items[p.ID] = p.Clone()
	s.skuIdx[skuKey] = p.ID
	s.dirty = true
	return nil
}

func (s *MemoryProductStore) GetByID(ctx context.Context, id string) (*model.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.items[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return p.Clone(), nil
}

func (s *MemoryProductStore) GetBySKU(ctx context.Context, sku string) (*model.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.skuIdx[strings.ToUpper(sku)]
	if !ok {
		return nil, model.ErrNotFound
	}
	p, ok := s.items[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return p.Clone(), nil
}

func (s *MemoryProductStore) Update(ctx context.Context, p *model.Product) error {
	if p == nil || p.ID == "" {
		return model.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[p.ID]; !ok {
		return model.ErrNotFound
	}
	s.items[p.ID] = p.Clone()
	s.dirty = true
	return nil
}

func (s *MemoryProductStore) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.items[id]
	if !ok {
		return model.ErrNotFound
	}
	delete(s.skuIdx, strings.ToUpper(p.SKU))
	delete(s.items, id)
	s.dirty = true
	return nil
}

func (s *MemoryProductStore) List(ctx context.Context, filter model.ProductFilter) ([]*model.Product, error) {
	s.mu.RLock()
	var out []*model.Product
	for _, p := range s.items {
		if filter.Matches(p) {
			out = append(out, p.Clone())
		}
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].SKU != out[j].SKU {
			return out[i].SKU < out[j].SKU
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (s *MemoryProductStore) Close() error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	close(s.stop)
	s.mu.Unlock()
	<-s.done
	return s.flush()
}

func (s *MemoryProductStore) saveLoop(interval time.Duration) {
	defer close(s.done)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			s.mu.RLock()
			dirty := s.dirty
			s.mu.RUnlock()
			if dirty {
				s.flush()
			}
		}
	}
}

func (s *MemoryProductStore) flush() error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	snapshot := make([]*model.Product, 0, len(s.items))
	for _, p := range s.items {
		snapshot = append(snapshot, p.Clone())
	}
	s.dirty = false
	s.mu.Unlock()
	sort.Slice(snapshot, func(i, j int) bool { return snapshot[i].ID < snapshot[j].ID })
	payload, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal products: %w", err)
	}
	dir := filepath.Dir(s.path)
	if dir != "" && dir != "." {
		os.MkdirAll(dir, 0o755) // #nosec G301
	}
	tmp, err := os.CreateTemp(dir, ".stockpile-prod-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(payload); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, s.path)
}

func (s *MemoryProductStore) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	var items []*model.Product
	if err := json.Unmarshal(data, &items); err != nil {
		return fmt.Errorf("corrupt product data: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range items {
		if p != nil && p.ID != "" && p.SKU != "" {
			s.items[p.ID] = p
			s.skuIdx[strings.ToUpper(p.SKU)] = p.ID
		}
	}
	return nil
}

// MemoryStockLevelStore manages stock levels.
type MemoryStockLevelStore struct {
	mu       sync.RWMutex
	items    map[string]*model.StockLevel
	keyIdx   map[string]string // "warehouseID:productID" -> id
	products map[string]*model.Product
	log      *logger.Logger
}

func NewMemoryStockLevelStore(log *logger.Logger) (*MemoryStockLevelStore, error) {
	if log == nil {
		log = logger.Default()
	}
	return &MemoryStockLevelStore{
		items:    make(map[string]*model.StockLevel),
		keyIdx:   make(map[string]string),
		products: make(map[string]*model.Product),
		log:      log,
	}, nil
}

func (s *MemoryStockLevelStore) GetByKey(ctx context.Context, warehouseID, productID string) (*model.StockLevel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.keyIdx[warehouseID+":"+productID]
	if !ok {
		return nil, model.ErrNotFound
	}
	return s.items[id].Clone(), nil
}

func (s *MemoryStockLevelStore) Upsert(ctx context.Context, sl *model.StockLevel) error {
	if sl == nil || sl.ID == "" || sl.WarehouseID == "" || sl.ProductID == "" {
		return model.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sl.UpdatedAt = time.Now().UTC()
	s.items[sl.ID] = sl.Clone()
	s.keyIdx[sl.WarehouseID+":"+sl.ProductID] = sl.ID
	return nil
}

func (s *MemoryStockLevelStore) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sl, ok := s.items[id]
	if !ok {
		return model.ErrNotFound
	}
	delete(s.keyIdx, sl.WarehouseID+":"+sl.ProductID)
	delete(s.items, id)
	return nil
}

func (s *MemoryStockLevelStore) List(ctx context.Context, filter model.StockLevelFilter) ([]*model.StockLevel, error) {
	s.mu.RLock()
	var out []*model.StockLevel
	for _, sl := range s.items {
		minStock := 0
		if p, ok := s.products[sl.ProductID]; ok {
			minStock = p.MinStock
		}
		if filter.Matches(sl, minStock) {
			out = append(out, sl.Clone())
		}
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *MemoryStockLevelStore) SetProductCache(products []*model.Product) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.products = make(map[string]*model.Product, len(products))
	for _, p := range products {
		s.products[p.SKU] = p
	}
}

func (s *MemoryStockLevelStore) Close() error { return nil }

// MemoryMovementStore manages inventory movements.
type MemoryMovementStore struct {
	mu    sync.RWMutex
	items []*model.Movement
	log   *logger.Logger
}

func NewMemoryMovementStore(log *logger.Logger) (*MemoryMovementStore, error) {
	if log == nil {
		log = logger.Default()
	}
	return &MemoryMovementStore{items: make([]*model.Movement, 0), log: log}, nil
}

func (s *MemoryMovementStore) Create(ctx context.Context, m *model.Movement) error {
	if m == nil || m.ID == "" {
		return model.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, m.Clone())
	return nil
}

func (s *MemoryMovementStore) ListByProduct(ctx context.Context, productID string, limit int) ([]*model.Movement, error) {
	s.mu.RLock()
	var out []*model.Movement
	for _, m := range s.items {
		if m.ProductID == productID {
			out = append(out, m.Clone())
		}
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *MemoryMovementStore) ListByWarehouse(ctx context.Context, warehouseID string, limit int) ([]*model.Movement, error) {
	s.mu.RLock()
	var out []*model.Movement
	for _, m := range s.items {
		if m.WarehouseID == warehouseID || m.ToWarehouseID == warehouseID {
			out = append(out, m.Clone())
		}
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *MemoryMovementStore) Close() error { return nil }
