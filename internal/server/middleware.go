package server

import (
	"log"
	"net/http"
	"time"
	"github.com/google/uuid"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		log.Printf("[%d] %s %s (%v)", rw.status, r.Method, r.URL.Path, time.Since(start))
	})
}
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-ms-request-id", uuid.New().String()); next.ServeHTTP(w, r)
	})
}
type responseWriter struct {
	http.ResponseWriter
	status int
}
func (rw *responseWriter) WriteHeader(code int) { rw.status = code; rw.ResponseWriter.WriteHeader(code) }
