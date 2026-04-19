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

variable "namespace_sku" {
  description = "Event Hub Namespace SKU: Basic, Standard, or Premium"
  type        = string
  default     = "Standard"
}

variable "namespace_capacity" {
  description = "Throughput units for the namespace"
  type        = number
  default     = 1
}

variable "eventhub_partition_count" {
  description = "Number of partitions for the Event Hub"
  type        = number
  default     = 4
}

variable "eventhub_message_retention" {
  description = "Number of days to retain messages"
  type        = number
  default     = 7
}
