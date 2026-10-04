variable "IMAGE_REGISTRY" {
  default = "192.168.1.195:40000/kive"
}

variable "PLATFORMS" {
  default = "linux/amd64"
}

variable "BASE_IMAGE" {
  description = "Required UBI-compatible organizational golden image"
}

variable "PROMETHEUS_SOURCE_IMAGE" {
  default = "prom/prometheus:v2.55.1@sha256:b1935d181b6dd8e9c827705e89438815337e1b10ae35605126f05f44e5c6940f"
}

variable "PROMETHEUS_UID" {
  default = "65534"
}

variable "PROMETHEUS_GID" {
  default = "65534"
}

variable "IMAGE_VERSION" {
  default = "2.55.1-golden1"
}

group "default" {
  targets = ["prometheus"]
}

target "prometheus" {
  context    = "."
  dockerfile = "Containerfile"
  args = {
    BASE_IMAGE              = BASE_IMAGE
    PROMETHEUS_SOURCE_IMAGE = PROMETHEUS_SOURCE_IMAGE
    PROMETHEUS_UID          = PROMETHEUS_UID
    PROMETHEUS_GID          = PROMETHEUS_GID
  }
  tags = [
    "${IMAGE_REGISTRY}/prometheus:${IMAGE_VERSION}",
    "${IMAGE_REGISTRY}/prometheus:latest",
  ]
  platforms = split(",", PLATFORMS)
}
