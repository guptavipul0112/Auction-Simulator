.PHONY: build test race lint clean run verify fuzz

BIN       := auction-sim
BUILD_DIR := build
GO        ?= go

build:
	$(GO) build -o $(BUILD_DIR)/$(BIN) ./cmd/auction-sim

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

lint:
	$(GO) vet ./...

clean:
	rm -rf $(BUILD_DIR) outputs/

run: build
	./$(BUILD_DIR)/$(BIN) run --config configs/default.json --cpuprofile

verify: build
	./$(BUILD_DIR)/$(BIN) verify --dir outputs/$(shell ls -t outputs/ 2>/dev/null | head -1)

fuzz:
	$(GO) test -fuzz=FuzzConfigLoad ./internal/config/ -fuzztime=30s
