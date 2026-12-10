package getledger

import (
	"context"
	"fms/internal/features/ledger/domain"
	"fms/internal/kernel"
	"time"
)

func Handle(ctx context.Context, repo domain.Repository, month string) (domain.Ledger, error) {
	t, err := time.Parse("2006-01", month)
	if err != nil || t.Format("2006-01") != month {
		return domain.Ledger{}, kernel.Invalid("El mes es inválido", map[string]any{"field": "month"})
	}
	result, err := repo.GetLedger(ctx, t, t.AddDate(0, 1, 0))
	if err != nil {
		return domain.Ledger{}, err
	}
	result.Month = month
	return result, nil
}
