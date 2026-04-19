locals {
  rg = "${var.project_name}-${var.environment}-rg"

  la_order_processing_name = "${var.project_name}-${var.environment}-la-order-processing-${var.azure_region}"
  la_inventory_sync_name   = "${var.project_name}-${var.environment}-la-inventory-sync-${var.azure_region}"

  fa_shared_name           = "${var.project_name}-${var.environment}-fa-shared-${var.azure_region}"
  fa_order_processing_name = "${var.project_name}-${var.environment}-fa-order-processing-${var.azure_region}"
  fa_inventory_sync_name   = "${var.project_name}-${var.environment}-fa-inventory-sync-${var.azure_region}"
}

output "topology" {
  description = "EIP resource topology — consumed by visualizer script"
  value = {
    environment = var.environment
    project     = var.project_name
    region      = var.azure_region

    logic_apps = {
      order_processing = {
        name      = local.la_order_processing_name
        type      = "logic-app"
        group     = local.rg
        plan      = "WS1 Premium"
        workflows = ["new-order-intake", "order-validation", "fulfillment-router", "customer-notification"]
      }
      inventory_sync = {
        name      = local.la_inventory_sync_name
        type      = "logic-app"
        group     = local.rg
        plan      = "WS1 Premium"
        workflows = ["inventory-poller", "stock-level-processor", "replenishment-trigger"]
      }
    }

    function_apps = {
      shared = {
        name      = local.fa_shared_name
        type      = "function-app"
        group     = local.rg
        plan      = "EP1 Premium"
        functions = ["PayloadTransformer", "AuditLogger", "AwsSqsConnector", "AwsS3Connector"]
        shared    = true
      }
      order_processing = {
        name      = local.fa_order_processing_name
        type      = "function-app"
        group     = local.rg
        plan      = "Y1 Consumption"
        functions = ["OrderValidator"]
        shared    = false
      }
      inventory_sync = {
        name      = local.fa_inventory_sync_name
        type      = "function-app"
        group     = local.rg
        plan      = "Y1 Consumption"
        functions = ["StockCalculator"]
        shared    = false
      }
    }

    key_vault = {
      name           = var.key_vault_name
      resource_group = var.key_vault_resource_group
      type           = "key-vault"
      admin_owned    = true
      plan           = "Standard SKU"
      secrets = [
        "aws-account-a-sqs-access-key-id",
        "aws-account-a-sqs-secret-access-key",
        "aws-account-a-sqs-region",
        "aws-account-b-sqs-access-key-id",
        "aws-account-b-sqs-secret-access-key",
        "aws-account-b-sqs-region",
        "aws-account-b-s3-access-key-id",
        "aws-account-b-s3-secret-access-key",
        "aws-account-b-s3-region",
        "aws-account-c-sqs-access-key-id",
        "aws-account-c-sqs-secret-access-key",
        "aws-account-c-sqs-region"
      ]
    }

    aws_accounts = {
      account_a = {
        id       = "aws-a"
        label    = "AWS Account A"
        sublabel = "Orders — SQS only"
        region   = "us-east-1"
        resources = {
          sqs = ["standard-fulfillment", "express-fulfillment", "international-fulfillment", "b2b-fulfillment", "partial-orders"]
          s3  = []
        }
      }
      account_b = {
        id       = "aws-b"
        label    = "AWS Account B"
        sublabel = "Inventory — SQS + S3"
        region   = "us-east-1"
        resources = {
          sqs = ["critical-restock", "standard-restock", "purchase-orders"]
          s3  = ["inventory-updates", "inventory-archive", "seasonal-forecasts", "subscription-orders", "notification-archive"]
        }
      }
      account_c = {
        id       = "aws-c"
        label    = "AWS Account C"
        sublabel = "Notifications — SQS only"
        region   = "us-east-1"
        resources = {
          sqs = ["notifications", "digital-delivery", "urgent-alerts"]
          s3  = []
        }
      }
    }

    connections = [
      { from = local.la_order_processing_name, to = local.fa_shared_name,           type = "function-call", label = "calls shared functions",          bidirectional = false },
      { from = local.la_order_processing_name, to = local.fa_order_processing_name, type = "function-call", label = "calls OrderValidator",             bidirectional = false },
      { from = local.la_order_processing_name, to = "key-vault",                    type = "key-vault",     label = "reads KEY_VAULT_URI",              bidirectional = false },
      { from = local.la_order_processing_name, to = "aws-a",                        type = "sqs",           label = "sends to fulfillment queues",      bidirectional = false },
      { from = local.la_order_processing_name, to = "aws-b",                        type = "s3",            label = "writes subscription orders",       bidirectional = false },
      { from = local.la_order_processing_name, to = "aws-c",                        type = "sqs",           label = "sends notifications",              bidirectional = false },
      { from = local.la_inventory_sync_name,   to = local.fa_shared_name,           type = "function-call", label = "calls shared functions",          bidirectional = false },
      { from = local.la_inventory_sync_name,   to = local.fa_inventory_sync_name,   type = "function-call", label = "calls StockCalculator",            bidirectional = false },
      { from = local.la_inventory_sync_name,   to = "key-vault",                    type = "key-vault",     label = "reads KEY_VAULT_URI",              bidirectional = false },
      { from = local.la_inventory_sync_name,   to = "aws-b",                        type = "sqs",           label = "sends restock messages",           bidirectional = false },
      { from = local.la_inventory_sync_name,   to = "aws-b",                        type = "s3",            label = "reads and writes inventory files", bidirectional = true  },
      { from = local.la_inventory_sync_name,   to = "aws-c",                        type = "sqs",           label = "sends urgent alerts",              bidirectional = false },
      { from = local.fa_shared_name,           to = "key-vault",                    type = "key-vault",     label = "reads AWS credentials at runtime", bidirectional = false },
      { from = local.fa_shared_name,           to = "aws-a",                        type = "sqs",           label = "SQS connector Account A",          bidirectional = true  },
      { from = local.fa_shared_name,           to = "aws-b",                        type = "sqs",           label = "SQS connector Account B",          bidirectional = true  },
      { from = local.fa_shared_name,           to = "aws-b",                        type = "s3",            label = "S3 connector Account B",           bidirectional = true  },
      { from = local.fa_shared_name,           to = "aws-c",                        type = "sqs",           label = "SQS connector Account C",          bidirectional = true  },
      { from = local.fa_order_processing_name, to = "key-vault",                    type = "key-vault",     label = "KEY_VAULT_URI app setting",        bidirectional = false },
      { from = local.fa_inventory_sync_name,   to = "key-vault",                    type = "key-vault",     label = "KEY_VAULT_URI app setting",        bidirectional = false }
    ]
  }
}
