package createbank

import (
	"context"
	"fms/internal/features/banks/domain"
	"fms/internal/kernel"
	"strings"
)

func Handle(ctx context.Context, r domain.Repository, name string) (domain.Bank, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Bank{}, kernel.Invalid("El nombre es obligatorio", map[string]any{"field": "name"})
	}
	return r.CreateBank(ctx, name)
}
