.PHONY: format check test build release install-release-tools

VERSION ?=
APP_VERSION := $(patsubst v%,%,$(VERSION))
RELEASE_DIR := dist/$(VERSION)
APP_ID := com.github.gusdecool.image-signature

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

# Installs the Fyne CLI tools used by release into GOPATH/bin.
install-release-tools:
	go install fyne.io/fyne/v2/cmd/fyne@latest
	go install github.com/fyne-io/fyne-cross@latest

# Builds zipped release packages for macOS, Windows and Linux into dist/<version>/.
release:
	@if [ -z "$(VERSION)" ]; then \
		echo "VERSION is required, for example: make release VERSION=v0.1.0" >&2; \
		exit 1; \
	fi
	@if ! command -v fyne >/dev/null 2>&1; then \
		echo "fyne is not installed; run: make install-release-tools" >&2; \
		exit 1; \
	fi
	@if ! command -v fyne-cross >/dev/null 2>&1; then \
		echo "fyne-cross is not installed; run: make install-release-tools" >&2; \
		exit 1; \
	fi
	@if ! command -v docker >/dev/null 2>&1; then \
		echo "docker is not installed; install Docker to build with fyne-cross" >&2; \
		exit 1; \
	fi
	mkdir -p $(RELEASE_DIR)
	@if [ "$$(uname -s)" = "Darwin" ]; then \
		for arch in amd64 arm64; do \
			echo "Building darwin/$$arch with fyne package"; \
			GOARCH=$$arch fyne package -os darwin -name image-signature \
				-appID $(APP_ID) -appVersion $(APP_VERSION); \
			zip -qry "$(RELEASE_DIR)/image-signature-$(VERSION)-darwin-$$arch.zip" \
				image-signature.app; \
			rm -rf image-signature.app; \
		done; \
	else \
		for arch in amd64 arm64; do \
			fyne-cross darwin -arch=$$arch -name image-signature \
				-app-id $(APP_ID) -app-version $(APP_VERSION); \
			zip -qry "$(RELEASE_DIR)/image-signature-$(VERSION)-darwin-$$arch.zip" \
				"fyne-cross/dist/darwin-$$arch/image-signature.app"; \
		done; \
	fi
	fyne-cross windows -arch=amd64 -name image-signature -app-version $(APP_VERSION)
	cp fyne-cross/dist/windows-amd64/image-signature.zip \
		"$(RELEASE_DIR)/image-signature-$(VERSION)-windows-amd64.zip"
	fyne-cross linux -arch=amd64 -name image-signature -app-version $(APP_VERSION)
	rm -rf fyne-cross/tmp/linux-amd64-extract
	mkdir -p fyne-cross/tmp/linux-amd64-extract
	tar -xf fyne-cross/dist/linux-amd64/image-signature.tar.xz \
		-C fyne-cross/tmp/linux-amd64-extract --strip-components=3 usr/local/bin
	(cd fyne-cross/tmp/linux-amd64-extract && \
		zip -q "$(CURDIR)/$(RELEASE_DIR)/image-signature-$(VERSION)-linux-amd64.zip" image-signature)
	rm -rf fyne-cross/tmp/linux-amd64-extract
