.DEFAULT_GOAL := build

IMAGE_REGISTRY ?= 192.168.1.195:40000/kive
IMAGE_VERSION ?= 0.157.0-golden1
PLATFORMS ?= linux/amd64
OTEL_SOURCE_IMAGE ?= otel/opentelemetry-collector-contrib:0.157.0@sha256:4eb842091c796156d4d3c994eb22ba793590f5723719dbf6b8436cb4dfc17f48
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
	OTEL_SOURCE_IMAGE="$(OTEL_SOURCE_IMAGE)" \
	docker buildx bake otel_collector --print

build: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	OTEL_SOURCE_IMAGE="$(OTEL_SOURCE_IMAGE)" \
	docker buildx bake otel_collector --load

# Multi-arch bake without --load/--push (CI PR validation).
ci: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	OTEL_SOURCE_IMAGE="$(OTEL_SOURCE_IMAGE)" \
	docker buildx bake otel_collector --set "*.output=type=cacheonly"

push: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	OTEL_SOURCE_IMAGE="$(OTEL_SOURCE_IMAGE)" \
	docker buildx bake otel_collector --push
