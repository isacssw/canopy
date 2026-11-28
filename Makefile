.PHONY: build install run lint test check tidy-check vet

build:
	go build -o canopy ./cmd/canopy

install:
	go install ./cmd/canopy

run:
	go run ./cmd/canopy

# Unit tests with the race detector, as CI runs them.
test:
	go test -race ./...

# The static checks CI runs. Before a PR: make check test
check: tidy-check vet lint

tidy-check:
	go mod tidy -diff

vet:
	go vet ./...

# Use the golangci-lint version pinned in .github/workflows/ci.yml.
lint:
	golangci-lint run
