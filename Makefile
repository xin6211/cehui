APP_NAME ?= cehui
CMD_PATH ?= .
DIST_DIR ?= dist

GO ?= go
CGO_ENABLED ?= 0
LDFLAGS ?= -s -w

PLATFORMS ?= \
	linux/amd64 \
	linux/arm64 \
	darwin/amd64 \
	darwin/arm64 \
	windows/amd64 \
	windows/arm64

.PHONY: help build build-all clean

help:
	@echo "Targets:"
	@echo "  make build      Build binary for current platform"
	@echo "  make build-all  Build binaries for common platforms"
	@echo "  make clean      Remove build artifacts"

build:
	@mkdir -p "$(DIST_DIR)"
	CGO_ENABLED=$(CGO_ENABLED) $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o "$(DIST_DIR)/$(APP_NAME)" "$(CMD_PATH)"

build-all:
	@mkdir -p "$(DIST_DIR)"
	@for platform in $(PLATFORMS); do \
		GOOS=$${platform%/*}; \
		GOARCH=$${platform#*/}; \
		OUTPUT="$(DIST_DIR)/$(APP_NAME)-$${GOOS}-$${GOARCH}"; \
		if [ "$$GOOS" = "windows" ]; then OUTPUT="$$OUTPUT.exe"; fi; \
		echo "==> Building $$OUTPUT"; \
		CGO_ENABLED=$(CGO_ENABLED) GOOS=$$GOOS GOARCH=$$GOARCH $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o "$$OUTPUT" "$(CMD_PATH)" || exit $$?; \
	done

clean:
	rm -rf "$(DIST_DIR)"
