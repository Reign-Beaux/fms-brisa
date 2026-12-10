package domain

import (
	"context"
	"github.com/google/uuid"
)

type User struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Lastname string    `json:"lastname"`
}
type Repository interface {
	ListUsers(context.Context) ([]User, error)
	GetUser(context.Context, uuid.UUID) (User, error)
}
