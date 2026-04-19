---
title: Supported Resources
nav_order: 6
---

# Supported Resources

All create / read / update / delete operations are implemented for every resource listed here. The `azurerm` provider uses the same HTTP verbs and URL patterns as real Azure — tflocalarm handles them all.

---

## Microsoft.Resources

### Subscriptions

| Operation | Method | Path |
|---|---|---|
| List | GET | `/subscriptions` |
| Get | GET | `/subscriptions/{subscriptionId}` |

### Resource Groups

| Operation | Method | Path |
|---|---|---|
| List | GET | `/subscriptions/{sub}/resourcegroups` |
| Get | GET | `/subscriptions/{sub}/resourcegroups/{name}` |
| Create or update | PUT | `/subscriptions/{sub}/resourcegroups/{name}` |
| Delete | DELETE | `/subscriptions/{sub}/resourcegroups/{name}` |
| Check existence | HEAD | `/subscriptions/{sub}/resourcegroups/{name}` |

---

## Microsoft.KeyVault

LRO (long-running operation) polling is supported. The operation resolves to `Succeeded` within 100 ms.

| Operation | Method | Path |
|---|---|---|
| List | GET | `.../providers/Microsoft.KeyVault/vaults` |
| Get | GET | `.../providers/Microsoft.KeyVault/vaults/{name}` |
| Create or update | PUT | `.../providers/Microsoft.KeyVault/vaults/{name}` |
| Delete | DELETE | `.../providers/Microsoft.KeyVault/vaults/{name}` |
| Update access policies | PUT | `.../vaults/{name}/accessPolicies/{operation}` |

Response includes: `id`, `name`, `type`, `location`, `properties.vaultUri`, `properties.provisioningState`, `properties.sku`, `properties.accessPolicies`.

---

## Microsoft.Logic

LRO polling is supported.

| Operation | Method | Path |
|---|---|---|
| List | GET | `.../providers/Microsoft.Logic/workflows` |
| Get | GET | `.../providers/Microsoft.Logic/workflows/{name}` |
| Create or update | PUT | `.../providers/Microsoft.Logic/workflows/{name}` |
| Delete | DELETE | `.../providers/Microsoft.Logic/workflows/{name}` |

Response includes: `id`, `name`, `type`, `location`, `properties.state`, `properties.accessEndpoint`, `properties.provisioningState`, `properties.createdTime`, `properties.changedTime`.

---

## Microsoft.Web

### Web Connections

| Operation | Method | Path |
|---|---|---|
| List | GET | `.../providers/Microsoft.Web/connections` |
| Get | GET | `.../providers/Microsoft.Web/connections/{name}` |
| Create or update | PUT | `.../providers/Microsoft.Web/connections/{name}` |
| Delete | DELETE | `.../providers/Microsoft.Web/connections/{name}` |

### App Service Plans

| Operation | Method | Path |
|---|---|---|
| List | GET | `.../providers/Microsoft.Web/serverfarms` |
| Get | GET | `.../providers/Microsoft.Web/serverfarms/{name}` |
| Create or update | PUT | `.../providers/Microsoft.Web/serverfarms/{name}` |
| Delete | DELETE | `.../providers/Microsoft.Web/serverfarms/{name}` |

### Function Apps (Linux)

LRO polling is supported.

| Operation | Method | Path |
|---|---|---|
| List | GET | `.../providers/Microsoft.Web/sites` |
| Get | GET | `.../providers/Microsoft.Web/sites/{name}` |
| Create or update | PUT | `.../providers/Microsoft.Web/sites/{name}` |
| Delete | DELETE | `.../providers/Microsoft.Web/sites/{name}` |
| Update app settings | PUT | `.../sites/{name}/config/appsettings` |
| List app settings | GET | `.../sites/{name}/config/appsettings/list` |

Response includes: `id`, `name`, `type`, `kind`, `location`, `properties.defaultHostName`, `properties.state`, `properties.provisioningState`, `properties.siteConfig`.

---

## microsoft.insights

### Application Insights

| Operation | Method | Path |
|---|---|---|
| List | GET | `.../providers/microsoft.insights/components` |
| Get | GET | `.../providers/microsoft.insights/components/{name}` |
| Create or update | PUT | `.../providers/microsoft.insights/components/{name}` |
| Delete | DELETE | `.../providers/microsoft.insights/components/{name}` |

Response includes: `properties.InstrumentationKey`, `properties.ConnectionString`, `properties.provisioningState`.

### Diagnostic Settings

Diagnostic settings are scoped to any resource path — they can be attached to any resource type.

| Operation | Method | Path |
|---|---|---|
| List | GET | `/{resourcePath}/providers/microsoft.insights/diagnosticSettings` |
| Get | GET | `/{resourcePath}/providers/microsoft.insights/diagnosticSettings/{name}` |
| Create or update | PUT | `/{resourcePath}/providers/microsoft.insights/diagnosticSettings/{name}` |
| Delete | DELETE | `/{resourcePath}/providers/microsoft.insights/diagnosticSettings/{name}` |

---

## Microsoft.EventHub

### Namespaces

LRO polling is supported.

| Operation | Method | Path |
|---|---|---|
| List | GET | `.../providers/Microsoft.EventHub/namespaces` |
| Get | GET | `.../providers/Microsoft.EventHub/namespaces/{name}` |
| Create or update | PUT | `.../providers/Microsoft.EventHub/namespaces/{name}` |
| Delete | DELETE | `.../providers/Microsoft.EventHub/namespaces/{name}` |

Response includes: `properties.serviceBusEndpoint`, `properties.provisioningState`, `properties.status`, `sku`.

### Event Hubs

| Operation | Method | Path |
|---|---|---|
| List | GET | `.../namespaces/{ns}/eventhubs` |
| Get | GET | `.../namespaces/{ns}/eventhubs/{name}` |
| Create or update | PUT | `.../namespaces/{ns}/eventhubs/{name}` |
| Delete | DELETE | `.../namespaces/{ns}/eventhubs/{name}` |

Response includes: `properties.partitionIds`, `properties.partitionCount`, `properties.messageRetentionInDays`, `properties.status`.

### Consumer Groups

| Operation | Method | Path |
|---|---|---|
| List | GET | `.../eventhubs/{eh}/consumergroups` |
| Get | GET | `.../eventhubs/{eh}/consumergroups/{name}` |
| Create or update | PUT | `.../eventhubs/{eh}/consumergroups/{name}` |
| Delete | DELETE | `.../eventhubs/{eh}/consumergroups/{name}` |

---

## OAuth2 (mock)

The mock token endpoint accepts any POST with any credentials and returns a valid-looking bearer token. The `azurerm` provider authenticates against this before making ARM calls.

| Endpoint | Method |
|---|---|
| `/{tenantId}/oauth2/v2.0/token` | POST |
| `/{tenantId}/oauth2/token` | POST |

---

## Provider registration

| Endpoint | Method |
|---|---|
| `/subscriptions/{sub}/providers/{provider}` | GET |
| `/subscriptions/{sub}/providers/{provider}/register` | POST |

Both return `{"registrationState":"Registered"}` so the `azurerm` provider does not retry registration.

---

## ARM response contract

Every response from tflocalarm follows these invariants:

- `Content-Type: application/json` on every response
- `x-ms-request-id` header on every response
- `x-ms-correlation-request-id` header on every response
- Every resource body has `id`, `name`, `type` at the top level
- `provisioningState` is always `"Succeeded"` in GET responses
- Resource IDs use canonical Azure casing (`Microsoft.EventHub`, not `microsoft.eventhub`)
- LRO operations resolve to `"Succeeded"` within 100 ms
