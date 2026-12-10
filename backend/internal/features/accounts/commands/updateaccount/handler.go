package updateaccount

import (
	"context"
	"fms/internal/features/accounts/commands/createaccount"
	"fms/internal/features/accounts/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, r domain.Repository, value, bank, name string) (domain.Account, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return domain.Account{}, kernel.NotFound("Cuenta no encontrada")
	}
	bid, name, err := createaccount.Validate(bank, name)
	if err != nil {
		return domain.Account{}, err
	}
	return r.UpdateAccount(ctx, id, bid, name)
}
