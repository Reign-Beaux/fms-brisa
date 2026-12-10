package deletemovement

import (
	"context"
	"fms/internal/features/creditcardmovements/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, id string) error {
	v, e := uuid.Parse(id)
	if e != nil {
		return kernel.NotFound("Movimiento no encontrado")
	}
	return r.DeleteMovement(ctx, v)
}
