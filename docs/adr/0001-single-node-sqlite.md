# ADR 0001: SQLite-first single-node architecture

Status: Accepted

Qlytt V1 uses one daemon and one local SQLite database in WAL mode. This keeps
idle resource usage and deployment complexity low. Multi-manager operation is
explicitly unsupported because it would require distributed claiming, routing,
and leadership semantics that are outside the first release.
