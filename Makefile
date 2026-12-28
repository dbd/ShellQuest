# =========================================================
# ShellQuest Makefile
#
# Targets:
#   make test            - run tests
#   make boundaries      - enforce import boundaries
#   make build           - build cmd/spsq -> ./spsq
#   make build-internal  - build-check all packages under ./internal/...
#   make viewer          - serve the world and area viewer (cmd/viewworld)
#   make clean           - remove binary
#   make coverage        - generate coverage report
#   make coverage-html   - generate HTML coverage report
#   make coverage-report - generate and serve coverage report via HTTP
#   make all             - boundaries + test + lint + fmt + build
# =========================================================

SHELL := /bin/sh

GO  ?= go
BIN := spsq
EBIN := espsq
CMD := ./cmd/spsq
ECMD := ./cmd/espsq

.PHONY: all test content_check boundaries build build-internal viewer clean coverage coverage-html coverage-report lint lint-install fmt check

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

# Loads the shipped content and lists any loaded key the load test does not cover.
content_check:
	@echo "==> checking shipped content"
	@$(GO) test -count=1 -v -run 'TestLoadDir_Shipped' ./internal/domain/registry


# ---------------------------------------------------------
# Coverage
# ---------------------------------------------------------

coverage:
	@echo "==> running coverage checks"
	@mkdir -p coverage
	@failed=0; \
	pkgs="$$( $(GO) list ./... | grep -v 'internal/ui' | grep -v 'testutil' | grep -v '/cmd/' )"; \
	for p in $$pkgs; do \
		pkg_name=$$(echo $$p | sed 's/github.com\/dbd\/ShellQuest\///'); \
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
	MOD=github.com/dbd/ShellQuest; \
	echo "==> boundary checks"; \
	\
	echo " -> rand: stdlib only"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/rand/... \
		| grep -E "$$MOD/internal/" >/dev/null 2>&1; then \
		echo "ERROR: internal/rand imports internal/*"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/rand/... | grep -E "$$MOD/internal/"; \
		exit 1; \
	fi; \
	\
	echo " -> trace: stdlib only"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/trace/... \
		| grep -E "$$MOD/internal/" >/dev/null 2>&1; then \
		echo "ERROR: internal/trace imports internal/*"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/trace/... | grep -E "$$MOD/internal/"; \
		exit 1; \
	fi; \
	\
	echo " -> testutil: no state/resolve/rules/events/intent/roll/feature/effect"; \
	testutil_pkgs=$$($(GO) list ./internal/testutil/... | grep -v '/dummies'); \
	if [ -n "$$testutil_pkgs" ] && $(GO) list -f '{{join .Imports " "}}' $$testutil_pkgs \
		| grep -E "$$MOD/internal/domain/(resolve|rules|events|intent|roll|feature|effect)" >/dev/null 2>&1; then \
		echo "ERROR: internal/testutil imports forbidden domain packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' $$testutil_pkgs | grep -E "$$MOD/internal/domain/"; \
		exit 1; \
	fi; \
	\
	echo " -> types: stdlib + dice only"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/types/... \
		| grep -E "$$MOD/internal/" \
		| grep -Ev "$$MOD/internal/domain/dice" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/types imports forbidden internal/* (only dice allowed)"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/types/... | grep -E "$$MOD/internal/" | grep -Ev "$$MOD/internal/domain/dice"; \
		exit 1; \
	fi; \
	\
	echo " -> dice: stdlib only (no internal/*)"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/dice/... \
		| grep -E "$$MOD/internal/" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/dice imports internal/*"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/dice/... | grep -E "$$MOD/internal/"; \
		exit 1; \
	fi; \
	\
	echo " -> events: no state/feature/effect/resolve/hooks"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/events/... \
		| grep -E "$$MOD/internal/domain/(state|feature|effect|resolve|hooks)" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/events imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/events/... | grep -E "$$MOD/internal/domain/(state|feature|effect|resolve|hooks)"; \
		exit 1; \
	fi; \
	\
	echo " -> intent: no state/feature/effect/resolve/hooks"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/intent/... \
		| grep -E "$$MOD/internal/domain/(state|feature|effect|resolve|hooks)" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/intent imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/intent/... | grep -E "$$MOD/internal/domain/(state|feature|effect|resolve|hooks)"; \
		exit 1; \
	fi; \
	\
	echo " -> targeting: no state/feature/effect/resolve/hooks"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/targeting/... \
		| grep -E "$$MOD/internal/domain/(state|feature|effect|resolve|hooks)" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/targeting imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/targeting/... | grep -E "$$MOD/internal/domain/(state|feature|effect|resolve|hooks)"; \
		exit 1; \
	fi; \
	\
	echo " -> hooks: no state/feature/effect/resolve"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/hooks/... \
		| grep -E "$$MOD/internal/domain/(state|feature|effect|resolve)" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/hooks imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/hooks/... | grep -E "$$MOD/internal/domain/(state|feature|effect|resolve)"; \
		exit 1; \
	fi; \
	\
	echo " -> effect: no state/resolve/hooks"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/effect/... \
		| grep -E "$$MOD/internal/domain/(state|resolve|hooks)" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/effect imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/effect/... | grep -E "$$MOD/internal/domain/(state|resolve|hooks)"; \
		exit 1; \
	fi; \
	\
	echo " -> feature: no state/resolve"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/feature/... \
		| grep -E "$$MOD/internal/domain/(state|resolve)" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/feature imports forbidden packages"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/feature/... | grep -E "$$MOD/internal/domain/(state|resolve)"; \
		exit 1; \
	fi; \
	\
	echo " -> resolve: must not import internal/rand (use hooks.RNG interface)"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/resolve/... \
		| grep -E "$$MOD/internal/rand" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/resolve imports internal/rand directly"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/resolve/... | grep -E "$$MOD/internal/rand"; \
		exit 1; \
	fi; \
	\
	echo " -> state: must not import resolve"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/state/... \
		| grep -E "$$MOD/internal/domain/resolve" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain/state imports internal/domain/resolve (cycle)"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/state/... | grep -E "$$MOD/internal/domain/resolve"; \
		exit 1; \
	fi; \
	\
	echo " -> domain: no adapters"; \
	if $(GO) list -f '{{join .Imports " "}}' ./internal/domain/... \
		| grep -E "$$MOD/internal/adapters" >/dev/null 2>&1; then \
		echo "ERROR: internal/domain imports internal/adapters"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/domain/... | grep -E "$$MOD/internal/adapters"; \
		exit 1; \
	fi; \
	\
	echo " -> domain: only procedural imports procedural"; \
	domain_pkgs=$$($(GO) list ./internal/domain/... | grep -v "$$MOD/internal/domain/procedural"); \
	if $(GO) list -f '{{join .Imports " "}}' $$domain_pkgs \
		| grep -E "$$MOD/internal/domain/procedural" >/dev/null 2>&1; then \
		echo "ERROR: a domain package outside procedural imports internal/domain/procedural"; \
		$(GO) list -f '{{.ImportPath}} {{join .Imports " "}}' $$domain_pkgs | grep -E "$$MOD/internal/domain/procedural"; \
		exit 1; \
	fi; \
	\
	echo " -> universe: integers only"; \
	universe_src="internal/domain/procedural/gridgen internal/domain/procedural/grid internal/domain/procedural/world internal/domain/world internal/rand/hash.go"; \
	if grep -rn "float" $$universe_src >/dev/null 2>&1; then \
		echo "ERROR: float used in world generation code"; \
		grep -rn "float" $$universe_src; \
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

builde:
	@echo "==> building ebit $(EBIN)"
	@$(GO) build -o $(EBIN) $(ECMD)

build-logtail:
	@echo "==> building logtail"
	@$(GO) build -o logtail ./cmd/logtail

build-internal:
	@echo "==> build-checking ./internal/..."
	@$(GO) build ./internal/...
	@echo "==> internal build passed"


# ---------------------------------------------------------
# Dev tools
# ---------------------------------------------------------

viewer:
	@$(GO) run ./cmd/viewworld


# ---------------------------------------------------------
# Clean
# ---------------------------------------------------------

clean:
	@echo "==> cleaning"
	@rm -f $(BIN)
	@rm -rf coverage/
