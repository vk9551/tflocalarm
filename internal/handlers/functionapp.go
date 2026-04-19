package handlers

import (
	"fmt"
	"net/http"
	"github.com/go-chi/chi/v5"
	"github.com/vk9551/tflocalarm/internal/arm"
	"github.com/vk9551/tflocalarm/internal/store"
)

func (h *Handler) ListAppServicePlans(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListAppServicePlans(chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"))})
}
func (h *Handler) GetAppServicePlan(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "serverFarmName")
	p, ok := h.store.GetAppServicePlan(subID, rg, name)
	if !ok { arm.NotFound(w, "Microsoft.Web/serverfarms", name); return }
	arm.WriteJSON(w, 200, p)
}
func (h *Handler) PutAppServicePlan(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "serverFarmName")
	var body store.AppServicePlan
	if !decode(w, r, &body) { return }
	body.Name = name; body.Type = "Microsoft.Web/serverfarms"
	body.ID = store.BuildResourceID(subID, rg, "Microsoft.Web", "serverfarms", name)
	body.Properties.ProvisioningState = "Succeeded"; body.Properties.Name = name
	if body.Properties.NumberOfWorkers == 0 { body.Properties.NumberOfWorkers = 1 }
	if body.SKU.Name == "" { body.SKU = store.AppServiceSKU{Name: "Y1", Tier: "Dynamic", Size: "Y1", Family: "Y"} }
	_, exists := h.store.GetAppServicePlan(subID, rg, name)
	h.store.PutAppServicePlan(subID, rg, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteAppServicePlan(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "serverFarmName")
	if _, ok := h.store.GetAppServicePlan(subID, rg, name); !ok { arm.NotFound(w, "Microsoft.Web/serverfarms", name); return }
	h.store.DeleteAppServicePlan(subID, rg, name); w.WriteHeader(200)
}
func (h *Handler) ListFunctionApps(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListFunctionApps(chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"))})
}
func (h *Handler) GetFunctionApp(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "siteName")
	fa, ok := h.store.GetFunctionApp(subID, rg, name)
	if !ok { arm.NotFound(w, "Microsoft.Web/sites", name); return }
	arm.WriteJSON(w, 200, fa)
}
func (h *Handler) PutFunctionApp(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "siteName")
	var body store.FunctionApp
	if !decode(w, r, &body) { return }
	body.Name = name; body.Type = "Microsoft.Web/sites"; body.Kind = "functionapp"
	body.ID = store.BuildResourceID(subID, rg, "Microsoft.Web", "sites", name)
	body.Properties.Name = name; body.Properties.State = "Running"
	body.Properties.DefaultHostName = fmt.Sprintf("%s.azurewebsites.net", name)
	body.Properties.Enabled = true; body.Properties.ProvisioningState = "Succeeded"
	body.Properties.HTTPSOnly = true; body.Properties.OutboundIPAddresses = "1.2.3.4"
	if body.Properties.SiteConfig.FtpsState == "" { body.Properties.SiteConfig.FtpsState = "FtpsOnly" }
	if body.Properties.SiteConfig.MinTLSVersion == "" { body.Properties.SiteConfig.MinTLSVersion = "1.2" }
	_, exists := h.store.GetFunctionApp(subID, rg, name)
	opID := h.store.CreateOperation(body.ID)
	w.Header().Set("Azure-AsyncOperation", fmt.Sprintf("http://localhost:8080/subscriptions/%s/providers/Microsoft.Web/locations/local/sites/%s?api-version=2022-03-01", subID, opID))
	w.Header().Set("Retry-After", "1")
	h.store.PutFunctionApp(subID, rg, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteFunctionApp(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "siteName")
	if _, ok := h.store.GetFunctionApp(subID, rg, name); !ok { arm.NotFound(w, "Microsoft.Web/sites", name); return }
	h.store.DeleteFunctionApp(subID, rg, name); w.WriteHeader(200)
}
func (h *Handler) PutFunctionAppSettings(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "siteName")
	fa, ok := h.store.GetFunctionApp(subID, rg, name)
	if !ok { arm.NotFound(w, "Microsoft.Web/sites", name); return }
	var body struct{ Properties map[string]string `json:"properties"` }
	if !decode(w, r, &body) { return }
	fa.Properties.SiteConfig.AppSettings = nil
	for k, v := range body.Properties { fa.Properties.SiteConfig.AppSettings = append(fa.Properties.SiteConfig.AppSettings, store.AppSetting{Name: k, Value: v}) }
	h.store.PutFunctionApp(subID, rg, *fa)
	arm.WriteJSON(w, 200, map[string]interface{}{"properties": body.Properties})
}
func (h *Handler) ListFunctionAppSettings(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "siteName")
	fa, ok := h.store.GetFunctionApp(subID, rg, name)
	if !ok { arm.NotFound(w, "Microsoft.Web/sites", name); return }
	props := map[string]string{}
	for _, as := range fa.Properties.SiteConfig.AppSettings { props[as.Name] = as.Value }
	arm.WriteJSON(w, 200, map[string]interface{}{"properties": props})
}
