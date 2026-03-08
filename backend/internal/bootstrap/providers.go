package bootstrap

import (
	"sync"

	"nuoying-ai/backend/internal/config"
	dbrepo "nuoying-ai/backend/internal/repository/db"
	"nuoying-ai/backend/internal/service/aigwsvc"
	"nuoying-ai/backend/internal/service/opssvc"
)

type Providers struct {
	Ops       opssvc.Service
	AIGateway *aigwsvc.Service
}

var (
	providersMu sync.RWMutex
	providers   Providers
)

func Init(cfg config.Config) {
	providersMu.Lock()
	defer providersMu.Unlock()
	aiGateway := aigwsvc.New(cfg.AI)
	providers = Providers{
		Ops:       newOpsService(cfg),
		AIGateway: &aiGateway,
	}
}

func GetProviders() Providers {
	providersMu.RLock()
	defer providersMu.RUnlock()
	return providers
}

func newOpsService(cfg config.Config) opssvc.Service {
	return opssvc.New(
		dbrepo.NewOrderReader(cfg.Database),
		dbrepo.NewPaymentReader(cfg.Database),
		dbrepo.NewFulfillmentReader(cfg.Database),
		dbrepo.NewTicketReader(cfg.Database),
		dbrepo.NewRefundReader(cfg.Database),
	)
}
