package createaccount

import (
	"context"
	"fms/internal/features/accounts/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"strings"
)

func Validate(bank, value string) (uuid.UUID, string, error) {
	id, err := uuid.Parse(bank)
	if err != nil {
		return uuid.Nil, "", kernel.Invalid("El banco es obligatorio", map[string]any{"field": "bank_id"})
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return uuid.Nil, "", kernel.Invalid("El número de cuenta es obligatorio", map[string]any{"field": "account_number"})
	}
	return id, value, nil
}
func Handle(ctx context.Context, r domain.Repository, bank, value string) (domain.Account, error) {
	actor, ok := kernel.ActorFrom(ctx)
	if !ok {
		return domain.Account{}, kernel.Unauthorized("Selecciona un usuario")
	}
	id, value, err := Validate(bank, value)
	if err != nil {
		return domain.Account{}, err
	}
	return r.CreateAccount(ctx, actor.UserID, id, value)
}
