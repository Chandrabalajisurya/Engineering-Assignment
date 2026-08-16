# AI_USAGE

- Tool used: ChatGPT.
- Rough usage: interpreted the assignment, proposed the service structure, generated the initial Go implementation and documentation, and reviewed edge cases.
- AI suggestion I changed/rejected: I chose in-memory storage instead of introducing SQLite because the assignment explicitly allows in-memory persistence and the stated traffic is only a few thousand events/day. This keeps the submission dependency-free and easier to explain.
- One thing AI helped me understand: provider retries make idempotency a core requirement, so `event_id` should be checked atomically with insertion.
- Generated code that needed human verification: the HTTP behavior, validation rules, concurrency protection, and tests should be run with `go test ./...` and `go test -race ./...` before submission.
