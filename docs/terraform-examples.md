---
title: Terraform Examples
nav_order: 3
---

# Terraform Examples

Six standalone examples live under `terraform/examples/`. Each one is fully self-contained — you can run any single example without touching the others.

---

## How the examples are structured

Every example directory has the same four files:

```
terraform/examples/03_key_vault/
  variables.tf      declares every input: type, description, default
  providers.tf      wires variables into the azurerm provider block
  main.tf           the actual resources
  terraform.tfvars  your local values — this is the only file you need to edit
```

You never need to touch `variables.tf` or `providers.tf`. Open `terraform.tfvars`, change what you want, then apply.

---

## The one required environment variable

The `azurerm` provider SDK reads `ARM_ENDPOINT` before the provider block is evaluated — it cannot be set inside the Terraform config. It must be in your shell environment.

**If you use the Makefile, this is set for you automatically.** If you run Terraform directly, set it first:

```bash
export ARM_ENDPOINT=http://localhost:8080
```

---

## Available examples

### 01 — Subscription

**Directory:** `terraform/examples/01_subscription`

Reads the mock subscription and outputs its ID. Good for a sanity check that the provider is connected.

```bash
make tf-01
make tf-destroy-01
```

---

### 02 — Resource Group

**Directory:** `terraform/examples/02_resource_group`

Provisions a resource group.

```bash
make tf-02
make tf-destroy-02
```

`terraform.tfvars`:

```hcl
subscription_id = "00000000-0000-0000-0000-000000000002"
tenant_id       = "00000000-0000-0000-0000-000000000001"
client_id       = "tflocalarm-client"
client_secret   = "tflocalarm-secret"
location        = "eastus"
prefix          = "demo"
```

---

### 03 — Key Vault

**Directory:** `terraform/examples/03_key_vault`

Provisions a resource group and a Key Vault with soft-delete enabled.

```bash
make tf-03
make tf-destroy-03
```

`terraform.tfvars`:

```hcl
subscription_id            = "00000000-0000-0000-0000-000000000002"
tenant_id                  = "00000000-0000-0000-0000-000000000001"
client_id                  = "tflocalarm-client"
client_secret              = "tflocalarm-secret"
location                   = "eastus"
prefix                     = "demo"
kv_sku                     = "standard"
soft_delete_retention_days = 90
```

Verify after apply:

```bash
curl "http://localhost:8080/subscriptions/00000000-0000-0000-0000-000000000002/resourceGroups/demo-rg/providers/Microsoft.KeyVault/vaults/demo-kv"
```

---

### 04 — Logic App

**Directory:** `terraform/examples/04_logic_app`

Provisions a resource group and a Logic App workflow.

```bash
make tf-04
make tf-destroy-04
```

`terraform.tfvars`:

```hcl
subscription_id = "00000000-0000-0000-0000-000000000002"
tenant_id       = "00000000-0000-0000-0000-000000000001"
client_id       = "tflocalarm-client"
client_secret   = "tflocalarm-secret"
location        = "eastus"
prefix          = "demo"
```

---

### 05 — Function App

**Directory:** `terraform/examples/05_function_app`

Provisions a resource group, Application Insights, App Service Plan (Consumption), and a Linux Function App. This is the most complex example — it mirrors the full set of dependencies a real Function App requires.

```bash
make tf-05
make tf-destroy-05
```

`terraform.tfvars`:

```hcl
subscription_id      = "00000000-0000-0000-0000-000000000002"
tenant_id            = "00000000-0000-0000-0000-000000000001"
client_id            = "tflocalarm-client"
client_secret        = "tflocalarm-secret"
location             = "eastus"
prefix               = "demo"
storage_account_name = "demolocalstore"
```

---

### 06 — Event Hub

**Directory:** `terraform/examples/06_event_hub`

Provisions a resource group, Event Hub Namespace, Event Hub, and Consumer Group.

```bash
make tf-06
make tf-destroy-06
```

`terraform.tfvars`:

```hcl
subscription_id   = "00000000-0000-0000-0000-000000000002"
tenant_id         = "00000000-0000-0000-0000-000000000001"
client_id         = "tflocalarm-client"
client_secret     = "tflocalarm-secret"
location          = "eastus"
prefix            = "demo"
eh_sku            = "Standard"
partition_count   = 4
message_retention = 7
```

---

## Running examples without the Makefile

If you prefer to run Terraform directly, the steps are the same for every example:

```bash
export ARM_ENDPOINT=http://localhost:8080

cd terraform/examples/05_function_app
terraform init
terraform plan
terraform apply
terraform destroy
```

---

## Running multiple examples at the same time

The server holds all resources in a single in-memory store. If you apply multiple examples simultaneously, their resource names might collide if they use the same `prefix`. Change `prefix` in each example's `terraform.tfvars` to keep them separate:

```hcl
# 03_key_vault/terraform.tfvars
prefix = "kv-test"

# 05_function_app/terraform.tfvars
prefix = "func-test"
```

---

## Full environment (all resources together)

For a complete setup with all resource types provisioned together and the topology visualizer in sync, use the `local` environment instead of the individual examples:

```bash
terraform -chdir=terraform/environments/local init
make tf-apply ENV=local
```

See [Topology Visualizer](topology-visualizer) for what this unlocks.
