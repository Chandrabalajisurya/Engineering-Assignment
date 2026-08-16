# Relay Campaign Events Service

A small Go HTTP service for receiving provider events and serving campaign statistics.

## Design choices

- Go standard library only.
- In-memory persistence, because the assignment explicitly permits it and the target traffic is only a few thousand events/day.
- `event_id` is the idempotency key. A repeated provider event is stored/counts only once.
- Events are independent. `opened` does not require `delivered` to have arrived first.
- A batch is processed per event: valid events are accepted, duplicates are reported, malformed/invalid events are rejected.
- Statistics count unique stored events by event type.
- The optional recent-events endpoint sorts by provider event timestamp, so late/out-of-order arrival does not change the activity view.
- A mutex protects the event store against concurrent requests.

## Run

Requires Go 1.22+.

```bash
go test ./...
go run .
```

Server:

```text
http://localhost:8080
```

## POST /events

Example:

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '[
    {
      "event_id":"evt_00042",
      "campaign_id":"cmp_summer_sale",
      "contact_id":"ct_017",
      "type":"opened",
      "timestamp":"2026-08-10T09:15:04Z",
      "metadata":{"url":"https://example.com/offer"}
    }
  ]'
```

Response contains `accepted`, `duplicates`, `rejected`, and a result for every array position.

## GET /campaigns/{campaign_id}/stats

```bash
curl http://localhost:8080/campaigns/cmp_summer_sale/stats
```

Example response:

```json
{
  "campaign_id": "cmp_summer_sale",
  "sent": 100,
  "delivered": 97,
  "opened": 25,
  "clicked": 4
}
```

## Optional GET /campaigns/{campaign_id}/events

```bash
curl "http://localhost:8080/campaigns/cmp_summer_sale/events?limit=20"
```

Use the returned `next_cursor` as `cursor` for the next page.

## What is intentionally not included

- Authentication
- Deployment/cloud setup
- Kubernetes
- Frontend
- Durable database
- Background queue

Those are outside the required scope for the assignment time box.

## Known limitation

In-memory data disappears when the process stops. For production scale, storage and ingestion would need to become durable and horizontally scalable.
