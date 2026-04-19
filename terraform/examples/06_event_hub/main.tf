resource "azurerm_resource_group" "rg" {
  name     = "${var.prefix}-rg"
  location = var.location
}

resource "azurerm_eventhub_namespace" "ehns" {
  name                = "${var.prefix}-ehns"
  location            = azurerm_resource_group.rg.location
  resource_group_name = azurerm_resource_group.rg.name
  sku                 = var.namespace_sku
  capacity            = var.namespace_capacity
}

resource "azurerm_eventhub" "eh" {
  name                = "${var.prefix}-eh"
  namespace_name      = azurerm_eventhub_namespace.ehns.name
  resource_group_name = azurerm_resource_group.rg.name
  partition_count     = var.eventhub_partition_count
  message_retention   = var.eventhub_message_retention
}

resource "azurerm_eventhub_consumer_group" "cg" {
  name                = "${var.prefix}-cg"
  namespace_name      = azurerm_eventhub_namespace.ehns.name
  eventhub_name       = azurerm_eventhub.eh.name
  resource_group_name = azurerm_resource_group.rg.name
}

output "namespace_id" {
  value = azurerm_eventhub_namespace.ehns.id
}

output "eventhub_id" {
  value = azurerm_eventhub.eh.id
}

output "consumer_group_id" {
  value = azurerm_eventhub_consumer_group.cg.id
}
