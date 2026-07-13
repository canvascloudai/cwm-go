# Cloud World Model — Go SDK

Zero-dependency Go client for the [Cloud World Model](https://www.cloudworldmodel.ai) simulation API. Uses only the Go standard library (`net/http`, `encoding/json`, `context`).

## Installation

```bash
go get github.com/cloudworldmodel/cwm-go
```

> **Self-hosted / Replit:** Point `baseURL` at your own deployment
> (`http://localhost:5000` in dev, `https://your-app.replit.app` in prod).

## Quickstart

```go
package main

import (
        "context"
        "fmt"
        "log"

        "github.com/cloudworldmodel/cwm-go/cwm"
)

func main() {
        client := cwm.New("https://www.cloudworldmodel.ai", "cwm_your_key_here")
        ctx := context.Background()

        // 1. Create a simulation
        sim, err := client.CreateSimulation(ctx, map[string]interface{}{
                "name": "prod-replica",
                "resources": []map[string]interface{}{
                        {
                                "id":       "web",
                                "type":     "compute",
                                "name":     "Web Server",
                                "provider": "aws",
                                "characteristics": map[string]interface{}{
                                        "size": "t3.medium",
                                },
                        },
                },
        })
        if err != nil {
                log.Fatal(err)
        }
        fmt.Println("Simulation ID:", sim.ID)

        // 2. Run a simulation step (pass cwm.Float64(rps) to set traffic, or nil to keep current)
        result, err := client.SimulateStep(ctx, sim.ID, cwm.Float64(1500), false)
        if err != nil {
                log.Fatal(err)
        }
        m := result.Metrics
        fmt.Printf("CPU: %.1f%%  Latency P95: %.1fms  Cost: $%.4f/hr\n",
                m.CPUUsage*100, m.LatencyP95, m.CostPerHour)
}
```

## RL Training Loop

```go
package main

import (
        "context"
        "fmt"
        "log"

        "github.com/cloudworldmodel/cwm-go/cwm"
)

func main() {
        client := cwm.New("https://www.cloudworldmodel.ai", "cwm_your_key_here")
        ctx := context.Background()

        // Create the simulation
        sim, err := client.CreateSimulation(ctx, map[string]interface{}{
                "name": "rl-training",
                "resources": []map[string]interface{}{
                        {"id": "web", "type": "compute", "name": "Web Server", "provider": "aws"},
                },
        })
        if err != nil {
                log.Fatal(err)
        }

        // Create the RL environment
        env, err := client.CreateRLEnvironment(ctx, sim.ID, &cwm.RlEpisodeConfig{
                MaxSteps:       100,
                InitialTraffic: 1000,
        })
        if err != nil {
                log.Fatal(err)
        }
        envID := env.Environment.ID

        // Training loop
        for episode := 0; episode < 5; episode++ {
                if episode > 0 {
                        if _, err := client.RLReset(ctx, envID); err != nil {
                                log.Fatal(err)
                        }
                }
                var totalReward float64
                for step := 0; step < 100; step++ {
                        result, err := client.RLStep(ctx, envID, cwm.RlAction{
                                Type: "scale_out",
                        })
                        if err != nil {
                                log.Fatal(err)
                        }
                        totalReward += result.Reward.Total
                        if result.Done {
                                break
                        }
                }
                fmt.Printf("Episode %d  total_reward=%.3f\n", episode+1, totalReward)
        }

        // Cleanup
        _ = client.DeleteSimulation(ctx, sim.ID)
}
```

## Chaos Engineering

```go
job, err := client.RunChaos(ctx, simID, "zone_failure", 300, "")
if err != nil {
    log.Fatal(err)
}

// Block until complete (default 2 s poll, 5 min timeout)
result, err := client.WaitForChaosJob(ctx, job.JobID, 0, 0)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Resilience score: %.1f  Grade: %s\n",
    result.ResilienceScore.Overall, result.ResilienceScore.Grade)
```

## Error Handling

```go
_, err := client.GetSimulation(ctx, "bad-id")
if err != nil {
    var cwmErr *cwm.CwmError
    if errors.As(err, &cwmErr) {
        fmt.Println(cwmErr.StatusCode) // e.g. 404
        fmt.Println(cwmErr.Message)    // e.g. "Simulation not found"
    }
}
```

## API Reference

| Method | Description |
|---|---|
| `CreateSimulation(ctx, spec)` | Create a virtual cloud environment |
| `GetSimulation(ctx, id)` | Fetch simulation state |
| `ListSimulations(ctx)` | List all simulations for the current key |
| `DeleteSimulation(ctx, id)` | Delete a simulation |
| `SimulateStep(ctx, id, traffic, beginnerMode)` | Advance one tick; returns `{Metrics, Simulation, Events}` |
| `InjectTraffic(ctx, id)` | Inject a random traffic spike |
| `InjectFailure(ctx, id)` | Trigger a random node failure |
| `CreateRLEnvironment(ctx, simID, cfg)` | Create Gym-compatible RL env |
| `RLStep(ctx, envID, action)` | Execute one RL action; returns `{Observation, Reward, Done, Info}` |
| `RLReset(ctx, envID)` | Start a new RL episode |
| `GetRLObservation(ctx, envID)` | Read current observation without stepping |
| `CloseRLEnvironment(ctx, envID)` | Cancel an RL environment |
| `ListChaosScenarios(ctx)` | Browse built-in failure scenarios |
| `RunChaos(ctx, simID, scenarioID, duration, webhookURL)` | Start async chaos experiment; returns `AsyncJobRef` |
| `GetChaosJob(ctx, jobID)` | Poll chaos job status |
| `GetChaosResults(ctx, jobID)` | Fetch resilience score + vulnerabilities |
| `WaitForChaosJob(ctx, jobID, poll, timeout)` | Block until chaos job finishes |
| `ExploreMulticloud(ctx, workload, weights, webhookURL)` | Start multi-cloud strategy exploration |
| `GetMulticloudJob(ctx, jobID)` | Poll exploration job status |
| `WaitForMulticloudJob(ctx, jobID, poll, timeout)` | Block until multi-cloud job finishes |
| `ValidatePrediction(ctx, simID, forecast, steps, webhookURL)` | Start prediction validation job |
| `OptimizePredictionThresholds(ctx, simID, forecast, steps, webhookURL)` | Start threshold optimization job |
| `WaitForPredictionJob(ctx, jobID, poll, timeout)` | Block until prediction job finishes |
| `CreateApiKey(ctx, name, scopes, expiresAt)` | Create an API key (admin scope required) |
| `ListApiKeys(ctx)` | List all API keys |
| `RevokeApiKey(ctx, keyID)` | Revoke an API key |

## RL Action Types

Valid values for `RlAction.Type`: `adjust_threshold`, `scale_out`, `scale_in`, `add_resource`, `remove_resource`

## Publishing the module

The `go get` command above resolves once `github.com/cloudworldmodel/cwm-go` is live.
To create the repo, push the code, and tag `v0.1.0` in one step:

```bash
# Requires a GitHub Personal Access Token with `repo` + `write:org` (create_repo) scopes.
GITHUB_TOKEN=ghp_... bash scripts/publish-go-sdk.sh
```

The script (at `scripts/publish-go-sdk.sh` in the main repo):
1. Creates `cloudworldmodel/cwm-go` via the GitHub REST API
2. Initialises a clean git repo from `sdk/go/`
3. Pushes `main` + the `v0.1.0` tag
4. Waits for `proxy.golang.org` to index the module
5. Verifies `go get github.com/cloudworldmodel/cwm-go@v0.1.0` in a temp module
