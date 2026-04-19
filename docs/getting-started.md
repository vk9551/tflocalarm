---
title: Getting Started
nav_order: 2
---

# Getting Started

This page walks you through installing tflocalarm, starting the server, running your first Terraform example, and verifying everything works.

---

## Requirements

| Tool | Version | Notes |
|---|---|---|
| Go | 1.22+ | [Download](https://go.dev/dl/) |
| Terraform | any recent | See install instructions below |
| Node.js | 18+ | Only needed for the topology visualizer |
| Docker | any | Only needed for the Docker path |

### Install Terraform on macOS

HashiCorp is not in the default Homebrew core. Use the official tap:

```bash
brew tap hashicorp/tap
brew install hashicorp/tap/terraform
terraform version
```

### Install Terraform on Linux

```bash
wget -O- https://apt.releases.hashicorp.com/gpg | sudo gpg --dearmor -o /usr/share/keyrings/hashicorp-archive-keyring.gpg
echo "deb [signed-by=/usr/share/keyrings/hashicorp-archive-keyring.gpg] https://apt.releases.hashicorp.com $(lsb_release -cs) main" | sudo tee /etc/apt/sources.list.d/hashicorp.list
sudo apt update && sudo apt install terraform
```

### Install Terraform without sudo (any OS)

```bash
mkdir -p ~/.local/bin
curl -sL https://releases.hashicorp.com/terraform/1.9.0/terraform_1.9.0_linux_amd64.zip -o /tmp/tf.zip
unzip -o /tmp/tf.zip -d ~/.local/bin
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc   # or ~/.bashrc
source ~/.zshrc
terraform version
```

---

## Step 1 — Clone and build

```bash
git clone https://github.com/vk9551/tflocalarm.git
cd tflocalarm
make build
```

You should see the `tflocalarm` binary created in the project root.

---

## Step 2 — Start the server

Open a terminal and leave it running throughout your session:

```bash
make run
```

Expected output:

```
tflocalarm listening on :8080  tenant=00000000-0000-0000-0000-000000000001  sub=00000000-0000-0000-0000-000000000002
```

> **Keep this terminal open.** The server is in-memory — closing it clears all state.

---

## Step 3 — Verify the server is up

Open a second terminal:

```bash
curl http://localhost:8080/subscriptions
```

Expected response:

```json
{
  "value": [{
    "subscriptionId": "00000000-0000-0000-0000-000000000002",
    "displayName": "tflocalarm Dev Subscription",
    "state": "Enabled",
    "tenantId": "00000000-0000-0000-0000-000000000001"
  }]
}
```

---

## Step 4 — Run your first Terraform example

Still in the second terminal, run the Key Vault example:

```bash
make tf-03
```

This runs `terraform init` and `terraform apply` against the local server. Expected output:

```
Apply complete! Resources: 2 added, 0 changed, 0 destroyed.
```

Verify the Key Vault was created:

```bash
curl http://localhost:8080/subscriptions/00000000-0000-0000-0000-000000000002/resourceGroups/demo-rg/providers/Microsoft.KeyVault/vaults/demo-kv
```

You should see the full Key Vault JSON with `"provisioningState": "Succeeded"`.

Clean up:

```bash
make tf-destroy-03
```

---

## Step 5 — Run the smoke tests

The smoke test suite creates every resource type, reads it back, and checks the response:

```bash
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

## Alternative: Docker

If you prefer Docker over building Go locally:

```bash
# Terminal 1
docker-compose up --build

# Terminal 2
curl http://localhost:8080/subscriptions
make smoke-test
```

---

## What's next?

- Try all six [Terraform Examples](terraform-examples)
- See the provisioned resources in the [Topology Visualizer](topology-visualizer)
- Adjust server IDs in [Configuration](configuration)
