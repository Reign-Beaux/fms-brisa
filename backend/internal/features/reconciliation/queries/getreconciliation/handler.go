package getreconciliation

import (
	"context"
	"fms/internal/features/reconciliation/domain"
)

func Handle(ctx context.Context, repo domain.Repository) (domain.Reconciliation, error) {
	result, err := repo.GetReconciliation(ctx)
	if err == nil && result.Items == nil {
		result.Items = []domain.Item{}
	}
	return result, err
}
