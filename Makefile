BINARY_NAME=task
BUILD_DIR=bin

build:
    go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/task

.PHONY: build