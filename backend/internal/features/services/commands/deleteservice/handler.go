package deleteservice

import (
	"context"
	"fms/internal/features/services/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, value string) error {
	id, err := uuid.Parse(value)
	if err != nil {
		return kernel.NotFound("Servicio no encontrado")
	}
	return r.DeleteService(ctx, id)
}
