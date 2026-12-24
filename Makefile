# SPDX-License-Identifier: Apache-2.0
# Copyright (C) 2026 The go-hamapping Authors.

# go-hamapping — make targets. `make help` lists them.
GO ?= go
# The pins of the four tools the pipeline installs: this Makefile is their
# one source, and CI installs them with `make setup`.
GOFUMPT_VERSION       ?= v0.12.0
GOLANGCI_LINT_VERSION ?= v2.15.0
GOVULNCHECK_VERSION   ?= v1.10.0
GOLICENSES_VERSION    ?= v1.6.0

.DEFAULT_GOAL := help

help: ## show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-14s %s\n", $$1, $$2}'

setup: ## install the pinned gofumpt, golangci-lint, govulncheck and go-licenses
	$(GO) install mvdan.cc/gofumpt@$(GOFUMPT_VERSION)
	$(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	$(GO) install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	$(GO) install github.com/google/go-licenses@$(GOLICENSES_VERSION)

build: ## go build ./...
	CGO_ENABLED=0 $(GO) build ./...

vet: ## go vet ./...
	$(GO) vet ./...

test: ## go test -count=1 ./...
	CGO_ENABLED=0 $(GO) test -count=1 ./...

race: ## go test -race (needs CGO_ENABLED=1)
	CGO_ENABLED=1 $(GO) test -race -count=1 ./...

# A 32-bit build: int is 32 bits there, so a constant or a conversion that
# only fits 64 bits shows here. No race detector, no CGo.
test-386: ## go test with GOARCH=386
	CGO_ENABLED=0 GOARCH=386 $(GO) test -count=1 -timeout=300s ./...

fmt: ## gofumpt -w .
	gofumpt -w .

fmt-check: ## fail when a file is not gofumpt-clean
	@diff=$$(gofumpt -l .); if [ -n "$$diff" ]; then echo "gofumpt would rewrite:"; echo "$$diff"; exit 1; fi

lint: fmt-check ## gofumpt check + golangci-lint + go mod tidy -diff + go mod verify
	golangci-lint config verify
	golangci-lint run --timeout=5m ./...
	$(GO) mod tidy -diff
	$(GO) mod verify

# The main configuration excludes generated files leniently
# (exclusions.generated: lax); this run is SA1019 alone with that exclusion
# off, so a deprecated identifier in rows_gen.go or a test fails too.
deprecated-check: ## fail on a deprecated identifier, generated code and tests included (SA1019)
	golangci-lint config verify --config .golangci-deprecated.yaml
	golangci-lint run --config .golangci-deprecated.yaml --timeout=5m ./...

tidy-check: ## verify go.mod/go.sum are tidy and the module checksums verify
	$(GO) mod tidy -diff
	$(GO) mod verify

vuln: ## govulncheck ./...
	govulncheck ./...

# GOROOT explicit: go-licenses tells the standard library by its GOROOT,
# and a toolchain installed elsewhere than go-licenses was built for leaves
# every std package "without module info". An allow-list, not a deny-list:
# a licence go-licenses cannot classify fails too. modernc.org/mathutil's
# LICENSE (BSD-3-Clause, in go-fabric's graph) is not classified by its
# wording, so it is ignored by name; read it again when its version moves.
licenses: ## fail on a dependency licence other than Apache-2.0, MIT, BSD-2-Clause or BSD-3-Clause (go-licenses)
	GOROOT=$$($(GO) env GOROOT) go-licenses check ./... \
	  --allowed_licenses=Apache-2.0,MIT,BSD-2-Clause,BSD-3-Clause --ignore modernc.org/mathutil

# Every citation of go-fabric, go-ha-catalog and go-hamqtt names go.mod's
# version, and its file and lines exist there (module cache); every citation of
# home-assistant/core, matter.js, home-assistant-matter-hub and connectedhomeip
# names the one pin (the forms it reads are in script/cite's doc).
cite: ## fail on a citation that does not hold at go.mod's version or names another pin
	$(GO) run ./script/cite

# The four exported references, read locally: CORE is the directory that
# holds a core 2026.12.2 export's homeassistant/, MATTERJS, HUB and CHIP
# are git clones, read at the pin with git show. Not in CI.
cite-check: ## file and range of every citation at the pins: make cite-check CORE=… MATTERJS=… HUB=… CHIP=…
	$(GO) run ./script/cite -core "$(CORE)" -matterjs "$(MATTERJS)" -hub "$(HUB)" -chip "$(CHIP)"

generate: ## regenerate rows_gen.go and the row table of docs/rows.md from rows/*.yaml
	$(GO) run ./internal/gen/cmd

cover: ## coverage profile of every package, as the floors count it
	CGO_ENABLED=0 $(GO) test -count=1 -timeout 300s -coverpkg=./... -coverprofile=coverage.out ./...

cover-check: cover ## fail when a package is below its floor (script/coverfloor/floors.txt)
	$(GO) run ./script/coverfloor coverage.out

# FUZZTIME is a duration (10s) or an execution count (20000x, as CI sets
# it); FUZZPROCS bounds the workers of one target. A package that does not
# compile fails the target, and so does a tree without any target.
FUZZTIME ?= 10s
FUZZPROCS ?= 2
fuzz-smoke: ## every Fuzz target of every package, $(FUZZTIME) each
	@set -e; total=0; \
	for pkg in $$($(GO) list ./...); do \
	  listed=$$($(GO) test -list '^Fuzz' "$$pkg"); \
	  for t in $$(printf '%s\n' "$$listed" | grep '^Fuzz' || true); do \
	    echo "== $$pkg $$t ($(FUZZTIME))"; \
	    GOMAXPROCS=$(FUZZPROCS) $(GO) test -run '^$$' -fuzz "^$$t\$$" -fuzztime $(FUZZTIME) -parallel $(FUZZPROCS) "$$pkg"; \
	    total=$$((total + 1)); \
	  done; \
	done; \
	if [ "$$total" -eq 0 ]; then echo "fuzz-smoke: no Fuzz targets found"; exit 1; fi; \
	echo "fuzz-smoke: $$total targets ok"

.PHONY: spectext-check
spectext-check: ## compare the tracked text with the Matter specification's, whose text files MATTER_SPEC_TEXT names
	@test -n "$$MATTER_SPEC_TEXT" || { echo "spectext-check: MATTER_SPEC_TEXT names no directory with the text of the specification: not compared"; exit 2; }
	$(GO) test -count=1 -v -run TestSpecificationText ./script/headercheck

ci: build vet test lint deprecated-check cite ## everything the pipeline's main jobs run

.PHONY: help setup build vet test race test-386 cite cite-check fmt fmt-check lint deprecated-check tidy-check vuln licenses generate cover cover-check fuzz-smoke ci
