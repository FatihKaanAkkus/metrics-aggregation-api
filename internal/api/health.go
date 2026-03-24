package api

import "net/http"

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	// Simple health check endpoint
	// TODO: Extend this to check connectivity to Redis and ClickHouse
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
