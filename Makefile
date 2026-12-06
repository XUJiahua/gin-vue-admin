SHELL = /bin/bash

#SCRIPT_DIR         = $(shell pwd)/etc/script
# Canonical Starter artifacts: embedded Vue dist + starterd/starterctl.
IMAGE_NAME          ?= starter
TAGS_OPT            ?= review
STARTER_RELEASE_DIR ?= $(CURDIR)/starter-release

.PHONY: build image images build-web-local build-local build-image-starter

build:
	cd web && corepack pnpm install --frozen-lockfile
	STARTER_RELEASE_DIR="$(STARTER_RELEASE_DIR)" bash scripts/build-starter-release.sh

# Development-only frontend compilation. Production always embeds dist in starterd.
build-web-local:
	cd web && corepack pnpm install --frozen-lockfile && corepack pnpm run build

build-local: build

build-image-starter: build
	docker build -t ${IMAGE_NAME}:${TAGS_OPT} "$(STARTER_RELEASE_DIR)"

image: build-image-starter
images: build-image-starter
