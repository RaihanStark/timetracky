.PHONY: dev run build test

# Run the app in dev mode straight from source (no binary produced).
dev:
	go run .

# Alias for `make dev`.
run: dev

# Compile a release binary.
build:
	go build -o timetracky .

# Run the test suite.
test:
	go test ./...
