package updateservice

import (
	"context"
	"fms/internal/features/services/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"strings"
)

func Handle(ctx context.Context, r domain.Repository, value, name string) (domain.Service, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return domain.Service{}, kernel.NotFound("Servicio no encontrado")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Service{}, kernel.Invalid("El nombre es obligatorio", map[string]any{"field": "name"})
	}
	return r.UpdateService(ctx, id, name)
}
