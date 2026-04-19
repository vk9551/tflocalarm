data "azurerm_subscription" "this" {}

output "subscription_id" {
  value = data.azurerm_subscription.this.subscription_id
}

output "display_name" {
  value = data.azurerm_subscription.this.display_name
}

output "tenant_id" {
  value = data.azurerm_subscription.this.tenant_id
}
