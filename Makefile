# Zarzara build targets. Works with GNU Make 3.81 (macOS) and later.

GO      ?= go
BIN     ?= zarzara
ROM     ?= roms/bur_uxn/life.rom
ARGS    ?=
OUT     ?= screen.png
FRAMES  ?= 120

# On Linux, build raylib for X11 only, so Wayland headers are not needed.
ifeq ($(shell uname -s),Linux)
TAGS ?= x11
endif

.PHONY: all build headless run shot test vet fmt fmt-check check tidy \
	setup-linux keytest windowtest screenshot clean help

all: build

build: ## Build the window version
	$(GO) build -tags "$(TAGS)" -o $(BIN) ./cmd/zarzara

headless: ## Build without a window or graphics libraries
	$(GO) build -tags headless -o $(BIN)-headless ./cmd/zarzara

run: build ## Run a ROM: make run ROM=file.rom ARGS="a b"
	./$(BIN) $(ROM) $(ARGS)

shot: headless ## Render FRAMES frames of ROM to OUT, with no window
	./$(BIN)-headless -frames $(FRAMES) -o $(OUT) $(ROM)

test: ## Run the tests, with and without the window driver
	$(GO) test -tags "$(TAGS)" ./...
	$(GO) test -tags headless ./...

vet: ## Run go vet on both builds
	$(GO) vet -tags "$(TAGS)" ./...
	$(GO) vet -tags headless ./...

fmt: ## Format the sources
	gofmt -w cmd pkg

fmt-check: ## Fail if any source needs formatting
	@files=$$(gofmt -l cmd pkg); \
	if [ -n "$$files" ]; then echo "gofmt needed:"; echo "$$files"; exit 1; fi

check: fmt-check vet test ## Everything to run before a commit

tidy: ## Tidy go.mod and go.sum
	$(GO) mod tidy

setup-linux: ## Install Ubuntu 24.04 packages
	scripts/setup-linux.sh

keytest: ## Keyboard test under Xvfb (Linux)
	scripts/keytest.sh

windowtest: ## Scaling and zoom test under Xvfb (Linux)
	scripts/windowtest.sh

screenshot: build ## Capture the window under Xvfb (Linux): ROM, OUT
	scripts/screenshot.sh "$(abspath $(ROM))" "$(abspath $(OUT))"

clean: ## Remove built files
	rm -f $(BIN) $(BIN)-headless screen.png

help: ## List the targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | \
	while IFS= read -r line; do \
		printf '  %-12s %s\n' "$${line%%:*}" "$${line#*## }"; \
	done
