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

variable "app_service_sku" {
  description = "App Service Plan SKU name"
  type        = string
  default     = "Y1"
}

variable "storage_account_name" {
  description = "Storage account name for the Function App"
  type        = string
  default     = "demostorage"
}

variable "storage_account_key" {
  description = "Storage account access key"
  type        = string
  sensitive   = true
  default     = "mock-access-key"
}
