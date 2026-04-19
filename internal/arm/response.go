package arm

import (
	"encoding/json"
	"net/http"
	"time"
	"github.com/google/uuid"
)

type CloudError     struct{ Error CloudErrorBody `json:"error"` }
type CloudErrorBody struct {
	Code    string           `json:"code"`
	Message string           `json:"message"`
	Details []CloudErrorBody `json:"details,omitempty"`
}
type OperationStatus struct {
	ID              string      `json:"id"`
	Name            string      `json:"name"`
	Status          string      `json:"status"`
	StartTime       time.Time   `json:"startTime"`
	EndTime         *time.Time  `json:"endTime,omitempty"`
	PercentComplete float64     `json:"percentComplete"`
	Properties      interface{} `json:"properties,omitempty"`
}

func WriteHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("x-ms-request-id", uuid.New().String())
	w.Header().Set("x-ms-correlation-request-id", uuid.New().String())
}
func WriteJSON(w http.ResponseWriter, statusCode int, body interface{}) {
	WriteHeaders(w); w.WriteHeader(statusCode); json.NewEncoder(w).Encode(body)
}
func WriteError(w http.ResponseWriter, statusCode int, code, message string) {
	WriteHeaders(w); w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(CloudError{Error: CloudErrorBody{Code: code, Message: message}})
}
func NotFound(w http.ResponseWriter, resourceType, name string) {
	WriteError(w, 404, "ResourceNotFound", "The Resource '"+resourceType+"/"+name+"' under resource group was not found.")
}
func Conflict(w http.ResponseWriter, name string) {
	WriteError(w, 409, "ResourceExists", "The resource '"+name+"' already exists.")
}
