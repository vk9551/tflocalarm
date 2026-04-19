package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vk9551/tflocalarm/internal/router"
	"github.com/vk9551/tflocalarm/internal/store"
)

const (
	tenantID = "00000000-0000-0000-0000-000000000001"
	subID    = "00000000-0000-0000-0000-000000000002"
	rg       = "test-rg"
)

func newServer(t *testing.T) http.Handler {
	t.Helper()
	st := store.NewMemoryStore(tenantID, subID)
	return router.New(st, tenantID)
}

func do(t *testing.T, srv http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var b bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&b).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &b)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	return w
}

func mustJSON(t *testing.T, w *httptest.ResponseRecorder, target interface{}) {
	t.Helper()
	if err := json.NewDecoder(w.Body).Decode(target); err != nil {
		t.Fatalf("decode response: %v (body: %s)", err, w.Body.String())
	}
}

// ── OAuth2 ────────────────────────────────────────────────────────────────────

func TestOAuth2Token(t *testing.T) {
	srv := newServer(t)
	w := do(t, srv, http.MethodPost, "/"+tenantID+"/oauth2/v2.0/token", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	mustJSON(t, w, &resp)
	if resp["access_token"] == nil {
		t.Fatal("expected access_token in response")
	}
}

// ── Subscriptions ─────────────────────────────────────────────────────────────

func TestGetSubscription(t *testing.T) {
	srv := newServer(t)
	w := do(t, srv, http.MethodGet, "/subscriptions/"+subID, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	mustJSON(t, w, &resp)
	if resp["subscriptionId"] != subID {
		t.Fatalf("want subscriptionId=%s, got %v", subID, resp["subscriptionId"])
	}
}

func TestGetSubscription_NotFound(t *testing.T) {
	srv := newServer(t)
	w := do(t, srv, http.MethodGet, "/subscriptions/does-not-exist", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}

// ── Resource Groups ───────────────────────────────────────────────────────────

func TestResourceGroup_PutGetDelete(t *testing.T) {
	srv := newServer(t)
	path := "/subscriptions/" + subID + "/resourcegroups/" + rg

	w := do(t, srv, http.MethodPut, path, map[string]string{"location": "eastus"})
	if w.Code != http.StatusCreated {
		t.Fatalf("PUT want 201, got %d: %s", w.Code, w.Body)
	}

	w = do(t, srv, http.MethodGet, path, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET want 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	mustJSON(t, w, &resp)
	if resp["name"] != rg {
		t.Fatalf("want name=%s, got %v", rg, resp["name"])
	}
	props := resp["properties"].(map[string]interface{})
	if props["provisioningState"] != "Succeeded" {
		t.Fatalf("want provisioningState=Succeeded, got %v", props["provisioningState"])
	}

	w = do(t, srv, http.MethodDelete, path, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE want 200, got %d", w.Code)
	}

	w = do(t, srv, http.MethodGet, path, nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET after DELETE want 404, got %d", w.Code)
	}
}

func TestResourceGroup_PutIdempotent(t *testing.T) {
	srv := newServer(t)
	path := "/subscriptions/" + subID + "/resourcegroups/" + rg
	body := map[string]string{"location": "eastus"}

	w := do(t, srv, http.MethodPut, path, body)
	if w.Code != http.StatusCreated {
		t.Fatalf("first PUT want 201, got %d", w.Code)
	}
	w = do(t, srv, http.MethodPut, path, body)
	if w.Code != http.StatusOK {
		t.Fatalf("second PUT want 200, got %d", w.Code)
	}
}

func TestResourceGroup_RequiredHeaders(t *testing.T) {
	srv := newServer(t)
	w := do(t, srv, http.MethodPut, "/subscriptions/"+subID+"/resourcegroups/"+rg, map[string]string{"location": "eastus"})
	if w.Header().Get("x-ms-request-id") == "" {
		t.Fatal("missing x-ms-request-id header")
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("want Content-Type application/json, got %s", w.Header().Get("Content-Type"))
	}
}

// ── Key Vault ─────────────────────────────────────────────────────────────────

func rgPath() string { return "/subscriptions/" + subID + "/resourcegroups/" + rg }
func kvPath() string {
	return "/subscriptions/" + subID + "/resourceGroups/" + rg + "/providers/Microsoft.KeyVault/vaults/test-kv"
}

func createRG(t *testing.T, srv http.Handler) {
	t.Helper()
	w := do(t, srv, http.MethodPut, rgPath(), map[string]string{"location": "eastus"})
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("createRG: want 201/200, got %d", w.Code)
	}
}

func TestKeyVault_PutGetDelete(t *testing.T) {
	srv := newServer(t)
	createRG(t, srv)

	body := map[string]interface{}{
		"location": "eastus",
		"properties": map[string]interface{}{
			"sku": map[string]string{"family": "A", "name": "standard"},
		},
	}

	w := do(t, srv, http.MethodPut, kvPath(), body)
	if w.Code != http.StatusCreated {
		t.Fatalf("PUT want 201, got %d: %s", w.Code, w.Body)
	}
	if w.Header().Get("Azure-AsyncOperation") == "" {
		t.Fatal("PUT Key Vault must return Azure-AsyncOperation header")
	}

	w = do(t, srv, http.MethodGet, kvPath(), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET want 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	mustJSON(t, w, &resp)
	props := resp["properties"].(map[string]interface{})
	if props["vaultUri"] == nil {
		t.Fatal("expected vaultUri in properties")
	}
	if props["provisioningState"] != "Succeeded" {
		t.Fatalf("want provisioningState=Succeeded, got %v", props["provisioningState"])
	}

	w = do(t, srv, http.MethodDelete, kvPath(), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE want 200, got %d", w.Code)
	}
	w = do(t, srv, http.MethodGet, kvPath(), nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET after DELETE want 404, got %d", w.Code)
	}
}

// ── Logic App ─────────────────────────────────────────────────────────────────

func laPath() string {
	return "/subscriptions/" + subID + "/resourceGroups/" + rg + "/providers/Microsoft.Logic/workflows/test-la"
}

func TestLogicApp_PutGetDelete(t *testing.T) {
	srv := newServer(t)
	createRG(t, srv)

	body := map[string]interface{}{
		"location":   "eastus",
		"properties": map[string]string{"state": "Enabled"},
	}

	w := do(t, srv, http.MethodPut, laPath(), body)
	if w.Code != http.StatusCreated {
		t.Fatalf("PUT want 201, got %d: %s", w.Code, w.Body)
	}

	w = do(t, srv, http.MethodGet, laPath(), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET want 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	mustJSON(t, w, &resp)
	props := resp["properties"].(map[string]interface{})
	if props["accessEndpoint"] == nil {
		t.Fatal("expected accessEndpoint in properties")
	}

	w = do(t, srv, http.MethodDelete, laPath(), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE want 200, got %d", w.Code)
	}
}

// ── Function App ──────────────────────────────────────────────────────────────

func aspPath() string {
	return "/subscriptions/" + subID + "/resourceGroups/" + rg + "/providers/Microsoft.Web/serverfarms/test-asp"
}
func faPath() string {
	return "/subscriptions/" + subID + "/resourceGroups/" + rg + "/providers/Microsoft.Web/sites/test-fa"
}

func TestFunctionApp_PutGetDelete(t *testing.T) {
	srv := newServer(t)
	createRG(t, srv)

	w := do(t, srv, http.MethodPut, aspPath(), map[string]interface{}{
		"location": "eastus",
		"sku":      map[string]string{"name": "Y1", "tier": "Dynamic"},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("PUT ASP want 201, got %d: %s", w.Code, w.Body)
	}

	w = do(t, srv, http.MethodPut, faPath(), map[string]interface{}{
		"location":   "eastus",
		"kind":       "functionapp",
		"properties": map[string]interface{}{},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("PUT FA want 201, got %d: %s", w.Code, w.Body)
	}
	if w.Header().Get("Azure-AsyncOperation") == "" {
		t.Fatal("PUT Function App must return Azure-AsyncOperation header")
	}

	w = do(t, srv, http.MethodGet, faPath(), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET want 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	mustJSON(t, w, &resp)
	props := resp["properties"].(map[string]interface{})
	if props["defaultHostName"] == nil {
		t.Fatal("expected defaultHostName in properties")
	}
}

func TestFunctionApp_AppSettings(t *testing.T) {
	srv := newServer(t)
	createRG(t, srv)
	do(t, srv, http.MethodPut, faPath(), map[string]interface{}{
		"location": "eastus", "kind": "functionapp", "properties": map[string]interface{}{},
	})

	settings := map[string]interface{}{
		"properties": map[string]string{
			"APP_ENV":    "local",
			"LOG_LEVEL":  "debug",
		},
	}
	w := do(t, srv, http.MethodPut, faPath()+"/config/appsettings", settings)
	if w.Code != http.StatusOK {
		t.Fatalf("PUT appsettings want 200, got %d: %s", w.Code, w.Body)
	}

	w = do(t, srv, http.MethodGet, faPath()+"/config/appsettings/list", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET appsettings want 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	mustJSON(t, w, &resp)
	props := resp["properties"].(map[string]interface{})
	if props["APP_ENV"] != "local" {
		t.Fatalf("want APP_ENV=local, got %v", props["APP_ENV"])
	}
}

// ── Event Hub ─────────────────────────────────────────────────────────────────

func ehnsPath() string {
	return "/subscriptions/" + subID + "/resourceGroups/" + rg + "/providers/Microsoft.EventHub/namespaces/test-ns"
}
func ehPath() string  { return ehnsPath() + "/eventhubs/test-eh" }
func cgPath() string  { return ehPath() + "/consumergroups/test-cg" }

func TestEventHub_FullHierarchy(t *testing.T) {
	srv := newServer(t)
	createRG(t, srv)

	w := do(t, srv, http.MethodPut, ehnsPath(), map[string]interface{}{
		"location": "eastus",
		"sku":      map[string]interface{}{"name": "Standard", "tier": "Standard", "capacity": 1},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("PUT namespace want 201, got %d: %s", w.Code, w.Body)
	}
	if w.Header().Get("Azure-AsyncOperation") == "" {
		t.Fatal("PUT namespace must return Azure-AsyncOperation header")
	}

	w = do(t, srv, http.MethodPut, ehPath(), map[string]interface{}{
		"properties": map[string]interface{}{"partitionCount": 4, "messageRetentionInDays": 7},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("PUT eventhub want 201, got %d: %s", w.Code, w.Body)
	}
	var ehResp map[string]interface{}
	mustJSON(t, w, &ehResp)
	props := ehResp["properties"].(map[string]interface{})
	partitions := props["partitionIds"].([]interface{})
	if len(partitions) != 4 {
		t.Fatalf("want 4 partitionIds, got %d", len(partitions))
	}

	w = do(t, srv, http.MethodPut, cgPath(), map[string]interface{}{"properties": map[string]interface{}{}})
	if w.Code != http.StatusCreated {
		t.Fatalf("PUT consumer group want 201, got %d: %s", w.Code, w.Body)
	}

	w = do(t, srv, http.MethodGet, cgPath(), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET consumer group want 200, got %d", w.Code)
	}

	w = do(t, srv, http.MethodDelete, ehPath(), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE eventhub want 200, got %d", w.Code)
	}
	w = do(t, srv, http.MethodGet, ehPath(), nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET deleted eventhub want 404, got %d", w.Code)
	}
}

// ── App Insights ──────────────────────────────────────────────────────────────

func aiPath() string {
	return "/subscriptions/" + subID + "/resourceGroups/" + rg + "/providers/microsoft.insights/components/test-ai"
}

func TestAppInsights_PutGet(t *testing.T) {
	srv := newServer(t)
	createRG(t, srv)

	w := do(t, srv, http.MethodPut, aiPath(), map[string]interface{}{
		"location":   "eastus",
		"kind":       "web",
		"properties": map[string]string{"Application_Type": "web"},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("PUT want 201, got %d: %s", w.Code, w.Body)
	}

	w = do(t, srv, http.MethodGet, aiPath(), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET want 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	mustJSON(t, w, &resp)
	props := resp["properties"].(map[string]interface{})
	if props["InstrumentationKey"] == nil {
		t.Fatal("expected InstrumentationKey in properties")
	}
	if props["ConnectionString"] == nil {
		t.Fatal("expected ConnectionString in properties")
	}
}
