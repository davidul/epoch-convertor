.PHONY: build test tidy tools scan scan-deps scan-code scan-secrets scan-all

## Resolve the Go tool binaries reliably.
## `go install` places executables in $(go env GOPATH)/bin (or $GOBIN/bin),
## which is usually NOT on the PATH that `make` runs in. We compute it here
## so the scan targets can invoke the tools by their absolute path.
GOBIN := $(shell go env GOPATH)/bin

GITLEAKS_VERSION := 8.24.3

## Tools installation target for security scanners
TOOLS := \
	golang.org/x/vuln/cmd/govulncheck@latest \
	github.com/securego/gosec/v2/cmd/gosec@latest

build:
	go build

test:
	go test -v ./...

tidy:
	go mod tidy

## Security scanning targets

## Install Go-based security tools (govulncheck, gosec)
tools:
	@echo "==> Installing security scanning tools into $(GOBIN)..."
	go install $(TOOLS)

## Download and install gitleaks (standalone binary, not a Go module)
$(GOBIN)/gitleaks:
	@echo "==> Installing gitleaks v$(GITLEAKS_VERSION)..."
	@os=$$(uname | tr '[:upper:]' '[:lower:]'); \
	arch=$$(uname -m); \
	case $$arch in x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; \
	echo "unsupported architecture: $$arch" && exit 1 ;; esac; \
	curl -sSL "https://github.com/gitleaks/gitleaks/releases/download/v$(GITLEAKS_VERSION)/gitleaks_v$(GITLEAKS_VERSION)_$${os}_$${arch}.tar.gz" \
		| tar -xz -C $(GOBIN) gitleaks

## Scan for known vulnerabilities in dependencies and code
scan-deps:
	@echo "==> Scanning dependencies for known vulnerabilities (govulncheck)..."
	$(GOBIN)/govulncheck ./...

## Static analysis / SAST for Go code
scan-code:
	@echo "==> Scanning code for security issues (gosec)..."
	$(GOBIN)/gosec ./...

## Scan for hardcoded secrets in the source
scan-secrets: $(GOBIN)/gitleaks
	@echo "==> Scanning for hardcoded secrets (gitleaks)..."
	$(GOBIN)/gitleaks detect --source . --no-git --verbose

## Run all security scans
scan-all: tools scan-deps scan-code scan-secrets
	@echo "==> All security scans complete."

## Alias for convenience
scan: scan-all