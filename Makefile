# The Go module lives in the time-tracker/ subdirectory.
MODULE_DIR := time-tracker

.PHONY: dev run build test

# Run the app in dev mode straight from source (no binary produced).
dev:
	cd $(MODULE_DIR) && go run .

# Alias for `make dev`.
run: dev

# Compile a release binary.
build:
	cd $(MODULE_DIR) && go build -o timetracky .

# Run the test suite.
test:
	cd $(MODULE_DIR) && go test ./...
