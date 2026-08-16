package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func main() {
	store := NewStore()
	api := NewAPI(store)

	mux := http.NewServeMux()
	mux.HandleFunc("/events", api.handleEvents)
	mux.HandleFunc("/campaigns/", api.handleCampaign)

	addr := ":8080"
	log.Printf("Relay campaign service listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func (api *API) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	api.postEvents(w, r)
}

func (api *API) handleCampaign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/campaigns/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "expected /campaigns/{campaign_id}/stats or /events")
		return
	}

	campaignID := parts[0]
	switch parts[1] {
	case "stats":
		api.getStats(w, r, campaignID)
	case "events":
		api.getEvents(w, r, campaignID)
	default:
		writeError(w, http.StatusNotFound, "unknown campaign endpoint")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
