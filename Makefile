.PHONY: dev test

# Start the server
dev:
	go run ./cmd/server

# Run all tests in all packages
test:
	go test ./...
