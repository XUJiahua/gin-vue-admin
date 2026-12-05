SHELL = /bin/bash

#SCRIPT_DIR         = $(shell pwd)/etc/script
# Canonical Starter artifacts: embedded Vue dist + starterd/starterctl.
IMAGE_NAME          ?= starter
TAGS_OPT            ?= review
STARTER_RELEASE_DIR ?= $(CURDIR)/starter-release
PLUGIN              ?= email

.PHONY: build image images build-web-local build-local build-image-starter

build:
	cd web && corepack pnpm install --frozen-lockfile
	STARTER_RELEASE_DIR="$(abspath $(STARTER_RELEASE_DIR))" bash scripts/build-starter-release.sh

# Development-only frontend compilation. Production always embeds dist in starterd.
build-web-local:
	cd web && corepack pnpm install --frozen-lockfile && corepack pnpm run build

build-local: build

build-image-starter: build
	docker build -t ${IMAGE_NAME}:${TAGS_OPT} "$(abspath $(STARTER_RELEASE_DIR))"

image: build-image-starter
images: build-image-starter

#swagger 文档生成
doc:
	@cd server && swag init

#插件快捷打包： make plugin PLUGIN="这里是插件文件夹名称,默认为email"
plugin:
	if [ -d ".plugin" ];then rm -rf .plugin ; else echo "OK!"; fi && mkdir -p .plugin/${PLUGIN}/{server/plugin,web/plugin} \
	&& if [ -d "server/plugin/${PLUGIN}" ];then cp -r server/plugin/${PLUGIN} .plugin/${PLUGIN}/server/plugin/ ; else echo "OK!"; fi \
	&& if [ -d "web/src/plugin/${PLUGIN}" ];then cp -r web/src/plugin/${PLUGIN} .plugin/${PLUGIN}/web/plugin/ ; else echo "OK!"; fi \
	&& cd .plugin && zip -r ${PLUGIN}.zip ${PLUGIN} && mv ${PLUGIN}.zip ../ && cd ..
