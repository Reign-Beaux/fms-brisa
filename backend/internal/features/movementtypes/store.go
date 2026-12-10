package movementtypes

import (
	"context"
	"errors"
	"fms/internal/features/movementtypes/domain"
	"fms/internal/kernel"
	"fms/internal/store/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type Store struct{ q *sqlcgen.Queries }

func NewStore(q *sqlcgen.Queries) *Store { return &Store{q} }
func dbid(id uuid.UUID) pgtype.UUID      { return pgtype.UUID{Bytes: id, Valid: true} }
func convert(m sqlcgen.MovementType) domain.MovementType {
	return domain.MovementType{ID: uuid.UUID(m.ID.Bytes), Name: m.Name, AppliesTo: m.AppliesTo, Direction: m.Direction, IsCreditCardPayment: m.IsCreditCardPayment}
}
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return kernel.NotFound("Tipo de movimiento no encontrado")
	}
	var e *pgconn.PgError
	if errors.As(err, &e) {
		if e.Code == "23505" && e.ConstraintName == "uq_movement_types_name" {
			return kernel.Conflict("Ya existe un tipo de movimiento con ese nombre", nil)
		}
		if e.Code == "23503" {
			return kernel.Conflict("El tipo está en uso", nil)
		}
	}
	return err
}
func (s *Store) List(ctx context.Context, filter string) ([]domain.MovementType, error) {
	rows, err := s.q.ListMovementTypes(ctx, pgtype.Text{String: filter, Valid: filter != ""})
	if err != nil {
		return nil, err
	}
	out := make([]domain.MovementType, 0, len(rows))
	for _, m := range rows {
		out = append(out, convert(m))
	}
	return out, nil
}
func (s *Store) Get(ctx context.Context, id uuid.UUID) (domain.MovementType, error) {
	m, err := s.q.GetMovementType(ctx, dbid(id))
	return convert(m), translate(err)
}
func (s *Store) Create(ctx context.Context, m domain.MovementType) (domain.MovementType, error) {
	v, err := s.q.CreateMovementType(ctx, sqlcgen.CreateMovementTypeParams{ID: dbid(uuid.New()), Name: m.Name, AppliesTo: m.AppliesTo, Direction: m.Direction})
	return convert(v), translate(err)
}
func (s *Store) Update(ctx context.Context, m domain.MovementType) (domain.MovementType, error) {
	v, err := s.q.UpdateMovementType(ctx, sqlcgen.UpdateMovementTypeParams{ID: dbid(m.ID), Name: m.Name, AppliesTo: m.AppliesTo, Direction: m.Direction})
	return convert(v), translate(err)
}
func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.DeleteMovementType(ctx, dbid(id))
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return kernel.NotFound("Tipo de movimiento no encontrado")
	}
	return nil
}
func (s *Store) HasMovements(ctx context.Context, id uuid.UUID) (bool, error) {
	v, err := s.q.MovementTypeHasMovements(ctx, dbid(id))
	return v.Bool, err
}
