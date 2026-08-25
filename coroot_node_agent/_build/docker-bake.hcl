variable "IMAGE_REGISTRY" {
  default = "192.168.1.195:40000/kive"
}

variable "PLATFORMS" {
  default = "linux/amd64"
}

variable "BASE_IMAGE" {
  description = "Required UBI-compatible organizational golden image"
}

variable "COROOT_VERSION" {
  default = "v1.34.2"
}

variable "IMAGE_VERSION" {
  default = "1.34.2-golden2"
}

group "default" {
  targets = ["coroot_node_agent"]
}

target "coroot_node_agent" {
  context    = "."
  dockerfile = "Containerfile"
  args = {
    BASE_IMAGE     = BASE_IMAGE
    COROOT_VERSION = COROOT_VERSION
    VERSION        = IMAGE_VERSION
  }
  tags = [
    "${IMAGE_REGISTRY}/coroot_node_agent:${IMAGE_VERSION}",
    "${IMAGE_REGISTRY}/coroot_node_agent:latest",
  ]
  platforms = split(",", PLATFORMS)
}
