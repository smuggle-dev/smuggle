# smuggle — task runner. Run `make` (or `make help`) to list targets.
# Like npm scripts: `make build`, `make dev`, `make test`.

# Inject a version (git tag/sha) into the CLI, mirroring .goreleaser.yaml.
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BIN     := $(CURDIR)/bin
LDFLAGS := -s -w -X main.version=$(VERSION)

.DEFAULT_GOAL := help

## help: list available targets
.PHONY: help
help:
	@echo "smuggle targets (version: $(VERSION)):"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'

# ---- build ----------------------------------------------------------------

## build: build the smuggle CLI and tray into ./bin
.PHONY: build
build: build-cli build-tray

## build-cli: build just the smuggle CLI into ./bin/smuggle
.PHONY: build-cli
build-cli:
	go build -C apps/cli -ldflags "$(LDFLAGS)" -o "$(BIN)/smuggle" ./cmd/smuggle
	@echo "built $(BIN)/smuggle"

## build-tray: build the macOS tray app into ./bin/smuggle-tray (needs CGO)
.PHONY: build-tray
build-tray:
	CGO_ENABLED=1 go build -C apps/cli -ldflags "-s -w" -o "$(BIN)/smuggle-tray" ./cmd/smuggle-tray
	@echo "built $(BIN)/smuggle-tray"

## tray-windows: cross-compile the Windows tray (.exe, no console window)
.PHONY: tray-windows
tray-windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -C apps/cli -ldflags "-s -w -H=windowsgui" -o "$(BIN)/smuggle-tray.exe" ./cmd/smuggle-tray
	@echo "built $(BIN)/smuggle-tray.exe"

## app: bundle the macOS tray as ./bin/Smuggle.app (Spotlight-launchable)
.PHONY: app
app: build-tray
	bash scripts/macapp.sh "$(BIN)/smuggle-tray" "$(VERSION)" "$(BIN)/Smuggle.app"

## install: go install both the smuggle CLI and tray to GOPATH/bin
.PHONY: install
install: install-cli install-tray

## install-cli: go install just the smuggle CLI to GOPATH/bin (on your PATH)
.PHONY: install-cli
install-cli:
	go install -C apps/cli -ldflags "$(LDFLAGS)" ./cmd/smuggle
	@echo "installed smuggle to $$(go env GOPATH)/bin"

## install-tray: go install the macOS tray app to GOPATH/bin (needs CGO)
.PHONY: install-tray
install-tray:
	CGO_ENABLED=1 go install -C apps/cli -ldflags "-s -w" ./cmd/smuggle-tray
	@echo "installed smuggle-tray to $$(go env GOPATH)/bin"

# ---- test / quality -------------------------------------------------------

## test: run Go unit + integration tests
.PHONY: test
test:
	go test -C apps/cli ./...

## e2e: full end-to-end suite — starts a throwaway backend, then runs the
## API tests, the CLI recovery-key e2e, and the desktop app e2e (over CDP)
.PHONY: e2e
e2e:
	bash scripts/e2e-all.sh

## e2e-api: backend API tests only — needs a server running (see e2e-all.sh)
.PHONY: e2e-api
e2e-api:
	cd apps/web && E2E_REMOTE="$${E2E_REMOTE:-http://localhost:8787}" npx vitest run

## e2e-gui: desktop app e2e only — needs a backend running + `npm run build`
## in apps/gui. SMUGGLE_BIN/E2E_REMOTE/SERVER_DATA are honored.
.PHONY: e2e-gui
e2e-gui: build-cli
	cd apps/gui && SMUGGLE_BIN="$(CURDIR)/bin/smuggle" node scripts/e2e.mjs

## fmt: format all Go code
.PHONY: fmt
fmt:
	go fmt -C apps/cli ./...

## vet: run go vet
.PHONY: vet
vet:
	go vet -C apps/cli ./...

## tidy: tidy go.mod/go.sum
.PHONY: tidy
tidy:
	go mod tidy -C apps/cli

# ---- server (Next.js) -----------------------------------------------------

## deps: install server npm dependencies
.PHONY: deps
deps:
	cd apps/web && npm install

## dev: run the backend + website in dev mode (http://localhost:8787)
.PHONY: dev
dev:
	cd apps/web && npm run dev

## server-build: production build of the server
.PHONY: server-build
server-build:
	cd apps/web && npm run build

# ---- gui (Electron desktop app) --------------------------------------------

## gui-deps: install desktop app npm dependencies
.PHONY: gui-deps
gui-deps:
	cd apps/gui && npm install

## gui-dev: run the desktop app in dev mode (HMR via electron-vite)
.PHONY: gui-dev
gui-dev:
	cd apps/gui && npm run dev

## gui-build: production build of the desktop app (main/preload/renderer)
.PHONY: gui-build
gui-build:
	cd apps/gui && npm run build

## gui-typecheck: type-check the desktop app
.PHONY: gui-typecheck
gui-typecheck:
	cd apps/gui && npm run typecheck

## gui-package: build the CLI + package Smuggle.app (dmg + zip) into apps/gui/dist
## Unsigned unless a "Developer ID Application" identity is in the login
## keychain; unnotarized unless APPLE_ID/APPLE_APP_SPECIFIC_PASSWORD/
## APPLE_TEAM_ID are set — see apps/gui/electron-builder.yml.
.PHONY: gui-package
gui-package: build-cli
	cd apps/gui && npm run package

# ---- release --------------------------------------------------------------

## snapshot: local goreleaser build (no publish) into ./dist
.PHONY: snapshot
snapshot:
	goreleaser build --snapshot --clean

## release-check: validate .goreleaser.yaml
.PHONY: release-check
release-check:
	goreleaser check

# ---- housekeeping ---------------------------------------------------------

## clean: remove build artifacts (./bin, ./dist)
.PHONY: clean
clean:
	rm -rf "$(BIN)" dist
