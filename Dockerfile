# syntax=docker/dockerfile:1.7
FROM node:22-alpine AS web-build
WORKDIR /src/web
COPY web/package.json ./
RUN npm install
COPY web/ ./
RUN npm run build

FROM alpine:3.21 AS web-normalize
WORKDIR /out
COPY --from=web-build /src/web/out/ ./
# Next emits HTML at the export root while those documents reference the
# configured /admin base path. Normalize the embedded tree so /admin/* maps
# directly to the requested URL path, including /admin/_next/static/*.
RUN mkdir -p /normalized/admin \
    && cp -R /out/. /normalized/admin/ \
    && test -f /normalized/admin/setup/index.html \
    && test -n "$(find /normalized/admin/_next/static -type f -name '*.css' -print -quit)" \
    && test -n "$(find /normalized/admin/_next/static -type f -name '*.js' -print -quit)"

FROM golang:1.22-alpine AS go-base
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown

FROM go-base AS server-core
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildDate=${BUILD_DATE}" \
    -o /out/qlytt ./cmd/qlytt

FROM go-base AS server-ui
COPY --from=web-normalize /normalized/ /src/internal/webui/dist/
RUN CGO_ENABLED=0 go build -tags ui -trimpath \
    -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildDate=${BUILD_DATE}" \
    -o /out/qlytt ./cmd/qlytt

FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 qlytt \
    && adduser -S -D -H -u 10001 -G qlytt qlytt \
    && mkdir -p /var/lib/qlytt \
    && chown -R qlytt:qlytt /var/lib/qlytt
USER 10001:10001
VOLUME ["/var/lib/qlytt"]
EXPOSE 8787
ENV QLYTT_ADDR=0.0.0.0:8787 \
    QLYTT_DATABASE=/var/lib/qlytt/qlytt.db \
    QLYTT_UI_ENABLED=false
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:8787/readyz || exit 1
ENTRYPOINT ["qlytt"]
CMD ["serve"]

FROM runtime AS core
COPY --from=server-core /out/qlytt /usr/local/bin/qlytt

FROM runtime AS ui
COPY --from=server-ui /out/qlytt /usr/local/bin/qlytt
