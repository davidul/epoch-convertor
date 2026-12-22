.PHONY: build test clean tidy

## Resolve the Go tool binaries reliably.
## `go install` places executables in $(go env GOPATH)/bin (or $GOBIN/bin),
## which is usually NOT on the PATH that `make` runs in. We compute it here
## so the scan targets can invoke the tools by their absolute path.
GOBIN := $(shell go env GOPATH)/bin
export GOBIN

## Tools installation target for security scanners
TOOLS := \
	golang.org/x/vuln/cmd/govulncheck@latest \
	github.com/securego/gosec/v2/cmd/gosec@latest \
	github.com/zricethezav/gitleaks/v8@latest

build:
	go build

test:
	go test -v ./...

tidy:
	go mod tidy

## Security scanning targets

.PHONY: scan scan-deps scan-code scan-secrets scan-all tools

## Install the security scanning tools into $(GOBIN)
tools:
	@echo "==> Installing security scanning tools into $(GOBIN)..."
	go install $(TOOLS)

## Scan for known vulnerabilities in dependencies and code
scan-deps:
	@echo "==> Scanning dependencies for known vulnerabilities (govulncheck)..."
	$(GOBIN)/govulncheck ./...

## Static analysis / SAST for Go code
scan-code:
	@echo "==> Scanning code for security issues (gosec)..."
	$(GOBIN)/gosec ./...

## Scan for hardcoded secrets in the source and git history
scan-secrets:
	@echo "==> Scanning for hardcoded secrets (gitleaks)..."
	gitleaks detect --source . --no-git --verbose

## Run all security scans
scan-all: scan-deps scan-code scan-secrets
	@echo "==> All security scans complete."

## Alias for convenience
scan: scan-all