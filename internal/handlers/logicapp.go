package handlers

import (
	"fmt"
	"net/http"
	"time"
	"github.com/go-chi/chi/v5"
	"github.com/vk9551/tflocalarm/internal/arm"
	"github.com/vk9551/tflocalarm/internal/store"
)

func (h *Handler) ListLogicApps(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListLogicApps(chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"))})
}
func (h *Handler) GetLogicApp(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "workflowName")
	la, ok := h.store.GetLogicApp(subID, rg, name)
	if !ok { arm.NotFound(w, "Microsoft.Logic/workflows", name); return }
	arm.WriteJSON(w, 200, la)
}
func (h *Handler) PutLogicApp(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "workflowName")
	var body store.LogicApp
	if !decode(w, r, &body) { return }
	now := time.Now()
	body.Name = name; body.Type = "Microsoft.Logic/workflows"
	body.ID = store.BuildResourceID(subID, rg, "Microsoft.Logic", "workflows", name)
	body.Properties.ProvisioningState = "Succeeded"
	body.Properties.AccessEndpoint = fmt.Sprintf("https://prod-01.westus.logic.azure.com:443/workflows/%s", name)
	body.Properties.CreatedTime = now; body.Properties.ChangedTime = now
	if body.Properties.State == "" { body.Properties.State = "Enabled" }
	_, exists := h.store.GetLogicApp(subID, rg, name)
	opID := h.store.CreateOperation(body.ID)
	w.Header().Set("Azure-AsyncOperation", fmt.Sprintf("http://localhost:8080/subscriptions/%s/providers/Microsoft.Logic/locations/local/workflows/%s?api-version=2019-05-01", subID, opID))
	w.Header().Set("Retry-After", "1")
	h.store.PutLogicApp(subID, rg, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteLogicApp(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "workflowName")
	if _, ok := h.store.GetLogicApp(subID, rg, name); !ok { arm.NotFound(w, "Microsoft.Logic/workflows", name); return }
	h.store.DeleteLogicApp(subID, rg, name); w.WriteHeader(200)
}
func (h *Handler) ListConnections(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListConnections(chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"))})
}
func (h *Handler) GetConnection(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "connectionName")
	c, ok := h.store.GetConnection(subID, rg, name)
	if !ok { arm.NotFound(w, "Microsoft.Web/connections", name); return }
	arm.WriteJSON(w, 200, c)
}
func (h *Handler) PutConnection(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "connectionName")
	var body store.LogicAppConnection
	if !decode(w, r, &body) { return }
	now := time.Now()
	body.Name = name; body.Type = "Microsoft.Web/connections"
	body.ID = store.BuildResourceID(subID, rg, "Microsoft.Web", "connections", name)
	body.Properties.ProvisioningState = "Succeeded"
	body.Properties.CreatedTime = now; body.Properties.ChangedTime = now
	body.Properties.Statuses = []store.ConnStatus{{Status: "Connected"}}
	_, exists := h.store.GetConnection(subID, rg, name)
	h.store.PutConnection(subID, rg, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteConnection(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "connectionName")
	if _, ok := h.store.GetConnection(subID, rg, name); !ok { arm.NotFound(w, "Microsoft.Web/connections", name); return }
	h.store.DeleteConnection(subID, rg, name); w.WriteHeader(200)
}
