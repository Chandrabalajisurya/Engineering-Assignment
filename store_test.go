package main

import (
	"testing"
	"time"
)

func testEvent(id, campaign, typ string) Event {
	return Event{
		EventID: id, CampaignID: campaign, ContactID: "ct-1",
		Type: typ, Timestamp: time.Date(2026, 8, 10, 9, 0, 0, 0, time.UTC),
	}
}

func TestDuplicateEventDoesNotDoubleCount(t *testing.T) {
	s := NewStore()
	e := testEvent("evt-1", "cmp-1", "opened")

	if !s.Add(e) {
		t.Fatal("first insert should succeed")
	}
	if s.Add(e) {
		t.Fatal("second insert should be a duplicate")
	}

	got := s.Stats("cmp-1")
	if got.Opened != 1 {
		t.Fatalf("opened = %d, want 1", got.Opened)
	}
}

func TestOutOfOrderEventsStillCount(t *testing.T) {
	s := NewStore()
	for _, e := range []Event{
		testEvent("evt-3", "cmp-1", "opened"),
		testEvent("evt-1", "cmp-1", "sent"),
		testEvent("evt-2", "cmp-1", "delivered"),
	} {
		s.Add(e)
	}

	got := s.Stats("cmp-1")
	if got.Sent != 1 || got.Delivered != 1 || got.Opened != 1 {
		t.Fatalf("unexpected stats: %+v", got)
	}
}

func TestDifferentEventIDsCountSeparately(t *testing.T) {
	s := NewStore()
	s.Add(testEvent("evt-1", "cmp-1", "opened"))
	s.Add(testEvent("evt-2", "cmp-1", "opened"))

	got := s.Stats("cmp-1")
	if got.Opened != 2 {
		t.Fatalf("opened = %d, want 2", got.Opened)
	}
}
