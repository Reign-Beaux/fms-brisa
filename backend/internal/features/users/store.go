package users

import (
	"context"
	"errors"
	"fms/internal/features/users/domain"
	"fms/internal/kernel"
	"fms/internal/store/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Store struct{ q *sqlcgen.Queries }

func NewStore(q *sqlcgen.Queries) *Store { return &Store{q} }
func convert(u sqlcgen.User) domain.User {
	return domain.User{ID: uuid.UUID(u.ID.Bytes), Name: u.Name, Lastname: u.Lastname}
}
func (s *Store) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := s.q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.User, 0, len(rows))
	for _, u := range rows {
		out = append(out, convert(u))
	}
	return out, nil
}
func (s *Store) GetUser(ctx context.Context, id uuid.UUID) (domain.User, error) {
	u, err := s.q.GetUser(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, kernel.NotFound("Usuario no encontrado")
	}
	return convert(u), err
}
func (s *Store) UserExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.q.UserExists(ctx, pgtype.UUID{Bytes: id, Valid: true})
}
