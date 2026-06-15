# Web Console Architecture

The console lives in `web/` and uses Next.js, strict TypeScript, and Tailwind CSS
v4. `next build` exports static assets under `web/out`. An UI-enabled Go build
copies those assets to `internal/webui/dist` and compiles with the `ui` build tag.

The Go embed directive uses `all:dist`. This is required because standard Go
directory embedding excludes names beginning with `_`, while Next.js stores its
CSS and JavaScript below `_next/static`.

Production does not run Node.js. The Go daemon serves:

```text
/admin/*          Embedded console
/v1/*             REST and worker APIs
/healthz          Liveness
/readyz           Readiness
/metrics          Prometheus metrics
```

`QLYTT_UI_ENABLED` controls whether `/admin` is registered at runtime. A core
binary compiled without the `ui` build tag contains no console assets.

## Design system

The console derives its dark theme from `referenec-globals.css`:

- Background: `#09090b`
- Layered surfaces: `#111114`, `#18181b`, `#1f1f23`, `#27272a`
- Primary violet: `#a78bfa`
- Foreground: `#f4f4f5`
- Secondary text: `#a1a1aa`
- Success, warning, and danger: `#4ade80`, `#fbbf24`, `#f87171`

Semantic tokens are defined in `web/src/app/globals.css`. Pages must use those
tokens and shared components instead of introducing isolated colors.
