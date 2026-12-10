package listservices

import (
	"context"
	"fms/internal/features/services/domain"
)

func Handle(ctx context.Context, r domain.Repository) ([]domain.Service, error) {
	return r.ListServices(ctx)
}
