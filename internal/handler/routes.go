package handler

import (
	"encoding/json"
	"net/http"
	"goboxd/internal/config"
)

type RunRequest struct {
	Language string `json:"language"`
	Source   string `json:"source"`
}

var AppConfig *config.Config

func SetupRoutes(cfg *config.Config) *http.ServeMux {
	AppConfig = cfg
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("POST /run", HandleRun)
	return mux
}

func HandleRun(w http.ResponseWriter, r *http.Request) {
	var req RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	resultChan := make(chan interface{})
	
	select {
	case JobQueue <- Job{Request: req, Result: resultChan}:
		execResult := <-resultChan
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(execResult)
	default:
		http.Error(w, `{"error":"Server busy"}`, http.StatusServiceUnavailable)
	}
}