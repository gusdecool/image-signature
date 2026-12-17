.PHONY: format check test build app release install-release-tools

FYNE ?= $(shell command -v fyne 2>/dev/null || echo "$$(go env GOPATH)/bin/fyne")
OPEN ?= open

VERSION ?=
APP_VERSION := $(patsubst v%,%,$(VERSION))
RELEASE_DIR := dist/$(VERSION)
APP_ID := com.github.gusdecool.image-signature
LDFLAGS := -s -w -X github.com/gusdecool/image-signature/internal/version.Version=$(VERSION)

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

# Builds dist/image-signature.app (with the icon) and opens it, so no Terminal window appears. macOS only.
app:
	@test -x "$(FYNE)" || { echo "fyne is not installed; run: make install-release-tools" >&2; exit 1; }
	mkdir -p dist
	go build -o dist/image-signature .
	cd dist && rm -rf image-signature.app && $(FYNE) package -os darwin -name image-signature \
		-appID com.github.gusdecool.image-signature --icon $(abspath assets/icon.png) --exe image-signature
	$(OPEN) dist/image-signature.app

# Installs the Fyne CLI used by release into GOPATH/bin.
install-release-tools:
	go install fyne.io/tools/cmd/fyne@latest

# Builds zipped macOS packages into dist/<version>/ with the same ldflags and zip
# names as the release workflow, plus SHA256SUMS. Local fallback for a Mac with
# the fyne CLI; the release workflow builds and publishes all three OSes on a v* tag.
release:
	@if [ -z "$(VERSION)" ]; then \
		echo "VERSION is required, for example: make release VERSION=v0.1.0" >&2; \
		exit 1; \
	fi
	@if ! command -v fyne >/dev/null 2>&1; then \
		echo "fyne is not installed; run: make install-release-tools" >&2; \
		exit 1; \
	fi
	mkdir -p $(RELEASE_DIR)
	set -e; for arch in arm64 amd64; do \
		if [ "$$arch" = "arm64" ]; then label=mac-apple-silicon; else label=mac-intel; fi; \
		echo "Building darwin/$$arch"; \
		GOARCH=$$arch CGO_ENABLED=1 go build -ldflags "$(LDFLAGS)" -o image-signature .; \
		fyne package -os darwin -name image-signature -appID $(APP_ID) \
			-appVersion $(APP_VERSION) --icon assets/icon.png --exe image-signature; \
		zip -qry "$(RELEASE_DIR)/$$label-image-signature-$(VERSION).zip" \
			image-signature.app; \
		rm -rf image-signature.app image-signature; \
	done
	(cd $(RELEASE_DIR) && shasum -a 256 *.zip > SHA256SUMS)
