variable "IMAGE_REGISTRY" {
  default = "192.168.1.195:40000/kive"
}

variable "PLATFORMS" {
  default = "linux/amd64"
}

variable "BASE_IMAGE" {
  description = "Required UBI-compatible organizational golden image"
}

variable "OTEL_SOURCE_IMAGE" {
  default = "otel/opentelemetry-collector-contrib:0.157.0@sha256:4eb842091c796156d4d3c994eb22ba793590f5723719dbf6b8436cb4dfc17f48"
}

variable "IMAGE_VERSION" {
  default = "0.157.0-golden1"
}

group "default" {
  targets = ["otel_collector"]
}

target "otel_collector" {
  context    = "."
  dockerfile = "Containerfile"
  args = {
    BASE_IMAGE        = BASE_IMAGE
    OTEL_SOURCE_IMAGE = OTEL_SOURCE_IMAGE
  }
  tags = [
    "${IMAGE_REGISTRY}/otel_collector:${IMAGE_VERSION}",
    "${IMAGE_REGISTRY}/otel_collector:latest",
  ]
  platforms = split(",", PLATFORMS)
}
