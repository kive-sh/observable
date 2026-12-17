variable "IMAGE_REGISTRY" {
  default = "192.168.1.195:40000/kive"
}

variable "PLATFORMS" {
  default = "linux/amd64"
}

variable "BASE_IMAGE" {
  description = "Required by image_factory; ClickHouse packages from CLICKHOUSE_SOURCE_IMAGE"
}

variable "CLICKHOUSE_SOURCE_IMAGE" {
  default = "clickhouse:26.8@sha256:47ef918e86854015f4e75848fe37f893808dd379055b0fcab1adcde583e693d4"
}

variable "IMAGE_VERSION" {
  default = "26.8-golden2"
}

group "default" {
  targets = ["clickhouse"]
}

target "clickhouse" {
  context    = "."
  dockerfile = "Containerfile"
  labels = {
    "org.opencontainers.image.source" = "https://github.com/kive-sh/observable"
  }
  args = {
    BASE_IMAGE               = BASE_IMAGE
    CLICKHOUSE_SOURCE_IMAGE  = CLICKHOUSE_SOURCE_IMAGE
  }
  tags = [
    "${IMAGE_REGISTRY}/clickhouse:${IMAGE_VERSION}",
    "${IMAGE_REGISTRY}/clickhouse:latest",
  ]
  platforms = split(",", PLATFORMS)
}
