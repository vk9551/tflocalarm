package handlers

import (
	"net/http"
	"github.com/go-chi/chi/v5"
	"github.com/vk9551/tflocalarm/internal/arm"
)

func (h *Handler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	arm.WriteJSON(w, 200, map[string]interface{}{"value": h.store.ListSubscriptions()})
}
func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "subscriptionId")
	sub, ok := h.store.GetSubscription(id)
	if !ok { arm.NotFound(w, "subscriptions", id); return }
	arm.WriteJSON(w, 200, sub)
}
