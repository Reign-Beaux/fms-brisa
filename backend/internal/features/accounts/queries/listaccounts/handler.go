package listaccounts

import (
	"context"
	"fms/internal/features/accounts/domain"
)

func Handle(ctx context.Context, r domain.Repository) ([]domain.Account, error) {
	return r.ListAccounts(ctx)
}
