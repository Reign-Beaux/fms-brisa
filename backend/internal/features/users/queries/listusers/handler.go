package listusers

import (
	"context"
	"fms/internal/features/users/domain"
)

func Handle(ctx context.Context, r domain.Repository) ([]domain.User, error) {
	users, err := r.ListUsers(ctx)
	if users == nil && err == nil {
		users = []domain.User{}
	}
	return users, err
}
