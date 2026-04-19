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

variable "location" {
  description = "Azure region"
  type        = string
  default     = "eastus"
}

variable "prefix" {
  description = "Naming prefix for all resources"
  type        = string
  default     = "demo"
}

variable "workflow_state" {
  description = "Initial state of the Logic App: Enabled or Disabled"
  type        = string
  default     = "Enabled"
}
