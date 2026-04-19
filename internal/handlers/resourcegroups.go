package handlers

import (
	"fmt"
	"net/http"
	"github.com/go-chi/chi/v5"
	"github.com/vk9551/tflocalarm/internal/arm"
	"github.com/vk9551/tflocalarm/internal/store"
)

func (h *Handler) ListResourceGroups(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListResourceGroups(chi.URLParam(r, "subscriptionId"))})
}
func (h *Handler) GetResourceGroup(w http.ResponseWriter, r *http.Request) {
	subID, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName")
	rg, ok := h.store.GetResourceGroup(subID, name)
	if !ok { arm.NotFound(w, "resourceGroups", name); return }
	arm.WriteJSON(w, 200, rg)
}
func (h *Handler) PutResourceGroup(w http.ResponseWriter, r *http.Request) {
	subID, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName")
	var body store.ResourceGroup
	if !decode(w, r, &body) { return }
	body.Name = name
	body.ID = fmt.Sprintf("/subscriptions/%s/resourceGroups/%s", subID, name)
	body.Properties = store.RGProperties{ProvisioningState: "Succeeded"}
	_, exists := h.store.GetResourceGroup(subID, name)
	h.store.PutResourceGroup(subID, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteResourceGroup(w http.ResponseWriter, r *http.Request) {
	subID, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName")
	if _, ok := h.store.GetResourceGroup(subID, name); !ok { arm.NotFound(w, "resourceGroups", name); return }
	h.store.DeleteResourceGroup(subID, name); w.WriteHeader(200)
}
func (h *Handler) HeadResourceGroup(w http.ResponseWriter, r *http.Request) {
	subID, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName")
	if _, ok := h.store.GetResourceGroup(subID, name); !ok { w.WriteHeader(404); return }
	w.WriteHeader(204)
}
