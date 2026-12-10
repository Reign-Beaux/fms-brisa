package createbalancecheck

import (
	"context"
	"fms/internal/features/reconciliation/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"regexp"
)

var amountPattern = regexp.MustCompile(`^-?\d{1,12}(\.\d{1,2})?$`)

func Handle(ctx context.Context, repo domain.Repository, account, amount string) (domain.BalanceCheck, error) {
	actor, ok := kernel.ActorFrom(ctx)
	if !ok {
		return domain.BalanceCheck{}, kernel.Unauthorized("Selecciona un usuario")
	}
	id, err := uuid.Parse(account)
	if err != nil {
		return domain.BalanceCheck{}, kernel.Invalid("La cuenta es obligatoria", map[string]any{"field": "account_id"})
	}
	if !amountPattern.MatchString(amount) {
		return domain.BalanceCheck{}, kernel.Invalid("El monto debe ser válido", map[string]any{"field": "amount"})
	}
	return repo.CreateBalanceCheck(ctx, actor.UserID, id, amount)
}
