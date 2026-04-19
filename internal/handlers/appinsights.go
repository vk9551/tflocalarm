package handlers

import (
	"fmt"
	"net/http"
	"time"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/vk9551/tflocalarm/internal/arm"
	"github.com/vk9551/tflocalarm/internal/store"
)

func (h *Handler) ListAppInsights(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListAppInsights(chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"))})
}
func (h *Handler) GetAppInsights(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "componentName")
	ai, ok := h.store.GetAppInsights(subID, rg, name)
	if !ok { arm.NotFound(w, "microsoft.insights/components", name); return }
	arm.WriteJSON(w, 200, ai)
}
func (h *Handler) PutAppInsights(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "componentName")
	var body store.AppInsightsComponent
	if !decode(w, r, &body) { return }
	iKey := uuid.New().String()
	body.Name = name; body.Type = "microsoft.insights/components"
	body.ID = store.BuildResourceID(subID, rg, "microsoft.insights", "components", name)
	if body.Kind == "" { body.Kind = "web" }
	body.Properties.ApplicationID = name; body.Properties.AppID = uuid.New().String()
	body.Properties.InstrumentationKey = iKey
	body.Properties.ConnectionString = fmt.Sprintf("InstrumentationKey=%s;IngestionEndpoint=https://eastus-8.in.applicationinsights.azure.com/", iKey)
	body.Properties.IngestionEndpoint = "https://eastus-8.in.applicationinsights.azure.com/"
	body.Properties.TenantID = uuid.New().String(); body.Properties.CreationDate = time.Now()
	body.Properties.ProvisioningState = "Succeeded"; body.Properties.RetentionInDays = 90
	body.Properties.PublicNetworkAccessForIngestion = "Enabled"; body.Properties.PublicNetworkAccessForQuery = "Enabled"
	if body.Properties.ApplicationType == "" { body.Properties.ApplicationType = "web" }
	_, exists := h.store.GetAppInsights(subID, rg, name)
	h.store.PutAppInsights(subID, rg, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteAppInsights(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "componentName")
	if _, ok := h.store.GetAppInsights(subID, rg, name); !ok { arm.NotFound(w, "microsoft.insights/components", name); return }
	h.store.DeleteAppInsights(subID, rg, name); w.WriteHeader(200)
}
func (h *Handler) ListDiagnosticSettings(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListDiagnosticSettings("/"+chi.URLParam(r, "resourcePath"))})
}
func (h *Handler) GetDiagnosticSetting(w http.ResponseWriter, r *http.Request) {
	resourcePath, name := chi.URLParam(r, "resourcePath"), chi.URLParam(r, "settingName")
	ds, ok := h.store.GetDiagnosticSetting("/"+resourcePath, name)
	if !ok { arm.NotFound(w, "microsoft.insights/diagnosticSettings", name); return }
	arm.WriteJSON(w, 200, ds)
}
func (h *Handler) PutDiagnosticSetting(w http.ResponseWriter, r *http.Request) {
	resourcePath, name := chi.URLParam(r, "resourcePath"), chi.URLParam(r, "settingName")
	var body store.DiagnosticSetting
	if !decode(w, r, &body) { return }
	resourceID := "/" + resourcePath
	body.Name = name; body.Type = "microsoft.insights/diagnosticSettings"
	body.ID = resourceID + "/providers/microsoft.insights/diagnosticSettings/" + name
	_, exists := h.store.GetDiagnosticSetting(resourceID, name)
	h.store.PutDiagnosticSetting(resourceID, name, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteDiagnosticSetting(w http.ResponseWriter, r *http.Request) {
	resourcePath, name := chi.URLParam(r, "resourcePath"), chi.URLParam(r, "settingName")
	resourceID := "/" + resourcePath
	if _, ok := h.store.GetDiagnosticSetting(resourceID, name); !ok { arm.NotFound(w, "microsoft.insights/diagnosticSettings", name); return }
	h.store.DeleteDiagnosticSetting(resourceID, name); w.WriteHeader(200)
}
