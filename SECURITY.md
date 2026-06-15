# Security Policy

Until a private reporting address is published, report vulnerabilities through
GitHub private vulnerability reporting. Do not include active credentials,
private job payloads, or database files in a public issue.

Qlytt should be placed behind TLS in production. Set `QLYTT_TOKEN`, keep the
SQLite volume private, and do not expose `/metrics` publicly without protection
at the reverse proxy.
