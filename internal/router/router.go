package router

import (
	"net/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/vk9551/tflocalarm/internal/auth"
	"github.com/vk9551/tflocalarm/internal/handlers"
	sv "github.com/vk9551/tflocalarm/internal/server"
	"github.com/vk9551/tflocalarm/internal/store"
)

func New(st store.Store, tenantID string) http.Handler {
	r := chi.NewRouter()
	r.Use(sv.Logger, sv.RequestID, middleware.Recoverer, auth.Middleware)

	r.Post("/{tenantID}/oauth2/v2.0/token", auth.HandleToken)
	r.Post("/{tenantID}/oauth2/token", auth.HandleToken)
	r.Get("/subscriptions/{subscriptionId}/providers/{provider}", handlers.GetProvider())
	r.Post("/subscriptions/{subscriptionId}/providers/{provider}/register", handlers.RegisterProvider())

	h := handlers.New(st)
	r.Get("/subscriptions", h.ListSubscriptions)
	r.Get("/subscriptions/{subscriptionId}", h.GetSubscription)
	r.Get("/subscriptions/{subscriptionId}/resourcegroups", h.ListResourceGroups)
	r.Get("/subscriptions/{subscriptionId}/resourcegroups/{resourceGroupName}", h.GetResourceGroup)
	r.Put("/subscriptions/{subscriptionId}/resourcegroups/{resourceGroupName}", h.PutResourceGroup)
	r.Delete("/subscriptions/{subscriptionId}/resourcegroups/{resourceGroupName}", h.DeleteResourceGroup)
	r.Head("/subscriptions/{subscriptionId}/resourcegroups/{resourceGroupName}", h.HeadResourceGroup)

	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.KeyVault/vaults", h.ListKeyVaults)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.KeyVault/vaults/{vaultName}", h.GetKeyVault)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.KeyVault/vaults/{vaultName}", h.PutKeyVault)
	r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.KeyVault/vaults/{vaultName}", h.DeleteKeyVault)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.KeyVault/vaults/{vaultName}/accessPolicies/{operationKind}", h.UpdateKeyVaultAccessPolicies)

	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Logic/workflows", h.ListLogicApps)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Logic/workflows/{workflowName}", h.GetLogicApp)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Logic/workflows/{workflowName}", h.PutLogicApp)
	r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Logic/workflows/{workflowName}", h.DeleteLogicApp)

	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/connections", h.ListConnections)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/connections/{connectionName}", h.GetConnection)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/connections/{connectionName}", h.PutConnection)
	r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/connections/{connectionName}", h.DeleteConnection)

	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/serverfarms", h.ListAppServicePlans)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/serverfarms/{serverFarmName}", h.GetAppServicePlan)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/serverfarms/{serverFarmName}", h.PutAppServicePlan)
	r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/serverfarms/{serverFarmName}", h.DeleteAppServicePlan)

	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/sites", h.ListFunctionApps)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/sites/{siteName}", h.GetFunctionApp)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/sites/{siteName}", h.PutFunctionApp)
	r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/sites/{siteName}", h.DeleteFunctionApp)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/sites/{siteName}/config/appsettings", h.PutFunctionAppSettings)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.Web/sites/{siteName}/config/appsettings/list", h.ListFunctionAppSettings)

	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/microsoft.insights/components", h.ListAppInsights)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/microsoft.insights/components/{componentName}", h.GetAppInsights)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/microsoft.insights/components/{componentName}", h.PutAppInsights)
	r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/microsoft.insights/components/{componentName}", h.DeleteAppInsights)

	r.Get("/{resourcePath:.*}/providers/microsoft.insights/diagnosticSettings", h.ListDiagnosticSettings)
	r.Get("/{resourcePath:.*}/providers/microsoft.insights/diagnosticSettings/{settingName}", h.GetDiagnosticSetting)
	r.Put("/{resourcePath:.*}/providers/microsoft.insights/diagnosticSettings/{settingName}", h.PutDiagnosticSetting)
	r.Delete("/{resourcePath:.*}/providers/microsoft.insights/diagnosticSettings/{settingName}", h.DeleteDiagnosticSetting)

	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces", h.ListEventHubNamespaces)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}", h.GetEventHubNamespace)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}", h.PutEventHubNamespace)
	r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}", h.DeleteEventHubNamespace)

	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}/eventhubs", h.ListEventHubs)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}/eventhubs/{eventHubName}", h.GetEventHub)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}/eventhubs/{eventHubName}", h.PutEventHub)
	r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}/eventhubs/{eventHubName}", h.DeleteEventHub)

	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}/eventhubs/{eventHubName}/consumergroups", h.ListConsumerGroups)
	r.Get("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}/eventhubs/{eventHubName}/consumergroups/{consumerGroupName}", h.GetConsumerGroup)
	r.Put("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}/eventhubs/{eventHubName}/consumergroups/{consumerGroupName}", h.PutConsumerGroup)
	r.Delete("/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/Microsoft.EventHub/namespaces/{namespaceName}/eventhubs/{eventHubName}/consumergroups/{consumerGroupName}", h.DeleteConsumerGroup)

	r.Get("/subscriptions/{subscriptionId}/providers/Microsoft.Logic/locations/{location}/workflows/{operationId}", h.GetOperation)
	r.Get("/subscriptions/{subscriptionId}/providers/Microsoft.Web/locations/{location}/sites/{operationId}", h.GetOperation)
	r.Get("/subscriptions/{subscriptionId}/providers/Microsoft.EventHub/locations/{location}/asyncoperations/{operationId}", h.GetOperation)
	r.Get("/subscriptions/{subscriptionId}/providers/Microsoft.KeyVault/locations/{location}/asyncoperations/{operationId}", h.GetOperation)

	return r
}
