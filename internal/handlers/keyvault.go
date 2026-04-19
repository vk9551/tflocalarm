package handlers

import (
	"fmt"
	"net/http"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/vk9551/tflocalarm/internal/arm"
	"github.com/vk9551/tflocalarm/internal/store"
)

func (h *Handler) ListKeyVaults(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListKeyVaults(chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"))})
}
func (h *Handler) GetKeyVault(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "vaultName")
	kv, ok := h.store.GetKeyVault(subID, rg, name)
	if !ok { arm.NotFound(w, "Microsoft.KeyVault/vaults", name); return }
	arm.WriteJSON(w, 200, kv)
}
func (h *Handler) PutKeyVault(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "vaultName")
	var body store.KeyVault
	if !decode(w, r, &body) { return }
	body.Name = name; body.Type = "Microsoft.KeyVault/vaults"
	body.ID = store.BuildResourceID(subID, rg, "Microsoft.KeyVault", "vaults", name)
	body.Properties.VaultURI = fmt.Sprintf("https://%s.vault.azure.net/", name)
	body.Properties.ProvisioningState = "Succeeded"
	if body.Properties.SKU.Family == "" { body.Properties.SKU.Family = "A" }
	if body.Properties.SKU.Name == "" { body.Properties.SKU.Name = "standard" }
	if body.Properties.TenantID == "" { body.Properties.TenantID = uuid.New().String() }
	if body.Properties.SoftDeleteRetentionInDays == 0 { body.Properties.SoftDeleteRetentionInDays = 90 }
	_, exists := h.store.GetKeyVault(subID, rg, name)
	opID := h.store.CreateOperation(body.ID)
	w.Header().Set("Azure-AsyncOperation", fmt.Sprintf("http://localhost:8080/subscriptions/%s/providers/Microsoft.KeyVault/locations/local/asyncoperations/%s?api-version=2021-10-01", subID, opID))
	w.Header().Set("Retry-After", "1")
	h.store.PutKeyVault(subID, rg, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteKeyVault(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "vaultName")
	if _, ok := h.store.GetKeyVault(subID, rg, name); !ok { arm.NotFound(w, "Microsoft.KeyVault/vaults", name); return }
	h.store.DeleteKeyVault(subID, rg, name); w.WriteHeader(200)
}
func (h *Handler) UpdateKeyVaultAccessPolicies(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "vaultName")
	kv, ok := h.store.GetKeyVault(subID, rg, name)
	if !ok { arm.NotFound(w, "Microsoft.KeyVault/vaults", name); return }
	var body struct{ Properties struct{ AccessPolicies []store.AccessPolicy `json:"accessPolicies"` } `json:"properties"` }
	if !decode(w, r, &body) { return }
	kv.Properties.AccessPolicies = append(kv.Properties.AccessPolicies, body.Properties.AccessPolicies...)
	h.store.PutKeyVault(subID, rg, *kv); arm.WriteJSON(w, 200, kv)
}
