package domain

import (
	"context"
	"github.com/google/uuid"
)

type Service struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type Repository interface {
	ListServices(context.Context) ([]Service, error)
	CreateService(context.Context, string) (Service, error)
	UpdateService(context.Context, uuid.UUID, string) (Service, error)
	DeleteService(context.Context, uuid.UUID) error
}
