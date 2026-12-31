.PHONY: verify verify-static verify-template check ci ci-legacy fmt lint lint-version-check test test-wasm race cross snapshot tidy corrections-base bump

GOCMD ?= go

# The kit builds without CGO everywhere: MyGo loads GTK, OpenGL and the
# platform's libraries at run time with purego.
CGO_ENABLED = 0

# The Go modules that every gate below runs in: the MyGo kit at the root.
MODULES := .

# Pinned golangci-lint release, read from mise.toml:
# `mise install` provisions it locally and CI installs it with
# jdx/mise-action, verified against mise.lock. Compared with `golangci-lint
# version --short`, which prints the bare "MAJOR.MINOR.PATCH".
GOLANGCI_LINT_VERSION := $(strip $(shell sed -n 's/^golangci-lint = "\(.*\)"/\1/p' mise.toml))
# The Go release from go.mod's go line, the only Go pin. golangci-lint must be
# built with a Go of at least this language version (MAJOR.MINOR).
GO_VERSION := $(strip $(shell sed -n 's/^go \(.*\)/\1/p' go.mod))
GO_LANGUAGE := $(shell echo "$(GO_VERSION)" | cut -d. -f1,2)
# The major version of the Node on PATH (mise.toml pins it): the template gate
# and the js/wasm tests run on it.
NODE_MAJOR := $(shell node -p "process.versions.node.split('.')[0]" 2>/dev/null)

# The GOOS/GOARCH pairs the kit builds for. internal/repocheck's
# TestKitCrossCompiles and the cross-build matrix of
# .github/workflows/ci.yml list the same pairs
# (TestCrossTargetsAreListedEverywhere).
CROSS_TARGETS ?= linux/amd64 linux/arm64 js/wasm

# Where make snapshot writes the examples' PNGs.
SNAPSHOT_DIR ?= build/snapshots

# The tests need no display: MyGo's Tester draws on the CPU with Pango and
# cairo. Unsetting DISPLAY and WAYLAND_DISPLAY proves it on a desktop too.
HEADLESS = env -u DISPLAY -u WAYLAND_DISPLAY

fmt:
	gofmt -s -w .

tidy:
	@for module in $(MODULES); do \
		echo "==> tidy: $$module"; \
		(cd $$module && $(GOCMD) mod tidy) || exit 1; \
	done

test:
	@for module in $(MODULES); do \
		echo "==> test: $$module"; \
		(cd $$module && $(HEADLESS) CGO_ENABLED=$(CGO_ENABLED) $(GOCMD) test ./...) || exit 1; \
	done

# The tests again as js/wasm under Node: the only off-Linux platform this
# host can run, so the _other.go fallbacks run too.
test-wasm:
	@if ! command -v node >/dev/null 2>&1; then echo "FAIL: test-wasm requires Node.js (run: mise install)"; exit 1; fi
	@for module in $(MODULES); do \
		echo "==> test-wasm: $$module"; \
		(cd $$module && GOOS=js GOARCH=wasm CGO_ENABLED=0 $(GOCMD) test -exec="$$($(GOCMD) env GOROOT)/lib/wasm/go_js_wasm_exec" ./...) || exit 1; \
	done

# The race detector needs CGO and a C compiler.
race:
	@for module in $(MODULES); do \
		echo "==> race: $$module"; \
		(cd $$module && $(HEADLESS) CGO_ENABLED=1 $(GOCMD) test -race -short ./...) || exit 1; \
	done

# Build and vet every package of every module, tests included, for each
# target. The build writes nothing.
cross:
	@for target in $(CROSS_TARGETS); do \
		goos=$${target%/*}; goarch=$${target#*/}; \
		for module in $(MODULES); do \
			echo "==> cross: $$goos/$$goarch $$module"; \
			(cd $$module && GOOS=$$goos GOARCH=$$goarch CGO_ENABLED=0 $(GOCMD) build -o /dev/null ./...) || exit 1; \
			(cd $$module && GOOS=$$goos GOARCH=$$goarch CGO_ENABLED=0 $(GOCMD) vet ./...) || exit 1; \
		done; \
	done

# Write the examples' frames, light and dark, as PNGs. Copy
# $(SNAPSHOT_DIR)/commandcenter.png to docs/images/ to refresh the docs'
# picture.
snapshot:
	@mkdir -p $(SNAPSHOT_DIR)
	$(HEADLESS) FROSTUI_SNAPSHOT_DIR=$(abspath $(SNAPSHOT_DIR)) CGO_ENABLED=$(CGO_ENABLED) $(GOCMD) test -count=1 -run 'Snapshot$$' -v ./examples/...

# Lint (fails when the mise.toml pin is missing or the installed release
# differs), as the host and as each other system the kit builds for, so the
# platform files (_linux.go, _other.go) are linted too
lint:
	$(MAKE) --no-print-directory lint-version-check
	@for module in $(MODULES); do \
		for target in host js/wasm; do \
			echo "==> lint: $$module $$target"; \
			(cd $$module && \
				if [ "$$target" != host ]; then export GOOS=$${target%/*} GOARCH=$${target#*/}; fi && \
				CGO_ENABLED=$(CGO_ENABLED) golangci-lint run) || exit 1; \
		done; \
	done

# Fail unless the installed golangci-lint is the mise.toml pin and was built
# with a Go no older than go.mod's go line
lint-version-check:
	@test -n "$(GOLANGCI_LINT_VERSION)" || { echo "mise.toml pins no golangci-lint"; exit 1; }
	@installed="$$(golangci-lint version --short 2>/dev/null)" || { \
		echo "golangci-lint $(GOLANGCI_LINT_VERSION) is required (not installed; run: mise install)"; exit 1; }; \
	if [ "$$installed" != "$(GOLANGCI_LINT_VERSION)" ]; then \
		echo "expected golangci-lint $(GOLANGCI_LINT_VERSION), found $$installed (run: mise install)"; \
		exit 1; \
	fi; \
	built="$$(golangci-lint version 2>/dev/null | sed -n 's/.*built with go\([0-9]*\.[0-9]*\).*/\1/p')"; \
	if [ -n "$$built" ] && [ "$$(printf '%s\n%s\n' "$(GO_LANGUAGE)" "$$built" | sort -V | head -1)" != "$(GO_LANGUAGE)" ]; then \
		echo "golangci-lint $(GOLANGCI_LINT_VERSION) was built with go$$built, older than go.mod's go$(GO_LANGUAGE): bump golangci-lint first"; \
		exit 1; \
	fi

# Check the agent surfaces, docs index, risk paths, corrections and vendored
# copies (needs Node.js 22 or later, from mise.toml)
verify-template:
	@if ! command -v node >/dev/null 2>&1; then echo "FAIL: make verify requires Node.js 22 or later and make; run: mise install"; exit 1; fi
	@if [ "$(NODE_MAJOR)" = "" ] || [ "$(NODE_MAJOR)" -lt 22 ]; then echo "FAIL: make verify requires Node.js 22 or later and make (found: $$(node --version 2>/dev/null || echo missing)); run: mise install"; exit 1; fi
	node scripts/check-template.mjs
	node --test test/*.test.mjs

# The non-mutating static checks: tidy diff, vet, gofmt, the pinned lint and
# the template gate
verify-static:
	@for module in $(MODULES); do \
		echo "==> verify: go.mod is tidy ($$module)"; \
		(cd $$module && $(GOCMD) mod tidy -diff) || exit 1; \
		echo "==> verify: go vet ($$module)"; \
		(cd $$module && CGO_ENABLED=$(CGO_ENABLED) $(GOCMD) vet ./...) || exit 1; \
	done
	@echo "==> verify: gofmt"
	test -z "$$(gofmt -s -l .)"
	@echo "==> verify: lint"
	$(MAKE) --no-print-directory lint
	@echo "==> verify: template, docs index, risk paths, corrections, vendored copies"
	$(MAKE) --no-print-directory verify-template

# The credential-free gate that leaves git status unchanged: verify-static,
# then every test (the import, API and cross-build guards included)
verify: verify-static
	@echo "==> verify: tests"
	$(MAKE) --no-print-directory test

# Developer gate: format, then verify
check: fmt verify

# What CI's verify job runs, in fail-fast order: verify, the corrections
# check against BASE when it is set (make ci BASE=origin/main), the js/wasm
# tests, the race detector and the cross-build of every target.
ci-legacy: verify
	$(MAKE) --no-print-directory corrections-base
	@echo "==> ci-legacy: js/wasm tests"
	$(MAKE) --no-print-directory test-wasm
	@echo "==> ci-legacy: race detector"
	$(MAKE) --no-print-directory race
	@echo "==> ci-legacy: cross-build"
	$(MAKE) --no-print-directory cross
	@echo "==> ci-legacy passed"

# List the hosted targets directly so Core's ciCoverageGaps (B12) can
# match each prerequisite to its workflow step. Keep this rule recipe-free.
ci: ci-legacy

# The records in .memory/corrections/ against BASE: no record removed or
# renamed, only an empty promoted_to filled, and the old single corrections
# file does not come back. A BASE that does not resolve to a commit is an
# error, never a silent pass.
corrections-base:
	@if [ -z "$(BASE)" ]; then exit 0; fi; \
	if ! git rev-parse --verify --quiet "$(BASE)^{commit}" >/dev/null; then \
		echo "FAIL: BASE $(BASE) does not resolve to a commit (fetch it first)"; \
		exit 1; \
	fi; \
	node scripts/check-corrections.mjs --base "$(BASE)"

# Tag the next version of the MyGo kit (svu, .svu.yml) and push the tag. The
# maintainer runs it; agents never tag or push a tag. The pattern keeps svu
# to the root's series: without it, svu reads a suite/v* or workspaceui/v*
# tag as the newest one and stops.
bump:
	$(MAKE) --no-print-directory verify
	@if [ -n "$$(git status --porcelain)" ]; then \
		echo "Working directory is not clean. Please commit or stash changes before bumping version."; \
		exit 1; \
	fi
	@version=$$(svu next --pattern 'v*') || exit 1; \
		git tag -a $$version -m "Version $$version"; \
		echo "Tagged version $$version"; \
		echo "Pushing tag $$version to origin..."; \
		git push origin $$version
