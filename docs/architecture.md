# Architecture

Qlytt is a single-node job server. The daemon owns all writes to a SQLite
database stored on local disk. Applications enqueue work through REST and
worker processes consume jobs over one WebSocket connection per process.

## Delivery guarantee

Delivery is at least once. Claiming a job increments its attempt and creates a
random lease token. Completion and failure events are accepted only when the
job ID, attempt, and lease token match the current database row. An expired
lease is scheduled for retry or moved to `dead` after its retry budget is
exhausted.

Workers renew all active leases in a single protocol message. The server writes
the batch in one transaction, avoiding one heartbeat per job while still
supporting jobs longer than the initial lease.

## State model

Persisted states are `queued`, `scheduled`, `running`, `succeeded`, `failed`,
`cancelled`, and `dead`. The API presents a scheduled first attempt as
`delayed`, and a scheduled later attempt as `retrying`.

Cancellation of queued or scheduled jobs is immediate. Running cancellation is
cooperative: the server asks the worker to abort and records a cancellation
request. The worker may finish before it observes that request.

## SQLite constraints

Qlytt enables WAL mode and a busy timeout. The database must be on local disk,
must not be shared over NFS/SMB, and must not be opened by multiple Qlytt
servers. PostgreSQL and multi-manager coordination require a separate design.
