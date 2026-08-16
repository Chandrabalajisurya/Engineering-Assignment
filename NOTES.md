# NOTES

## Part 1 — Read and think

### My interpretation

Relay receives webhook events from external delivery providers. Each event represents a provider-observed message lifecycle event: sent, delivered, opened, or clicked. The service must accept batches, avoid double-counting provider retries, and expose campaign-level counts for a live dashboard.

The difficult parts are idempotency, invalid input, late/out-of-order delivery, concurrent requests, and deciding what exactly each dashboard count represents.

### Assumptions

- `event_id` is globally unique for one provider event and is the idempotency key.
- An event is counted once when it is successfully accepted.
- Each event belongs to exactly one campaign and contact.
- Event type must be one of sent, delivered, opened, clicked.
- The provider timestamp is the event occurrence time; ingestion time is not used for campaign counts.
- For this assignment, in-memory storage is acceptable because the brief explicitly allows it.
- A duplicate is not an error; it is reported as a duplicate and does not change counters.
- Invalid events are rejected individually so a single bad record does not discard an otherwise useful provider batch.

### Ambiguities

- Whether event IDs are globally unique across providers or only unique within a provider.
- Whether counts mean unique events, unique contacts, or unique messages.
- Whether an `opened` event should be accepted if `delivered` has not arrived yet.
- Whether invalid records should cause the whole batch to fail.
- Whether future-dated timestamps should be accepted.
- Whether event metadata needs validation or indexing.
- Whether historical events can be corrected or deleted.

### Questions for the PM

1. Is `event_id` globally unique across every provider?
2. Is there a separate message ID that should be used for unique recipients?
3. Should dashboard counts represent event occurrences or unique contacts/messages?
4. What should the API return for a mixed valid/invalid batch?
5. Do providers sign requests in production?
6. How long must raw events be retained?
7. Is eventual consistency acceptable for the dashboard?
8. Do we need correction/reversal events later?

### Priority

1. Correct event ingestion and idempotency.
2. Campaign statistics.
3. Concurrency safety and tests for duplicate handling.
4. Clear API behavior and README.
5. Debugging exercise.
6. Scale/operations notes.
7. Optional recent activity endpoint.

## Part 4 — Scale memo

At 100 million events/day, the in-memory map becomes the first major problem: memory consumption, process restarts losing data, and the inability to scale ingestion safely across multiple instances.

I would change things in this order:

1. Introduce durable storage with a unique constraint on the provider event identity.
2. Separate ingestion from statistics projection if dashboard latency allows it.
3. Add a queue/stream so webhook traffic can be absorbed during bursts.
4. Partition/shard event storage by campaign/time or another measured access pattern.
5. Maintain durable aggregate counters or materialized views for dashboard reads.
6. Add retention/archival for raw events.

The API can remain mostly unchanged because clients need the same logical operations. Internally, storage would change substantially.

A queue introduces at-least-once delivery, replay, poison messages, ordering questions, consumer lag, and another place where duplicates can appear. The database's unique constraint/idempotency key remains the final guard.

Duplicates can sneak in at the HTTP retry layer, queue redelivery, consumer restart, replay/backfill jobs, and parallel workers.

To keep counters trustworthy, derive aggregates from a durable source of truth and make the event insert + aggregate update transactional where possible. Reconciliation jobs should periodically compare aggregates against raw accepted events.

I would monitor ingestion rate, rejection rate, duplicate rate, queue lag, processing latency, storage growth, database errors, aggregate-vs-raw reconciliation drift, and API latency/error rate.

I would deliberately not solve global multi-region active/active ingestion, advanced analytics, and complex event correction rules until product requirements justify them.

## Part 5 — Angry marketer

Possible explanations for opened dropping while delivered rises:

- Events are arriving late and out of order.
- The dashboard's two snapshots are calculated from different event arrival states.
- The source system may have a correction/reconciliation process.
- Duplicate handling could have changed or an aggregation job could have been rebuilt.
- Different filtering/window definitions could be applied to opened and delivered.
- Some opened events may be invalidated or excluded by a downstream rule.
- Data could have been backfilled for delivered events but not opened events.
- A caching/materialization issue could make the two counters come from different snapshots.
- A real bug in the aggregation pipeline is also possible.

I would first compare raw accepted events between 10:00 and 10:30, then verify whether the dashboard reads a single consistent snapshot or independently refreshed counters. I would check event IDs and timestamps for opens, duplicate/replay behavior, ingestion errors, and any aggregation/reconciliation jobs.

Delivered rising is not suspicious by itself. Delivery events can legitimately arrive after the first snapshot because providers retry and events can arrive late. The suspicious part is opened decreasing if the metric is defined as a cumulative count of immutable accepted events. If the service's contract guarantees monotonic cumulative unique-event counts, a decrease strongly suggests either a different query/window or a data/aggregation problem.

## What I completed / what I intentionally skipped

Completed:
- POST /events
- Validation
- Idempotent duplicate handling
- Campaign stats
- Concurrency-safe store
- Tests for the most important behavior
- Optional recent-events endpoint
- Scale and angry-marketer reasoning
- README

Intentionally skipped:
- Durable database
- Authentication
- Deployment/cloud/Kubernetes
- Frontend
- The supplied debugging exercise, because the actual `debugging/` starter files were not included in the uploaded assignment PDF.

## If I had another day

I would add durable SQLite/PostgreSQL storage, provider-specific idempotency keys if required, stronger request validation, structured logging/metrics, integration tests, graceful shutdown, and the exact supplied debugging exercise once its files are available.
