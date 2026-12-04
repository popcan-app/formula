FORMULA ?= go run ./cmd/formula

check: lint test rules

lint:
	golangci-lint run ./...

test:
	go test -race ./...

rules:
	$(FORMULA) check "$(CURDIR)"
