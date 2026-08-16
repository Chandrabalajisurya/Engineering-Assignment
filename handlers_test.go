package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostEventsPartialBatch(t *testing.T) {
	api := NewAPI(NewStore())
	body := []byte(`[
		{"event_id":"evt-1","campaign_id":"cmp-1","contact_id":"ct-1","type":"sent","timestamp":"2026-08-10T09:00:00Z"},
		{"event_id":"","campaign_id":"cmp-1","contact_id":"ct-2","type":"opened","timestamp":"2026-08-10T09:01:00Z"},
		{"event_id":"evt-2","campaign_id":"cmp-1","contact_id":"ct-3","type":"opened","timestamp":"2026-08-10T09:02:00Z"},
		{"event_id":"evt-1","campaign_id":"cmp-1","contact_id":"ct-1","type":"sent","timestamp":"2026-08-10T09:00:00Z"}
	]`)

	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	api.postEvents(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	stats := api.store.Stats("cmp-1")
	if stats.Sent != 1 || stats.Opened != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}
