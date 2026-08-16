package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/stockpile/internal/config"
	"github.com/example/stockpile/internal/logger"
	"github.com/example/stockpile/internal/middleware"
	"github.com/example/stockpile/internal/service"
	"github.com/example/stockpile/internal/store"
)

// Server is the top-level HTTP server that wires all layers together.
type Server struct {
	httpServer *http.Server
	whStore   store.WarehouseStore
	prodStore store.ProductStore
}

// NewServer creates a new Server with all routes and middleware wired up.
func NewServer(cfg config.Config) (*Server, error) {
	log := logger.Default()

	whStore, err := store.NewMemoryWarehouseStore(cfg.DataFile+"warehouses.json", log, cfg.SaveInterval)
	if err != nil {
		return nil, fmt.Errorf("warehouse store: %w", err)
	}
	prodStore, err := store.NewMemoryProductStore(cfg.DataFile+"products.json", log, cfg.SaveInterval)
	if err != nil {
		return nil, fmt.Errorf("product store: %w", err)
	}
	stockStore, err := store.NewMemoryStockLevelStore(log)
	if err != nil {
		return nil, fmt.Errorf("stock store: %w", err)
	}
	movStore, err := store.NewMemoryMovementStore(log)
	if err != nil {
		return nil, fmt.Errorf("movement store: %w", err)
	}

	whSvc := service.NewWarehouseService(whStore)
	prodSvc := service.NewProductService(prodStore)
	invSvc := service.NewInventoryService(stockStore, movStore, prodStore)

	whHandler := NewWarehouseHandler(whSvc, cfg.MaxBody)
	prodHandler := NewProductHandler(prodSvc, cfg.MaxBody)
	invHandler := NewInventoryHandler(invSvc, cfg.MaxBody)

	router := NewRouter(whHandler, prodHandler, invHandler)

	var handler http.Handler = router.Handler()
	handler = middleware.RequestID(handler)
	handler = middleware.Logging(handler)
	handler = middleware.Recovery(handler)
	handler = middleware.RequireAuth(cfg.AuthToken, handler)
	handler = middleware.LimitFromConfig(cfg.RateLimit)(handler)
	handler = middleware.Timeout(30 * time.Second)(handler)

	return &Server{
		httpServer: &http.Server{
			Addr:         cfg.Addr,
			Handler:      handler,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		whStore:   whStore,
		prodStore: prodStore,
	}, nil
}

// Start starts the HTTP server and blocks until the context is cancelled.
func (s *Server) Start(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.httpServer.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	case <-ctx.Done():
		return s.Shutdown(context.Background())
	}
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	_ = s.whStore.Close()
	_ = s.prodStore.Close()
	return s.httpServer.Shutdown(ctx)
}

// ListenAndRun creates a server, listens for connections, and handles graceful shutdown.
func ListenAndRun(cfg config.Config) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	srv, err := NewServer(cfg)
	if err != nil {
		return fmt.Errorf("create server: %w", err)
	}

	go func() {
		<-sigCh
		cancel()
	}()

	return srv.Start(ctx)
}
