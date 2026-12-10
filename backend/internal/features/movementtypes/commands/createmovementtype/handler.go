package createmovementtype

import (
	"context"
	"fms/internal/features/movementtypes/domain"
	"fms/internal/kernel"
	"strings"
)

func Validate(m domain.MovementType) (domain.MovementType, error) {
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		return m, kernel.Invalid("El nombre es obligatorio", map[string]any{"field": "name"})
	}
	if m.AppliesTo != "account" && m.AppliesTo != "credit_card" {
		return m, kernel.Invalid("Aplica a inválido", map[string]any{"field": "applies_to"})
	}
	if m.Direction != "income" && m.Direction != "expense" {
		return m, kernel.Invalid("Dirección inválida", map[string]any{"field": "direction"})
	}
	return m, nil
}
func Handle(ctx context.Context, r domain.Repository, m domain.MovementType) (domain.MovementType, error) {
	m, err := Validate(m)
	if err != nil {
		return m, err
	}
	return r.Create(ctx, m)
}
