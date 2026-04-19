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

variable "kv_sku" {
  description = "Key Vault SKU: standard or premium"
  type        = string
  default     = "standard"
}

variable "soft_delete_retention_days" {
  description = "Number of days to retain soft-deleted vaults"
  type        = number
  default     = 90
}
