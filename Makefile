# Intentionally minimal. All build/test logic lives in Go: `go run ./cmd/codriver-ci <command>`.
# This file exists only because people type `make`; it forwards and nothing else.
SHELL := /bin/bash
.PHONY: help verify build build-all smoke test gate clean
help verify build build-all smoke test gate clean:
	@go run ./cmd/codriver-ci make $@
