package main

import (
	"log"
	"os"
	"github.com/vk9551/tflocalarm/internal/router"
	"github.com/vk9551/tflocalarm/internal/server"
	"github.com/vk9551/tflocalarm/internal/store"
)

func main() {
	cfg := server.DefaultConfig()
	if v := os.Getenv("TFLOCALARM_TENANT_ID");       v != "" { cfg.TenantID = v }
	if v := os.Getenv("TFLOCALARM_SUBSCRIPTION_ID"); v != "" { cfg.SubscriptionID = v }
	st := store.NewMemoryStore(cfg.TenantID, cfg.SubscriptionID)
	r  := router.New(st, cfg.TenantID)
	if err := server.Run(cfg, r); err != nil { log.Fatal(err) }
}
