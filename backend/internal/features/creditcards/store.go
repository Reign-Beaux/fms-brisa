package creditcards

import (
	"context"
	"errors"
	"fms/internal/features/creditcards/domain"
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
func convert(r sqlcgen.GetCreditCardRow) domain.CreditCard {
	return domain.CreditCard{ID: uuid.UUID(r.ID.Bytes), UserID: uuid.UUID(r.UserID.Bytes), UserName: r.UserName, BankID: uuid.UUID(r.BankID.Bytes), BankName: r.BankName, Name: r.Name}
}
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return kernel.NotFound("TDC no encontrada")
	}
	var e *pgconn.PgError
	if errors.As(err, &e) && e.Code == "23503" {
		if e.ConstraintName == "fk_credit_cards_banks" {
			return kernel.Invalid("El banco no existe", map[string]any{"field": "bank_id"})
		}
		if e.ConstraintName == "fk_credit_card_movements_credit_cards" || e.ConstraintName == "fk_account_movements_credit_cards" {
			return kernel.Conflict("La TDC tiene movimientos", nil)
		}
	}
	return err
}
func (s *Store) get(ctx context.Context, id uuid.UUID) (domain.CreditCard, error) {
	r, e := s.q.GetCreditCard(ctx, dbid(id))
	return convert(r), translate(e)
}
func (s *Store) ListCreditCards(ctx context.Context) ([]domain.CreditCard, error) {
	rows, e := s.q.ListCreditCards(ctx)
	if e != nil {
		return nil, e
	}
	out := make([]domain.CreditCard, 0, len(rows))
	for _, r := range rows {
		out = append(out, convert(sqlcgen.GetCreditCardRow(r)))
	}
	return out, nil
}
func (s *Store) CreateCreditCard(ctx context.Context, user, bank uuid.UUID, name string) (domain.CreditCard, error) {
	id := uuid.New()
	e := s.q.CreateCreditCard(ctx, sqlcgen.CreateCreditCardParams{ID: dbid(id), UserID: dbid(user), BankID: dbid(bank), Name: name})
	if e != nil {
		return domain.CreditCard{}, translate(e)
	}
	return s.get(ctx, id)
}
func (s *Store) UpdateCreditCard(ctx context.Context, id, bank uuid.UUID, name string) (domain.CreditCard, error) {
	n, e := s.q.UpdateCreditCard(ctx, sqlcgen.UpdateCreditCardParams{ID: dbid(id), BankID: dbid(bank), Name: name})
	if e != nil {
		return domain.CreditCard{}, translate(e)
	}
	if n == 0 {
		return domain.CreditCard{}, kernel.NotFound("TDC no encontrada")
	}
	return s.get(ctx, id)
}
func (s *Store) DeleteCreditCard(ctx context.Context, id uuid.UUID) error {
	n, e := s.q.DeleteCreditCard(ctx, dbid(id))
	if e != nil {
		return translate(e)
	}
	if n == 0 {
		return kernel.NotFound("TDC no encontrada")
	}
	return nil
}
