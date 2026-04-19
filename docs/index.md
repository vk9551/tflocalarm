---
title: tflocalarm
nav_order: 1
---

# tflocalarm

A fully local Azure ARM API emulator that lets `terraform plan` and `terraform apply` run without any real Azure subscription.

The `azurerm` Terraform provider talks to this server instead of Azure — it never knows it is talking to a mock.

---

## Why tflocalarm?

| Problem | Solution |
|---|---|
| Every `terraform apply` hits real Azure and costs money | tflocalarm runs entirely on your laptop — zero cloud cost |
| CI pipelines need real credentials to run Terraform | Point `ARM_ENDPOINT` at tflocalarm — no credentials required |
| Onboarding a new developer takes hours of Azure setup | Clone, `make run`, done |
| You want to test destructive changes safely | Apply and destroy as many times as you want — nothing is real |

---

## Quick links

- [Getting Started](getting-started) — install and run in under 5 minutes
- [Terraform Examples](terraform-examples) — six standalone examples to try
- [Topology Visualizer](topology-visualizer) — interactive diagram of your provisioned resources
- [Configuration](configuration) — server options and environment variables
- [Supported Resources](supported-resources) — full ARM resource reference
- [Contributing](contributing) — add new Azure resource types

---

## How it works

```
terraform apply
      │
      ▼  ARM_ENDPOINT=http://localhost:8080
tflocalarm (port 8080)
      │
      ▼  in-memory store (no database)
  All resources live in memory until the process exits
```

tflocalarm implements the Azure ARM REST API surface that the `azurerm` provider uses: OAuth2 token endpoint, long-running operation (LRO) polling, resource CRUD, and all required response headers (`x-ms-request-id`, `Content-Type`). The provider cannot distinguish it from real Azure.

---

## Supported resources at a glance

Resource Groups · Key Vaults · Logic App Workflows · Web Connections · App Service Plans · Function Apps · Application Insights · Diagnostic Settings · Event Hub Namespaces · Event Hubs · Consumer Groups

See [Supported Resources](supported-resources) for the full reference.
