package apisvc

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type APIService struct {
}

type AuditErrors struct {
	Number      string
	Description string
	Count       string
}

var APISvc *APIService

func NewAPIService() *APIService {
	return &APIService{}
}

func init() {
	APISvc = NewAPIService()
}	

func (m *APIService) HandleEvents(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	slog.Info("API Service HandleEvents", "Path", path)

	segments := len(r.URL.Path)
	if segments < 6 {
		slog.Error("Invalid API path", "Path", r.URL.Path)
		http.Error(w, "Invalid API path", http.StatusBadRequest)
		return
	}

	// Route to correct handler based on path
	switch {
	case path == "/api/testapi":
		m.TestAPI(w, r)
	default:
		slog.Error("Unknown API path", "Path", r.URL.Path)
		http.Error(w, "Unknown API path", http.StatusNotFound)
		return
	}
}

func (m *APIService) TestAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "API is working",
	})
}

