package handlers

import (
	"fmt"
	"net/http"
	"time"
	"github.com/go-chi/chi/v5"
	"github.com/vk9551/tflocalarm/internal/arm"
	"github.com/vk9551/tflocalarm/internal/store"
)

func (h *Handler) ListEventHubNamespaces(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListEventHubNamespaces(chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"))})
}
func (h *Handler) GetEventHubNamespace(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName")
	ns, ok := h.store.GetEventHubNamespace(subID, rg, name)
	if !ok { arm.NotFound(w, "Microsoft.EventHub/namespaces", name); return }
	arm.WriteJSON(w, 200, ns)
}
func (h *Handler) PutEventHubNamespace(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName")
	var body store.EventHubNamespace
	if !decode(w, r, &body) { return }
	now := time.Now()
	body.Name = name; body.Type = "Microsoft.EventHub/namespaces"
	body.ID = store.BuildResourceID(subID, rg, "Microsoft.EventHub", "namespaces", name)
	body.Properties.ProvisioningState = "Succeeded"; body.Properties.Status = "Active"
	body.Properties.CreatedAt = now; body.Properties.UpdatedAt = now
	body.Properties.ServiceBusEndpoint = fmt.Sprintf("https://%s.servicebus.windows.net:443/", name)
	body.Properties.MetricID = fmt.Sprintf("%s:%s", subID, name)
	if body.SKU.Name == "" { body.SKU = store.EventHubSKU{Name: "Standard", Tier: "Standard", Capacity: 1} }
	_, exists := h.store.GetEventHubNamespace(subID, rg, name)
	opID := h.store.CreateOperation(body.ID)
	w.Header().Set("Azure-AsyncOperation", fmt.Sprintf("http://localhost:8080/subscriptions/%s/providers/Microsoft.EventHub/locations/local/asyncoperations/%s?api-version=2021-11-01", subID, opID))
	w.Header().Set("Retry-After", "1")
	h.store.PutEventHubNamespace(subID, rg, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteEventHubNamespace(w http.ResponseWriter, r *http.Request) {
	subID, rg, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName")
	if _, ok := h.store.GetEventHubNamespace(subID, rg, name); !ok { arm.NotFound(w, "Microsoft.EventHub/namespaces", name); return }
	h.store.DeleteEventHubNamespace(subID, rg, name); w.WriteHeader(200)
}
func (h *Handler) ListEventHubs(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListEventHubs(chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName"))})
}
func (h *Handler) GetEventHub(w http.ResponseWriter, r *http.Request) {
	subID, rg, ns, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName"), chi.URLParam(r, "eventHubName")
	eh, ok := h.store.GetEventHub(subID, rg, ns, name)
	if !ok { arm.NotFound(w, "Microsoft.EventHub/namespaces/eventhubs", name); return }
	arm.WriteJSON(w, 200, eh)
}
func (h *Handler) PutEventHub(w http.ResponseWriter, r *http.Request) {
	subID, rg, ns, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName"), chi.URLParam(r, "eventHubName")
	var body store.EventHub
	if !decode(w, r, &body) { return }
	now := time.Now()
	nsID := store.BuildResourceID(subID, rg, "Microsoft.EventHub", "namespaces", ns)
	body.Name = name; body.Type = "Microsoft.EventHub/namespaces/eventhubs"
	body.ID = store.BuildChildResourceID(nsID, "eventhubs", name)
	body.Properties.Status = "Active"; body.Properties.CreatedAt = now; body.Properties.UpdatedAt = now
	if body.Properties.PartitionCount == 0 { body.Properties.PartitionCount = 4 }
	if body.Properties.MessageRetentionInDays == 0 { body.Properties.MessageRetentionInDays = 7 }
	body.Properties.PartitionIDs = make([]string, body.Properties.PartitionCount)
	for i := int64(0); i < body.Properties.PartitionCount; i++ { body.Properties.PartitionIDs[i] = fmt.Sprintf("%d", i) }
	_, exists := h.store.GetEventHub(subID, rg, ns, name)
	h.store.PutEventHub(subID, rg, ns, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteEventHub(w http.ResponseWriter, r *http.Request) {
	subID, rg, ns, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName"), chi.URLParam(r, "eventHubName")
	if _, ok := h.store.GetEventHub(subID, rg, ns, name); !ok { arm.NotFound(w, "Microsoft.EventHub/namespaces/eventhubs", name); return }
	h.store.DeleteEventHub(subID, rg, ns, name); w.WriteHeader(200)
}
func (h *Handler) ListConsumerGroups(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListConsumerGroups(chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName"), chi.URLParam(r, "eventHubName"))})
}
func (h *Handler) GetConsumerGroup(w http.ResponseWriter, r *http.Request) {
	subID, rg, ns, eh, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName"), chi.URLParam(r, "eventHubName"), chi.URLParam(r, "consumerGroupName")
	cg, ok := h.store.GetConsumerGroup(subID, rg, ns, eh, name)
	if !ok { arm.NotFound(w, "Microsoft.EventHub/namespaces/eventhubs/consumergroups", name); return }
	arm.WriteJSON(w, 200, cg)
}
func (h *Handler) PutConsumerGroup(w http.ResponseWriter, r *http.Request) {
	subID, rg, ns, ehName, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName"), chi.URLParam(r, "eventHubName"), chi.URLParam(r, "consumerGroupName")
	var body store.ConsumerGroup
	if !decode(w, r, &body) { return }
	nsID := store.BuildResourceID(subID, rg, "Microsoft.EventHub", "namespaces", ns)
	ehID := store.BuildChildResourceID(nsID, "eventhubs", ehName)
	now := time.Now()
	body.Name = name; body.Type = "Microsoft.EventHub/namespaces/eventhubs/consumergroups"
	body.ID = store.BuildChildResourceID(ehID, "consumergroups", name)
	body.Properties.CreatedAt = now; body.Properties.UpdatedAt = now
	_, exists := h.store.GetConsumerGroup(subID, rg, ns, ehName, name)
	h.store.PutConsumerGroup(subID, rg, ns, ehName, body)
	status := 201; if exists { status = 200 }
	arm.WriteJSON(w, status, body)
}
func (h *Handler) DeleteConsumerGroup(w http.ResponseWriter, r *http.Request) {
	subID, rg, ns, ehName, name := chi.URLParam(r, "subscriptionId"), chi.URLParam(r, "resourceGroupName"), chi.URLParam(r, "namespaceName"), chi.URLParam(r, "eventHubName"), chi.URLParam(r, "consumerGroupName")
	if _, ok := h.store.GetConsumerGroup(subID, rg, ns, ehName, name); !ok { arm.NotFound(w, "Microsoft.EventHub/namespaces/eventhubs/consumergroups", name); return }
	h.store.DeleteConsumerGroup(subID, rg, ns, ehName, name); w.WriteHeader(200)
}
func (h *Handler) GetOperation(w http.ResponseWriter, r *http.Request) {
	opID := chi.URLParam(r, "operationId")
	op, ok := h.store.GetOperation(opID)
	if !ok { arm.WriteJSON(w, 200, map[string]interface{}{"id": opID, "status": "Succeeded"}); return }
	arm.WriteJSON(w, 200, map[string]interface{}{"id": op.ID, "status": op.Status})
}
