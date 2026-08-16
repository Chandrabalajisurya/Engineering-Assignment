package main

import (
	"sort"
	"sync"
)

type Store struct {
	mu      sync.RWMutex
	events  map[string]Event
	order   []string
	byCamp  map[string][]string
}

func NewStore() *Store {
	return &Store{
		events: make(map[string]Event),
		byCamp: make(map[string][]string),
	}
}

// Add atomically checks the provider event_id and inserts the event.
// event_id is treated as the provider's idempotency key.
func (s *Store) Add(e Event) (inserted bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.events[e.EventID]; exists {
		return false
	}

	s.events[e.EventID] = e
	s.order = append(s.order, e.EventID)
	s.byCamp[e.CampaignID] = append(s.byCamp[e.CampaignID], e.EventID)
	return true
}

func (s *Store) Stats(campaignID string) CampaignStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := CampaignStats{CampaignID: campaignID}
	for _, id := range s.byCamp[campaignID] {
		e := s.events[id]
		switch e.Type {
		case "sent":
			stats.Sent++
		case "delivered":
			stats.Delivered++
		case "opened":
			stats.Opened++
		case "clicked":
			stats.Clicked++
		}
	}
	return stats
}

func (s *Store) Events(campaignID string, offset, limit int) ([]Event, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := append([]string(nil), s.byCamp[campaignID]...)
	// Provider timestamps can arrive out of order, so the optional activity
	// endpoint sorts by event time rather than insertion order.
	events := make([]Event, 0, len(ids))
	for _, id := range ids {
		events = append(events, s.events[id])
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].Timestamp.After(events[j].Timestamp)
	})

	if offset >= len(events) {
		return []Event{}, false
	}
	end := offset + limit
	if end > len(events) {
		end = len(events)
	}
	return events[offset:end], end < len(events)
}
