# Qlytt

Qlytt is a small, self-hosted background job server with embedded SQLite
persistence. It is designed for applications that need delayed jobs, retries,
priorities, cancellation, and crash recovery without operating Redis.

Qlytt provides **at-least-once delivery**. Job handlers must be idempotent.

## Quick start

```bash
docker run --rm -p 8787:8787 \
  -e QLYTT_DEV=true \
  -v qlytt-data:/var/lib/qlytt \
  ghcr.io/qlytt/qlytt:latest
```

Production deployments must set `QLYTT_TOKEN` and should terminate TLS at a
reverse proxy.

Enable the optional embedded console with `QLYTT_UI_ENABLED=true`, then open
`/admin/setup` and use the one-time setup token printed in server logs. Build
the Docker `core` target when the console should be excluded entirely.

When enabling the console, set `QLYTT_PUBLIC_URL` to the browser-facing URL.
Non-local deployments must use HTTPS. Each installation stores its owner and
session records locally; Qlytt does not operate a central account service.

```bash
curl -X POST http://localhost:8787/v1/jobs \
  -H 'Content-Type: application/json' \
  -d '{"name":"scan-site","payload":{"url":"https://example.com"}}'
```

See [docs/architecture.md](docs/architecture.md) and the
[TypeScript example](examples/typescript/index.ts).

For complete backend, console, authentication, and container checks, follow the
[validation guide](docs/VALIDATION.md).

## Scope

The first release intentionally supports one Qlytt server, one trusted project,
multiple named queues, and SQLite on local disk. PostgreSQL, clustering,
multi-tenancy, DAG workflows, and exactly-once execution are not V1 features.

## License

Apache-2.0. See [LICENSE](LICENSE).
