variable "subscription_id" {
  description = "Mock subscription ID used by tflocalarm"
  type        = string
}

variable "tenant_id" {
  description = "Mock tenant ID used by tflocalarm"
  type        = string
}

variable "client_id" {
  description = "Mock client ID used by tflocalarm"
  type        = string
}

variable "client_secret" {
  description = "Mock client secret used by tflocalarm"
  type        = string
  sensitive   = true
}
