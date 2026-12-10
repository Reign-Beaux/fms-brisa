package deleteaccount

import (
	"context"
	"fms/internal/features/accounts/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, value string) error {
	id, err := uuid.Parse(value)
	if err != nil {
		return kernel.NotFound("Cuenta no encontrada")
	}
	return r.DeleteAccount(ctx, id)
}
