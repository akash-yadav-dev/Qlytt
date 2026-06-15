# Qlytt Validation Guide

This checklist validates source quality, the backend-only build, the embedded
console, authentication, dynamic job data, security boundaries, and container
packaging.

## 1. Prepare dependencies

```bash
go mod tidy
npm --prefix sdk/typescript install
npm --prefix web install
```

Confirm that `go.sum`, `sdk/typescript/package-lock.json`, and
`web/package-lock.json` are generated and reviewed before committing.

Review dependency advisories without applying forced upgrades:

```bash
npm --prefix sdk/typescript audit
npm --prefix web audit --omit=dev
npm --prefix web audit
```

`audit --omit=dev` determines whether the exported production application has a
known vulnerable dependency. The full audit also reports build, lint, and test
tools. Record the advisory package and dependency path before upgrading; do not
use `npm audit fix --force` blindly because it may cross framework major
versions.

## 2. Static checks

```bash
gofmt -w cmd internal api tests
go vet ./api/... ./cmd/... ./internal/... ./tests/...
go test ./api/... ./cmd/... ./internal/... ./tests/...
go test -tags ui ./internal/webui
npm --prefix sdk/typescript run typecheck
npm --prefix sdk/typescript run build
npm --prefix web run typecheck
npm --prefix web run lint
npm --prefix web run test
npm --prefix web run build
```

Run the race detector separately on a machine with CGO and a supported C
compiler:

```bash
CGO_ENABLED=1 go test -race ./api/... ./cmd/... ./internal/... ./tests/...
```

On Windows PowerShell use `$env:CGO_ENABLED=1` before the command. If `GOPATH`
and `GOROOT` point to the same directory, correct the Go installation first;
that warning is an environment configuration issue rather than a Qlytt failure.

Expected result: every command exits successfully and `web/out/admin` is not
required; Next.js emits route files in `web/out` whose URLs use `/admin`.

## 3. Validate the backend-only build

```bash
docker build --target core -t qlytt:core .
docker run --rm -p 8787:8787 \
  -e QLYTT_DEV=true \
  -e QLYTT_UI_ENABLED=true \
  -e QLYTT_PUBLIC_URL=http://localhost:8787 \
  qlytt:core
```

Verify:

- `GET /healthz` returns `200`.
- `GET /readyz` returns `200`.
- `GET /admin/` returns `404`, proving the console is absent from the core
  binary even when the runtime flag is enabled.

## 4. Validate the UI-enabled build

For a native Windows binary, build the frontend and embedded Go executable in
one operation:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/build-ui.ps1
```

Stop any previously running Qlytt process before launching `bin/qlytt.exe`.
Static assets are embedded at Go compilation time, so rebuilding Next.js alone
does not update an existing executable.

For Docker:

```bash
docker rm -f qlytt-ui 2>/dev/null || true
docker build --no-cache --target ui -t qlytt:ui .
docker run --name qlytt-ui --rm -p 8787:8787 \
  -e QLYTT_UI_ENABLED=true \
  -e QLYTT_PUBLIC_URL=http://localhost:8787 \
  -e QLYTT_TOKEN=development-sdk-token-change-me \
  -v qlytt-validation:/var/lib/qlytt \
  qlytt:ui
```

The Docker build normalizes `web/out` into `internal/webui/dist/admin` before
compiling Go. The Go router strips `/admin/`, so a browser request for
`/admin/_next/static/...` maps directly to the embedded
`dist/admin/_next/static/...` file. The Go embed directive must retain its
`all:dist` prefix; without it, Go silently excludes the `_next` directory.

Read the one-time setup token:

```bash
docker logs qlytt-ui
```

Open `http://localhost:8787/admin/setup`, create the owner, and confirm that
refreshing the browser keeps the session while browser storage contains no
session credential.

Before opening the browser, inspect the setup HTML and one referenced CSS and
JavaScript asset. Use commands matching the active shell.

PowerShell:

```powershell
$html = (Invoke-WebRequest http://localhost:8787/admin/setup/).Content
$css = [regex]::Match($html, 'href="([^"]+\.css)"').Groups[1].Value
$js = [regex]::Match($html, 'src="([^"]+\.js)"').Groups[1].Value
Invoke-WebRequest ("http://localhost:8787" + $css) | Select-Object StatusCode, Headers
Invoke-WebRequest ("http://localhost:8787" + $js) | Select-Object StatusCode, Headers
```

Git Bash, WSL, or Linux:

```bash
html="$(curl -fsS http://localhost:8787/admin/setup/)"
css="$(printf '%s' "$html" | grep -oE 'href="[^"]+\.css"' | head -n1 | cut -d'"' -f2)"
js="$(printf '%s' "$html" | grep -oE 'src="[^"]+\.js"' | head -n1 | cut -d'"' -f2)"

printf 'CSS asset: %s\n' "$css"
curl -fsSI "http://localhost:8787$css"

printf 'JavaScript asset: %s\n' "$js"
curl -fsSI "http://localhost:8787$js"
```

Expected results:

- Both assets return HTTP `200`.
- CSS uses `Content-Type: text/css`.
- JavaScript uses `Content-Type: text/javascript` or an equivalent JavaScript
  MIME type.
- Asset URLs remain below `/admin/_next/static/`.

## 5. Validate real job data

Create a job with the bearer credential:

```bash
curl -X POST http://localhost:8787/v1/jobs \
  -H "Authorization: Bearer development-sdk-token-change-me" \
  -H "Content-Type: application/json" \
  -d '{"name":"validation-job","queue":"validation","payload":{"source":"manual-check"},"retries":2}'
```

Verify in the console:

- Overview counts change without hard-coded records.
- The job appears in Jobs and Queues.
- Search finds its name, queue, and ID.
- Inspect shows its payload and persisted timestamps.
- Cancel updates its state.
- Retry is enabled only for a terminal retryable state.

## 6. Validate authentication and CSRF

- A private window is redirected to `/admin/login`.
- An incorrect password returns a generic error.
- Repeated failed logins eventually return HTTP `429`.
- Removing `qlytt_csrf` or sending a wrong `X-CSRF-Token` causes mutations to
  return HTTP `403`.
- Session cookies are `HttpOnly` and `SameSite=Strict`.
- With an HTTPS `QLYTT_PUBLIC_URL`, session cookies include `Secure`.
- A second attempt to use the setup token fails.

## 7. Validate UI disabling

Restart the UI image with `QLYTT_UI_ENABLED=false`.

- `/admin/` returns `404`.
- REST, workers, health, readiness, and metrics continue functioning.
- No Node.js process exists in the running container.

## 8. Browser quality checks

- Test widths at 360, 768, 1024, and 1440 pixels.
- Navigate every interactive control using only the keyboard.
- Confirm visible focus states and reduced-motion behavior.
- Confirm payload and error content cannot inject HTML.
- Check loading, empty, API error, unauthorized, and disconnected states.
- Run an accessibility audit and resolve serious or critical findings.

## 9. Resource check

Record idle and loaded RSS for both `qlytt:core` and `qlytt:ui`. The UI should
not materially change server memory after static assets are served, because no
Node.js runtime is included.
