---
title: Topology Visualizer
nav_order: 4
---

# Topology Visualizer

The topology visualizer is an interactive diagram that shows all provisioned resources and how they connect to each other. It reads directly from your Terraform state — every time you run `make tf-apply`, the diagram updates automatically.

---

## What it looks like

The visualizer renders three horizontal layers:

```
┌─────────────────────────────────────────────────────┐
│  Logic Apps                                          │
│  [ Order Processing ]  [ Inventory Sync ]            │
├─────────────────────────────────────────────────────┤
│  Functions & Key Vault                               │
│  [ Shared FA ]  [ Order FA ]  [ Inventory FA ]  [KV]│
├─────────────────────────────────────────────────────┤
│  AWS Accounts (External)                             │
│  [ AWS East ]  [ AWS West ]  [ AWS DR ]              │
└─────────────────────────────────────────────────────┘
```

Bezier curves connect the cards to show relationships. Connection types are colour-coded:

| Colour | Connection type |
|---|---|
| Indigo | Function call |
| Green | Key Vault access |
| Amber | SQS |
| Blue | S3 |

Click any card to open a detail panel on the right showing the resource's items, plan, region, and all its connections. Click a connection in the detail panel to navigate directly to the connected resource.

---

## Requirements

Node.js 18+ must be installed:

```bash
node --version   # should print v18.x.x or higher
```

If you do not have Node.js, download it from [nodejs.org](https://nodejs.org).

---

## How the data flows

```
terraform/environments/local/outputs.tf
         │  (source of truth — defines what appears in the diagram)
         ▼
terraform apply
         │
         ▼
make tf-apply ENV=local
         │  (runs generate-topology.js automatically after apply)
         ▼
ui/topology-visualizer/src/data/topology.js
         │  (auto-generated — never edit this file manually)
         ▼
http://localhost:5173
```

`topology.js` is always in sync with what Terraform last applied. You never touch it directly.

---

## First-time setup

```bash
# Terminal 1 — start the server
make run

# Terminal 2 — init the environment (one time only)
terraform -chdir=terraform/environments/local init

# Apply and auto-generate topology
make tf-apply ENV=local

# Start the visualizer
make visualize ENV=local
```

Open **http://localhost:5173** in your browser.

---

## Day-to-day workflow

After the first-time setup, the only commands you need are:

```bash
# When you change Terraform config and want to apply + refresh the diagram
make tf-apply ENV=local
# → then refresh http://localhost:5173

# When the server is already applied and you just want to reopen the browser tab
make open-ui
```

---

## Adding a new resource to the diagram

1. Add the resource to Terraform in `terraform/environments/local/`
2. Add it to the `topology` output block in `terraform/environments/local/outputs.tf`
3. Run `make tf-apply ENV=local`
4. Refresh the browser

The `outputs.tf` file is the single source of truth for what appears in the visualizer. Resources not listed there will not appear in the diagram even if they are provisioned.

### Example: adding a new Logic App

In `terraform/environments/local/outputs.tf`, add the new app inside the `logic_apps` block:

```hcl
logic_apps = {
  order_processing = { ... }   # existing
  inventory_sync   = { ... }   # existing
  new_workflow = {              # new
    name      = local.la_new_workflow_name
    type      = "Standard"
    plan      = "Standard"
    workflows = ["WorkflowA", "WorkflowB"]
  }
}
```

Then add connections for it inside the `connections` list:

```hcl
{ from = local.la_new_workflow_name, to = local.fa_shared_name, type = "function-call", label = "calls shared functions" },
```

Run `make tf-apply ENV=local` and refresh the browser.

---

## Troubleshooting

### Browser shows old data after tf-apply

Vite's hot-reload picks up changes to `topology.js` automatically, but if it misses one, do a hard refresh: `Cmd+Shift+R` (Mac) or `Ctrl+Shift+R` (Windows/Linux).

### "No terraform state found" error

You need to run `terraform init` and at least one `terraform apply` before the topology can be generated:

```bash
terraform -chdir=terraform/environments/local init
make tf-apply ENV=local
```

### Visualizer port 5173 already in use

Another Vite instance is running. Kill it:

```bash
lsof -ti:5173 | xargs kill -9
make open-ui
```

### topology.js shows resources I already destroyed

Run `make tf-apply ENV=local` again to resync. The file is only updated when you apply — it does not update on destroy automatically. To update after a destroy:

```bash
ARM_ENDPOINT=http://localhost:8080 terraform -chdir=terraform/environments/local apply -auto-approve
make visualize ENV=local
```
