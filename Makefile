APP_NAME := krkn-go-demo
BUILD_DIR := bin

.PHONY: all build run clean

all: build

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/root.go

run: build
	./$(BUILD_DIR)/$(APP_NAME) discover "hello world" --debug

clean:
	rm -rf $(BUILD_DIR)
