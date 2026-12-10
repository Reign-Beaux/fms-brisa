package listmovements

import (
	"context"
	"fms/internal/features/creditcardmovements/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"time"
)

func Handle(ctx context.Context, r domain.Repository, id, month string) ([]domain.Movement, string, string, error) {
	v, e := uuid.Parse(id)
	if e != nil {
		return nil, "", "", kernel.NotFound("TDC no encontrada")
	}
	t, e := time.Parse("2006-01", month)
	if e != nil || t.Format("2006-01") != month {
		return nil, "", "", domain.Invalid("month", "El mes es inválido")
	}
	return r.ListMovements(ctx, v, t, t.AddDate(0, 1, 0))
}
