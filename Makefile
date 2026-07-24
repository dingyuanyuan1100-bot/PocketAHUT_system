.DEFAULT_GOAL := help

# 构建入口统一委托给 build/main.go
# 先编译再执行，避免 Windows 上 go run 缓存路径报错
BUILD_TOOL := build/build-tool$(shell go env GOEXE)

$(BUILD_TOOL): build/main.go
	go build -o $(BUILD_TOOL) ./build

.PHONY: \
	help \
	linux \
	deps \
	admin-install \
	admin-build \
	status-install \
	status-build \
	backend-build \
	backend-build-cross \
	build \
	build-all \
	run \
	test \
	fmt \
	clean \
	clean-admin \
	clean-frontends

# 所有目标先确保编译构建工具
help linux deps admin-install admin-build status-install status-build backend-build backend-build-cross build build-all run test fmt clean clean-admin clean-frontends: $(BUILD_TOOL)

help:
	$(BUILD_TOOL) help

linux:
	$(BUILD_TOOL) linux

deps:
	$(BUILD_TOOL) deps

admin-install:
	$(BUILD_TOOL) admin-install

admin-build:
	$(BUILD_TOOL) admin-build

status-install:
	$(BUILD_TOOL) status-install

status-build:
	$(BUILD_TOOL) status-build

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

clean-frontends:
	$(BUILD_TOOL) clean-frontends
