package services

import (
	"context"
	"errors"
	"fms/internal/features/services/domain"
	"fms/internal/kernel"
	"fms/internal/store/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type Store struct{ q *sqlcgen.Queries }

func NewStore(q *sqlcgen.Queries) *Store { return &Store{q} }
func convert(b sqlcgen.Service) domain.Service {
	return domain.Service{ID: uuid.UUID(b.ID.Bytes), Name: b.Name}
}
func dbid(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return kernel.NotFound("Servicio no encontrado")
	}
	var e *pgconn.PgError
	if errors.As(err, &e) {
		if e.Code == "23505" && e.ConstraintName == "uq_services_name" {
			return kernel.Conflict("Ya existe un servicio con ese nombre", nil)
		}
		if e.Code == "23503" {
			return kernel.Conflict("El servicio está en uso", nil)
		}
	}
	return err
}
func (s *Store) ListServices(ctx context.Context) ([]domain.Service, error) {
	rows, err := s.q.ListServices(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Service, 0, len(rows))
	for _, row := range rows {
		out = append(out, convert(row))
	}
	return out, nil
}
func (s *Store) CreateService(ctx context.Context, name string) (domain.Service, error) {
	b, err := s.q.CreateService(ctx, sqlcgen.CreateServiceParams{ID: dbid(uuid.New()), Name: name})
	return convert(b), translate(err)
}
func (s *Store) UpdateService(ctx context.Context, id uuid.UUID, name string) (domain.Service, error) {
	b, err := s.q.UpdateService(ctx, sqlcgen.UpdateServiceParams{ID: dbid(id), Name: name})
	return convert(b), translate(err)
}
func (s *Store) DeleteService(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.DeleteService(ctx, dbid(id))
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return kernel.NotFound("Servicio no encontrado")
	}
	return nil
}
