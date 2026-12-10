package updatemovement

import (
	"context"
	"fms/internal/features/accountmovements/commands/createmovement"
	"fms/internal/features/accountmovements/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, id string, b createmovement.Body) (domain.Movement, error) {
	v, e := uuid.Parse(id)
	if e != nil {
		return domain.Movement{}, kernel.NotFound("Movimiento no encontrado")
	}
	in, e := createmovement.Validate(b)
	if e != nil {
		return domain.Movement{}, e
	}
	return r.UpdateMovement(ctx, v, in)
}
