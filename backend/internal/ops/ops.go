package ops

import (
	"nuoying-ai/backend/internal/bootstrap"
	"nuoying-ai/backend/internal/service/opssvc"
)

type Metrics = opssvc.Metrics

type BreakdownItem = opssvc.BreakdownItem

type Overview = opssvc.Overview

type ReconciliationMetrics = opssvc.ReconciliationMetrics

type LedgerEntry = opssvc.LedgerEntry

type Reconciliation = opssvc.Reconciliation

func BuildOverview(userID int64) Overview {
	providers := bootstrap.GetProviders()
	return providers.Ops.BuildOverview(userID)
}

func BuildReconciliation(userID int64) Reconciliation {
	providers := bootstrap.GetProviders()
	return providers.Ops.BuildReconciliation(userID)
}
