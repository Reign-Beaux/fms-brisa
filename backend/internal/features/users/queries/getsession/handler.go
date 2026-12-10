package getsession

import (
	"context"
	"errors"
	"fms/internal/features/users/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
)

func Handle(ctx context.Context, repo domain.Repository, value string) (domain.User, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return domain.User{}, kernel.Unauthorized("Selecciona un usuario")
	}
	u, err := repo.GetUser(ctx, id)
	var e *kernel.Error
	if errors.As(err, &e) && e.Kind == kernel.NotFoundKind {
		return domain.User{}, kernel.Unauthorized("Selecciona un usuario")
	}
	return u, err
}
