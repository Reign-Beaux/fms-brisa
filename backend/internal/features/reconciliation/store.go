package reconciliation

import (
	"context"
	"errors"
	"fms/internal/features/reconciliation/domain"
	"fms/internal/kernel"
	"fms/internal/store/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type Store struct{ q *sqlcgen.Queries }

func NewStore(q *sqlcgen.Queries) *Store { return &Store{q} }
func dbid(id uuid.UUID) pgtype.UUID      { return pgtype.UUID{Bytes: id, Valid: true} }
func ptr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}
func (s *Store) CreateBalanceCheck(ctx context.Context, actor, account uuid.UUID, amount string) (domain.BalanceCheck, error) {
	var n pgtype.Numeric
	if err := n.Scan(amount); err != nil {
		return domain.BalanceCheck{}, err
	}
	r, err := s.q.CreateBalanceCheck(ctx, sqlcgen.CreateBalanceCheckParams{ID: dbid(uuid.New()), AccountID: dbid(account), Amount: n, CreatedBy: dbid(actor)})
	if err != nil {
		var e *pgconn.PgError
		if errors.As(err, &e) && e.Code == "23503" && e.ConstraintName == "fk_balance_checks_accounts" {
			return domain.BalanceCheck{}, kernel.Invalid("La cuenta no existe", map[string]any{"field": "account_id"})
		}
		return domain.BalanceCheck{}, err
	}
	return domain.BalanceCheck{ID: uuid.UUID(r.ID.Bytes), AccountID: uuid.UUID(r.AccountID.Bytes), Amount: r.Amount, CheckedAt: r.CheckedAt.Time, CreatedBy: uuid.UUID(r.CreatedBy.Bytes), CreatedByName: r.CreatedByName}, nil
}
func (s *Store) GetReconciliation(ctx context.Context) (domain.Reconciliation, error) {
	rows, err := s.q.ListReconciliation(ctx)
	if err != nil {
		return domain.Reconciliation{}, err
	}
	totals, err := s.q.ReconciliationTotals(ctx)
	if err != nil {
		return domain.Reconciliation{}, err
	}
	result := domain.Reconciliation{Items: make([]domain.Item, 0, len(rows)), CalculatedTotal: totals.CalculatedTotal, RealTotal: totals.RealTotal, DifferenceTotal: totals.DifferenceTotal}
	for _, r := range rows {
		item := domain.Item{AccountID: uuid.UUID(r.ID.Bytes), AccountType: r.AccountType, BankName: ptr(r.BankName), AccountNumber: ptr(r.AccountNumber), CalculatedBalance: r.CalculatedBalance}
		if r.UserFirstName.Valid && r.UserLastName.Valid {
			name := r.UserFirstName.String + " " + r.UserLastName.String
			item.UserName = &name
		}
		if r.CheckedAt.Valid {
			item.RealBalance = &r.RealBalance
			item.CheckedAt = &r.CheckedAt.Time
			item.CheckedByName = &r.CheckedByName
			item.Difference = &r.Difference
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}
