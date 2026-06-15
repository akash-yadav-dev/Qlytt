# Docker Deployment

The default Docker target includes the console but leaves it disabled until the
operator opts in:

```bash
docker build --target ui -t qlytt:ui .
docker run --rm -p 8787:8787 \
  -e QLYTT_UI_ENABLED=true \
  -e QLYTT_PUBLIC_URL=http://localhost:8787 \
  -e QLYTT_TOKEN=replace-with-a-long-random-token \
  -v qlytt-data:/var/lib/qlytt \
  qlytt:ui
```

Open `http://localhost:8787/admin/setup` and use the one-time token printed in
the container logs.

Build the backend-only image with:

```bash
docker build --target core -t qlytt:core .
```

For public domains, terminate TLS at Caddy, Nginx, Traefik, or the hosting
platform and set `QLYTT_PUBLIC_URL=https://queue.example.com`. Qlytt does not
manage DNS or certificates.
