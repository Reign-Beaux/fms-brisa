package deletebank

import (
	"context"
	"fms/internal/features/banks/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, value string) error {
	id, err := uuid.Parse(value)
	if err != nil {
		return kernel.NotFound("Banco no encontrado")
	}
	return r.DeleteBank(ctx, id)
}
