package deletecreditcard

import (
	"context"
	"fms/internal/features/creditcards/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, value string) error {
	id, err := uuid.Parse(value)
	if err != nil {
		return kernel.NotFound("TDC no encontrada")
	}
	return r.DeleteCreditCard(ctx, id)
}
