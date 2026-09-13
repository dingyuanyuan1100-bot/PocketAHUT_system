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
	lint \
	lint-new \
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

# lint 跑全量规范检查（.golangci.yml 契约，v2 格式），含存量技术债。
# 需 golangci-lint v2（v1 读不了 version: "2" 配置，且其二进制会被 go.mod 的 go 1.26 目标拒绝）。
lint:
	golangci-lint run --timeout 10m ./...

# lint-new 只检查相对 HEAD 的新增/修改代码，用于提交前快速自检。
lint-new:
	golangci-lint run --timeout 10m --new-from-rev=HEAD ./...

fmt:
	$(BUILD_TOOL) fmt

clean:
	$(BUILD_TOOL) clean

clean-admin:
	$(BUILD_TOOL) clean-admin

clean-frontends:
	$(BUILD_TOOL) clean-frontends
