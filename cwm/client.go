package cwm

import (
        "bytes"
        "context"
        "encoding/json"
        "fmt"
        "io"
        "net/http"
        "strings"
        "time"
)

// CwmError is returned when the Cloud World Model API responds with a non-2xx
// status code. It exposes the HTTP status code and the server error message so
// callers can branch on specific failure modes.
type CwmError struct {
        StatusCode int
        Message    string
}

func (e *CwmError) Error() string {
        return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

// Client is the Cloud World Model API client. Create one with New and reuse it
// across calls — it holds a single *http.Client internally.
type Client struct {
        baseURL    string
        apiKey     string
        httpClient *http.Client
}

// New creates a Client for the given base URL and API key.
// Pass an empty apiKey string to use the client without authentication
// (demo / unauthenticated endpoints only).
func New(baseURL, apiKey string) *Client {
        return &Client{
                baseURL: strings.TrimRight(baseURL, "/"),
                apiKey:  apiKey,
                httpClient: &http.Client{
                        Timeout: 30 * time.Second,
                },
        }
}

// request executes an authenticated HTTP request and decodes the JSON response
// into out. Pass nil for out to discard the response body (e.g. DELETE 204).
func (c *Client) request(ctx context.Context, method, path string, body, out interface{}) error {
        url := c.baseURL + path

        var reqBody io.Reader
        if body != nil {
                data, err := json.Marshal(body)
                if err != nil {
                        return fmt.Errorf("cwm: marshal request body: %w", err)
                }
                reqBody = bytes.NewReader(data)
        }

        req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
        if err != nil {
                return fmt.Errorf("cwm: build request: %w", err)
        }
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("Accept", "application/json")
        if c.apiKey != "" {
                req.Header.Set("Authorization", "Bearer "+c.apiKey)
        }

        resp, err := c.httpClient.Do(req)
        if err != nil {
                return fmt.Errorf("cwm: do request: %w", err)
        }
        defer resp.Body.Close()

        raw, err := io.ReadAll(resp.Body)
        if err != nil {
                return fmt.Errorf("cwm: read response body: %w", err)
        }

        if resp.StatusCode < 200 || resp.StatusCode >= 300 {
                var payload struct {
                        Error   string `json:"error"`
                        Message string `json:"message"`
                }
                msg := resp.Status
                if jerr := json.Unmarshal(raw, &payload); jerr == nil {
                        if payload.Error != "" {
                                msg = payload.Error
                        } else if payload.Message != "" {
                                msg = payload.Message
                        }
                }
                return &CwmError{StatusCode: resp.StatusCode, Message: msg}
        }

        if out != nil && len(raw) > 0 {
                if err := json.Unmarshal(raw, out); err != nil {
                        return fmt.Errorf("cwm: decode response: %w", err)
                }
        }
        return nil
}

// -----------------------------------------------------------------------
// Simulations
// -----------------------------------------------------------------------

// CreateSimulation provisions a new virtual cloud environment.
// spec must include at least "name" and "resources".
func (c *Client) CreateSimulation(ctx context.Context, spec map[string]interface{}) (*Simulation, error) {
        var out Simulation
        if err := c.request(ctx, http.MethodPost, "/api/simulations", spec, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// GetSimulation fetches the current state of a simulation by ID.
func (c *Client) GetSimulation(ctx context.Context, simulationID string) (*Simulation, error) {
        var out Simulation
        if err := c.request(ctx, http.MethodGet, "/api/simulations/"+simulationID, nil, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// ListSimulations returns all simulations visible to the current API key.
func (c *Client) ListSimulations(ctx context.Context) ([]Simulation, error) {
        var out []Simulation
        if err := c.request(ctx, http.MethodGet, "/api/simulations", nil, &out); err != nil {
                return nil, err
        }
        return out, nil
}

// DeleteSimulation deletes a simulation and all its associated resources.
func (c *Client) DeleteSimulation(ctx context.Context, simulationID string) error {
        return c.request(ctx, http.MethodDelete, "/api/simulations/"+simulationID, nil, nil)
}

// SimulateStep advances the simulation by one tick.
//
// Set traffic to a non-nil pointer to override the active traffic RPS for this
// step (including zero, which idles the simulation). Pass nil to leave the
// current traffic level unchanged.
// Set beginnerMode to true to request simplified AI explanations.
//
//      // Advance with 1500 RPS:
//      result, err := client.SimulateStep(ctx, simID, cwm.Float64(1500), false)
//
//      // Advance without changing traffic:
//      result, err := client.SimulateStep(ctx, simID, nil, false)
func (c *Client) SimulateStep(ctx context.Context, simulationID string, traffic *float64, beginnerMode bool) (*SimulateStepResult, error) {
        body := map[string]interface{}{
                "beginnerMode": beginnerMode,
        }
        if traffic != nil {
                body["traffic"] = *traffic
        }
        var out SimulateStepResult
        if err := c.request(ctx, http.MethodPost, "/api/simulations/"+simulationID+"/step", body, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// Float64 returns a pointer to the provided float64 value.
// Use it when calling SimulateStep to pass an explicit traffic override,
// including zero:
//
//      client.SimulateStep(ctx, id, cwm.Float64(0), false)   // idle step
//      client.SimulateStep(ctx, id, cwm.Float64(1500), false) // 1500 RPS
func Float64(v float64) *float64 { return &v }

// InjectTraffic injects a random traffic spike into the simulation.
func (c *Client) InjectTraffic(ctx context.Context, simulationID string) error {
        return c.request(ctx, http.MethodPost, "/api/simulations/"+simulationID+"/inject-traffic", nil, nil)
}

// InjectFailure triggers a random node failure in the simulation.
func (c *Client) InjectFailure(ctx context.Context, simulationID string) error {
        return c.request(ctx, http.MethodPost, "/api/simulations/"+simulationID+"/inject-failure", nil, nil)
}

// -----------------------------------------------------------------------
// RL Environments
// -----------------------------------------------------------------------

// CreateRLEnvironment creates a Gym-compatible RL environment linked to a
// simulation. Pass nil cfg to use the server default (maxSteps=300).
func (c *Client) CreateRLEnvironment(ctx context.Context, simulationID string, cfg *RlEpisodeConfig) (*CreateRlEnvironmentResult, error) {
        episodeCfg := interface{}(map[string]interface{}{"maxSteps": 300})
        if cfg != nil {
                episodeCfg = cfg
        }
        body := map[string]interface{}{
                "simulationId":  simulationID,
                "episodeConfig": episodeCfg,
        }
        var out CreateRlEnvironmentResult
        if err := c.request(ctx, http.MethodPost, "/api/rl/environments", body, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// RLStep executes one RL action and returns the next observation and reward.
func (c *Client) RLStep(ctx context.Context, envID string, action RlAction) (*RlStepResult, error) {
        body := map[string]interface{}{"action": action}
        var out RlStepResult
        if err := c.request(ctx, http.MethodPost, "/api/rl/environments/"+envID+"/step", body, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// RLReset resets the RL environment to start a new episode.
func (c *Client) RLReset(ctx context.Context, envID string) (map[string]interface{}, error) {
        var out map[string]interface{}
        if err := c.request(ctx, http.MethodPost, "/api/rl/environments/"+envID+"/reset", nil, &out); err != nil {
                return nil, err
        }
        return out, nil
}

// GetRLObservation returns the current observation without advancing the step.
func (c *Client) GetRLObservation(ctx context.Context, envID string) (map[string]interface{}, error) {
        var out map[string]interface{}
        if err := c.request(ctx, http.MethodGet, "/api/rl/environments/"+envID+"/observation", nil, &out); err != nil {
                return nil, err
        }
        return out, nil
}

// CloseRLEnvironment cancels an RL environment.
func (c *Client) CloseRLEnvironment(ctx context.Context, envID string) error {
        return c.request(ctx, http.MethodDelete, "/api/rl/environments/"+envID, nil, nil)
}

// -----------------------------------------------------------------------
// Chaos Engineering
// -----------------------------------------------------------------------

// ListChaosScenarios returns all built-in chaos scenarios (no auth required).
func (c *Client) ListChaosScenarios(ctx context.Context) ([]interface{}, error) {
        var out []interface{}
        if err := c.request(ctx, http.MethodGet, "/api/chaos/scenarios", nil, &out); err != nil {
                return nil, err
        }
        return out, nil
}

// RunChaos starts an asynchronous chaos experiment.
// scenarioID is the ID of a built-in scenario from ListChaosScenarios; pass an
// empty string to let the server pick its default failure mix.
// duration is the experiment duration in simulation steps.
// webhookURL may be empty to skip webhook delivery.
func (c *Client) RunChaos(ctx context.Context, simulationID, scenarioID string, duration int, webhookURL string) (*AsyncJobRef, error) {
        body := map[string]interface{}{
                "simulationId": simulationID,
                "duration":     duration,
        }
        if scenarioID != "" {
                body["scenarioId"] = scenarioID
        }
        if webhookURL != "" {
                body["webhookUrl"] = webhookURL
        }
        var envelope struct {
                Job struct {
                        ID string `json:"id"`
                } `json:"job"`
        }
        if err := c.request(ctx, http.MethodPost, "/api/chaos/run", body, &envelope); err != nil {
                return nil, err
        }
        return &AsyncJobRef{JobID: envelope.Job.ID}, nil
}

// GetChaosJob polls the status of a chaos job.
func (c *Client) GetChaosJob(ctx context.Context, jobID string) (*ChaosJob, error) {
        var out ChaosJob
        if err := c.request(ctx, http.MethodGet, "/api/chaos/jobs/"+jobID, nil, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// GetChaosResults returns the full results of a completed chaos job.
func (c *Client) GetChaosResults(ctx context.Context, jobID string) (*ChaosJob, error) {
        var out ChaosJob
        if err := c.request(ctx, http.MethodGet, "/api/chaos/jobs/"+jobID+"/results", nil, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// WaitForChaosJob blocks until the chaos job reaches a terminal state.
// pollInterval and timeout are standard Go time.Duration values; pass 0 for
// defaults (2s poll interval, 5 min timeout). Example:
//
//      result, err := client.WaitForChaosJob(ctx, jobID, 2*time.Second, 5*time.Minute)
//      result, err := client.WaitForChaosJob(ctx, jobID, 0, 0) // use defaults
func (c *Client) WaitForChaosJob(ctx context.Context, jobID string, pollInterval, timeout time.Duration) (*ChaosJob, error) {
        if pollInterval <= 0 {
                pollInterval = 2 * time.Second
        }
        if timeout <= 0 {
                timeout = 300 * time.Second
        }
        deadline := time.Now().Add(timeout)
        for {
                job, err := c.GetChaosJob(ctx, jobID)
                if err != nil {
                        return nil, err
                }
                switch job.Status {
                case "completed":
                        return c.GetChaosResults(ctx, jobID)
                case "failed", "cancelled":
                        return nil, &CwmError{StatusCode: 0, Message: fmt.Sprintf("chaos job %s ended with status %q: %s", jobID, job.Status, job.Error)}
                }
                if time.Now().After(deadline) {
                        return nil, fmt.Errorf("cwm: chaos job %s did not complete within %s (last status: %s)", jobID, timeout, job.Status)
                }
                select {
                case <-ctx.Done():
                        return nil, ctx.Err()
                case <-time.After(pollInterval):
                }
        }
}

// -----------------------------------------------------------------------
// Multi-Cloud Strategy
// -----------------------------------------------------------------------

// ExploreMulticloud starts an asynchronous multi-cloud strategy exploration.
// workload must include computeInstances, databaseInstances, storageGB,
// trafficRPS, latencyRequirementMs, and primaryRegion.
func (c *Client) ExploreMulticloud(ctx context.Context, workload map[string]interface{}, optimizationWeights map[string]float64, webhookURL string) (*AsyncJobRef, error) {
        body := map[string]interface{}{"workloadProfile": workload}
        if optimizationWeights != nil {
                body["optimizationWeights"] = optimizationWeights
        }
        if webhookURL != "" {
                body["webhookUrl"] = webhookURL
        }
        var envelope struct {
                Job struct {
                        ID string `json:"id"`
                } `json:"job"`
        }
        if err := c.request(ctx, http.MethodPost, "/api/multi-cloud/explore", body, &envelope); err != nil {
                return nil, err
        }
        return &AsyncJobRef{JobID: envelope.Job.ID}, nil
}

// GetMulticloudJob polls the status of a multi-cloud exploration job.
func (c *Client) GetMulticloudJob(ctx context.Context, jobID string) (*MultiCloudJob, error) {
        var out MultiCloudJob
        if err := c.request(ctx, http.MethodGet, "/api/multi-cloud/jobs/"+jobID, nil, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// GetMulticloudResults returns the ranked strategies from a completed job.
func (c *Client) GetMulticloudResults(ctx context.Context, jobID string) (*MultiCloudJob, error) {
        var out MultiCloudJob
        if err := c.request(ctx, http.MethodGet, "/api/multi-cloud/jobs/"+jobID+"/results", nil, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// WaitForMulticloudJob blocks until the multi-cloud job reaches a terminal state.
// pollInterval and timeout are standard Go time.Duration values; pass 0 for
// defaults (2s poll interval, 5 min timeout). Example:
//
//      result, err := client.WaitForMulticloudJob(ctx, jobID, 2*time.Second, 5*time.Minute)
//      result, err := client.WaitForMulticloudJob(ctx, jobID, 0, 0) // use defaults
func (c *Client) WaitForMulticloudJob(ctx context.Context, jobID string, pollInterval, timeout time.Duration) (*MultiCloudJob, error) {
        if pollInterval <= 0 {
                pollInterval = 2 * time.Second
        }
        if timeout <= 0 {
                timeout = 300 * time.Second
        }
        deadline := time.Now().Add(timeout)
        for {
                job, err := c.GetMulticloudJob(ctx, jobID)
                if err != nil {
                        return nil, err
                }
                switch job.Status {
                case "completed":
                        return c.GetMulticloudResults(ctx, jobID)
                case "failed", "cancelled":
                        return nil, &CwmError{StatusCode: 0, Message: fmt.Sprintf("multi-cloud job %s ended with status %q: %s", jobID, job.Status, job.Error)}
                }
                if time.Now().After(deadline) {
                        return nil, fmt.Errorf("cwm: multi-cloud job %s did not complete within %s (last status: %s)", jobID, timeout, job.Status)
                }
                select {
                case <-ctx.Done():
                        return nil, ctx.Err()
                case <-time.After(pollInterval):
                }
        }
}

// -----------------------------------------------------------------------
// Predictive Scaling
// -----------------------------------------------------------------------

// ValidatePrediction starts an async prediction validation job.
func (c *Client) ValidatePrediction(ctx context.Context, simulationID string, trafficForecast map[string]interface{}, testSteps int, webhookURL string) (*AsyncJobRef, error) {
        if testSteps <= 0 {
                testSteps = 100
        }
        body := map[string]interface{}{
                "simulationId":    simulationID,
                "trafficForecast": trafficForecast,
                "testSteps":       testSteps,
        }
        if webhookURL != "" {
                body["webhookUrl"] = webhookURL
        }
        var envelope struct {
                Job struct {
                        ID string `json:"id"`
                } `json:"job"`
        }
        if err := c.request(ctx, http.MethodPost, "/api/predictions/validate", body, &envelope); err != nil {
                return nil, err
        }
        return &AsyncJobRef{JobID: envelope.Job.ID}, nil
}

// OptimizePredictionThresholds starts an async autoscaling threshold optimization job.
func (c *Client) OptimizePredictionThresholds(ctx context.Context, simulationID string, trafficForecast map[string]interface{}, testSteps int, webhookURL string) (*AsyncJobRef, error) {
        if testSteps <= 0 {
                testSteps = 100
        }
        body := map[string]interface{}{
                "simulationId":    simulationID,
                "trafficForecast": trafficForecast,
                "testSteps":       testSteps,
        }
        if webhookURL != "" {
                body["webhookUrl"] = webhookURL
        }
        var envelope struct {
                Job struct {
                        ID string `json:"id"`
                } `json:"job"`
        }
        if err := c.request(ctx, http.MethodPost, "/api/predictions/optimize-thresholds", body, &envelope); err != nil {
                return nil, err
        }
        return &AsyncJobRef{JobID: envelope.Job.ID}, nil
}

// GetPredictionJob polls the status of a prediction job.
func (c *Client) GetPredictionJob(ctx context.Context, jobID string) (*PredictionJob, error) {
        var out PredictionJob
        if err := c.request(ctx, http.MethodGet, "/api/predictions/jobs/"+jobID, nil, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// GetPredictionResults returns the full results of a completed prediction job.
func (c *Client) GetPredictionResults(ctx context.Context, jobID string) (*PredictionJob, error) {
        var out PredictionJob
        if err := c.request(ctx, http.MethodGet, "/api/predictions/jobs/"+jobID+"/results", nil, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// WaitForPredictionJob blocks until the prediction job reaches a terminal state.
// pollInterval and timeout are standard Go time.Duration values; pass 0 for
// defaults (2s poll interval, 5 min timeout). Example:
//
//      result, err := client.WaitForPredictionJob(ctx, jobID, 2*time.Second, 5*time.Minute)
//      result, err := client.WaitForPredictionJob(ctx, jobID, 0, 0) // use defaults
func (c *Client) WaitForPredictionJob(ctx context.Context, jobID string, pollInterval, timeout time.Duration) (*PredictionJob, error) {
        if pollInterval <= 0 {
                pollInterval = 2 * time.Second
        }
        if timeout <= 0 {
                timeout = 300 * time.Second
        }
        deadline := time.Now().Add(timeout)
        for {
                job, err := c.GetPredictionJob(ctx, jobID)
                if err != nil {
                        return nil, err
                }
                switch job.Status {
                case "completed":
                        return c.GetPredictionResults(ctx, jobID)
                case "failed", "cancelled":
                        return nil, &CwmError{StatusCode: 0, Message: fmt.Sprintf("prediction job %s ended with status %q: %s", jobID, job.Status, job.Error)}
                }
                if time.Now().After(deadline) {
                        return nil, fmt.Errorf("cwm: prediction job %s did not complete within %s (last status: %s)", jobID, timeout, job.Status)
                }
                select {
                case <-ctx.Done():
                        return nil, ctx.Err()
                case <-time.After(pollInterval):
                }
        }
}

// -----------------------------------------------------------------------
// API Key Management
// -----------------------------------------------------------------------

// CreateApiKey creates a new API key (requires admin scope).
// scopes may be nil to use the server default. expiresAt is an ISO 8601
// timestamp string or empty to create a non-expiring key.
func (c *Client) CreateApiKey(ctx context.Context, name string, scopes []string, expiresAt string) (*CreateApiKeyResult, error) {
        body := map[string]interface{}{"name": name}
        if scopes != nil {
                body["scopes"] = scopes
        }
        if expiresAt != "" {
                body["expiresAt"] = expiresAt
        }
        var out CreateApiKeyResult
        if err := c.request(ctx, http.MethodPost, "/api/keys", body, &out); err != nil {
                return nil, err
        }
        return &out, nil
}

// ListApiKeys returns all API keys visible to the current principal.
func (c *Client) ListApiKeys(ctx context.Context) ([]ApiKey, error) {
        var out []ApiKey
        if err := c.request(ctx, http.MethodGet, "/api/keys", nil, &out); err != nil {
                return nil, err
        }
        return out, nil
}

// RevokeApiKey permanently deactivates an API key.
func (c *Client) RevokeApiKey(ctx context.Context, keyID string) error {
        return c.request(ctx, http.MethodDelete, "/api/keys/"+keyID, nil, nil)
}
