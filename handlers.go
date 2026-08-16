package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type API struct {
	store *Store
}

func NewAPI(store *Store) *API {
	return &API{store: store}
}

func (api *API) postEvents(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20) // 2 MiB request limit

	var raw []json.RawMessage
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&raw); err != nil {
		writeError(w, http.StatusBadRequest, "request body must be a JSON array")
		return
	}

	if raw == nil {
		writeError(w, http.StatusBadRequest, "request body must be a JSON array")
		return
	}

	response := BatchResponse{
		Results: make([]EventResult, 0, len(raw)),
	}

	// Deliberately use per-event validation: one malformed event does not
	// discard otherwise valid events in the same provider batch.
	for i, item := range raw {
		var event Event
		if err := json.Unmarshal(item, &event); err != nil {
			response.Rejected++
			response.Results = append(response.Results, EventResult{
				Index:  i,
				Status: "rejected",
				Error:  "invalid event JSON: " + err.Error(),
			})
			continue
		}

		if err := validateEvent(event); err != nil {
			response.Rejected++
			response.Results = append(response.Results, EventResult{
				Index:   i,
				EventID: event.EventID,
				Status:  "rejected",
				Error:   err.Error(),
			})
			continue
		}

		if api.store.Add(event) {
			response.Accepted++
			response.Results = append(response.Results, EventResult{
				Index:   i,
				EventID: event.EventID,
				Status:  "accepted",
			})
		} else {
			response.Duplicates++
			response.Results = append(response.Results, EventResult{
				Index:   i,
				EventID: event.EventID,
				Status:  "duplicate",
			})
		}
	}

	// 200 means the batch was processed and callers can inspect per-event
	// results. Rejected records are not stored.
	writeJSON(w, http.StatusOK, response)
}

func validateEvent(e Event) error {
	if e.EventID == "" {
		return fmt.Errorf("event_id is required")
	}
	if e.CampaignID == "" {
		return fmt.Errorf("campaign_id is required")
	}
	if e.ContactID == "" {
		return fmt.Errorf("contact_id is required")
	}
	if !validEventTypes[e.Type] {
		return fmt.Errorf("invalid event type %q", e.Type)
	}
	if e.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}
	if e.Timestamp.After(time.Now().UTC().Add(5 * time.Minute)) {
		return fmt.Errorf("timestamp is too far in the future")
	}
	return nil
}

func (api *API) getStats(w http.ResponseWriter, _ *http.Request, campaignID string) {
	if campaignID == "" {
		writeError(w, http.StatusBadRequest, "campaign_id is required")
		return
	}
	writeJSON(w, http.StatusOK, api.store.Stats(campaignID))
}

func (api *API) getEvents(w http.ResponseWriter, r *http.Request, campaignID string) {
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			writeError(w, http.StatusBadRequest, "limit must be between 1 and 100")
			return
		}
		limit = n
	}

	offset := 0
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "cursor must be a non-negative integer")
			return
		}
		offset = n
	}

	events, hasMore := api.store.Events(campaignID, offset, limit)
	next := ""
	if hasMore {
		next = strconv.Itoa(offset + len(events))
	}

	writeJSON(w, http.StatusOK, PaginatedEvents{
		CampaignID: campaignID,
		Events:     events,
		NextCursor: next,
	})
}
