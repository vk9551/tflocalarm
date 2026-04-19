resource "azurerm_resource_group" "rg" {
  name     = "${var.prefix}-rg"
  location = var.location
}

resource "azurerm_logic_app_workflow" "la" {
  name                = "${var.prefix}-logic"
  location            = azurerm_resource_group.rg.location
  resource_group_name = azurerm_resource_group.rg.name

  parameters = {
    "$connections" = jsonencode({})
  }

  tags = {
    environment = "local"
  }
}

output "logic_app_id" {
  value = azurerm_logic_app_workflow.la.id
}

output "access_endpoint" {
  value = azurerm_logic_app_workflow.la.access_endpoint
}
