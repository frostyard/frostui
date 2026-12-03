.PHONY: verify verify-static verify-template check ci ci-legacy suite-ci suite-web-check suite-check suite-tidy suite-vet suite-lint suite-test suite-cross fmt lint lint-version-check test test-wasm race cross snapshot tidy corrections-base bump bump-workspaceui bump-suite gallery gallery-live gallery-pictures gallery-pictures-web

GOCMD ?= go

# The kit builds without CGO everywhere: MyGo loads GTK, OpenGL and the
# platform's libraries at run time with purego.
CGO_ENABLED = 0

# The Go modules of the repository: the MyGo kit at the root, workspaceui,
# the NSGo kit (ADR-0014), and its gallery, an app that shows the kit, each
# with a go.mod of its own. The go command stops at a nested go.mod, so
# every gate below runs once in each.
MODULES := . workspaceui workspaceui/gallery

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
CROSS_TARGETS ?= linux/amd64 linux/arm64 windows/amd64 windows/arm64 darwin/amd64 darwin/arm64 js/wasm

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
# target. The build writes nothing: a module of one main package, as the
# gallery, would otherwise leave its binary in its directory.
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
# $(SNAPSHOT_DIR)/commandcenter.png, threepane.png and sourcelist.png to
# docs/images/ to refresh the docs' pictures.
snapshot:
	@mkdir -p $(SNAPSHOT_DIR)
	$(HEADLESS) FROSTUI_SNAPSHOT_DIR=$(abspath $(SNAPSHOT_DIR)) CGO_ENABLED=$(CGO_ENABLED) $(GOCMD) test -count=1 -run 'Snapshot$$' -v ./examples/...

# Lint (fails when the mise.toml pin is missing or the installed release
# differs), as the host and as each other system the kit builds for, so the
# platform files (_linux.go, _other.go) are linted too
lint:
	$(MAKE) --no-print-directory lint-version-check
	@for module in $(MODULES); do \
		for target in host windows/amd64 darwin/arm64 js/wasm; do \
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

# The suite's Go modules (ADR-0015): the Go module in suite/, and the
# gallery when P2 adds it. They are not in MODULES: the root's CGO_ENABLED=0,
# js/wasm and cross-build loops keep the older kits' scope, and
# TestCrossTargetsAreListedEverywhere keeps the root's cross matrix as it is.
SUITE_MODULES := suite

# The suite's local cross-build targets: the 2 Windows pairs, since Windows
# and macOS run their own vet and test in CI's suite-windows and suite-macos
# jobs, the 2 jobs outside make ci under ADR-0015 decision 6.
SUITE_CROSS_TARGETS ?= windows/amd64 windows/arm64

# The suite's Go modules: tidy, vet, the pinned lint and the tests with the
# race detector, on Linux with cgo (ADR-0015 decision 6).
suite-tidy:
	@for module in $(SUITE_MODULES); do \
		echo "==> suite-tidy: $$module"; \
		(cd $$module && $(GOCMD) mod tidy -diff) || exit 1; \
	done

suite-vet:
	@for module in $(SUITE_MODULES); do \
		echo "==> suite-vet: $$module"; \
		(cd $$module && $(GOCMD) vet ./...) || exit 1; \
	done

suite-lint:
	$(MAKE) --no-print-directory lint-version-check
	@for module in $(SUITE_MODULES); do \
		echo "==> suite-lint: $$module"; \
		(cd $$module && golangci-lint run) || exit 1; \
	done

suite-test:
	@for module in $(SUITE_MODULES); do \
		echo "==> suite-test: $$module"; \
		(cd $$module && $(HEADLESS) $(GOCMD) test -race ./...) || exit 1; \
	done

# The suite's Windows and macOS vet and tests run in CI only (ADR-0015
# decision 6): these 2 jobs are the local gate's one exception. A Linux host
# still vets the suite for Windows here.
suite-cross:
	@for target in $(SUITE_CROSS_TARGETS); do \
		goos=$${target%/*}; goarch=$${target#*/}; \
		for module in $(SUITE_MODULES); do \
			echo "==> suite-cross: $$goos/$$goarch $$module"; \
			(cd $$module && GOOS=$$goos GOARCH=$$goarch CGO_ENABLED=0 $(GOCMD) vet ./...) || exit 1; \
		done; \
	done

# The web package: a frozen install with mise's Node and the packageManager's
# pnpm, then Biome, tsc and Vitest, the contrast test included.
suite-web-check:
	@if ! command -v node >/dev/null 2>&1; then echo "FAIL: suite-web-check requires Node.js (run: mise install)"; exit 1; fi
	@if ! command -v corepack >/dev/null 2>&1; then echo "FAIL: suite-web-check requires corepack (comes with mise's Node)"; exit 1; fi
	@echo "==> suite-web-check: frozen install"
	cd suite/web && corepack pnpm install --frozen-lockfile
	@echo "==> suite-web-check: Biome, tsc and Vitest"
	cd suite/web && corepack pnpm run check

# suite-check is the suite's credential-free Go and web gate: the web
# package first, then tidy, vet, the pinned lint and the tests in each module
# of SUITE_MODULES. It is what make bump-suite runs before a tag.
suite-check: suite-web-check suite-tidy suite-vet suite-lint suite-test
	@echo "==> suite-check passed"

# The suite's checks (docs/design/suite.md, the gate map): suite-check and
# the local cross-target vet. The suite job runs it.
suite-ci: suite-check suite-cross
	@echo "==> suite-ci passed"

# Both halves, as prerequisites only: a recipe command here would be an
# unrepresented command in the workflows (core ciCoverageGaps, B12).
# The verify job runs ci-legacy and the suite job runs suite-ci
# (TestCIJobsRunEveryMakeCIPart, TestMakeCIRuleHasNoRecipe).
ci: ci-legacy suite-ci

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

# The gallery of the NSGo kit (docs/design/workspaceui.md). gallery opens it
# in a window. gallery-live runs its picture tours in a real GTK 4 window
# under Xvfb, and gallery-pictures takes the kept pictures again
# (workspaceui/gallery/comparison/linux). GDK_BACKEND=x11 is what keeps the
# windows on Xvfb: without it GTK tries Wayland first, and with
# WAYLAND_DISPLAY unset it still finds a desktop's compositor at the default
# socket. GTK reads testdata/xdg's settings last of the system's: they stop
# the caret's blinking.
GALLERY := workspaceui/gallery
GALLERY_LIVE = env -u WAYLAND_DISPLAY GDK_BACKEND=x11 XDG_SESSION_TYPE=x11 \
	XDG_CONFIG_DIRS=/etc/xdg:$(CURDIR)/$(GALLERY)/testdata/xdg \
	xvfb-run -a -s "-screen 0 1600x1200x24" $(GOCMD) tool nsgo test -target linux

gallery:
	cd $(GALLERY) && $(GOCMD) run .

gallery-live:
	@command -v xvfb-run >/dev/null 2>&1 || { echo "make gallery-live needs xvfb-run (the xvfb package)"; exit 1; }
	cd $(GALLERY) && $(GALLERY_LIVE) .

gallery-pictures:
	@command -v xvfb-run >/dev/null 2>&1 || { echo "make gallery-pictures needs xvfb-run (the xvfb package)"; exit 1; }
	cd $(GALLERY) && $(GALLERY_LIVE) -screenshots comparison/linux .

# The same tours in a headless Chromium, for workspaceui/gallery/comparison/web.
# NSGo finds Chrome, Chromium or Edge, or takes the one NSGO_BROWSER names.
gallery-pictures-web:
	cd $(GALLERY) && $(GOCMD) tool nsgo test -target web -screenshots comparison/web .

# Tag the next version of the MyGo kit (svu, .svu.yml) and push the tag. The
# maintainer runs it; agents never tag or push a tag. The pattern keeps svu
# to the root's series: without it, svu reads a workspaceui/v* tag as the
# newest one and stops.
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

# Tag the next version of workspaceui, the NSGo kit, and push the tag. Go
# reads a nested module's versions from tags named <directory>/vX.Y.Z. svu
# derives the next one from the Conventional Commits that touched
# workspaceui/ since its last tag. The first tag has none before it: name it,
# make bump-workspaceui VERSION=workspaceui/v0.1.0. The maintainer runs it;
# agents never tag or push a tag.
bump-workspaceui:
	$(MAKE) --no-print-directory verify
	@if [ -n "$$(git status --porcelain)" ]; then \
		echo "Working directory is not clean. Please commit or stash changes before bumping version."; \
		exit 1; \
	fi
	@version="$(VERSION)"; \
		if [ -z "$$version" ]; then \
			version=$$(svu next --prefix workspaceui/v --pattern 'workspaceui/v*' --directory workspaceui) || { \
				echo "svu found no version (no workspaceui/v* tag yet?): name it, make bump-workspaceui VERSION=workspaceui/v0.1.0"; exit 1; }; \
		fi; \
		if ! printf '%s\n' "$$version" | grep -Eq '^workspaceui/v[0-9]+\.[0-9]+\.[0-9]+$$'; then \
			echo "$$version is not workspaceui/vMAJOR.MINOR.PATCH"; exit 1; \
		fi; \
		if git rev-parse --verify --quiet "refs/tags/$$version" >/dev/null; then \
			echo "tag $$version exists"; exit 1; \
		fi; \
		git tag -a $$version -m "Version $$version"; \
		echo "Tagged version $$version"; \
		echo "Pushing tag $$version to origin..."; \
		git push origin $$version

# Tag the next version of the suite and push it. The suite is the Go module
# in suite/ and the web package in suite/web, released under 1 tag,
# suite/vX.Y.Z (ADR-0015 decision 5). The script refuses unless the tree is
# clean and equals origin/main, the version equals suite/web/package.json's
# and suite/web/CHANGELOG.md's first release, and make suite-check passes.
# VERSION is required for the first tag; after it, svu's next version over
# the suite/v* tags and the suite/ commits. The maintainer runs it; agents
# never run it, create or push a tag, not even in a fixture.
bump-suite:
	@VERSION="$(VERSION)" scripts/bump-suite.sh
