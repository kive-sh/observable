.DEFAULT_GOAL := build

IMAGE_REGISTRY ?= 192.168.1.195:40000/kive
IMAGE_VERSION ?= 1.34.2-golden2
PLATFORMS ?= linux/amd64
BASE_IMAGE ?=
COROOT_VERSION ?= v1.34.2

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
	COROOT_VERSION="$(COROOT_VERSION)" \
	docker buildx bake coroot_node_agent --print

build: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	COROOT_VERSION="$(COROOT_VERSION)" \
	docker buildx bake coroot_node_agent --load

# Multi-arch bake without --load/--push (CI PR validation).
ci: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	COROOT_VERSION="$(COROOT_VERSION)" \
	docker buildx bake coroot_node_agent --set "*.output=type=cacheonly"

push: check-base
	BASE_IMAGE="$(BASE_IMAGE)" \
	IMAGE_REGISTRY="$(IMAGE_REGISTRY)" \
	IMAGE_VERSION="$(IMAGE_VERSION)" \
	PLATFORMS="$(PLATFORMS)" \
	COROOT_VERSION="$(COROOT_VERSION)" \
	docker buildx bake coroot_node_agent --push
