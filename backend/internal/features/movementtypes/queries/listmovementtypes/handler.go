package listmovementtypes

import (
	"context"
	"fms/internal/features/movementtypes/domain"
	"fms/internal/kernel"
)

func Handle(ctx context.Context, r domain.Repository, filter string) ([]domain.MovementType, error) {
	if filter != "" && filter != "account" && filter != "credit_card" {
		return nil, kernel.Invalid("Aplica a inválido", map[string]any{"field": "applies_to"})
	}
	return r.List(ctx, filter)
}
