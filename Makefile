# The Go module lives in the time-tracker/ subdirectory.
MODULE_DIR := time-tracker

.PHONY: dev run demo build test

# Run the app in dev mode straight from source (no binary produced).
dev:
	cd $(MODULE_DIR) && go run .

# Alias for `make dev`.
run: dev

# Run against a throwaway database seeded with demo data (real data untouched).
demo:
	cd $(MODULE_DIR) && go run . -db /tmp/timetracky-demo.db -seed

# Compile a release binary.
build:
	cd $(MODULE_DIR) && go build -o timetracky .

# Run the test suite.
test:
	cd $(MODULE_DIR) && go test ./...
