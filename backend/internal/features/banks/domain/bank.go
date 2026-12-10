package domain

import (
	"context"
	"github.com/google/uuid"
)

type Bank struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type Repository interface {
	ListBanks(context.Context) ([]Bank, error)
	CreateBank(context.Context, string) (Bank, error)
	UpdateBank(context.Context, uuid.UUID, string) (Bank, error)
	DeleteBank(context.Context, uuid.UUID) error
}
