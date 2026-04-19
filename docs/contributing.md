---
title: Contributing
nav_order: 7
---

# Contributing

This page explains how the codebase is structured and how to add support for a new Azure resource type.

---

## Project structure

```
tflocalarm/
├── cmd/server/main.go              entry point — reads env vars, wires everything
├── internal/
│   ├── arm/response.go             ARM response helpers (WriteJSON, WriteError, NotFound)
│   ├── auth/oauth.go               mock OAuth2 token endpoint
│   ├── server/server.go            HTTP server lifecycle (graceful shutdown)
│   ├── server/middleware.go        request logger, x-ms-request-id injector
│   ├── store/
│   │   ├── types.go                all resource struct definitions
│   │   └── store.go                Store interface + MemoryStore implementation
│   ├── handlers/
│   │   ├── handler.go              Handler struct, decode() helper, provider stubs
│   │   ├── subscriptions.go        /subscriptions routes
│   │   ├── resourcegroups.go       resource group routes
│   │   ├── keyvault.go             Key Vault routes
│   │   ├── logicapp.go             Logic App + Web Connection routes
│   │   ├── functionapp.go          App Service Plan + Function App routes
│   │   ├── appinsights.go          App Insights + Diagnostic Settings routes
│   │   └── eventhub.go             Event Hub Namespace + Hub + Consumer Group routes
│   └── router/router.go            all ~50 routes wired onto the chi router
├── terraform/examples/             six standalone Terraform examples
├── terraform/environments/local/   full local environment with topology output
├── ui/topology-visualizer/         React visualizer (Node.js required)
├── scripts/
│   ├── generate-topology.js        reads terraform output, writes topology.js
│   └── test_all.sh                 curl-based smoke tests
└── docs/                           this documentation (GitHub Pages)
```

---

## Adding a new Azure resource type

Follow these four steps. Use `internal/handlers/keyvault.go` as your reference — it is the simplest complete example.

### Step 1 — Add structs to `internal/store/types.go`

Define the resource struct and its properties struct:

```go
type StorageAccount struct {
    ID         string                    `json:"id"`
    Name       string                    `json:"name"`
    Type       string                    `json:"type"`
    Location   string                    `json:"location"`
    Tags       map[string]string         `json:"tags,omitempty"`
    SKU        StorageAccountSKU         `json:"sku"`
    Properties StorageAccountProperties  `json:"properties"`
}

type StorageAccountSKU struct {
    Name string `json:"name"`
    Tier string `json:"tier"`
}

type StorageAccountProperties struct {
    ProvisioningState string `json:"provisioningState"`
    PrimaryEndpoints  StorageEndpoints `json:"primaryEndpoints"`
}

type StorageEndpoints struct {
    Blob  string `json:"blob"`
    Queue string `json:"queue"`
    Table string `json:"table"`
}
```

### Step 2 — Add methods to `internal/store/store.go`

Add to the `Store` interface:

```go
PutStorageAccount(subID, rg string, sa StorageAccount)
GetStorageAccount(subID, rg, name string) (*StorageAccount, bool)
ListStorageAccounts(subID, rg string) []StorageAccount
DeleteStorageAccount(subID, rg, name string)
```

Add the map field to `MemoryStore`:

```go
storageAccounts map[string]*StorageAccount
```

Initialise it in `NewMemoryStore`:

```go
storageAccounts: make(map[string]*StorageAccount),
```

Implement the four methods (copy the Key Vault pattern — they are identical in structure):

```go
func (s *MemoryStore) PutStorageAccount(subID, rg string, sa StorageAccount) {
    s.mu.Lock(); defer s.mu.Unlock()
    s.storageAccounts[kvKey(subID, rg, sa.Name)] = &sa
}
func (s *MemoryStore) GetStorageAccount(subID, rg, name string) (*StorageAccount, bool) {
    s.mu.RLock(); defer s.mu.RUnlock()
    v, ok := s.storageAccounts[kvKey(subID, rg, name)]; return v, ok
}
func (s *MemoryStore) ListStorageAccounts(subID, rg string) []StorageAccount {
    return listByPrefix(&s.mu, s.storageAccounts, subID+"/"+rg+"/")
}
func (s *MemoryStore) DeleteStorageAccount(subID, rg, name string) {
    s.mu.Lock(); defer s.mu.Unlock()
    delete(s.storageAccounts, kvKey(subID, rg, name))
}
```

### Step 3 — Add a handler file

Create `internal/handlers/storageaccount.go`:

```go
package handlers

import (
    "fmt"
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/vk9551/tflocalarm/internal/arm"
    "github.com/vk9551/tflocalarm/internal/store"
)

func (h *Handler) ListStorageAccounts(w http.ResponseWriter, r *http.Request) {
    arm.WriteJSON(w, 200, map[string]interface{}{
        "value": h.store.ListStorageAccounts(
            chi.URLParam(r, "subscriptionId"),
            chi.URLParam(r, "resourceGroupName"),
        ),
    })
}

func (h *Handler) GetStorageAccount(w http.ResponseWriter, r *http.Request) {
    subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "accountName")
    sa, ok := h.store.GetStorageAccount(subID, rg, name)
    if !ok { arm.NotFound(w, "Microsoft.Storage/storageAccounts", name); return }
    arm.WriteJSON(w, 200, sa)
}

func (h *Handler) PutStorageAccount(w http.ResponseWriter, r *http.Request) {
    subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "accountName")
    var body store.StorageAccount
    if !decode(w, r, &body) { return }
    body.Name = name
    body.Type = "Microsoft.Storage/storageAccounts"
    body.ID = store.BuildResourceID(subID, rg, "Microsoft.Storage", "storageAccounts", name)
    body.Properties.ProvisioningState = "Succeeded"
    body.Properties.PrimaryEndpoints = store.StorageEndpoints{
        Blob:  fmt.Sprintf("https://%s.blob.core.windows.net/", name),
        Queue: fmt.Sprintf("https://%s.queue.core.windows.net/", name),
        Table: fmt.Sprintf("https://%s.table.core.windows.net/", name),
    }
    if body.SKU.Name == "" { body.SKU = store.StorageAccountSKU{Name: "Standard_LRS", Tier: "Standard"} }
    _, exists := h.store.GetStorageAccount(subID, rg, name)
    h.store.PutStorageAccount(subID, rg, body)
    status := 201; if exists { status = 200 }
    arm.WriteJSON(w, status, body)
}

func (h *Handler) DeleteStorageAccount(w http.ResponseWriter, r *http.Request) {
    subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "accountName")
    if _, ok := h.store.GetStorageAccount(subID, rg, name); !ok {
        arm.NotFound(w, "Microsoft.Storage/storageAccounts", name); return
    }
    h.store.DeleteStorageAccount(subID, rg, name)
    w.WriteHeader(200)
}
```

### Step 4 — Register routes in `internal/router/router.go`

Add the four routes in the appropriate section:

```go
r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Storage/storageAccounts", h.ListStorageAccounts)
r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Storage/storageAccounts/{accountName}", h.GetStorageAccount)
r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Storage/storageAccounts/{accountName}", h.PutStorageAccount)
r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Storage/storageAccounts/{accountName}", h.DeleteStorageAccount)
```

---

## Verifying your changes

Build and run:

```bash
make build
make run
```

Test the new resource manually:

```bash
curl -X PUT http://localhost:8080/subscriptions/00000000-0000-0000-0000-000000000002/resourceGroups/test-rg/providers/Microsoft.Storage/storageAccounts/mystore \
  -H "Content-Type: application/json" \
  -d '{"location":"eastus","sku":{"name":"Standard_LRS"}}'

curl http://localhost:8080/subscriptions/00000000-0000-0000-0000-000000000002/resourceGroups/test-rg/providers/Microsoft.Storage/storageAccounts/mystore
```

Run the existing smoke tests to make sure nothing is broken:

```bash
make smoke-test
```

---

## Code rules

- **Errors returned, not panicked**
- **No external dependencies** — standard library only (except `chi` and `uuid` which are already imported)
- **Store mutex always held** — `RLock` for reads, `Lock` for writes, no exceptions
- **Every GET response has `provisioningState: "Succeeded"`**
- **Resource IDs use canonical Azure casing** — `Microsoft.Storage` not `microsoft.storage`
- **`go build ./...` compiles with zero errors** before opening a PR
- **`go test ./... -race` passes** with zero failures

---

## Opening a pull request

1. Fork the repository
2. Create a branch: `git checkout -b add-storage-account`
3. Make your changes following the steps above
4. Run `make build && make smoke-test`
5. Open a PR with a description of which Azure resource you added and a sample `terraform apply` output proving it works
