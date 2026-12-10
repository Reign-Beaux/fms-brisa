package ledger_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"fms/internal/app"
	"fms/internal/features/ledger/domain"
	"fms/internal/platform/config/source"
	"fms/internal/platform/postgres"
	"github.com/google/uuid"
)

func TestLedgerIntegration(t *testing.T) {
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
	defer a.Close()
	bank, acc1, acc2, card1, card2, charge, payment, linked := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	var user1, user2 uuid.UUID
	var name1, name2 string
	if err := pool.QueryRow(ctx, "SELECT id, name || ' ' || lastname FROM users ORDER BY id LIMIT 1").Scan(&user1, &name1); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "SELECT id, name || ' ' || lastname FROM users WHERE id <> $1 ORDER BY id LIMIT 1", user1).Scan(&user2, &name2); err != nil {
		t.Fatal(err)
	}
	move1, move2, cashMove, nextMove := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	var cash, acctPayment, cardPayment uuid.UUID
	for _, v := range []struct {
		query string
		id    *uuid.UUID
	}{{"SELECT id FROM accounts WHERE account_type='cash'", &cash}, {"SELECT id FROM movement_types WHERE applies_to='account' AND is_credit_card_payment", &acctPayment}, {"SELECT id FROM movement_types WHERE applies_to='credit_card' AND is_credit_card_payment", &cardPayment}} {
		if err := pool.QueryRow(ctx, v.query).Scan(v.id); err != nil {
			t.Fatal(err)
		}
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, v := range []struct {
			q    string
			args []any
		}{
			{"DELETE FROM credit_card_movements WHERE credit_card_id IN ($1,$2)", []any{card1, card2}},
			{"DELETE FROM account_movements WHERE id IN ($1,$2,$3,$4,$5)", []any{move1, move2, cashMove, nextMove, linked}},
			{"DELETE FROM credit_cards WHERE id IN ($1,$2)", []any{card1, card2}},
			{"DELETE FROM accounts WHERE id IN ($1,$2)", []any{acc1, acc2}},
			{"DELETE FROM movement_types WHERE id IN ($1,$2)", []any{charge, payment}},
			{"DELETE FROM banks WHERE id=$1", []any{bank}},
		} {
			if _, err := pool.Exec(context.Background(), v.q, v.args...); err != nil {
				t.Error(err)
			}
		}
	})
	exec("INSERT INTO banks(id,name) VALUES ($1,$2)", bank, "Ledger "+bank.String())
	exec("INSERT INTO accounts(id,account_type,user_id,bank_id,account_number) VALUES ($1,'bank',$3,$5,'123'),($2,'bank',$4,$5,'456')", acc1, acc2, user1, user2, bank)
	exec("INSERT INTO credit_cards(id,user_id,bank_id,name) VALUES ($1,$3,$5,'Test card'),($2,$4,$5,'Empty card')", card1, card2, user1, user2, bank)
	exec("INSERT INTO movement_types(id,name,applies_to,direction) VALUES ($1,$2,'credit_card','expense'),($3,$4,'credit_card','income')", charge, "charge "+charge.String(), payment, "payment "+payment.String())
	exec("INSERT INTO account_movements(id,account_id,amount,occurred_at,description,created_by) VALUES ($1,$2,100.50,'2099-02-01','ingreso',$3),($4,$5,-20.25,'2099-02-01','gasto',$6),($7,$8,-30.50,'2099-02-28','café 😃',$3),($9,$2,777,'2099-03-01','fuera',$3)", move1, acc1, user1, move2, acc2, user2, cashMove, cash, nextMove)
	exec("INSERT INTO account_movements(id,account_id,amount,occurred_at,movement_type_id,credit_card_id,created_by) VALUES ($1,$2,-10,'2099-02-28',$3,$4,$5)", linked, acc1, acctPayment, card1, user1)
	exec("INSERT INTO credit_card_movements(id,credit_card_id,amount,occurred_at,movement_type_id,created_by,account_movement_id) VALUES ($1,$2,10,'2099-02-28',$3,$4,$5)", uuid.New(), card1, cardPayment, user1, linked)
	exec("INSERT INTO credit_card_movements(id,credit_card_id,amount,occurred_at,movement_type_id,created_by) VALUES ($1,$2,-55.75,'2099-02-01',$3,$4),($5,$2,20,'2099-02-02',$6,$4)", uuid.New(), card1, charge, user1, uuid.New(), payment)
	request := func(month string, cookie bool) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", "/api/ledger?month="+month, nil)
		if cookie {
			r.AddCookie(&http.Cookie{Name: "fms_user", Value: user1.String()})
		}
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	w := request("2099-02", true)
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var out domain.Ledger
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Days) != 2 || out.Days[0].Date != "2099-02-01" || out.Days[1].Date != "2099-02-28" || out.Days[0].IncomeTotal != "100.50" || out.Days[0].ExpenseTotal != "20.25" || out.Days[1].ExpenseTotal != "40.50" || out.IncomeTotal != "100.50" || out.ExpenseTotal != "60.75" || out.NetTotal != "39.75" {
		t.Fatalf("totals: %+v", out)
	}
	var foundCash, foundBank bool
	for _, day := range out.Days {
		for _, m := range day.Movements {
			if m.AccountID == cash {
				foundCash = true
				if m.BankName != nil || m.AccountNumber != nil || m.AccountUserName != nil || m.Description == nil || *m.Description != "café 😃" {
					t.Fatalf("cash %+v", m)
				}
			}
			if m.AccountID == acc2 {
				foundBank = m.AccountUserName != nil && *m.AccountUserName == name2 && m.BankName != nil && m.AccountNumber != nil
			}
		}
	}
	if !foundCash || !foundBank {
		t.Fatalf("missing accounts: %+v", out.Days)
	}
	found := map[uuid.UUID]domain.CreditCard{}
	for _, c := range out.CreditCards {
		found[c.CreditCardID] = c
	}
	if found[card1].ChargesTotal != "55.75" || found[card2].ChargesTotal != "0.00" || found[card1].UserName != name1 || found[card1].BankName == "" {
		t.Fatalf("cards %+v", found)
	}
	w = request("2099-04", true)
	if w.Code != 200 {
		t.Fatalf("empty %d %s", w.Code, w.Body.String())
	}
	if err = json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Days == nil || len(out.Days) != 0 || out.IncomeTotal != "0.00" || out.ExpenseTotal != "0.00" || out.NetTotal != "0.00" {
		t.Fatalf("empty %+v %v", out, err)
	}
	if w = request("2026-13", true); w.Code != 400 {
		t.Fatalf("invalid %d", w.Code)
	}
	if w = request("2099-02", false); w.Code != 401 {
		t.Fatalf("auth %d", w.Code)
	}
}
