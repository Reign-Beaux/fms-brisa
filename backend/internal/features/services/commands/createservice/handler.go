package createservice

import (
	"context"
	"fms/internal/features/services/domain"
	"fms/internal/kernel"
	"strings"
)

func Handle(ctx context.Context, r domain.Repository, name string) (domain.Service, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Service{}, kernel.Invalid("El nombre es obligatorio", map[string]any{"field": "name"})
	}
	return r.CreateService(ctx, name)
}
