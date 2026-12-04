check:
	bun run lint
	if command -v formula >/dev/null; then formula check "$$PWD"; else mise exec -C ../formula -- go run ./cmd/formula check "$$PWD"; fi
