# ADR 0002: At-least-once job delivery

Status: Accepted

Qlytt chooses at-least-once delivery with fenced leases. Exactly-once execution
cannot be guaranteed across arbitrary external side effects. SDKs and
documentation therefore require idempotent handlers and expose attempt data to
support deduplication.
