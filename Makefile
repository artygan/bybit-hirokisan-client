.PHONY: test lint docs-update

test:
	go test ./...

lint:
	golangci-lint run

# Update the official Bybit API docs submodule (docs/bybit) to the latest upstream commit.
# Also initialises it after a fresh clone. Commit docs/bybit afterwards to pin the new version.
docs-update:
	git submodule update --init --remote docs/bybit
	@git -C docs/bybit log -1 --format='docs/bybit: %h %cd %s' --date=short
