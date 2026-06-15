CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    applied_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS jobs (
    id TEXT PRIMARY KEY,
    queue TEXT NOT NULL,
    name TEXT NOT NULL,
    payload BLOB NOT NULL,
    result BLOB,
    state TEXT NOT NULL CHECK (state IN ('queued','scheduled','running','succeeded','failed','cancelled','dead')),
    priority INTEGER NOT NULL DEFAULT 50 CHECK (priority BETWEEN 0 AND 100),
    max_retries INTEGER NOT NULL DEFAULT 3 CHECK (max_retries >= 0),
    attempt INTEGER NOT NULL DEFAULT 0 CHECK (attempt >= 0),
    run_at INTEGER NOT NULL,
    timeout_ms INTEGER NOT NULL,
    idempotency_key TEXT,
    lease_token TEXT,
    lease_expires_at INTEGER,
    worker_id TEXT,
    last_error TEXT,
    cancellation_requested INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    started_at INTEGER,
    completed_at INTEGER,
    cancelled_at INTEGER
);

CREATE UNIQUE INDEX IF NOT EXISTS jobs_queue_idempotency_key
    ON jobs(queue, idempotency_key)
    WHERE idempotency_key IS NOT NULL;

CREATE INDEX IF NOT EXISTS jobs_dispatch
    ON jobs(queue, state, priority DESC, run_at, created_at);

CREATE INDEX IF NOT EXISTS jobs_lease_expiry
    ON jobs(state, lease_expires_at)
    WHERE state = 'running';

CREATE INDEX IF NOT EXISTS jobs_retention
    ON jobs(state, completed_at);

CREATE TABLE IF NOT EXISTS worker_messages (
    message_id TEXT PRIMARY KEY,
    worker_id TEXT NOT NULL,
    received_at INTEGER NOT NULL
);

INSERT OR IGNORE INTO schema_migrations(version, applied_at)
VALUES (1, unixepoch('subsec') * 1000);
