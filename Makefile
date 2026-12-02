# P4 Go workspace entry points (see go/README.md).
SHELL := /bin/bash
.PHONY: help verify build test red wp gate
help:
	@echo "make verify  - cl-verify.sh (gofmt/vet/build/test-compile/deps)"
	@echo "make build   - go build ./..."
	@echo "make test    - go test ./... -count=1 (P4: green expected)"
	@echo "make red     - P3/W0 expected-red check (cl-verify + cl-wp --expect-red)"
	@echo "make wp W=W6 - run one WP's tests (cl-wp.sh) "
	@echo "make gate    - gate-p4.sh --report-only"
verify:
	bash tests/scripts/cl-verify.sh
build:
	go build ./...
test:
	go test ./... -count=1
red: verify
	bash tests/scripts/cl-wp.sh W6 --expect-red
wp:
	bash tests/scripts/cl-wp.sh $(W)
gate:
	bash tests/scripts/gate-p4.sh --report-only
