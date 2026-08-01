variable "IMAGE_REGISTRY" {
  default = "192.168.1.195:40000/kive"
}

variable "PLATFORMS" {
  default = "linux/amd64"
}

variable "BASE_IMAGE" {
  description = "Required UBI-compatible organizational golden image"
}

variable "COROOT_SOURCE_IMAGE" {
  default = "ghcr.io/coroot/coroot-node-agent:1.34.2@sha256:fae4a0a9d35a9d9ed9cbb0d313abc25a60f2673907c4d047357140df93fc20b7"
}

variable "IMAGE_VERSION" {
  default = "1.34.2-golden1"
}

group "default" {
  targets = ["coroot_node_agent"]
}

target "coroot_node_agent" {
  context    = "."
  dockerfile = "Containerfile"
  args = {
    BASE_IMAGE          = BASE_IMAGE
    COROOT_SOURCE_IMAGE = COROOT_SOURCE_IMAGE
  }
  tags = [
    "${IMAGE_REGISTRY}/coroot_node_agent:${IMAGE_VERSION}",
    "${IMAGE_REGISTRY}/coroot_node_agent:latest",
  ]
  platforms = split(",", PLATFORMS)
}
