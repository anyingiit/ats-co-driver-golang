# P4 Go workspace entry points (see go/README.md).
SHELL := /bin/bash
VERSION ?= 1.0.4-dev
OUT ?= bin
.PHONY: help verify build build-all smoke test red wp gate clean
help:
	@echo "make verify     - cl-verify.sh (gofmt/vet/build/test-compile/deps) + embedded assets"
	@echo "make build      - host binary + build-manifest.json (scripts/build.sh)"
	@echo "make build-all  - host + linux/amd64 + darwin/arm64 + windows/amd64"
	@echo "make smoke      - scripts/smoke.sh (version/help/tools/server ready+/api/meta/SIGTERM)"
	@echo "make test       - go test ./... -count=1 (P4: green expected)"
	@echo "make red        - P3/W0 expected-red check"
	@echo "make wp W=W6    - run one WP's tests"
	@echo "make gate       - gate-p4.sh --report-only"
verify:
	bash tests/scripts/cl-verify.sh
	go run ./scripts/verify_assets.go
build:
	bash scripts/build.sh --targets host --out $(OUT) --version $(VERSION)
build-all:
	bash scripts/build.sh --targets all --out $(OUT) --version $(VERSION)
smoke: build
	bash scripts/smoke.sh --bin $(OUT)/ats-co-driver
test:
	go test ./... -count=1
red: verify
	bash tests/scripts/cl-wp.sh W6 --expect-red
wp:
	bash tests/scripts/cl-wp.sh $(W)
gate:
	bash tests/scripts/gate-p4.sh --report-only
clean:
	rm -rf $(OUT)
