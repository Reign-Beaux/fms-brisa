package updatecreditcard

import (
	"context"
	"fms/internal/features/creditcards/commands/createcreditcard"
	"fms/internal/features/creditcards/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, value, bank, name string) (domain.CreditCard, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return domain.CreditCard{}, kernel.NotFound("TDC no encontrada")
	}
	bid, name, err := createcreditcard.Validate(bank, name)
	if err != nil {
		return domain.CreditCard{}, err
	}
	return r.UpdateCreditCard(ctx, id, bid, name)
}
