package banks

import (
	"context"
	"errors"
	"fms/internal/features/banks/domain"
	"fms/internal/kernel"
	"fms/internal/store/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type Store struct{ q *sqlcgen.Queries }

func NewStore(q *sqlcgen.Queries) *Store { return &Store{q} }
func convert(b sqlcgen.Bank) domain.Bank { return domain.Bank{ID: uuid.UUID(b.ID.Bytes), Name: b.Name} }
func dbid(id uuid.UUID) pgtype.UUID      { return pgtype.UUID{Bytes: id, Valid: true} }
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return kernel.NotFound("Banco no encontrado")
	}
	var e *pgconn.PgError
	if errors.As(err, &e) {
		if e.Code == "23505" && e.ConstraintName == "uq_banks_name" {
			return kernel.Conflict("Ya existe un banco con ese nombre", nil)
		}
		if e.Code == "23503" {
			return kernel.Conflict("El banco está en uso", nil)
		}
	}
	return err
}
func (s *Store) ListBanks(ctx context.Context) ([]domain.Bank, error) {
	rows, err := s.q.ListBanks(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Bank, 0, len(rows))
	for _, row := range rows {
		out = append(out, convert(row))
	}
	return out, nil
}
func (s *Store) CreateBank(ctx context.Context, name string) (domain.Bank, error) {
	b, err := s.q.CreateBank(ctx, sqlcgen.CreateBankParams{ID: dbid(uuid.New()), Name: name})
	return convert(b), translate(err)
}
func (s *Store) UpdateBank(ctx context.Context, id uuid.UUID, name string) (domain.Bank, error) {
	b, err := s.q.UpdateBank(ctx, sqlcgen.UpdateBankParams{ID: dbid(id), Name: name})
	return convert(b), translate(err)
}
func (s *Store) DeleteBank(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.DeleteBank(ctx, dbid(id))
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return kernel.NotFound("Banco no encontrado")
	}
	return nil
}
