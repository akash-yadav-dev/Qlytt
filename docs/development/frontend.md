# Frontend Development

Requirements: Node.js 20.9 or newer and a running Qlytt Go server.

```bash
npm --prefix web install
npm --prefix web run dev
```

The development server proxies `/v1/*` to `http://127.0.0.1:8787`. Override it
with `QLYTT_DEV_API_URL`. The production UI base path is `/admin`.

Quality checks:

```bash
npm --prefix web run typecheck
npm --prefix web run lint
npm --prefix web run test
npm --prefix web run build
```

UI text belongs in `web/src/messages/en.json`. Components should not own copied
labels when a catalog key already exists. Job, queue, worker, and system content
must come from APIs; do not add mock production records.
