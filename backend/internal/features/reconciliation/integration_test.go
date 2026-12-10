package reconciliation_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fms/internal/app"
	"fms/internal/features/reconciliation/domain"
	"fms/internal/platform/config/source"
	"fms/internal/platform/postgres"
	"github.com/google/uuid"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestReconciliationIntegration(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err = os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod missing")
		}
		dir = parent
	}
	if _, err = os.Stat(filepath.Join(dir, "config/config.dev.yaml")); os.IsNotExist(err) {
		t.Skip("config.dev.yaml missing")
	} else if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENV", "dev")
	t.Setenv("APP_ENV", "dev")
	cfg, err := source.Load(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, err := postgres.Open(ctx, cfg.Database.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	a, err := app.New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	var user uuid.UUID
	var name string
	if err = pool.QueryRow(ctx, "SELECT id, name || ' ' || lastname FROM users ORDER BY id LIMIT 1").Scan(&user, &name); err != nil {
		t.Fatal(err)
	}
	bank, account, empty, movement, oldCheck := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, q := range []string{"DELETE FROM balance_checks WHERE account_id IN ($1,$2)", "DELETE FROM account_movements WHERE account_id IN ($1,$2)", "DELETE FROM accounts WHERE id IN ($1,$2)"} {
			if _, e := pool.Exec(context.Background(), q, account, empty); e != nil {
				t.Error(e)
			}
		}
		if _, e := pool.Exec(context.Background(), "DELETE FROM banks WHERE id=$1", bank); e != nil {
			t.Error(e)
		}
	})
	exec("INSERT INTO banks(id,name) VALUES ($1,$2)", bank, "Reconciliation "+bank.String())
	exec("INSERT INTO accounts(id,account_type,user_id,bank_id,account_number) VALUES ($1,'bank',$3,$4,'test1'),($2,'bank',$3,$4,'test2')", account, empty, user, bank)
	exec("INSERT INTO account_movements(id,account_id,amount,occurred_at,description,created_by) VALUES ($1,$2,100.25,CURRENT_DATE,'test',$3)", movement, account, user)
	exec("INSERT INTO balance_checks(id,account_id,amount,checked_at,created_by) VALUES ($1,$2,45,'2000-01-01',$3)", oldCheck, account, user)
	request := func(method, path string, body []byte) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "fms_user", Value: user.String()})
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	w := request("POST", "/api/balance-checks", []byte(`{"account_id":"`+account.String()+`","amount":"-5.50"}`))
	if w.Code != 201 {
		t.Fatalf("post %d %s", w.Code, w.Body.String())
	}
	var check domain.BalanceCheck
	if err = json.Unmarshal(w.Body.Bytes(), &check); err != nil || check.ID == uuid.Nil || check.AccountID != account || check.Amount != "-5.50" || check.CreatedBy != user || check.CreatedByName != name || check.CheckedAt.IsZero() {
		t.Fatalf("check %+v %v", check, err)
	}
	var persisted string
	if err = pool.QueryRow(ctx, "SELECT amount::text FROM balance_checks WHERE id=$1", check.ID).Scan(&persisted); err != nil || persisted != "-5.50" {
		t.Fatalf("persisted %q %v", persisted, err)
	}
	w = request("POST", "/api/balance-checks", []byte(`{"account_id":"`+uuid.New().String()+`","amount":"0"}`))
	if w.Code != 400 || !bytes.Contains(w.Body.Bytes(), []byte(`"account_id"`)) {
		t.Fatalf("missing %d %s", w.Code, w.Body.String())
	}
	w = request("GET", "/api/reconciliation", nil)
	if w.Code != 200 {
		t.Fatalf("get %d %s", w.Code, w.Body.String())
	}
	var result domain.Reconciliation
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Items) == 0 || result.Items[0].AccountType != "cash" || result.Items[0].BankName != nil || result.Items[0].UserName != nil {
		t.Fatalf("cash %+v", result.Items)
	}
	parse := func(v string) *big.Rat {
		t.Helper()
		r, ok := new(big.Rat).SetString(v)
		if !ok {
			t.Fatal(v)
		}
		return r
	}
	calc, real := new(big.Rat), new(big.Rat)
	for _, it := range result.Items {
		calc.Add(calc, parse(it.CalculatedBalance))
		if it.RealBalance != nil {
			real.Add(real, parse(*it.RealBalance))
		}
	}
	if result.CalculatedTotal != calc.FloatString(2) || result.RealTotal != real.FloatString(2) || result.DifferenceTotal != new(big.Rat).Sub(real, calc).FloatString(2) {
		t.Fatalf("totals result=%+v", result)
	}
	found := map[uuid.UUID]domain.Item{}
	for _, item := range result.Items {
		found[item.AccountID] = item
	}
	item := found[account]
	if item.CalculatedBalance != "100.25" || item.RealBalance == nil || *item.RealBalance != "-5.50" || item.Difference == nil || *item.Difference != "-105.75" || item.CheckedByName == nil || *item.CheckedByName != name || item.CheckedAt == nil {
		t.Fatalf("item %+v", item)
	}
	item = found[empty]
	if item.CalculatedBalance != "0.00" || item.RealBalance != nil || item.Difference != nil || item.CheckedAt != nil || item.CheckedByName != nil {
		t.Fatalf("empty %+v", item)
	}
	// Un saldo real válido y un saldo calculado de signo opuesto pueden
	// producir una diferencia con más de doce dígitos enteros.
	largeMovement, largeCheck := uuid.New(), uuid.New()
	exec("INSERT INTO account_movements(id,account_id,amount,occurred_at,description,created_by) VALUES ($1,$2,-0.02,CURRENT_DATE,'extremo',$3)", largeMovement, empty, user)
	exec("INSERT INTO balance_checks(id,account_id,amount,created_by) VALUES ($1,$2,999999999999.99,$3)", largeCheck, empty, user)
	w = request("GET", "/api/reconciliation", nil)
	if w.Code != 200 {
		t.Fatalf("large difference: %d %s", w.Code, w.Body.String())
	}
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	foundLarge := false
	for _, item := range result.Items {
		if item.AccountID == empty {
			foundLarge = true
			if item.Difference == nil || *item.Difference != "1000000000000.01" {
				t.Fatalf("large difference: %+v", item)
			}
		}
	}
	if !foundLarge {
		t.Fatal("large account missing")
	}

}
