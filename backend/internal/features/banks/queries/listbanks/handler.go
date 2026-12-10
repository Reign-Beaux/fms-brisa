package listbanks

import (
	"context"
	"fms/internal/features/banks/domain"
)

func Handle(ctx context.Context, r domain.Repository) ([]domain.Bank, error) { return r.ListBanks(ctx) }
