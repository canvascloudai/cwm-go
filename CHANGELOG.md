# Changelog

All notable changes to the Cloud World Model Go SDK will be documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
This project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] — 2026-07-13

### Added

- `cwm.New(baseURL, apiKey)` — create an authenticated client
- `Float64(v float64) *float64` — helper for the optional `traffic` argument in `SimulateStep`
- **Simulation API**: `CreateSimulation`, `GetSimulation`, `ListSimulations`, `DeleteSimulation`, `SimulateStep`
- **Traffic & Failure**: `InjectTraffic`, `InjectFailure`
- **RL Lifecycle**: `CreateRLEnvironment`, `RLStep`, `RLReset`, `GetRLObservation`, `CloseRLEnvironment`
- **Chaos Engineering**: `ListChaosScenarios`, `RunChaos`, `GetChaosJob`, `GetChaosResults`, `WaitForChaosJob`
- **Multi-Cloud Exploration**: `ExploreMulticloud`, `GetMulticloudJob`, `WaitForMulticloudJob`
- **Predictive Scaling**: `ValidatePrediction`, `OptimizePredictionThresholds`, `WaitForPredictionJob`
- **API Key Management**: `CreateApiKey`, `ListApiKeys`, `RevokeApiKey`
- `CwmError` type exposing `StatusCode int` and `Message string` for structured error handling
- All blocking `WaitFor*` methods accept `time.Duration` for `pollInterval` and `timeout`; pass `0` to use defaults (2 s / 5 min)
- Zero external dependencies — only Go standard library (`net/http`, `encoding/json`, `context`, `time`)

[Unreleased]: https://github.com/cloudworldmodel/cwm-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/cloudworldmodel/cwm-go/releases/tag/v0.1.0
