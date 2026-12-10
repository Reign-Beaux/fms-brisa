package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fms/internal/features/ledger/domain"
	"fms/internal/features/ledger/queries/getledger"
	"fms/internal/kernel"
	"fms/internal/store/sqlcgen"
	"strings"
	"testing"
	"time"
)

type repoStub struct {
	called   bool
	from, to time.Time
}

func (r *repoStub) GetLedger(_ context.Context, from, to time.Time) (domain.Ledger, error) {
	r.called = true
	r.from = from
	r.to = to
	return domain.Ledger{}, nil
}
func TestMonthValidation(t *testing.T) {
	for _, m := range []string{"", "2026-13", "2026-1", "2026-01-15", "abcd-ef"} {
		r := &repoStub{}
		_, err := getledger.Handle(context.Background(), r, m)
		var k *kernel.Error
		if !errors.As(err, &k) || k.Kind != kernel.InvalidKind || k.Details["field"] != "month" || r.called {
			t.Fatalf("%q: %v called=%v", m, err, r.called)
		}
	}
	r := &repoStub{}
	result, err := getledger.Handle(context.Background(), r, "2024-02")
	if err != nil || result.Month != "2024-02" || r.to.Sub(r.from) != 29*24*time.Hour {
		t.Fatalf("range: %+v %v", r, err)
	}
}
func TestGroup(t *testing.T) {
	rows := []sqlcgen.ListLedgerMovementsRow{{OccurredAt: "2099-02-01"}, {OccurredAt: "2099-02-01"}, {OccurredAt: "2099-02-28"}}
	totals := []sqlcgen.LedgerDayTotalsRow{{OccurredAt: "2099-02-01", IncomeTotal: "2.00", ExpenseTotal: "1.00"}, {OccurredAt: "2099-02-28", IncomeTotal: "0.00", ExpenseTotal: "5.00"}}
	days := group(rows, totals)
	if len(days) != 2 || len(days[0].Movements) != 2 || days[1].Date != "2099-02-28" || days[1].ExpenseTotal != "5.00" {
		t.Fatalf("%+v", days)
	}
	b, err := json.Marshal(domain.Ledger{Days: group(nil, nil), CreditCards: []domain.CreditCard{}})
	if err != nil || !strings.Contains(string(b), `"days":[]`) || !strings.Contains(string(b), `"credit_cards":[]`) {
		t.Fatalf("%s %v", b, err)
	}
}
