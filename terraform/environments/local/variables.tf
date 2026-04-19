variable "environment" {
  description = "Deployment environment (local, dev, staging, prod)"
  type        = string
  default     = "local"
}

variable "project_name" {
  description = "Short project identifier used in resource names"
  type        = string
  default     = "eip"
}

variable "azure_region" {
  description = "Azure region short name used in resource names"
  type        = string
  default     = "eastus"
}

variable "key_vault_name" {
  description = "Name of the admin-owned Key Vault (pre-created, not managed by this Terraform)"
  type        = string
  default     = "eip-dev-kv-shared"
}

variable "key_vault_resource_group" {
  description = "Resource group of the admin-owned Key Vault"
  type        = string
  default     = "eip-dev-rg-shared"
}
