.PHONY: build build-ui test race lint sdk-build web-install web-build web-embed web-check docker

build:
	go build -o bin/qlytt ./cmd/qlytt

build-ui: web-embed
	go build -tags ui -o bin/qlytt ./cmd/qlytt

test:
	go test ./api/... ./cmd/... ./internal/... ./tests/...

race:
	CGO_ENABLED=1 go test -race ./api/... ./cmd/... ./internal/... ./tests/...

lint:
	go vet ./api/... ./cmd/... ./internal/... ./tests/...

sdk-build:
	npm --prefix sdk/typescript install
	npm --prefix sdk/typescript run build

web-install:
	npm --prefix web install

web-build:
	npm --prefix web run build

web-embed: web-build
	rm -rf internal/webui/dist
	mkdir -p internal/webui/dist
	cp -R web/out/. internal/webui/dist/

web-check:
	npm --prefix web run typecheck
	npm --prefix web run lint
	npm --prefix web run test

docker:
	docker build -t qlytt:dev .
