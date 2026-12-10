package reconciliation

import (
	"context"
	"encoding/json"
	"fms/internal/features/reconciliation/commands/createbalancecheck"
	"fms/internal/features/reconciliation/domain"
	"fms/internal/features/reconciliation/queries/getreconciliation"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"net/http/httptest"
	"strings"
	"testing"
)

type stub struct{ calls int }

func (s *stub) CreateBalanceCheck(_ context.Context, actor, account uuid.UUID, amount string) (domain.BalanceCheck, error) {
	s.calls++
	return domain.BalanceCheck{CreatedBy: actor, AccountID: account, Amount: amount}, nil
}
func (s *stub) GetReconciliation(context.Context) (domain.Reconciliation, error) {
	return domain.Reconciliation{}, nil
}
func TestCreateValidation(t *testing.T) {
	id := uuid.New()
	actor := uuid.New()
	ctx := kernel.WithActor(context.Background(), kernel.Actor{UserID: actor})
	repo := &stub{}
	for _, amount := range []string{"0", "-0.00", "-1500.5", "999999999999.99"} {
		t.Run(amount, func(t *testing.T) {
			result, err := createbalancecheck.Handle(ctx, repo, id.String(), amount)
			if err != nil || result.Amount != amount || result.CreatedBy != actor {
				t.Fatalf("%+v %v", result, err)
			}
		})
	}
	for _, amount := range []string{"", "1.234", "abc", "1000000000000", "1,00", " 1", "1 "} {
		t.Run("invalid_"+amount, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/balance-checks", strings.NewReader(`{"account_id":"`+id.String()+`","amount":"`+amount+`"}`)).WithContext(ctx)
			w := httptest.NewRecorder()
			createbalancecheck.REST(repo)(w, req)
			if w.Code != 400 || !strings.Contains(w.Body.String(), `"amount"`) {
				t.Fatalf("%d %s", w.Code, w.Body.String())
			}
		})
	}
	req := httptest.NewRequest("POST", "/api/balance-checks", strings.NewReader(`{"account_id":"bad","amount":"0"}`)).WithContext(ctx)
	w := httptest.NewRecorder()
	createbalancecheck.REST(repo)(w, req)
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"account_id"`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	req = httptest.NewRequest("POST", "/api/balance-checks", strings.NewReader(`{"account_id":"`+id.String()+`","amount":"0"}`))
	w = httptest.NewRecorder()
	createbalancecheck.REST(repo)(w, req)
	if w.Code != 401 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if repo.calls != 4 {
		t.Fatalf("unexpected writes: %d", repo.calls)
	}
}
func TestEmptyItems(t *testing.T) {
	result, err := getreconciliation.Handle(context.Background(), &stub{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(result)
	if err != nil || !strings.Contains(string(b), `"items":[]`) {
		t.Fatalf("%s %v", b, err)
	}
}
