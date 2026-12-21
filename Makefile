.PHONY: check build vet test fmt-check db-up docs-dev docs-build

# Run the same checks as .github/workflows/ci.yml.
check: build vet test fmt-check

build:
	go build ./...

vet:
	go vet ./...

test:
	go test ./...

# Report files that need gofmt without rewriting the working tree.
fmt-check:
	@unformatted=$$(gofmt -l .) || exit 1; \
	if [ -n "$$unformatted" ]; then \
		echo "The following files are not gofmt-formatted:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

db-up:
	docker compose up postgres

docs-dev:
	npm --prefix docs run dev

docs-build:
	npm --prefix docs run build
