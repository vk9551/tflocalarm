package handlers

import (
	"encoding/json"
	"net/http"
	"github.com/vk9551/tflocalarm/internal/store"
)

type Handler struct{ store store.Store }
func New(s store.Store) *Handler { return &Handler{store: s} }

func decode(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, `{"error":{"code":"InvalidRequestContent","message":"Invalid JSON"}}`, 400)
		return false
	}
	return true
}
func GetProvider() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json"); w.WriteHeader(200)
		w.Write([]byte(`{"registrationState":"Registered"}`))
	}
}
func RegisterProvider() http.HandlerFunc { return GetProvider() }
