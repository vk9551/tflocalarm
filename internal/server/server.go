package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Config struct {
	Port           int
	TenantID       string
	SubscriptionID string
}

func DefaultConfig() Config {
	return Config{
		Port:           8080,
		TenantID:       "00000000-0000-0000-0000-000000000001",
		SubscriptionID: "00000000-0000-0000-0000-000000000002",
	}
}

func Run(cfg Config, handler http.Handler) error {
	srv := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Port), Handler: handler,
		ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Printf("tflocalarm listening on :%d  tenant=%s  sub=%s", cfg.Port, cfg.TenantID, cfg.SubscriptionID)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed { errCh <- err }
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errCh: return err
	case <-quit:
		log.Println("Shutting down tflocalarm...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	}
}
