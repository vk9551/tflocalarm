# tflocalarm

**[Full documentation →](https://vk9551.github.io/tflocalarm)**

A fully local Azure ARM API emulator that lets `terraform plan` and `terraform apply` run without any real Azure subscription. The `azurerm` Terraform provider talks to this server — it never knows it is talking to a mock.

---

## Table of contents

- [How it works](#how-it-works)
- [Requirements](#requirements)
- [Getting started](#getting-started)
- [Running the topology visualizer](#running-the-topology-visualizer)
- [Terraform examples](#terraform-examples)
- [Using tf-apply with an environment](#using-tf-apply-with-an-environment)
- [Smoke tests](#smoke-tests)
- [Make targets reference](#make-targets-reference)
- [Server configuration](#server-configuration)
- [Supported resources](#supported-resources)
- [Project layout](#project-layout)
- [ARM contract invariants](#arm-contract-invariants)

---

## How it works

tflocalarm starts an HTTP server on port `8080` that implements the Azure ARM REST API: OAuth2 token endpoint, resource groups, Key Vault, Logic Apps, Function Apps, App Insights, Event Hubs, and more. All state lives in memory — no database, no external dependencies.

```
terraform apply
      │
      ▼  ARM_ENDPOINT=http://localhost:8080
tflocalarm (port 8080)
      │
      ▼  in-memory store
  Resources live here until the process exits
```

---

## Requirements

| Tool | Version | Required for |
|---|---|---|
| Go | 1.22+ | building and running the server |
| Terraform | any recent | running the examples |
| Node.js | 18+ | topology visualizer only |
| Docker + docker-compose | any | Docker path only |

Install Terraform on macOS (if you do not have it):

```bash
brew tap hashicorp/tap
brew install hashicorp/tap/terraform
```

---

## Getting started

### Step 1 — clone and build

```bash
git clone https://github.com/vk9551/tflocalarm.git
cd tflocalarm
make build
```

### Step 2 — start the server

Open a terminal and leave it running:

```bash
make run
```

You should see:

```
tflocalarm listening on :8080  tenant=00000000-0000-0000-0000-000000000001  sub=00000000-0000-0000-0000-000000000002
```

### Step 3 — verify the server is up

Open a second terminal and run:

```bash
curl http://localhost:8080/subscriptions
```

Expected response:

```json
{"value":[{"subscriptionId":"00000000-0000-0000-0000-000000000002","displayName":"tflocalarm Dev Subscription","state":"Enabled","tenantId":"00000000-0000-0000-0000-000000000001"}]}
```

---

## Running the topology visualizer

The topology visualizer is a React app that shows all provisioned resources and their connections as an interactive diagram. It reads from a generated file — `ui/topology-visualizer/src/data/topology.js` — that is automatically kept in sync with your Terraform state every time you run `make tf-apply`.

### Prerequisites

Node.js 18+ must be installed. Check with:

```bash
node --version
```

### First-time setup

```bash
# Terminal 1 — server must be running first
make run

# Terminal 2 — apply your environment and start the UI
make tf-apply ENV=local      # applies terraform + regenerates topology.js
make visualize ENV=local     # starts the React dev server
```

Open your browser at **http://localhost:5173**

You will see:
- Three horizontal layers: Logic Apps → Functions & Key Vault → AWS Accounts
- Colour-coded resource cards per type
- SVG connection lines between resources
- Click any card to inspect its details and navigate to connected resources

### After adding or removing resources

Every time you change your Terraform config and apply, `topology.js` updates automatically:

```bash
make tf-apply ENV=local
# → runs terraform apply
# → regenerates topology.js
# → refresh http://localhost:5173 in your browser
```

You do not need to manually edit `topology.js`. It is auto-generated — do not commit it.

### Open the UI without re-applying Terraform

```bash
make open-ui
```

This starts the React dev server using the last generated `topology.js`. Use this when the server is already applied and you just want to reopen the browser tab.

---

## Terraform examples

Each directory under `terraform/examples/` is a standalone example. Pick only what you need — you do not have to run them in order.

| Directory | What it provisions |
|---|---|
| `01_subscription` | Reads and outputs the mock subscription |
| `02_resource_group` | Resource group |
| `03_key_vault` | Resource group + Key Vault |
| `04_logic_app` | Resource group + Logic App workflow |
| `05_function_app` | Resource group + App Insights + App Service Plan + Function App |
| `06_event_hub` | Resource group + Event Hub Namespace + Event Hub + Consumer Group |

### File layout of each example

```
terraform/examples/03_key_vault/
  variables.tf      declares every input with type and description
  providers.tf      wires variables into the azurerm provider block
  main.tf           resources and outputs
  terraform.tfvars  your local values — edit this file
```

### Running an example — Option A: Makefile (recommended)

The Makefile sets `ARM_ENDPOINT` automatically. You do not need to export any environment variables.

```bash
# Terminal 1
make run

# Terminal 2
make tf-03            # init + apply the Key Vault example
make tf-destroy-03    # clean up
```

Replace `03` with the example number you want.

### Running an example — Option B: Terraform directly

If you prefer to run Terraform yourself, set `ARM_ENDPOINT` first:

```bash
export ARM_ENDPOINT=http://localhost:8080

cd terraform/examples/03_key_vault
terraform init
terraform plan
terraform apply
terraform destroy
```

### Customising an example

Open `terraform.tfvars` in the example directory and edit the values:

```hcl
# terraform/examples/03_key_vault/terraform.tfvars
subscription_id = "00000000-0000-0000-0000-000000000002"
tenant_id       = "00000000-0000-0000-0000-000000000001"
client_id       = "tflocalarm-client"
client_secret   = "tflocalarm-secret"

location                   = "eastus"
prefix                     = "myapp"
kv_sku                     = "standard"
soft_delete_retention_days = 90
```

Change `prefix` to avoid name collisions when running multiple examples at the same time.

> **Note:** `subscription_id` and `tenant_id` must match what the server was started with. The defaults match the server defaults — only change them if you set `TFLOCALARM_TENANT_ID` or `TFLOCALARM_SUBSCRIPTION_ID` when starting the server.

---

## Using tf-apply with an environment

`terraform/environments/local/` is a full environment configuration that provisions all resource types together, including the topology output that powers the visualizer.

```bash
# Terminal 1
make run

# Terminal 2 — init the environment first (one time only)
terraform -chdir=terraform/environments/local init

# Apply and auto-regenerate topology
make tf-apply ENV=local
```

After `tf-apply` completes you will see:

```
✓ topology.js updated — refresh http://localhost:5173 if the UI is open
```

### Adding a new resource to the environment

1. Edit `terraform/environments/local/outputs.tf` — add the resource to the `topology` output block
2. Run `make tf-apply ENV=local`
3. Refresh the browser — the new resource appears automatically

---

## Smoke tests

With the server running, run the full curl-based smoke test suite:

```bash
# Terminal 1
make run

# Terminal 2
make smoke-test
```

Expected output:

```
=== tflocalarm Smoke Tests ===
  ✓ oauth token
  ✓ get subscription
  ✓ resource group
  ✓ key vault
  ✓ app insights
  ✓ app service plan
  ✓ function app
  ✓ logic app
  ✓ eventhub namespace
  ✓ eventhub
  ✓ consumer group

=== Results: 11 passed, 0 failed ===
```

---

## Make targets reference

### Server

| Command | What it does |
|---|---|
| `make build` | Compile the binary |
| `make run` | Build and start the server on port 8080 |
| `make test` | Run Go unit tests with race detector |
| `make smoke-test` | Run curl-based integration tests (server must be running) |
| `make docker-up` | Build Docker image and start with docker-compose |
| `make docker-down` | Stop docker-compose |

### Topology visualizer

| Command | What it does |
|---|---|
| `make visualize ENV=local` | Regenerate topology.js from Terraform state and start the UI |
| `make open-ui` | Start the UI using the last generated topology.js (no re-apply) |

### Environment apply (with auto topology sync)

| Command | What it does |
|---|---|
| `make tf-apply ENV=local` | Apply `terraform/environments/local` and regenerate topology.js |

### Individual examples

| Command | What it does |
|---|---|
| `make tf-01` | init + apply `01_subscription` |
| `make tf-02` | init + apply `02_resource_group` |
| `make tf-03` | init + apply `03_key_vault` |
| `make tf-04` | init + apply `04_logic_app` |
| `make tf-05` | init + apply `05_function_app` |
| `make tf-06` | init + apply `06_event_hub` |
| `make tf-destroy-01` | destroy `01_subscription` |
| `make tf-destroy-02` | destroy `02_resource_group` |
| `make tf-destroy-03` | destroy `03_key_vault` |
| `make tf-destroy-04` | destroy `04_logic_app` |
| `make tf-destroy-05` | destroy `05_function_app` |
| `make tf-destroy-06` | destroy `06_event_hub` |

---

## Server configuration

The server is configured via environment variables. The defaults match the values pre-filled in every `terraform.tfvars`.

| Variable | Default | Description |
|---|---|---|
| `TFLOCALARM_TENANT_ID` | `00000000-0000-0000-0000-000000000001` | Tenant ID seeded into the in-memory store |
| `TFLOCALARM_SUBSCRIPTION_ID` | `00000000-0000-0000-0000-000000000002` | Subscription ID seeded into the in-memory store |

Example with custom IDs:

```bash
TFLOCALARM_TENANT_ID=my-tenant \
TFLOCALARM_SUBSCRIPTION_ID=my-sub \
./tflocalarm
```

If you change these, update the matching `tenant_id` / `subscription_id` in `terraform.tfvars`.

---

## Supported resources

| Resource | Provider namespace | Operations |
|---|---|---|
| Subscriptions | `Microsoft.Resources` | GET, LIST |
| Resource Groups | `Microsoft.Resources` | GET, LIST, PUT, DELETE, HEAD |
| Key Vaults | `Microsoft.KeyVault` | GET, LIST, PUT, DELETE + access policy update |
| Logic App Workflows | `Microsoft.Logic` | GET, LIST, PUT, DELETE |
| Web Connections | `Microsoft.Web` | GET, LIST, PUT, DELETE |
| App Service Plans | `Microsoft.Web` | GET, LIST, PUT, DELETE |
| Function Apps (Linux) | `Microsoft.Web` | GET, LIST, PUT, DELETE + app settings |
| Application Insights | `microsoft.insights` | GET, LIST, PUT, DELETE |
| Diagnostic Settings | `microsoft.insights` | GET, LIST, PUT, DELETE |
| Event Hub Namespaces | `Microsoft.EventHub` | GET, LIST, PUT, DELETE |
| Event Hubs | `Microsoft.EventHub` | GET, LIST, PUT, DELETE |
| Consumer Groups | `Microsoft.EventHub` | GET, LIST, PUT, DELETE |

LRO (long-running operation) polling is supported for Key Vault, Function App, Logic App, and Event Hub Namespace. Operations resolve to `Succeeded` within 100 ms.

---

## Project layout

```
tflocalarm/
├── cmd/server/main.go                  entry point
├── internal/
│   ├── arm/response.go                 ARM response helpers, error types, required headers
│   ├── auth/oauth.go                   mock OAuth2 token endpoint
│   ├── server/server.go                HTTP server lifecycle
│   ├── server/middleware.go            request logging, x-ms-request-id injection
│   ├── store/types.go                  all Azure resource struct definitions
│   ├── store/store.go                  in-memory store interface + implementation
│   ├── handlers/                       one file per resource family
│   └── router/router.go               all routes wired together
├── terraform/
│   ├── examples/
│   │   ├── 01_subscription/            variables.tf  providers.tf  main.tf  terraform.tfvars
│   │   ├── 02_resource_group/
│   │   ├── 03_key_vault/
│   │   ├── 04_logic_app/
│   │   ├── 05_function_app/
│   │   └── 06_event_hub/
│   └── environments/
│       └── local/                      full environment with topology output
│           ├── variables.tf
│           ├── outputs.tf              source of truth for the visualizer
│           └── terraform.tfvars
├── ui/
│   └── topology-visualizer/            React + Vite visualizer (Node.js required)
│       └── src/
│           └── data/topology.js        AUTO-GENERATED — do not edit
├── scripts/
│   ├── generate-topology.js            reads terraform output, writes topology.js
│   └── test_all.sh                     curl-based smoke tests
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

---

## ARM contract invariants

Every response from tflocalarm follows these rules so the `azurerm` provider cannot distinguish it from real Azure:

- Every response includes `x-ms-request-id` and `Content-Type: application/json`
- Every resource body includes `id`, `name`, `type` at the top level
- `provisioningState` is always `"Succeeded"` in GET responses
- LRO operations resolve to `"Succeeded"` within 100 ms
- The mock token endpoint accepts any POST and returns a valid bearer token
- Resource IDs use canonical Azure casing (`Microsoft.EventHub`, not `microsoft.eventhub`)
- Store mutex is held for all reads (`RLock`) and writes (`Lock`) — thread-safe under concurrent Terraform operations
