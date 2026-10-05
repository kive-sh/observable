.DEFAULT_GOAL := build

IMAGE_REGISTRY ?= 192.168.1.195:40000/kive
IMAGE_VERSION ?= 26.8-golden1
PLATFORMS ?= linux/amd64
CLICKHOUSE_SOURCE_IMAGE ?= clickhouse:26.8@sha256:47ef918e86854015f4e75848fe37f893808dd379055b0fcab1adcde583e693d4
BASE_IMAGE ?=

.PHONY: check-base print build ci push

check-base:
	@test -n "$(BASE_IMAGE)" || { \
		echo "BASE_IMAGE is required; use an approved UBI-compatible image digest" >&2; \
		exit 1; \
	}

print: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	CLICKHOUSE_SOURCE_IMAGE="$(CLICKHOUSE_SOURCE_IMAGE)" \
	docker buildx bake clickhouse --print

build: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	CLICKHOUSE_SOURCE_IMAGE="$(CLICKHOUSE_SOURCE_IMAGE)" \
	docker buildx bake clickhouse --load

ci: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	CLICKHOUSE_SOURCE_IMAGE="$(CLICKHOUSE_SOURCE_IMAGE)" \
	docker buildx bake clickhouse --set "*.output=type=cacheonly"

push: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	CLICKHOUSE_SOURCE_IMAGE="$(CLICKHOUSE_SOURCE_IMAGE)" \
	docker buildx bake clickhouse --push
