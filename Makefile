.DEFAULT_GOAL := help

# Tool versions for `make check`, run through `go run`, no local installation needed (plan.md, decision B)
GOLANGCI_LINT_VERSION := v2.15.0
GOVULNCHECK_VERSION := v1.10.0
HELM_DOCS_VERSION := v1.15.1
# golangci-lint only reports findings that are new since this commit. The existing ones are planned
# in plan.md (blocks 5 and 6). Remove the baseline once they are fixed.
GOLANGCI_LINT_BASELINE := 8569789

.PHONY: help
# From: http://disq.us/p/16327nq
help: ## This help.
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: deps
deps: ## Install required dependencies
	cd frontend/ && npm install

.PHONY: build
build: ## Build the project
	npm run build --prefix frontend/
	go build -ldflags="-s -w" -trimpath -o ./bin/hajimari ./cmd/hajimari/main.go

.PHONY: run
run: build ## Run the program
	./bin/hajimari

.PHONY: dev
dev: ## Run the frontend & backend in dev mode
	make -j 2 dev-backend dev-frontend

.PHONY: dev-backend
dev-backend: ## Run the backend in dev mode
	air &

.PHONY: dev-frontend
dev-frontend: ## Run the frontend in dev mode
	cd frontend/ && sleep 3 && npm run dev -- --open

.PHONY: fmt
fmt: ## Format the project with gofmt
	gofmt -l -w -s .

.PHONY: lint
lint: ## Lint code with golangci-lint
	golangci-lint run

.PHONY: test
test: ## Run the tests
	go test -cover ./...

.PHONY: check
check: ## Run all local checks (needs `make deps`)
	npm run build --prefix frontend/
	@echo "gofmt -l -s ."; files=$$(gofmt -l -s .); if [ -n "$$files" ]; then echo "$$files"; echo "gofmt: the files above need formatting (make fmt)"; exit 1; fi
	go vet ./...
	@# Race detector (decision L in plan.md), needs cgo and a C compiler (gcc)
	CGO_ENABLED=1 go test -race -cover ./...
	npm run check --prefix frontend/
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run --new-from-rev=$(GOLANGCI_LINT_BASELINE) --max-same-issues=0 --max-issues-per-linter=0 ./...
	@# Report only until the dependency updates in plan.md block 12 are done, then remove the leading "-"
	-go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

.PHONY: chart-check
chart-check: ## Check the Helm chart (needs helm)
	helm dependency update charts/hajimari
	helm lint charts/hajimari
	helm template hajimari charts/hajimari -f charts/hajimari/ci/ct-values.yaml > /dev/null
	@echo "helm-docs --dry-run: compare with charts/hajimari/README.md"
	@go run github.com/norwoodj/helm-docs/cmd/helm-docs@$(HELM_DOCS_VERSION) --chart-search-root charts --dry-run 2>/dev/null | diff -u charts/hajimari/README.md - || { echo "charts/hajimari/README.md is out of date, regenerate it: go run github.com/norwoodj/helm-docs/cmd/helm-docs@$(HELM_DOCS_VERSION) --chart-search-root charts"; exit 1; }
