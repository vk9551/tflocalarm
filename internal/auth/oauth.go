package auth

import (
	"encoding/json"
	"net/http"
	"time"
)

type TokenResponse struct {
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	AccessToken  string `json:"access_token"`
	ExtExpiresIn int    `json:"ext_expires_in"`
}

func HandleToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TokenResponse{
		TokenType:    "Bearer",
		ExpiresIn:    28800,
		ExtExpiresIn: 28800,
		AccessToken:  "tflocalarm-mock-token-" + time.Now().Format("20060102"),
	})
}
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { next.ServeHTTP(w, r) })
}
