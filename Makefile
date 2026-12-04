GO ?= go

.PHONY: check check-fast lint vet test cross build fmt fuzz vuln sync formula

check: lint vet test cross build formula

check-fast:
	bash scripts/check-fast.sh

lint:
	golangci-lint run ./...
	golangci-lint fmt --diff ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test -race ./...

cross:
	GOOS=linux GOARCH=amd64 $(GO) vet ./...
	GOOS=linux GOARCH=arm64 $(GO) vet ./...

build:
	CGO_ENABLED=0 $(GO) build -trimpath -o bin/formula ./cmd/formula

fmt:
	golangci-lint fmt ./...

fuzz:
	bash scripts/fuzz.sh all $(or $(SECONDS_PER_TARGET),60)

vuln:
	$(GO) mod verify
	govulncheck ./...

sync:
	$(GO) run ./cmd/formula sync "$(CURDIR)"

formula:
	$(GO) run ./cmd/formula check "$(CURDIR)"
