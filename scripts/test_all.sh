#!/usr/bin/env bash
set -euo pipefail
BASE="http://localhost:8080"
SUB="00000000-0000-0000-0000-000000000002"
RG="test-rg"; PASS=0; FAIL=0

assert() {
  local label="$1" expected="$2" actual="$3"
  if echo "$actual" | grep -q "$expected"; then echo "  ✓ $label"; PASS=$((PASS+1))
  else echo "  ✗ $label (expected: $expected)"; FAIL=$((FAIL+1)); fi
}

echo "=== tflocalarm Smoke Tests ==="
RESP=$(curl -sf -X POST "$BASE/00000000-0000-0000-0000-000000000001/oauth2/v2.0/token" -d "grant_type=client_credentials")
assert "oauth token" "access_token" "$RESP"
RESP=$(curl -sf "$BASE/subscriptions/$SUB"); assert "get subscription" "$SUB" "$RESP"
curl -sf -X PUT "$BASE/subscriptions/$SUB/resourcegroups/$RG" -H "Content-Type: application/json" -d '{"location":"eastus"}' > /dev/null
RESP=$(curl -sf "$BASE/subscriptions/$SUB/resourcegroups/$RG"); assert "resource group" "Succeeded" "$RESP"
curl -sf -X PUT "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.KeyVault/vaults/test-kv" -H "Content-Type: application/json" -d '{"location":"eastus","properties":{"sku":{"family":"A","name":"standard"}}}' > /dev/null
RESP=$(curl -sf "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.KeyVault/vaults/test-kv"); assert "key vault" "vault.azure.net" "$RESP"
curl -sf -X PUT "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/microsoft.insights/components/test-ai" -H "Content-Type: application/json" -d '{"location":"eastus","kind":"web","properties":{"Application_Type":"web"}}' > /dev/null
RESP=$(curl -sf "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/microsoft.insights/components/test-ai"); assert "app insights" "InstrumentationKey" "$RESP"
curl -sf -X PUT "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.Web/serverfarms/test-asp" -H "Content-Type: application/json" -d '{"location":"eastus","sku":{"name":"Y1","tier":"Dynamic"}}' > /dev/null
RESP=$(curl -sf "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.Web/serverfarms/test-asp"); assert "app service plan" "Succeeded" "$RESP"
curl -sf -X PUT "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.Web/sites/test-func" -H "Content-Type: application/json" -d '{"location":"eastus","kind":"functionapp","properties":{}}' > /dev/null
RESP=$(curl -sf "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.Web/sites/test-func"); assert "function app" "azurewebsites.net" "$RESP"
curl -sf -X PUT "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.Logic/workflows/test-logic" -H "Content-Type: application/json" -d '{"location":"eastus","properties":{"state":"Enabled"}}' > /dev/null
RESP=$(curl -sf "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.Logic/workflows/test-logic"); assert "logic app" "logic.azure.com" "$RESP"
curl -sf -X PUT "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.EventHub/namespaces/test-ehns" -H "Content-Type: application/json" -d '{"location":"eastus","sku":{"name":"Standard","tier":"Standard","capacity":1}}' > /dev/null
RESP=$(curl -sf "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.EventHub/namespaces/test-ehns"); assert "eventhub namespace" "servicebus.windows.net" "$RESP"
curl -sf -X PUT "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.EventHub/namespaces/test-ehns/eventhubs/test-eh" -H "Content-Type: application/json" -d '{"properties":{"partitionCount":4,"messageRetentionInDays":7}}' > /dev/null
RESP=$(curl -sf "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.EventHub/namespaces/test-ehns/eventhubs/test-eh"); assert "eventhub" "partitionIds" "$RESP"
curl -sf -X PUT "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.EventHub/namespaces/test-ehns/eventhubs/test-eh/consumergroups/test-cg" -H "Content-Type: application/json" -d '{"properties":{}}' > /dev/null
RESP=$(curl -sf "$BASE/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.EventHub/namespaces/test-ehns/eventhubs/test-eh/consumergroups/test-cg"); assert "consumer group" "consumergroups" "$RESP"

echo ""
echo "=== Results: $PASS passed, $FAIL failed ==="
[ $FAIL -eq 0 ] && exit 0 || exit 1
