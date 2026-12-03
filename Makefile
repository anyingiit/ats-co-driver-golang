# Build/test entry points. The heavy lifting lives in tests/scripts/ and scripts/.
# NOTE: a Go re-implementation (cmd/codriver-ci) is in progress and will replace these calls;
# until it lands this file must keep working on its own.
SHELL := /bin/bash
VERSION ?= 1.0.4-dev
OUT ?= bin
GO ?= go
.PHONY: help verify build build-all smoke test gate clean
help:
	@echo "make verify     - gofmt/vet/build/test-compile + embedded assets integrity"
	@echo "make build      - host binary + build-manifest.json"
	@echo "make build-all  - host + linux/amd64 + darwin/arm64 + windows/amd64"
	@echo "make smoke      - version/help/tools/server ready+/api/meta/SIGTERM"
	@echo "make test       - go test ./... -count=1"
	@echo "make gate       - phase-6 gate (report mode)"
	@echo "make clean      - remove build output"
verify:
	$(GO) run ./scripts/verify_assets.go
build:
	bash scripts/build.sh --targets host --out $(OUT) --version $(VERSION)
build-all:
	bash scripts/build.sh --targets all --out $(OUT) --version $(VERSION)
smoke: build
	bash scripts/smoke.sh --bin $(OUT)/ats-co-driver
test:
	$(GO) test ./... -count=1
gate:
	bash tests/scripts/gate-p6.sh --report-only
clean:
	rm -rf $(OUT)
