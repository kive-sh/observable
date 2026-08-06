.DEFAULT_GOAL := build

IMAGE_REGISTRY ?= 192.168.1.195:40000/kive
IMAGE_VERSION ?= 2.55.1-golden1
PLATFORMS ?= linux/amd64
PROMETHEUS_SOURCE_IMAGE ?= prom/prometheus:v2.55.1@sha256:b1935d181b6dd8e9c827705e89438815337e1b10ae35605126f05f44e5c6940f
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
	PROMETHEUS_SOURCE_IMAGE="$(PROMETHEUS_SOURCE_IMAGE)" \
	docker buildx bake prometheus --print

build: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	PROMETHEUS_SOURCE_IMAGE="$(PROMETHEUS_SOURCE_IMAGE)" \
	docker buildx bake prometheus --load

# Multi-arch bake without --load/--push (CI PR validation).
ci: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	PROMETHEUS_SOURCE_IMAGE="$(PROMETHEUS_SOURCE_IMAGE)" \
	docker buildx bake prometheus --set "*.output=type=cacheonly"

push: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	PROMETHEUS_SOURCE_IMAGE="$(PROMETHEUS_SOURCE_IMAGE)" \
	docker buildx bake prometheus --push
