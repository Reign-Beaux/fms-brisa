package accounts

import (
	"context"
	"errors"
	"fms/internal/features/accounts/domain"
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
func ptrid(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	v := uuid.UUID(id.Bytes)
	return &v
}
func ptrtext(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}
func convert(r sqlcgen.GetAccountRow) domain.Account {
	a := domain.Account{ID: uuid.UUID(r.ID.Bytes), AccountType: r.AccountType, UserID: ptrid(r.UserID), BankID: ptrid(r.BankID), BankName: ptrtext(r.BankName), AccountNumber: ptrtext(r.AccountNumber), Balance: r.Balance}
	if r.UserID.Valid {
		a.UserName = &r.UserName
	}
	return a
}
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return kernel.NotFound("Cuenta no encontrada")
	}
	var e *pgconn.PgError
	if errors.As(err, &e) && e.Code == "23503" {
		if e.ConstraintName == "fk_accounts_banks" {
			return kernel.Invalid("El banco no existe", map[string]any{"field": "bank_id"})
		}
		if e.ConstraintName == "fk_account_movements_accounts" || e.ConstraintName == "fk_balance_checks_accounts" {
			return kernel.Conflict("La cuenta tiene movimientos", nil)
		}
	}
	return err
}
func (s *Store) get(ctx context.Context, id uuid.UUID) (domain.Account, error) {
	r, e := s.q.GetAccount(ctx, dbid(id))
	return convert(r), translate(e)
}
func (s *Store) ListAccounts(ctx context.Context) ([]domain.Account, error) {
	rows, e := s.q.ListAccounts(ctx)
	if e != nil {
		return nil, e
	}
	out := make([]domain.Account, 0, len(rows))
	for _, r := range rows {
		out = append(out, convert(sqlcgen.GetAccountRow(r)))
	}
	return out, nil
}
func (s *Store) CreateAccount(ctx context.Context, user, bank uuid.UUID, number string) (domain.Account, error) {
	id := uuid.New()
	e := s.q.CreateAccount(ctx, sqlcgen.CreateAccountParams{ID: dbid(id), UserID: dbid(user), BankID: dbid(bank), AccountNumber: pgtype.Text{String: number, Valid: true}})
	if e != nil {
		return domain.Account{}, translate(e)
	}
	return s.get(ctx, id)
}
func (s *Store) UpdateAccount(ctx context.Context, id, bank uuid.UUID, number string) (domain.Account, error) {
	n, e := s.q.UpdateAccount(ctx, sqlcgen.UpdateAccountParams{ID: dbid(id), BankID: dbid(bank), AccountNumber: pgtype.Text{String: number, Valid: true}})
	if e != nil {
		return domain.Account{}, translate(e)
	}
	if n == 0 {
		a, e := s.get(ctx, id)
		if e != nil {
			return a, e
		}
		return domain.Account{}, kernel.Conflict("La Caja física no se puede editar", nil)
	}
	return s.get(ctx, id)
}
func (s *Store) DeleteAccount(ctx context.Context, id uuid.UUID) error {
	a, e := s.get(ctx, id)
	if e != nil {
		return e
	}
	if a.AccountType == "cash" {
		return kernel.Conflict("La Caja física no se puede borrar", nil)
	}
	n, e := s.q.DeleteAccount(ctx, dbid(id))
	if e != nil {
		return translate(e)
	}
	if n == 0 {
		return kernel.NotFound("Cuenta no encontrada")
	}
	return nil
}
