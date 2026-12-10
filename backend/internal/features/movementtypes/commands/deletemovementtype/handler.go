package deletemovementtype

import (
	"context"
	"fms/internal/features/movementtypes/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, value string) error {
	id, err := uuid.Parse(value)
	if err != nil {
		return kernel.NotFound("Tipo de movimiento no encontrado")
	}
	m, err := r.Get(ctx, id)
	if err != nil {
		return err
	}
	if m.IsCreditCardPayment {
		return kernel.Conflict("El tipo de pago a TDC no se puede borrar", nil)
	}
	return r.Delete(ctx, id)
}
