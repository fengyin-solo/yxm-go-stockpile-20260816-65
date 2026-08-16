package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/example/stockpile/internal/logger"
	"github.com/example/stockpile/internal/model"
)

// MemoryWarehouseStore is a warehouse store backed by a sync.RWMutex map + JSON file.
type MemoryWarehouseStore struct {
	mu    sync.RWMutex
	items map[string]*model.Warehouse
	path  string
	dirty bool
	log   *logger.Logger
	stop  chan struct{}
	done  chan struct{}
}

func NewMemoryWarehouseStore(path string, log *logger.Logger, interval time.Duration) (*MemoryWarehouseStore, error) {
	if log == nil {
		log = logger.Default()
	}
	s := &MemoryWarehouseStore{
		items: make(map[string]*model.Warehouse),
		path:  path,
		log:   log,
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}
	if path != "" {
		if err := s.load(); err != nil {
			log.Warn("warehouse store load failed", "err", err.Error())
		}
		go s.saveLoop(interval)
	} else {
		close(s.done)
	}
	return s, nil
}

func (s *MemoryWarehouseStore) Create(ctx context.Context, w *model.Warehouse) error {
	if w == nil || w.ID == "" {
		return model.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.items[w.ID]; exists {
		return model.ErrAlreadyExists
	}
	s.items[w.ID] = w.Clone()
	s.dirty = true
	return nil
}

func (s *MemoryWarehouseStore) GetByID(ctx context.Context, id string) (*model.Warehouse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.items[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return w.Clone(), nil
}

func (s *MemoryWarehouseStore) Update(ctx context.Context, w *model.Warehouse) error {
	if w == nil || w.ID == "" {
		return model.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[w.ID]; !ok {
		return model.ErrNotFound
	}
	s.items[w.ID] = w.Clone()
	s.dirty = true
	return nil
}

func (s *MemoryWarehouseStore) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return model.ErrNotFound
	}
	delete(s.items, id)
	s.dirty = true
	return nil
}

func (s *MemoryWarehouseStore) List(ctx context.Context, filter model.WarehouseFilter) ([]*model.Warehouse, error) {
	s.mu.RLock()
	var out []*model.Warehouse
	for _, w := range s.items {
		if filter.Matches(w) {
			out = append(out, w.Clone())
		}
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (s *MemoryWarehouseStore) Close() error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	close(s.stop)
	s.mu.Unlock()
	<-s.done
	return s.flush()
}

func (s *MemoryWarehouseStore) saveLoop(interval time.Duration) {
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

func (s *MemoryWarehouseStore) flush() error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	snapshot := make([]*model.Warehouse, 0, len(s.items))
	for _, w := range s.items {
		snapshot = append(snapshot, w.Clone())
	}
	s.dirty = false
	s.mu.Unlock()
	sort.Slice(snapshot, func(i, j int) bool { return snapshot[i].ID < snapshot[j].ID })
	payload, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal warehouses: %w", err)
	}
	dir := filepath.Dir(s.path)
	if dir != "" && dir != "." {
		os.MkdirAll(dir, 0o755) // #nosec G301
	}
	tmp, err := os.CreateTemp(dir, ".stockpile-wh-*.tmp")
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

func (s *MemoryWarehouseStore) load() error {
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
	var items []*model.Warehouse
	if err := json.Unmarshal(data, &items); err != nil {
		return fmt.Errorf("corrupt warehouse data: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, w := range items {
		if w != nil && w.ID != "" {
			s.items[w.ID] = w
		}
	}
	return nil
}
