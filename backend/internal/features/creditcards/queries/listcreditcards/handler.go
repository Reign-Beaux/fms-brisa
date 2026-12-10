package listcreditcards

import (
	"context"
	"fms/internal/features/creditcards/domain"
)

func Handle(ctx context.Context, r domain.Repository) ([]domain.CreditCard, error) {
	return r.ListCreditCards(ctx)
}
