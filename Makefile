.PHONY: format check test build release install-release-tools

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

# Installs the Fyne CLI used by release into GOPATH/bin.
install-release-tools:
	go install fyne.io/fyne/v2/cmd/fyne@latest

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
	set -e; for arch in amd64 arm64; do \
		echo "Building darwin/$$arch"; \
		GOARCH=$$arch CGO_ENABLED=1 go build -ldflags "$(LDFLAGS)" -o image-signature .; \
		fyne package -os darwin -name image-signature -appID $(APP_ID) \
			-appVersion $(APP_VERSION) --icon assets/icon.png --exe image-signature; \
		zip -qry "$(RELEASE_DIR)/image-signature-$(VERSION)-darwin-$$arch.zip" \
			image-signature.app; \
		rm -rf image-signature.app image-signature; \
	done
	(cd $(RELEASE_DIR) && shasum -a 256 *.zip > SHA256SUMS)
