.PHONY: format check test build release

# Fixes formatting with gofmt.
format:
	gofmt -w .

# Fails on unformatted code or vet findings.
check:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	go vet ./...

# Runs all tests.
test:
	go test ./...

# Builds the app for this machine.
build:
	mkdir -p dist
	go build -o dist/image-signature .

# Cross-platform release builds are added with the first app code (fyne-cross).
release:
	@echo "release is not set up yet" && exit 1
