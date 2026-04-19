---
title: Configuration
nav_order: 5
---

# Configuration

---

## Server environment variables

The server reads two environment variables at startup. The defaults match the values pre-filled in every `terraform.tfvars`, so you can start the server with no configuration and everything works out of the box.

| Variable | Default | Description |
|---|---|---|
| `TFLOCALARM_TENANT_ID` | `00000000-0000-0000-0000-000000000001` | Tenant ID seeded into the in-memory store and returned by the OAuth2 endpoint |
| `TFLOCALARM_SUBSCRIPTION_ID` | `00000000-0000-0000-0000-000000000002` | Subscription ID seeded into the in-memory store |

### Using custom IDs

```bash
TFLOCALARM_TENANT_ID=my-tenant-id \
TFLOCALARM_SUBSCRIPTION_ID=my-subscription-id \
./tflocalarm
```

Or with Docker:

```yaml
# docker-compose.yml
environment:
  TFLOCALARM_TENANT_ID: "my-tenant-id"
  TFLOCALARM_SUBSCRIPTION_ID: "my-subscription-id"
```

If you change these, update the matching values in every `terraform.tfvars` you use:

```hcl
tenant_id       = "my-tenant-id"
subscription_id = "my-subscription-id"
```

---

## ARM_ENDPOINT

The `azurerm` provider SDK reads `ARM_ENDPOINT` before Terraform evaluates the provider block — it cannot be set inside a `.tf` file. It must be in your shell environment or set inline.

The Makefile sets it automatically for all `make tf-*` targets. If you run Terraform directly, set it first:

```bash
export ARM_ENDPOINT=http://localhost:8080
```

Or inline per command:

```bash
ARM_ENDPOINT=http://localhost:8080 terraform apply
```

---

## Terraform provider block

Every `providers.tf` in the examples uses `skip_provider_registration = true` so Terraform does not try to call provider registration endpoints that are not implemented:

```hcl
provider "azurerm" {
  features {}
  subscription_id           = var.subscription_id
  tenant_id                 = var.tenant_id
  client_id                 = var.client_id
  client_secret             = var.client_secret
  skip_provider_registration = true
  use_cli                   = false
  use_msi                   = false
  use_oidc                  = false
}
```

`use_cli = false`, `use_msi = false`, and `use_oidc = false` prevent the provider from falling back to real Azure authentication.

---

## Server port

The server runs on port `8080`. This is hardcoded in `internal/server/server.go`. To change it, edit `DefaultConfig()`:

```go
func DefaultConfig() Config {
    return Config{
        Port: 9090,   // change here
        ...
    }
}
```

Then update `ARM_ENDPOINT` to match:

```bash
export ARM_ENDPOINT=http://localhost:9090
```

---

## State lifetime

All state is in-memory. When the server process exits, all provisioned resources are gone. This is intentional — tflocalarm is a development tool, not a persistent store.

If you need to reprovision from scratch:

1. Restart the server: `make run`
2. Re-apply Terraform: `make tf-apply ENV=local` or `make tf-03` etc.
