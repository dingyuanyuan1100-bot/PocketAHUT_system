.DEFAULT_GOAL := help

.PHONY: help deps deps-admin deps-front admin-install front-install \
	admin-build front-build front-build-h5 front-build-app front-build-weixin front-gen-api \
	frontend-build backend-build backend-build-cross build build-all run clean clean-front clean-admin test fmt

BUILD_TOOL := go run ./build

help:
	$(BUILD_TOOL) help

deps:
	$(BUILD_TOOL) deps

deps-admin:
	$(BUILD_TOOL) deps-admin

deps-front:
	$(BUILD_TOOL) deps-front

admin-install:
	$(BUILD_TOOL) admin-install

front-install:
	$(BUILD_TOOL) front-install

front-gen-api:
	$(BUILD_TOOL) front-gen-api

admin-build:
	$(BUILD_TOOL) admin-build

front-build:
	$(BUILD_TOOL) front-build

front-build-h5:
	$(BUILD_TOOL) front-build-h5

front-build-app:
	$(BUILD_TOOL) front-build-app

front-build-weixin:
	$(BUILD_TOOL) front-build-weixin

frontend-build:
	$(BUILD_TOOL) frontend-build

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

clean-front:
	$(BUILD_TOOL) clean-front
