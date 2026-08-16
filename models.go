package main

import "time"

type Event struct {
	EventID    string         `json:"event_id"`
	CampaignID string         `json:"campaign_id"`
	ContactID  string         `json:"contact_id"`
	Type       string         `json:"type"`
	Timestamp  time.Time      `json:"timestamp"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

var validEventTypes = map[string]bool{
	"sent":      true,
	"delivered": true,
	"opened":    true,
	"clicked":   true,
}

type EventResult struct {
	Index   int    `json:"index"`
	EventID string `json:"event_id,omitempty"`
	Status  string `json:"status"`
	Error   string `json:"error,omitempty"`
}

type BatchResponse struct {
	Accepted  int           `json:"accepted"`
	Duplicates int          `json:"duplicates"`
	Rejected  int           `json:"rejected"`
	Results   []EventResult `json:"results"`
}

type CampaignStats struct {
	CampaignID string `json:"campaign_id"`
	Sent       int    `json:"sent"`
	Delivered  int    `json:"delivered"`
	Opened     int    `json:"opened"`
	Clicked    int    `json:"clicked"`
}

type PaginatedEvents struct {
	CampaignID string  `json:"campaign_id"`
	Events     []Event `json:"events"`
	NextCursor string  `json:"next_cursor,omitempty"`
}
