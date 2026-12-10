package createsession

import (
	"context"
	"fms/internal/features/users/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Invalid() error { return kernel.Invalid("user_id inválido", map[string]any{"field": "user_id"}) }
func Handle(ctx context.Context, repo domain.Repository, value string) (domain.User, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return domain.User{}, Invalid()
	}
	return repo.GetUser(ctx, id)
}
