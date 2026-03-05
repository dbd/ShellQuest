# =========================================================
# dnt Makefile
#
# Targets:
#   make test            - run tests
#   make boundaries      - enforce import boundaries
#   make build           - build cmd/dnt-tui -> ./dnt-tui
#   make build-internal  - build-check all packages under ./internal/...
#   make clean           - remove binary
#   make coverage        - generate coverage report
#   make coverage-html   - generate HTML coverage report
#   make coverage-report - generate and serve coverage report via HTTP
#   make all             - boundaries + test + build
# =========================================================

SHELL := /bin/sh

GO  ?= go
BIN := dnt-tui
CMD := ./cmd/dnt-tui

.PHONY: all test boundaries build build-internal clean coverage coverage-html coverage-report lint lint-install fmt check

# ---------------------------------------------------------
# Default
# ---------------------------------------------------------

all: boundaries test lint fmt build

# Full CI check (used by GitHub Actions)
check: boundaries fmt lint test coverage build


# ---------------------------------------------------------
# Tests
# ---------------------------------------------------------

test:
	@echo "==> running tests (failures only)"
	@failed=0; \
	pkgs="$$( $(GO) list ./... )"; \
	for p in $$pkgs; do \
		out="$$( $(GO) test $$p 2>&1 )" || { \
			echo ""; \
			echo "FAIL: $$p"; \
			echo "$$out"; \
			failed=1; \
		}; \
	done; \
	if [ $$failed -ne 0 ]; then \
		echo ""; \
		echo "==> tests failed"; \
		exit 1; \
	fi; \
	echo "==> tests passed"


# ---------------------------------------------------------
# Coverage
# ---------------------------------------------------------

coverage:
	@echo "==> running coverage checks"
	@mkdir -p coverage
	@failed=0; \
	pkgs="$$( $(GO) list ./... )"; \
	for p in $$pkgs; do \
		pkg_name=$$(echo $$p | sed 's/github.com\/dbd\/dnt\///'); \
		safe_name=$$(echo $$pkg_name | sed 's/\//_/g'); \
		$(GO) test -coverprofile=coverage/$$safe_name.out -covermode=count $$p 2>&1 > /dev/null || { \
			echo "FAIL: coverage for $$p"; \
			failed=1; \
		}; \
	done; \
	if [ $$failed -ne 0 ]; then \
		echo "==> coverage check failed"; \
		exit 1; \
	fi; \
	echo ""; \
	echo "==> merging coverage profiles"; \
	echo "mode: count" > coverage/coverage.out; \
	grep -h -v "^mode:" coverage/*.out >> coverage/coverage.out 2>/dev/null || true; \
	echo ""; \
	$(GO) tool cover -func=coverage/coverage.out | tail -1; \
	echo "==> coverage report: coverage/coverage.out"

coverage-html: coverage
	@echo "==> generating HTML coverage report"
	@$(GO) tool cover -html=coverage/coverage.out -o coverage/coverage.html
	@echo "==> coverage HTML: coverage/coverage.html"

coverage-report: coverage
	@echo "==> generating HTML coverage report"
	@$(GO) tool cover -html=coverage/coverage.out -o coverage/coverage.html
	@echo "==> starting HTTP server on port 8000"
	@echo ""
	@echo "Coverage report available at:"
	@echo "  http://$$(hostname):8000/coverage.html"
	@echo ""
	@echo "Press Ctrl+C to stop the server"
	@cd coverage && python3 -m http.server 8000


# ---------------------------------------------------------
# Linting
# ---------------------------------------------------------

lint:
	@echo "==> linting Go files"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not found, running go vet instead"; \
		$(GO) vet ./...; \
	fi
	@echo "==> lint passed"

lint-install:
	@echo "==> installing golangci-lint v2.9.0"
	@curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v2.9.0
	@echo "==> golangci-lint installed successfully"


# ---------------------------------------------------------
# Formatting
# ---------------------------------------------------------

fmt:
	@echo "==> checking gofmt"
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "ERROR: the following files are not formatted:"; \
		echo "$$unformatted"; \
		echo ""; \
		echo "Run 'make fmt-fix' to fix formatting"; \
		exit 1; \
	fi; \
	echo "==> gofmt check passed"

fmt-fix:
	@echo "==> running gofmt -w"
	@gofmt -w .
	@echo "==> formatting applied"

# ---------------------------------------------------------
# Boundary checks
#
# Only prints status lines and errors (no shell noise).
# Fails fast on first violation.
# ---------------------------------------------------------

boundaries:
	@set -e; \
	echo "==> boundary checks"; \
	\
	echo " -> domain/types must not import internal/domain/*"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/types/... \
		| grep -E ' internal/domain/' >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/types imports internal/domain/*"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/types/... | grep -E ' internal/domain/'; \
		exit 1; \
	fi; \
	\
	echo " -> domain/world must remain pure (no actor/feature/combat/actions/targeting/spell/species)"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/world/... \
		| grep -E 'internal/domain/(actor|feature|combat|actions|targeting|spell|species)' >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/world imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/world/... \
			| grep -E 'internal/domain/(actor|feature|combat|actions|targeting|spell|species)'; \
		exit 1; \
	fi; \
	\
	echo " -> domain/hooks must stay contracts-only (world.View allowed)"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/hooks/... \
		| grep -E 'internal/domain/(actor|feature|combat|actions|targeting|spell|species)' >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/hooks imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/hooks/... \
			| grep -E 'internal/domain/(actor|feature|combat|actions|targeting|spell|species)'; \
		exit 1; \
	fi; \
	\
	echo " -> domain/species must not import actor/combat/actions or feature impl"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/species/... \
		| grep -E 'internal/domain/(actor|combat|actions)|internal/domain/feature/.*/impl|internal/domain/feature/impl' >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/species imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/species/... \
			| grep -E 'internal/domain/(actor|combat|actions)|internal/domain/feature/.*/impl|internal/domain/feature/impl'; \
		exit 1; \
	fi; \
	\
	echo " -> domain/targeting must not import actor/feature/combat/actions/spell/species"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/targeting/... \
		| grep -E 'internal/domain/(actor|feature|combat|actions|spell|species)' >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/targeting imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/targeting/... \
			| grep -E 'internal/domain/(actor|feature|combat|actions|spell|species)'; \
		exit 1; \
	fi; \
	\
	echo " -> domain/spell must not import combat/actions/targeting/species/ui/game"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/spell/... \
		| grep -E 'internal/domain/(combat|actions|targeting|species)|internal/(ui|game)' >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/spell imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/spell/... \
			| grep -E 'internal/domain/(combat|actions|targeting|species)|internal/(ui|game)'; \
		exit 1; \
	fi; \
	\
	echo " -> bridge must NOT import game (cannot access GameState directly)"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/game/bridge/... \
		| grep -E 'internal/game$$|internal/game[^/]' >/dev/null 2>&1; then \
		echo "ERROR: internal/game/bridge imports internal/game (forbidden - use server types only)"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/game/bridge/... \
			| grep -E 'internal/game'; \
		exit 1; \
	fi; \
	\
	echo " -> server must NOT import ui or bridge"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/server/... \
		| grep -E 'internal/(ui|game/bridge)' >/dev/null 2>&1; then \
		echo "ERROR: internal/server imports ui or bridge (forbidden)"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/server/... \
			| grep -E 'internal/(ui|game/bridge)'; \
		exit 1; \
	fi; \
	\
	echo " -> ui must NOT import server (OK to import game for event types)"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/ui/... \
		| grep -E 'internal/server' >/dev/null 2>&1; then \
		echo "ERROR: internal/ui imports server directly (must use bridge only)"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/ui/... \
			| grep -E 'internal/server'; \
		exit 1; \
	fi; \
	\
	echo " -> game (core) must NOT import server or ui (subpackages bridge/testutil excluded)"; \
	if $(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/game/*.go 2>/dev/null \
		| grep -v "can't load package" \
		| grep -E 'internal/(server|ui)' >/dev/null 2>&1; then \
		echo "ERROR: internal/game (core) imports server or ui (forbidden)"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/game/ \
			| grep -E 'internal/(server|ui)'; \
		exit 1; \
	fi; \
	\
	echo "==> boundary checks passed"


# ---------------------------------------------------------
# Build
# ---------------------------------------------------------

build:
	@echo "==> building $(BIN)"
	@$(GO) build -o $(BIN) $(CMD)

build-internal:
	@echo "==> build-checking ./internal/..."
	@$(GO) build ./internal/...
	@echo "==> internal build passed"


# ---------------------------------------------------------
# Clean
# ---------------------------------------------------------

clean:
	@echo "==> cleaning"
	@rm -f $(BIN)
	@rm -rf coverage/
