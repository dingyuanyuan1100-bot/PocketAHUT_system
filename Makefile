.DEFAULT_GOAL := help

# 构建入口统一委托给 [`build/main.go`](build/main.go:1)。
BUILD_TOOL := go run ./build

.PHONY: \
	help \
	deps \
	admin-install \
	admin-build \
	backend-build \
	backend-build-cross \
	build \
	build-all \
	run \
	test \
	fmt \
	clean \
	clean-admin

help:
	$(BUILD_TOOL) help

deps:
	$(BUILD_TOOL) deps

admin-install:
	$(BUILD_TOOL) admin-install

admin-build:
	$(BUILD_TOOL) admin-build

backend-build:
	$(BUILD_TOOL) backend-build

backend-build-cross:
	$(BUILD_TOOL) backend-build-cross

build:
	$(BUILD_TOOL) build

build-all:
	$(BUILD_TOOL) build-all

run:
	$(BUILD_TOOL) run

test:
	$(BUILD_TOOL) test

fmt:
	$(BUILD_TOOL) fmt

clean:
	$(BUILD_TOOL) clean

clean-admin:
	$(BUILD_TOOL) clean-admin
