package updatebank

import (
	"context"
	"fms/internal/features/banks/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"strings"
)

func Handle(ctx context.Context, r domain.Repository, value, name string) (domain.Bank, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return domain.Bank{}, kernel.NotFound("Banco no encontrado")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Bank{}, kernel.Invalid("El nombre es obligatorio", map[string]any{"field": "name"})
	}
	return r.UpdateBank(ctx, id, name)
}
