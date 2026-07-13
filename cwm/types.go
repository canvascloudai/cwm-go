// Package cwm provides a Go client for the Cloud World Model simulation API.
package cwm

// ResourceLocation describes the physical placement of a resource.
type ResourceLocation struct {
	RegionKey      string `json:"regionKey,omitempty"`
	ZoneKey        string `json:"zoneKey,omitempty"`
	LocalityType   string `json:"localityType,omitempty"`
	ProviderLabel  string `json:"providerLabel,omitempty"`
	FaultDomainKey string `json:"faultDomainKey,omitempty"`
}

// ResourceCharacteristics holds provider-specific sizing parameters.
type ResourceCharacteristics struct {
	Size          string  `json:"size,omitempty"`
	MaxThroughput float64 `json:"maxThroughput,omitempty"`
	MaxConnections int    `json:"maxConnections,omitempty"`
	BaseLatency   float64 `json:"baseLatency,omitempty"`
	CostMultiplier float64 `json:"costMultiplier,omitempty"`
	Autoscaling   bool    `json:"autoscaling,omitempty"`
	NodeCount     int     `json:"nodeCount,omitempty"`
}

// Resource represents a single cloud resource within a simulation.
type Resource struct {
	ID              string                  `json:"id,omitempty"`
	Type            string                  `json:"type,omitempty"`
	Name            string                  `json:"name,omitempty"`
	Provider        string                  `json:"provider,omitempty"`
	X               float64                 `json:"x,omitempty"`
	Y               float64                 `json:"y,omitempty"`
	Status          string                  `json:"status,omitempty"`
	CPUUsage        float64                 `json:"cpuUsage,omitempty"`
	Characteristics ResourceCharacteristics `json:"characteristics,omitempty"`
	Location        ResourceLocation        `json:"location,omitempty"`
}

// Connection represents a directed link between two resources.
type Connection struct {
	ID       string `json:"id,omitempty"`
	SourceID string `json:"sourceId,omitempty"`
	TargetID string `json:"targetId,omitempty"`
	Label    string `json:"label,omitempty"`
}

// AutoscalingConfig holds the autoscaling policy for a simulation.
type AutoscalingConfig struct {
	ScaleOutCPUThreshold        float64 `json:"scaleOutCpuThreshold,omitempty"`
	ScaleInCPUThreshold         float64 `json:"scaleInCpuThreshold,omitempty"`
	ScaleOutThroughputThreshold float64 `json:"scaleOutThroughputThreshold,omitempty"`
	ScaleInThroughputThreshold  float64 `json:"scaleInThroughputThreshold,omitempty"`
	ScaleOutLatencyThreshold    float64 `json:"scaleOutLatencyThreshold,omitempty"`
	CooldownSeconds             int     `json:"cooldownSeconds,omitempty"`
	MinInstances                int     `json:"minInstances,omitempty"`
	MaxInstances                int     `json:"maxInstances,omitempty"`
}

// Simulation is a virtual cloud environment managed by the API.
type Simulation struct {
	ID                string            `json:"id,omitempty"`
	Name              string            `json:"name,omitempty"`
	Description       string            `json:"description,omitempty"`
	Resources         []Resource        `json:"resources,omitempty"`
	Connections       []Connection      `json:"connections,omitempty"`
	CurrentTime       float64           `json:"currentTime,omitempty"`
	Traffic           float64           `json:"traffic,omitempty"`
	IsRunning         bool              `json:"isRunning,omitempty"`
	PlaybackSpeed     float64           `json:"playbackSpeed,omitempty"`
	LastCostPerHour   float64           `json:"lastCostPerHour,omitempty"`
	AutoscalingConfig AutoscalingConfig `json:"autoscalingConfig,omitempty"`
	APIKeyID          string            `json:"apiKeyId,omitempty"`
	CreatedAt         string            `json:"createdAt,omitempty"`
	UpdatedAt         string            `json:"updatedAt,omitempty"`
}

// Metrics holds a single time-series snapshot of simulation performance.
type Metrics struct {
	SimulationID      string  `json:"simulationId,omitempty"`
	Timestamp         float64 `json:"timestamp,omitempty"`
	LatencyP50        float64 `json:"latencyP50,omitempty"`
	LatencyP95        float64 `json:"latencyP95,omitempty"`
	LatencyP99        float64 `json:"latencyP99,omitempty"`
	CPUUsage          float64 `json:"cpuUsage,omitempty"`
	MemoryUsage       float64 `json:"memoryUsage,omitempty"`
	Throughput        float64 `json:"throughput,omitempty"`
	ErrorRate         float64 `json:"errorRate,omitempty"`
	CostPerHour       float64 `json:"costPerHour,omitempty"`
	CacheHitRate      float64 `json:"cacheHitRate,omitempty"`
	QueueDepth        float64 `json:"queueDepth,omitempty"`
}

// SimulateStepResult is returned by each call to SimulateStep.
type SimulateStepResult struct {
	Metrics    Metrics        `json:"metrics"`
	Simulation Simulation     `json:"simulation"`
	Events     []interface{}  `json:"events"`
}

// RlEpisodeConfig configures an RL training episode.
type RlEpisodeConfig struct {
	MaxSteps             int                `json:"maxSteps,omitempty"`
	TargetTrafficPattern string             `json:"targetTrafficPattern,omitempty"`
	InitialTraffic       float64            `json:"initialTraffic,omitempty"`
	TargetSLA            map[string]float64 `json:"targetSLA,omitempty"`
	CostBudgetPerHour    float64            `json:"costBudgetPerHour,omitempty"`
	EnableFailures       bool               `json:"enableFailures,omitempty"`
	ScenarioID           string             `json:"scenarioId,omitempty"`
}

// RlEnvironment represents an active RL training environment.
type RlEnvironment struct {
	ID            string          `json:"id,omitempty"`
	SimulationID  string          `json:"simulationId,omitempty"`
	EpisodeConfig RlEpisodeConfig `json:"episodeConfig,omitempty"`
	CurrentStep   int             `json:"currentStep,omitempty"`
	TotalReward   float64         `json:"totalReward,omitempty"`
	IsActive      bool            `json:"isActive,omitempty"`
	APIKeyID      string          `json:"apiKeyId,omitempty"`
	CreatedAt     string          `json:"createdAt,omitempty"`
	UpdatedAt     string          `json:"updatedAt,omitempty"`
}

// CreateRlEnvironmentResult is returned when creating an RL environment.
type CreateRlEnvironmentResult struct {
	Environment RlEnvironment          `json:"environment"`
	Observation map[string]interface{} `json:"observation"`
}

// RlAction represents a single action sent to the RL environment.
type RlAction struct {
	Type       string                 `json:"type"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// RlRewardComponents breaks down how the reward was computed.
type RlRewardComponents struct {
	Performance float64 `json:"performance"`
	Cost        float64 `json:"cost"`
	Stability   float64 `json:"stability"`
	SLA         float64 `json:"sla"`
}

// RlRewardMetrics holds the raw metrics used to compute the reward.
type RlRewardMetrics struct {
	AvgLatency   float64 `json:"avgLatency"`
	ErrorRate    float64 `json:"errorRate"`
	CostPerHour  float64 `json:"costPerHour"`
	SLAViolations float64 `json:"slaViolations"`
}

// RlReward is the reward signal returned after each RL step.
type RlReward struct {
	Total      float64            `json:"total"`
	Components RlRewardComponents `json:"components"`
	Metrics    RlRewardMetrics    `json:"metrics"`
}

// RlStepResult is returned by each call to RlStep.
type RlStepResult struct {
	Observation map[string]interface{} `json:"observation"`
	Reward      RlReward               `json:"reward"`
	Done        bool                   `json:"done"`
	Info        map[string]interface{} `json:"info"`
}

// ResilienceBreakdown holds the sub-scores of a chaos resilience result.
type ResilienceBreakdown struct {
	Recovery             float64 `json:"recovery"`
	Availability         float64 `json:"availability"`
	DataIntegrity        float64 `json:"dataIntegrity"`
	GracefulDegradation  float64 `json:"gracefulDegradation"`
}

// ResilienceScore is the overall result of a chaos experiment.
type ResilienceScore struct {
	Overall   float64             `json:"overall"`
	Breakdown ResilienceBreakdown `json:"breakdown"`
	Grade     string              `json:"grade"`
}

// ChaosJob represents an asynchronous chaos engineering job.
type ChaosJob struct {
	ID               string          `json:"id,omitempty"`
	Status           string          `json:"status,omitempty"`
	BaseSimulationID string          `json:"baseSimulationId,omitempty"`
	ScenarioID       string          `json:"scenarioId,omitempty"`
	ResilienceScore  ResilienceScore `json:"resilienceScore,omitempty"`
	Vulnerabilities  []interface{}   `json:"vulnerabilities,omitempty"`
	Recommendations  []string        `json:"recommendations,omitempty"`
	Timeline         []interface{}   `json:"timeline,omitempty"`
	CreatedAt        string          `json:"createdAt,omitempty"`
	CompletedAt      string          `json:"completedAt,omitempty"`
	Error            string          `json:"error,omitempty"`
}

// MultiCloudJob represents an asynchronous multi-cloud strategy exploration job.
type MultiCloudJob struct {
	ID               string                 `json:"id,omitempty"`
	Status           string                 `json:"status,omitempty"`
	WorkloadProfile  map[string]interface{} `json:"workloadProfile,omitempty"`
	TopStrategies    []interface{}          `json:"topStrategies,omitempty"`
	AllStrategies    []interface{}          `json:"allStrategies,omitempty"`
	ComparisonReport string                 `json:"comparisonReport,omitempty"`
	Progress         float64                `json:"progress,omitempty"`
	CreatedAt        string                 `json:"createdAt,omitempty"`
	UpdatedAt        string                 `json:"updatedAt,omitempty"`
	CompletedAt      string                 `json:"completedAt,omitempty"`
	Error            string                 `json:"error,omitempty"`
}

// PredictionJob represents an asynchronous predictive scaling job.
type PredictionJob struct {
	ID               string                 `json:"id,omitempty"`
	Type             string                 `json:"type,omitempty"`
	Status           string                 `json:"status,omitempty"`
	BaseSimulationID string                 `json:"baseSimulationId,omitempty"`
	ValidationResult map[string]interface{} `json:"validationResult,omitempty"`
	ThresholdTests   []interface{}          `json:"thresholdTests,omitempty"`
	BestThresholds   map[string]interface{} `json:"bestThresholds,omitempty"`
	Recommendations  []interface{}          `json:"recommendations,omitempty"`
	TrafficForecast  map[string]interface{} `json:"trafficForecast,omitempty"`
	CreatedAt        string                 `json:"createdAt,omitempty"`
	CompletedAt      string                 `json:"completedAt,omitempty"`
	Error            string                 `json:"error,omitempty"`
}

// AsyncJobRef is returned immediately when an async job is started.
type AsyncJobRef struct {
	JobID string `json:"jobId"`
}

// ApiKey represents an API key managed by the /api/keys endpoint.
type ApiKey struct {
	ID         string   `json:"id,omitempty"`
	Name       string   `json:"name,omitempty"`
	KeyPrefix  string   `json:"keyPrefix,omitempty"`
	Scopes     []string `json:"scopes,omitempty"`
	RateLimit  int      `json:"rateLimit,omitempty"`
	IsActive   bool     `json:"isActive,omitempty"`
	CreatedAt  string   `json:"createdAt,omitempty"`
	ExpiresAt  string   `json:"expiresAt,omitempty"`
	LastUsedAt string   `json:"lastUsedAt,omitempty"`
	UserID     string   `json:"userId,omitempty"`
}

// CreateApiKeyResult extends ApiKey with the one-time plaintext key.
type CreateApiKeyResult struct {
	ApiKey
	Key     string `json:"key,omitempty"`
	Message string `json:"message,omitempty"`
}
