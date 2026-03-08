package aigateway

import (
	"nuoying-ai/backend/internal/bootstrap"
	jobpkg "nuoying-ai/backend/internal/job"
	"nuoying-ai/backend/internal/service/aigwsvc"
)

type Overview = aigwsvc.Overview

type DispatchResult = aigwsvc.DispatchResult
type SimulationResult = aigwsvc.SimulationResult
type RuntimeConfig = aigwsvc.RuntimeConfig
type ProviderTestRequest = aigwsvc.ProviderTestRequest
type ProviderTestResult = aigwsvc.ProviderTestResult

func SubmitJob(userID int64, item jobpkg.Item) DispatchResult {
	providers := bootstrap.GetProviders()
	return providers.AIGateway.SubmitJob(userID, item)
}

func SyncJob(item jobpkg.Item) {
	providers := bootstrap.GetProviders()
	providers.AIGateway.SyncJob(item)
}

func BuildOverview(userID int64) Overview {
	providers := bootstrap.GetProviders()
	return providers.AIGateway.BuildOverview(userID)
}

func Simulate(req aigwsvc.SimulationRequest) SimulationResult {
	providers := bootstrap.GetProviders()
	return providers.AIGateway.Simulate(req)
}

func GetRuntimeConfig() RuntimeConfig {
	providers := bootstrap.GetProviders()
	return providers.AIGateway.GetRuntimeConfig()
}

func UpdateRuntimeConfig(next RuntimeConfig) (RuntimeConfig, error) {
	providers := bootstrap.GetProviders()
	return providers.AIGateway.UpdateRuntimeConfig(next)
}

func TestProvider(req ProviderTestRequest) (ProviderTestResult, error) {
	providers := bootstrap.GetProviders()
	return providers.AIGateway.TestProvider(req)
}

func DispatchMode() string {
	providers := bootstrap.GetProviders()
	return providers.AIGateway.DispatchMode()
}

func ExecuteDispatchedJob(item jobpkg.Item, workerID string) {
	providers := bootstrap.GetProviders()
	providers.AIGateway.ExecuteDispatchedJob(item, workerID)
}
