# qianliyan — terminal ISR console
#
# The default goal is `help`, not `build`: a bare `make` should explain the
# available commands instead of silently producing a binary.
.DEFAULT_GOAL := help

MAIN_PATH  := ./cmd/qianliyan
BUILD_PATH := build
APP_NAME   := qianliyan

GO      ?= go
GOFLAGS ?=

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo v0.1.0)
LDFLAGS := -X github.com/ctkqiang/qianliyan/internal/constants.BuildVersion=$(VERSION)

C_RESET := \033[0m
C_CYAN  := \033[36m
C_GREEN := \033[32m
C_RED   := \033[31m
C_GRAY  := \033[90m

.PHONY: help all build rebuild install clean test test-cover bench vet fmt fmt-check check smoke \
	run globe demo layers feeds brief watch theme man assets data data-inputs cross-build

help:
	@printf "\n  $(C_CYAN)qianliyan$(C_RESET) $(C_GRAY)· terminal ISR console · $(VERSION)$(C_RESET)\n\n"
	@printf "  $(C_GREEN)build$(C_RESET)        compile $(BUILD_PATH)/$(APP_NAME)\n"
	@printf "  $(C_GREEN)install$(C_RESET)      install into \$$(go env GOPATH)/bin\n"
	@printf "  $(C_GREEN)run$(C_RESET)          launch the interactive console\n"
	@printf "  $(C_GREEN)demo$(C_RESET)         one offline demo frame (no network)\n"
	@printf "  $(C_GREEN)globe$(C_RESET)        launch the console from source\n"
	@printf "  $(C_GREEN)layers$(C_RESET)       sensor catalogue\n"
	@printf "  $(C_GREEN)feeds$(C_RESET)        source health probe\n"
	@printf "  $(C_GREEN)brief$(C_RESET)        export a Markdown brief\n"
	@printf "  $(C_GREEN)watch$(C_RESET)        headless signal watch\n"
	@printf "  $(C_GREEN)theme$(C_RESET)        list or preview shaders\n"
	@printf "  $(C_GREEN)man$(C_RESET)          read the embedded manual\n"
	@printf "  $(C_GREEN)test$(C_RESET)         go test -race ./...\n"
	@printf "  $(C_GREEN)check$(C_RESET)        gofmt + vet + tests\n"
	@printf "  $(C_GREEN)smoke$(C_RESET)        CLI end-to-end smoke test\n"
	@printf "  $(C_GREEN)cross-build$(C_RESET)  build the release matrix\n"
	@printf "  $(C_GREEN)assets$(C_RESET)       regenerate README screenshots\n"
	@printf "  $(C_GREEN)data$(C_RESET)         regenerate embedded catalogs + mask\n"
	@printf "  $(C_GREEN)clean$(C_RESET)        remove build artefacts\n\n"

all: build

build:
	@mkdir -p $(BUILD_PATH)
	@$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BUILD_PATH)/$(APP_NAME) $(MAIN_PATH)
	@printf "  $(C_GREEN)✓$(C_RESET) %s $(C_GRAY)%s$(C_RESET)\n" "$(BUILD_PATH)/$(APP_NAME)" "$(VERSION)"

rebuild: clean build

install:
	@$(GO) install -trimpath -ldflags "$(LDFLAGS)" $(MAIN_PATH)
	@printf "  $(C_GREEN)✓$(C_RESET) installed → %s/bin/$(APP_NAME)\n" "$$($(GO) env GOPATH)"

clean:
	@rm -rf $(BUILD_PATH)
	@printf "  $(C_GREEN)✓$(C_RESET) build/ cleaned\n"

test:
	@$(GO) test -race -count=1 $(GOFLAGS) ./...

test-cover:
	@mkdir -p $(BUILD_PATH)
	@$(GO) test -race -count=1 -coverprofile=$(BUILD_PATH)/coverage.out ./...
	@$(GO) tool cover -func=$(BUILD_PATH)/coverage.out | tail -1
	@printf "  $(C_GREEN)✓$(C_RESET) coverage report in $(BUILD_PATH)/coverage.out\n"

bench:
	@$(GO) test -run '^$$' -bench . -benchmem ./...

vet:
	@$(GO) vet ./...
	@printf "  $(C_GREEN)✓$(C_RESET) go vet ./...\n"

fmt:
	@$(GO) fmt ./...
	@printf "  $(C_GREEN)✓$(C_RESET) go fmt ./...\n"

fmt-check:
	@files="$$(gofmt -l . | grep -v '^$$' || true)"; \
	if [ -n "$$files" ]; then \
		printf "  $(C_RED)✗$(C_RESET) unformatted files:\n$$files\n"; \
		exit 1; \
	fi; \
	printf "  $(C_GREEN)✓$(C_RESET) gofmt clean\n"

check: fmt-check vet test
	@printf "  $(C_GREEN)✓$(C_RESET) all checks passed\n"

smoke: build
	@./tests/cli_smoke.sh ./$(BUILD_PATH)/$(APP_NAME)

run:
	@$(GO) run $(MAIN_PATH)

globe:
	@$(GO) run $(MAIN_PATH) globe

demo:
	@$(GO) run $(MAIN_PATH) demo --once --width 120 --height 40 --plain

layers:
	@$(GO) run $(MAIN_PATH) layers --demo --all

feeds:
	@$(GO) run $(MAIN_PATH) feeds --demo

brief:
	@$(GO) run $(MAIN_PATH) brief --demo --out auto

watch:
	@$(GO) run $(MAIN_PATH) watch --demo --once

theme:
	@$(GO) run $(MAIN_PATH) theme

man:
	@$(GO) run $(MAIN_PATH) man

# Screenshots are generated from the same renderer the TUI uses, so they cannot
# drift from the real output. Requires rsvg-convert for PNG (optional).
assets: build
	@mkdir -p assets
	@./$(BUILD_PATH)/$(APP_NAME) demo --once --width 150 --height 44 --svg assets/console.svg >/dev/null
	@./$(BUILD_PATH)/$(APP_NAME) demo --once --width 132 --height 40 --mode nvg --svg assets/nvg.svg >/dev/null
	@./$(BUILD_PATH)/$(APP_NAME) demo --once --width 132 --height 40 --mode flir --svg assets/flir.svg >/dev/null
	@./$(BUILD_PATH)/$(APP_NAME) demo --once --width 120 --height 36 --mode crt --svg assets/crt.svg >/dev/null
	@chmod 644 assets/*.svg 2>/dev/null || true
	@if command -v rsvg-convert >/dev/null 2>&1; then \
		for f in console nvg flir crt; do rsvg-convert -w 1600 -o assets/$$f.png assets/$$f.svg; done; \
	fi
	@printf "  $(C_GREEN)✓$(C_RESET) assets/console.svg + nvg/flir/crt\n"

# Inputs come from the upstreams documented in the README. They are not
# fetched during a normal build: generated output is committed. Port and camera
# exports are provider-specific; place them in .cache/ if you want to rebuild
# those two catalogs.
data-inputs:
	@mkdir -p .cache
	@curl -fsSL -o .cache/ne_110m_land.geojson https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_110m_land.geojson
	@curl -fsSL -o .cache/airports.csv https://davidmegginson.github.io/ourairports-data/airports.csv
	@printf "  $(C_GREEN)✓$(C_RESET) land + airports in .cache/ (ports/cameras optional)\n"

data: data-inputs
	@$(GO) run ./tools/genmask -in .cache/ne_110m_land.geojson -out internal/data/worldmask.bin
	@$(GO) run ./tools/gencatalog -dir .cache -out internal/data/catalogs

cross-build:
	@mkdir -p $(BUILD_PATH)
	@for target in \
		darwin/amd64 darwin/arm64 \
		linux/amd64 linux/arm64 linux/arm \
		windows/amd64 windows/arm64 \
		android/arm64 freebsd/amd64; do \
		os=$${target%/*}; arch=$${target#*/}; \
		out="$(BUILD_PATH)/$(APP_NAME)-$$os-$$arch"; \
		[ "$$os" = "windows" ] && out="$$out.exe"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch \
			$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o "$$out" $(MAIN_PATH) || exit 1; \
		printf "  $(C_GREEN)✓$(C_RESET) %s\n" "$$out"; \
	done
