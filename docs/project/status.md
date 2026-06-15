# Project Status

## Completed

- SQLite queue core, retries, leases, cancellation, and retention.
- REST and WebSocket worker interfaces.
- TypeScript SDK and CLI foundation.
- Optional Next.js/Tailwind v4 web console.
- Local owner setup, password hashing, sessions, CSRF checks, and login rate
  limiting.
- Jobs, queues, workers, settings, login, and setup screens using API data.
- UI and core Docker build targets.

## Pending Verification

- Generate and commit `go.sum`, `web/package-lock.json`, and SDK lockfiles.
- Run Go formatting, compilation, race tests, and migrations.
- Run frontend typechecking, linting, tests, static export, and accessibility
  review.
- Review the complete npm audit dependency paths; the initial install reported
  two moderate and five high advisories without enough package detail to choose
  safe upgrades.
- Run the complete setup/login/job flow against the embedded Docker image.

## Deferred

- Persisted job attempt and operational event history.
- Dashboard time-series aggregation and Server-Sent Events.
- Password-change and CLI password-recovery commands.
- PostgreSQL, multiple managers, hosted Qlytt Cloud, and workflow DAGs.
