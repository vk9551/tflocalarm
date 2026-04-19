package store

import "time"

type Subscription struct {
	SubscriptionID string            `json:"subscriptionId"`
	DisplayName    string            `json:"displayName"`
	State          string            `json:"state"`
	TenantID       string            `json:"tenantId"`
	Tags           map[string]string `json:"tags,omitempty"`
}
type ResourceGroup struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Location   string            `json:"location"`
	Tags       map[string]string `json:"tags,omitempty"`
	Properties RGProperties      `json:"properties"`
}
type RGProperties struct{ ProvisioningState string `json:"provisioningState"` }

type KeyVault struct {
	ID         string             `json:"id"`
	Name       string             `json:"name"`
	Type       string             `json:"type"`
	Location   string             `json:"location"`
	Tags       map[string]string  `json:"tags,omitempty"`
	Properties KeyVaultProperties `json:"properties"`
}
type KeyVaultProperties struct {
	TenantID                     string              `json:"tenantId"`
	SKU                          KeyVaultSKU         `json:"sku"`
	AccessPolicies               []AccessPolicy      `json:"accessPolicies,omitempty"`
	VaultURI                     string              `json:"vaultUri"`
	EnabledForDeployment         bool                `json:"enabledForDeployment"`
	EnabledForDiskEncryption     bool                `json:"enabledForDiskEncryption"`
	EnabledForTemplateDeployment bool                `json:"enabledForTemplateDeployment"`
	EnableSoftDelete             bool                `json:"enableSoftDelete"`
	SoftDeleteRetentionInDays    int                 `json:"softDeleteRetentionInDays"`
	EnableRBACAuthorization      bool                `json:"enableRbacAuthorization"`
	ProvisioningState            string              `json:"provisioningState"`
	NetworkACLs                  *KeyVaultNetworkACL `json:"networkAcls,omitempty"`
}
type KeyVaultSKU    struct{ Family string `json:"family"`; Name string `json:"name"` }
type AccessPolicy   struct{ TenantID string `json:"tenantId"`; ObjectID string `json:"objectId"`; Permissions Permissions `json:"permissions"` }
type Permissions    struct{ Keys []string `json:"keys,omitempty"`; Secrets []string `json:"secrets,omitempty"`; Certificates []string `json:"certificates,omitempty"`; Storage []string `json:"storage,omitempty"` }
type KeyVaultNetworkACL struct {
	Bypass              string     `json:"bypass"`
	DefaultAction       string     `json:"defaultAction"`
	IPRules             []IPRule   `json:"ipRules,omitempty"`
	VirtualNetworkRules []VNetRule `json:"virtualNetworkRules,omitempty"`
}
type IPRule   struct{ Value string `json:"value"` }
type VNetRule struct{ ID string `json:"id"` }

type LogicApp struct {
	ID         string             `json:"id"`
	Name       string             `json:"name"`
	Type       string             `json:"type"`
	Location   string             `json:"location"`
	Tags       map[string]string  `json:"tags,omitempty"`
	Properties LogicAppProperties `json:"properties"`
	Identity   *ManagedIdentity   `json:"identity,omitempty"`
}
type LogicAppProperties struct {
	State             string      `json:"state"`
	CreatedTime       time.Time   `json:"createdTime"`
	ChangedTime       time.Time   `json:"changedTime"`
	Version           string      `json:"version"`
	AccessEndpoint    string      `json:"accessEndpoint"`
	EndpointsConfig   interface{} `json:"endpointsConfiguration,omitempty"`
	Definition        interface{} `json:"definition,omitempty"`
	Parameters        interface{} `json:"parameters,omitempty"`
	ProvisioningState string      `json:"provisioningState"`
}
type LogicAppConnection struct {
	ID         string                       `json:"id"`
	Name       string                       `json:"name"`
	Type       string                       `json:"type"`
	Location   string                       `json:"location"`
	Tags       map[string]string            `json:"tags,omitempty"`
	Properties LogicAppConnectionProperties `json:"properties"`
}
type LogicAppConnectionProperties struct {
	DisplayName       string       `json:"displayName"`
	Statuses          []ConnStatus `json:"statuses,omitempty"`
	API               ConnAPIRef   `json:"api"`
	ParameterValues   interface{}  `json:"parameterValues,omitempty"`
	ProvisioningState string       `json:"provisioningState"`
	CreatedTime       time.Time    `json:"createdTime"`
	ChangedTime       time.Time    `json:"changedTime"`
}
type ConnStatus    struct{ Status string `json:"status"`; Target string `json:"target,omitempty"`; Error *CloudErrorRef `json:"error,omitempty"` }
type CloudErrorRef struct{ Code string `json:"code"`; Message string `json:"message"` }
type ConnAPIRef    struct{ ID string `json:"id"`; Name string `json:"name"`; DisplayName string `json:"displayName,omitempty"`; Description string `json:"description,omitempty"`; Type string `json:"type"` }

type FunctionApp struct {
	ID         string                `json:"id"`
	Name       string                `json:"name"`
	Type       string                `json:"type"`
	Kind       string                `json:"kind"`
	Location   string                `json:"location"`
	Tags       map[string]string     `json:"tags,omitempty"`
	Properties FunctionAppProperties `json:"properties"`
	Identity   *ManagedIdentity      `json:"identity,omitempty"`
}
type FunctionAppProperties struct {
	Name                string     `json:"name"`
	State               string     `json:"state"`
	DefaultHostName     string     `json:"defaultHostName"`
	Enabled             bool       `json:"enabled"`
	ServerFarmID        string     `json:"serverFarmId"`
	Reserved            bool       `json:"reserved"`
	Kind                string     `json:"kind"`
	SiteConfig          SiteConfig `json:"siteConfig"`
	OutboundIPAddresses string     `json:"outboundIpAddresses"`
	HTTPSOnly           bool       `json:"httpsOnly"`
	ProvisioningState   string     `json:"provisioningState"`
}
type SiteConfig struct {
	NumberOfWorkers       int                `json:"numberOfWorkers"`
	DefaultDocuments      []string           `json:"defaultDocuments,omitempty"`
	NetFrameworkVersion   string             `json:"netFrameworkVersion,omitempty"`
	AppSettings           []AppSetting       `json:"appSettings,omitempty"`
	ConnectionStrings     []ConnectionString `json:"connectionStrings,omitempty"`
	Use32BitWorkerProcess bool               `json:"use32BitWorkerProcess"`
	FtpsState             string             `json:"ftpsState"`
	MinTLSVersion         string             `json:"minTlsVersion"`
	FunctionAppScaleLimit int                `json:"functionAppScaleLimit"`
}
type AppSetting      struct{ Name string `json:"name"`; Value string `json:"value"` }
type ConnectionString struct{ Name string `json:"name"`; ConnectionString string `json:"connectionString"`; Type int `json:"type"` }

type AppServicePlan struct {
	ID         string                   `json:"id"`
	Name       string                   `json:"name"`
	Type       string                   `json:"type"`
	Location   string                   `json:"location"`
	Kind       string                   `json:"kind"`
	Tags       map[string]string        `json:"tags,omitempty"`
	SKU        AppServiceSKU            `json:"sku"`
	Properties AppServicePlanProperties `json:"properties"`
}
type AppServiceSKU            struct{ Name string `json:"name"`; Tier string `json:"tier"`; Size string `json:"size"`; Family string `json:"family"`; Capacity int `json:"capacity"` }
type AppServicePlanProperties struct{ Name string `json:"name"`; WorkerSize int `json:"workerSize"`; WorkerSizeID int `json:"workerSizeId"`; NumberOfWorkers int `json:"numberOfWorkers"`; Reserved bool `json:"reserved"`; ProvisioningState string `json:"provisioningState"` }

type AppInsightsComponent struct {
	ID         string                `json:"id"`
	Name       string                `json:"name"`
	Type       string                `json:"type"`
	Location   string                `json:"location"`
	Kind       string                `json:"kind"`
	Tags       map[string]string     `json:"tags,omitempty"`
	Properties AppInsightsProperties `json:"properties"`
}
type AppInsightsProperties struct {
	ApplicationID                   string    `json:"ApplicationId"`
	AppID                           string    `json:"AppId"`
	ApplicationType                 string    `json:"Application_Type"`
	FlowType                        string    `json:"Flow_Type,omitempty"`
	RequestSource                   string    `json:"Request_Source,omitempty"`
	InstrumentationKey              string    `json:"InstrumentationKey"`
	ConnectionString                string    `json:"ConnectionString"`
	CreationDate                    time.Time `json:"CreationDate"`
	TenantID                        string    `json:"TenantId"`
	IngestionEndpoint               string    `json:"IngestionEndpoint"`
	WorkspaceResourceID             string    `json:"WorkspaceResourceId,omitempty"`
	RetentionInDays                 int       `json:"RetentionInDays"`
	ProvisioningState               string    `json:"provisioningState"`
	PublicNetworkAccessForIngestion string    `json:"publicNetworkAccessForIngestion"`
	PublicNetworkAccessForQuery     string    `json:"publicNetworkAccessForQuery"`
}

type DiagnosticSetting struct {
	ID         string                      `json:"id"`
	Name       string                      `json:"name"`
	Type       string                      `json:"type"`
	Properties DiagnosticSettingProperties `json:"properties"`
}
type DiagnosticSettingProperties struct {
	StorageAccountID   string         `json:"storageAccountId,omitempty"`
	EventHubAuthRuleID string         `json:"eventHubAuthorizationRuleId,omitempty"`
	EventHubName       string         `json:"eventHubName,omitempty"`
	WorkspaceID        string         `json:"workspaceId,omitempty"`
	Logs               []LogConfig    `json:"logs,omitempty"`
	Metrics            []MetricConfig `json:"metrics,omitempty"`
}
type LogConfig    struct{ Category string `json:"category,omitempty"`; CategoryGroup string `json:"categoryGroup,omitempty"`; Enabled bool `json:"enabled"`; RetentionPolicy *RetentionPolicy `json:"retentionPolicy,omitempty"` }
type MetricConfig struct{ TimeGrain string `json:"timeGrain,omitempty"`; Category string `json:"category"`; Enabled bool `json:"enabled"`; RetentionPolicy *RetentionPolicy `json:"retentionPolicy,omitempty"` }
type RetentionPolicy struct{ Enabled bool `json:"enabled"`; Days int `json:"days"` }

type EventHubNamespace struct {
	ID         string                      `json:"id"`
	Name       string                      `json:"name"`
	Type       string                      `json:"type"`
	Location   string                      `json:"location"`
	Tags       map[string]string           `json:"tags,omitempty"`
	SKU        EventHubSKU                 `json:"sku"`
	Properties EventHubNamespaceProperties `json:"properties"`
	Identity   *ManagedIdentity            `json:"identity,omitempty"`
}
type EventHubSKU struct{ Name string `json:"name"`; Tier string `json:"tier"`; Capacity int `json:"capacity"` }
type EventHubNamespaceProperties struct {
	ProvisioningState      string    `json:"provisioningState"`
	Status                 string    `json:"status"`
	CreatedAt              time.Time `json:"createdAt"`
	UpdatedAt              time.Time `json:"updatedAt"`
	ServiceBusEndpoint     string    `json:"serviceBusEndpoint"`
	MetricID               string    `json:"metricId"`
	IsAutoInflateEnabled   bool      `json:"isAutoInflateEnabled"`
	MaximumThroughputUnits int       `json:"maximumThroughputUnits"`
	KafkaEnabled           bool      `json:"kafkaEnabled"`
	ZoneRedundant          bool      `json:"zoneRedundant"`
	DisableLocalAuth       bool      `json:"disableLocalAuth"`
}
type EventHub struct {
	ID         string             `json:"id"`
	Name       string             `json:"name"`
	Type       string             `json:"type"`
	Properties EventHubProperties `json:"properties"`
}
type EventHubProperties struct {
	MessageRetentionInDays int64     `json:"messageRetentionInDays"`
	PartitionCount         int64     `json:"partitionCount"`
	PartitionIDs           []string  `json:"partitionIds"`
	Status                 string    `json:"status"`
	CreatedAt              time.Time `json:"createdAt"`
	UpdatedAt              time.Time `json:"updatedAt"`
}
type ConsumerGroup struct {
	ID         string                  `json:"id"`
	Name       string                  `json:"name"`
	Type       string                  `json:"type"`
	Properties ConsumerGroupProperties `json:"properties"`
}
type ConsumerGroupProperties struct {
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	UserMetadata string    `json:"userMetadata,omitempty"`
}
type ManagedIdentity struct {
	Type        string `json:"type"`
	PrincipalID string `json:"principalId,omitempty"`
	TenantID    string `json:"tenantId,omitempty"`
}
type PendingOperation struct {
	ID         string
	Status     string
	ResourceID string
	StartTime  time.Time
}
