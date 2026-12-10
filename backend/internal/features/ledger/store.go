package ledger

import (
	"context"
	"fms/internal/features/ledger/domain"
	"fms/internal/store/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"time"
)

type Store struct{ q *sqlcgen.Queries }

func NewStore(q *sqlcgen.Queries) *Store { return &Store{q: q} }
func ptr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}
func group(rows []sqlcgen.ListLedgerMovementsRow, totals []sqlcgen.LedgerDayTotalsRow) []domain.Day {
	byDate := make(map[string]sqlcgen.LedgerDayTotalsRow, len(totals))
	for _, t := range totals {
		byDate[t.OccurredAt] = t
	}
	days := make([]domain.Day, 0, len(totals))
	for _, r := range rows {
		if len(days) == 0 || days[len(days)-1].Date != r.OccurredAt {
			t := byDate[r.OccurredAt]
			days = append(days, domain.Day{Date: r.OccurredAt, Movements: []domain.Movement{}, IncomeTotal: t.IncomeTotal, ExpenseTotal: t.ExpenseTotal})
		}
		var name *string
		if r.AccountUserFirstName.Valid && r.AccountUserLastName.Valid {
			n := r.AccountUserFirstName.String + " " + r.AccountUserLastName.String
			name = &n
		}
		d := &days[len(days)-1]
		d.Movements = append(d.Movements, domain.Movement{ID: uuid.UUID(r.ID.Bytes), AccountID: uuid.UUID(r.AccountID.Bytes), AccountType: r.AccountType, BankName: ptr(r.BankName), AccountNumber: ptr(r.AccountNumber), AccountUserName: name, Amount: r.Amount, MovementTypeName: ptr(r.MovementTypeName), ServiceName: ptr(r.ServiceName), Description: ptr(r.Description), CreditCardName: ptr(r.CreditCardName), CreatedByName: r.CreatedByName})
	}
	return days
}
func (s *Store) GetLedger(ctx context.Context, from, to time.Time) (domain.Ledger, error) {
	a, b := pgtype.Date{Time: from, Valid: true}, pgtype.Date{Time: to, Valid: true}
	rows, err := s.q.ListLedgerMovements(ctx, sqlcgen.ListLedgerMovementsParams{DateFrom: a, DateTo: b})
	if err != nil {
		return domain.Ledger{}, err
	}
	days, err := s.q.LedgerDayTotals(ctx, sqlcgen.LedgerDayTotalsParams{DateFrom: a, DateTo: b})
	if err != nil {
		return domain.Ledger{}, err
	}
	totals, err := s.q.LedgerMonthTotals(ctx, sqlcgen.LedgerMonthTotalsParams{DateFrom: a, DateTo: b})
	if err != nil {
		return domain.Ledger{}, err
	}
	cards, err := s.q.LedgerCreditCardCharges(ctx, sqlcgen.LedgerCreditCardChargesParams{DateFrom: a, DateTo: b})
	if err != nil {
		return domain.Ledger{}, err
	}
	result := domain.Ledger{Days: group(rows, days), IncomeTotal: totals.IncomeTotal, ExpenseTotal: totals.ExpenseTotal, NetTotal: totals.NetTotal, CreditCards: make([]domain.CreditCard, 0, len(cards))}
	for _, c := range cards {
		result.CreditCards = append(result.CreditCards, domain.CreditCard{CreditCardID: uuid.UUID(c.ID.Bytes), Name: c.Name, BankName: c.BankName, UserName: c.UserName, ChargesTotal: c.ChargesTotal})
	}
	return result, nil
}
