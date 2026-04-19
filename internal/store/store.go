package store

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"github.com/google/uuid"
)

type Store interface {
	GetSubscription(id string) (*Subscription, bool)
	ListSubscriptions() []Subscription
	PutResourceGroup(subID string, rg ResourceGroup)
	GetResourceGroup(subID, name string) (*ResourceGroup, bool)
	ListResourceGroups(subID string) []ResourceGroup
	DeleteResourceGroup(subID, name string)
	PutKeyVault(subID, rg string, kv KeyVault)
	GetKeyVault(subID, rg, name string) (*KeyVault, bool)
	ListKeyVaults(subID, rg string) []KeyVault
	DeleteKeyVault(subID, rg, name string)
	PutLogicApp(subID, rg string, la LogicApp)
	GetLogicApp(subID, rg, name string) (*LogicApp, bool)
	ListLogicApps(subID, rg string) []LogicApp
	DeleteLogicApp(subID, rg, name string)
	PutConnection(subID, rg string, conn LogicAppConnection)
	GetConnection(subID, rg, name string) (*LogicAppConnection, bool)
	ListConnections(subID, rg string) []LogicAppConnection
	DeleteConnection(subID, rg, name string)
	PutAppServicePlan(subID, rg string, plan AppServicePlan)
	GetAppServicePlan(subID, rg, name string) (*AppServicePlan, bool)
	ListAppServicePlans(subID, rg string) []AppServicePlan
	DeleteAppServicePlan(subID, rg, name string)
	PutFunctionApp(subID, rg string, fa FunctionApp)
	GetFunctionApp(subID, rg, name string) (*FunctionApp, bool)
	ListFunctionApps(subID, rg string) []FunctionApp
	DeleteFunctionApp(subID, rg, name string)
	PutAppInsights(subID, rg string, ai AppInsightsComponent)
	GetAppInsights(subID, rg, name string) (*AppInsightsComponent, bool)
	ListAppInsights(subID, rg string) []AppInsightsComponent
	DeleteAppInsights(subID, rg, name string)
	PutDiagnosticSetting(resourceID, name string, ds DiagnosticSetting)
	GetDiagnosticSetting(resourceID, name string) (*DiagnosticSetting, bool)
	ListDiagnosticSettings(resourceID string) []DiagnosticSetting
	DeleteDiagnosticSetting(resourceID, name string)
	PutEventHubNamespace(subID, rg string, ns EventHubNamespace)
	GetEventHubNamespace(subID, rg, name string) (*EventHubNamespace, bool)
	ListEventHubNamespaces(subID, rg string) []EventHubNamespace
	DeleteEventHubNamespace(subID, rg, name string)
	PutEventHub(subID, rg, nsName string, eh EventHub)
	GetEventHub(subID, rg, nsName, name string) (*EventHub, bool)
	ListEventHubs(subID, rg, nsName string) []EventHub
	DeleteEventHub(subID, rg, nsName, name string)
	PutConsumerGroup(subID, rg, nsName, ehName string, cg ConsumerGroup)
	GetConsumerGroup(subID, rg, nsName, ehName, name string) (*ConsumerGroup, bool)
	ListConsumerGroups(subID, rg, nsName, ehName string) []ConsumerGroup
	DeleteConsumerGroup(subID, rg, nsName, ehName, name string)
	CreateOperation(resourceID string) string
	GetOperation(operationID string) (*PendingOperation, bool)
	CompleteOperation(operationID string)
}

type MemoryStore struct {
	mu              sync.RWMutex
	subscriptions   map[string]*Subscription
	resourceGroups  map[string]*ResourceGroup
	keyVaults       map[string]*KeyVault
	logicApps       map[string]*LogicApp
	connections     map[string]*LogicAppConnection
	appServicePlans map[string]*AppServicePlan
	functionApps    map[string]*FunctionApp
	appInsights     map[string]*AppInsightsComponent
	diagnostics     map[string]*DiagnosticSetting
	ehNamespaces    map[string]*EventHubNamespace
	eventHubs       map[string]*EventHub
	consumerGroups  map[string]*ConsumerGroup
	operations      map[string]*PendingOperation
}

func NewMemoryStore(tenantID, subscriptionID string) *MemoryStore {
	s := &MemoryStore{
		subscriptions: make(map[string]*Subscription), resourceGroups: make(map[string]*ResourceGroup),
		keyVaults: make(map[string]*KeyVault), logicApps: make(map[string]*LogicApp),
		connections: make(map[string]*LogicAppConnection), appServicePlans: make(map[string]*AppServicePlan),
		functionApps: make(map[string]*FunctionApp), appInsights: make(map[string]*AppInsightsComponent),
		diagnostics: make(map[string]*DiagnosticSetting), ehNamespaces: make(map[string]*EventHubNamespace),
		eventHubs: make(map[string]*EventHub), consumerGroups: make(map[string]*ConsumerGroup),
		operations: make(map[string]*PendingOperation),
	}
	s.subscriptions[subscriptionID] = &Subscription{
		SubscriptionID: subscriptionID,
		DisplayName:    "tflocalarm Dev Subscription",
		State:          "Enabled",
		TenantID:       tenantID,
	}
	return s
}

func rgKey(subID, name string) string             { return strings.ToLower(subID + "/" + name) }
func kvKey(subID, rg, name string) string         { return strings.ToLower(subID + "/" + rg + "/" + name) }
func ehKey(subID, rg, ns, name string) string     { return strings.ToLower(subID + "/" + rg + "/" + ns + "/" + name) }
func cgKey(s, r, n, e, name string) string        { return strings.ToLower(s + "/" + r + "/" + n + "/" + e + "/" + name) }
func dsKey(resourceID, name string) string        { return strings.ToLower(resourceID + "/" + name) }

func BuildResourceID(subID, rg, provider, resType, name string) string {
	return fmt.Sprintf("/subscriptions/%s/resourceGroups/%s/providers/%s/%s/%s", subID, rg, provider, resType, name)
}
func BuildChildResourceID(parentID, childType, childName string) string {
	return fmt.Sprintf("%s/%s/%s", parentID, childType, childName)
}

func listByPrefix[T any](mu *sync.RWMutex, m map[string]*T, prefix string) []T {
	mu.RLock(); defer mu.RUnlock()
	out := []T{}
	for k, v := range m { if strings.HasPrefix(k, strings.ToLower(prefix)) { out = append(out, *v) } }
	return out
}

func (s *MemoryStore) GetSubscription(id string) (*Subscription, bool)   { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.subscriptions[id]; return v, ok }
func (s *MemoryStore) ListSubscriptions() []Subscription                  { s.mu.RLock(); defer s.mu.RUnlock(); out := make([]Subscription, 0); for _, v := range s.subscriptions { out = append(out, *v) }; return out }
func (s *MemoryStore) PutResourceGroup(subID string, rg ResourceGroup)    { s.mu.Lock(); defer s.mu.Unlock(); s.resourceGroups[rgKey(subID, rg.Name)] = &rg }
func (s *MemoryStore) GetResourceGroup(subID, name string) (*ResourceGroup, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.resourceGroups[rgKey(subID, name)]; return v, ok }
func (s *MemoryStore) ListResourceGroups(subID string) []ResourceGroup    { return listByPrefix(&s.mu, s.resourceGroups, subID+"/") }
func (s *MemoryStore) DeleteResourceGroup(subID, name string)             { s.mu.Lock(); defer s.mu.Unlock(); delete(s.resourceGroups, rgKey(subID, name)) }
func (s *MemoryStore) PutKeyVault(subID, rg string, kv KeyVault)          { s.mu.Lock(); defer s.mu.Unlock(); s.keyVaults[kvKey(subID, rg, kv.Name)] = &kv }
func (s *MemoryStore) GetKeyVault(subID, rg, name string) (*KeyVault, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.keyVaults[kvKey(subID, rg, name)]; return v, ok }
func (s *MemoryStore) ListKeyVaults(subID, rg string) []KeyVault          { return listByPrefix(&s.mu, s.keyVaults, subID+"/"+rg+"/") }
func (s *MemoryStore) DeleteKeyVault(subID, rg, name string)              { s.mu.Lock(); defer s.mu.Unlock(); delete(s.keyVaults, kvKey(subID, rg, name)) }
func (s *MemoryStore) PutLogicApp(subID, rg string, la LogicApp)          { s.mu.Lock(); defer s.mu.Unlock(); s.logicApps[kvKey(subID, rg, la.Name)] = &la }
func (s *MemoryStore) GetLogicApp(subID, rg, name string) (*LogicApp, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.logicApps[kvKey(subID, rg, name)]; return v, ok }
func (s *MemoryStore) ListLogicApps(subID, rg string) []LogicApp          { return listByPrefix(&s.mu, s.logicApps, subID+"/"+rg+"/") }
func (s *MemoryStore) DeleteLogicApp(subID, rg, name string)              { s.mu.Lock(); defer s.mu.Unlock(); delete(s.logicApps, kvKey(subID, rg, name)) }
func (s *MemoryStore) PutConnection(subID, rg string, c LogicAppConnection) { s.mu.Lock(); defer s.mu.Unlock(); s.connections[kvKey(subID, rg, c.Name)] = &c }
func (s *MemoryStore) GetConnection(subID, rg, name string) (*LogicAppConnection, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.connections[kvKey(subID, rg, name)]; return v, ok }
func (s *MemoryStore) ListConnections(subID, rg string) []LogicAppConnection { return listByPrefix(&s.mu, s.connections, subID+"/"+rg+"/") }
func (s *MemoryStore) DeleteConnection(subID, rg, name string)            { s.mu.Lock(); defer s.mu.Unlock(); delete(s.connections, kvKey(subID, rg, name)) }
func (s *MemoryStore) PutAppServicePlan(subID, rg string, p AppServicePlan) { s.mu.Lock(); defer s.mu.Unlock(); s.appServicePlans[kvKey(subID, rg, p.Name)] = &p }
func (s *MemoryStore) GetAppServicePlan(subID, rg, name string) (*AppServicePlan, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.appServicePlans[kvKey(subID, rg, name)]; return v, ok }
func (s *MemoryStore) ListAppServicePlans(subID, rg string) []AppServicePlan { return listByPrefix(&s.mu, s.appServicePlans, subID+"/"+rg+"/") }
func (s *MemoryStore) DeleteAppServicePlan(subID, rg, name string)        { s.mu.Lock(); defer s.mu.Unlock(); delete(s.appServicePlans, kvKey(subID, rg, name)) }
func (s *MemoryStore) PutFunctionApp(subID, rg string, fa FunctionApp)    { s.mu.Lock(); defer s.mu.Unlock(); s.functionApps[kvKey(subID, rg, fa.Name)] = &fa }
func (s *MemoryStore) GetFunctionApp(subID, rg, name string) (*FunctionApp, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.functionApps[kvKey(subID, rg, name)]; return v, ok }
func (s *MemoryStore) ListFunctionApps(subID, rg string) []FunctionApp    { return listByPrefix(&s.mu, s.functionApps, subID+"/"+rg+"/") }
func (s *MemoryStore) DeleteFunctionApp(subID, rg, name string)           { s.mu.Lock(); defer s.mu.Unlock(); delete(s.functionApps, kvKey(subID, rg, name)) }
func (s *MemoryStore) PutAppInsights(subID, rg string, ai AppInsightsComponent) { s.mu.Lock(); defer s.mu.Unlock(); s.appInsights[kvKey(subID, rg, ai.Name)] = &ai }
func (s *MemoryStore) GetAppInsights(subID, rg, name string) (*AppInsightsComponent, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.appInsights[kvKey(subID, rg, name)]; return v, ok }
func (s *MemoryStore) ListAppInsights(subID, rg string) []AppInsightsComponent { return listByPrefix(&s.mu, s.appInsights, subID+"/"+rg+"/") }
func (s *MemoryStore) DeleteAppInsights(subID, rg, name string)           { s.mu.Lock(); defer s.mu.Unlock(); delete(s.appInsights, kvKey(subID, rg, name)) }
func (s *MemoryStore) PutDiagnosticSetting(resourceID, name string, ds DiagnosticSetting) { s.mu.Lock(); defer s.mu.Unlock(); s.diagnostics[dsKey(resourceID, name)] = &ds }
func (s *MemoryStore) GetDiagnosticSetting(resourceID, name string) (*DiagnosticSetting, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.diagnostics[dsKey(resourceID, name)]; return v, ok }
func (s *MemoryStore) ListDiagnosticSettings(resourceID string) []DiagnosticSetting { return listByPrefix(&s.mu, s.diagnostics, resourceID+"/") }
func (s *MemoryStore) DeleteDiagnosticSetting(resourceID, name string)    { s.mu.Lock(); defer s.mu.Unlock(); delete(s.diagnostics, dsKey(resourceID, name)) }
func (s *MemoryStore) PutEventHubNamespace(subID, rg string, ns EventHubNamespace) { s.mu.Lock(); defer s.mu.Unlock(); s.ehNamespaces[kvKey(subID, rg, ns.Name)] = &ns }
func (s *MemoryStore) GetEventHubNamespace(subID, rg, name string) (*EventHubNamespace, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.ehNamespaces[kvKey(subID, rg, name)]; return v, ok }
func (s *MemoryStore) ListEventHubNamespaces(subID, rg string) []EventHubNamespace { return listByPrefix(&s.mu, s.ehNamespaces, subID+"/"+rg+"/") }
func (s *MemoryStore) DeleteEventHubNamespace(subID, rg, name string)    { s.mu.Lock(); defer s.mu.Unlock(); delete(s.ehNamespaces, kvKey(subID, rg, name)) }
func (s *MemoryStore) PutEventHub(subID, rg, ns string, eh EventHub)     { s.mu.Lock(); defer s.mu.Unlock(); s.eventHubs[ehKey(subID, rg, ns, eh.Name)] = &eh }
func (s *MemoryStore) GetEventHub(subID, rg, ns, name string) (*EventHub, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.eventHubs[ehKey(subID, rg, ns, name)]; return v, ok }
func (s *MemoryStore) ListEventHubs(subID, rg, ns string) []EventHub     { return listByPrefix(&s.mu, s.eventHubs, subID+"/"+rg+"/"+ns+"/") }
func (s *MemoryStore) DeleteEventHub(subID, rg, ns, name string)         { s.mu.Lock(); defer s.mu.Unlock(); delete(s.eventHubs, ehKey(subID, rg, ns, name)) }
func (s *MemoryStore) PutConsumerGroup(subID, rg, ns, eh string, cg ConsumerGroup) { s.mu.Lock(); defer s.mu.Unlock(); s.consumerGroups[cgKey(subID, rg, ns, eh, cg.Name)] = &cg }
func (s *MemoryStore) GetConsumerGroup(subID, rg, ns, eh, name string) (*ConsumerGroup, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.consumerGroups[cgKey(subID, rg, ns, eh, name)]; return v, ok }
func (s *MemoryStore) ListConsumerGroups(subID, rg, ns, eh string) []ConsumerGroup { return listByPrefix(&s.mu, s.consumerGroups, subID+"/"+rg+"/"+ns+"/"+eh+"/") }
func (s *MemoryStore) DeleteConsumerGroup(subID, rg, ns, eh, name string) { s.mu.Lock(); defer s.mu.Unlock(); delete(s.consumerGroups, cgKey(subID, rg, ns, eh, name)) }

func (s *MemoryStore) CreateOperation(resourceID string) string {
	s.mu.Lock(); defer s.mu.Unlock()
	id := uuid.New().String()
	s.operations[id] = &PendingOperation{ID: id, Status: "Accepted", ResourceID: resourceID, StartTime: time.Now()}
	go func() {
		time.Sleep(50 * time.Millisecond)
		s.mu.Lock(); defer s.mu.Unlock()
		if op, ok := s.operations[id]; ok { op.Status = "Succeeded" }
	}()
	return id
}
func (s *MemoryStore) GetOperation(id string) (*PendingOperation, bool)  { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.operations[id]; return v, ok }
func (s *MemoryStore) CompleteOperation(id string)                       { s.mu.Lock(); defer s.mu.Unlock(); if op, ok := s.operations[id]; ok { op.Status = "Succeeded" } }
