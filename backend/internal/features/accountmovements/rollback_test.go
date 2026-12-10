package accountmovements

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fms/internal/kernel"
	"fms/internal/platform/config/source"
	"fms/internal/platform/postgres"
	"fms/internal/store/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type failingTx struct {
	pgx.Tx
	query string
}

func (tx failingTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if strings.Contains(sql, "-- name: "+tx.query+" ") {
		return pgconn.CommandTag{}, errors.New("forced")
	}
	return tx.Tx.Exec(ctx, sql, args...)
}

func rollbackPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod missing")
		}
		dir = parent
	}
	if _, err := os.Stat(filepath.Join(dir, "config/config.dev.yaml")); os.IsNotExist(err) {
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
	pool, err := postgres.Open(context.Background(), cfg.Database.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestPaymentRollbackIntegration(t *testing.T) {
	pool := rollbackPool(t)
	ctx := context.Background()
	var user, payment uuid.UUID
	for _, x := range []struct {
		query string
		dest  *uuid.UUID
	}{{"SELECT id FROM users LIMIT 1", &user}, {"SELECT id FROM movement_types WHERE applies_to='account' AND is_credit_card_payment", &payment}} {
		if err := pool.QueryRow(ctx, x.query).Scan(x.dest); err != nil {
			t.Fatal(err)
		}
	}
	bank, account, card1, card2, regular := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	cleanup := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, q, args...); err != nil {
			t.Error(err)
		}
	}
	exec("INSERT INTO banks(id,name) VALUES($1,$2)", bank, "rollback test "+bank.String())
	defer cleanup("DELETE FROM banks WHERE id=$1", bank)
	exec("INSERT INTO accounts(id,account_type,user_id,bank_id,account_number) VALUES($1,'bank',$2,$3,'test')", account, user, bank)
	defer cleanup("DELETE FROM accounts WHERE id=$1", account)
	exec("INSERT INTO credit_cards(id,user_id,bank_id,name) VALUES($1,$3,$4,$5),($2,$3,$4,$6)", card1, card2, user, bank, "rollback test "+card1.String(), "rollback test "+card2.String())
	defer cleanup("DELETE FROM credit_cards WHERE id IN ($1,$2)", card1, card2)
	exec("INSERT INTO movement_types(id,name,applies_to,direction) VALUES($1,$2,'account','expense')", regular, "rollback test "+regular.String())
	defer cleanup("DELETE FROM movement_types WHERE id=$1", regular)
	defer cleanup("DELETE FROM account_movements WHERE account_id=$1", account)
	ok := NewStore(pool, sqlcgen.New(pool))
	mux := func(s *Store) *http.ServeMux { m := http.NewServeMux(); New(s).Register(m); return m }
	good := mux(ok)
	fail := func(query string) *http.ServeMux {
		s := *ok
		s.begin = func(ctx context.Context) (pgx.Tx, error) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				return nil, err
			}
			return failingTx{Tx: tx, query: query}, nil
		}
		return mux(&s)
	}
	request := func(m *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r = r.WithContext(kernel.WithActor(r.Context(), kernel.Actor{UserID: user}))
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		return w
	}
	body := func(amount, day string, typ uuid.UUID, card *uuid.UUID, desc string) string {
		t.Helper()
		b, err := json.Marshal(map[string]any{"amount": amount, "occurred_at": day, "movement_type_id": typ, "credit_card_id": card, "service_id": nil, "description": desc})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	path := "/api/accounts/" + account.String() + "/movements"
	balance := func() string {
		t.Helper()
		w := request(good, "GET", path+"?month=2026-01", "")
		if w.Code != 200 {
			t.Fatalf("balance: %d %s", w.Code, w.Body.String())
		}
		var out struct {
			Balance string `json:"balance"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Balance
	}
	count := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	snapshot := func(id uuid.UUID) string {
		t.Helper()
		var s string
		err := pool.QueryRow(ctx, `SELECT json_build_object('account', row_to_json(a), 'payment', (SELECT row_to_json(c) FROM credit_card_movements c WHERE c.account_movement_id=a.id))::text FROM account_movements a WHERE a.id=$1`, id).Scan(&s)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	create := func(typ uuid.UUID, card *uuid.UUID) uuid.UUID {
		t.Helper()
		w := request(good, "POST", path, body("-10", "2026-01-15", typ, card, "antes"))
		if w.Code != 201 {
			t.Fatalf("create: %d %s", w.Code, w.Body.String())
		}
		var v struct {
			ID uuid.UUID `json:"id"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		if v.ID == uuid.Nil {
			t.Fatal("missing id")
		}
		return v.ID
	}
	checkError := func(w *httptest.ResponseRecorder) {
		t.Helper()
		var v struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		if w.Code != 500 || v.Error.Code != "internal" {
			t.Fatalf("expected 500 internal: %d %s", w.Code, w.Body.String())
		}
	}
	t.Run("create_insert", func(t *testing.T) {
		before := balance()
		n := count("SELECT count(*) FROM account_movements WHERE account_id=$1", account)
		cards := count("SELECT count(*) FROM credit_card_movements WHERE credit_card_id IN ($1,$2)", card1, card2)
		checkError(request(fail("InsertLinkedCreditCardMovement"), "POST", path, body("-10", "2026-01-15", payment, &card1, "antes")))
		if balance() != before || count("SELECT count(*) FROM account_movements WHERE account_id=$1", account) != n || count("SELECT count(*) FROM credit_card_movements WHERE credit_card_id IN ($1,$2)", card1, card2) != cards {
			t.Fatal("create changed committed data")
		}
	})
	for _, tc := range []struct {
		name, query           string
		initial, next         uuid.UUID
		initialCard, nextCard *uuid.UUID
		wantLinked            int
	}{{"update_payment", "UpdateLinkedCreditCardMovement", payment, payment, &card1, &card2, 1}, {"payment_to_normal", "DeleteLinkedCreditCardMovement", payment, regular, &card1, nil, 1}, {"normal_to_payment", "InsertLinkedCreditCardMovement", regular, payment, nil, &card1, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			id := create(tc.initial, tc.initialCard)
			before := snapshot(id)
			if n := count("SELECT count(*) FROM credit_card_movements WHERE account_movement_id=$1", id); n != tc.wantLinked {
				t.Fatalf("linked before: %d", n)
			}
			checkError(request(fail(tc.query), "PUT", "/api/account-movements/"+id.String(), body("-20", "2026-01-20", tc.next, tc.nextCard, "después")))
			if after := snapshot(id); after != before {
				t.Fatal(fmt.Sprintf("data changed: before %s after %s", before, after))
			}
			if n := count("SELECT count(*) FROM credit_card_movements WHERE account_movement_id=$1", id); n != tc.wantLinked {
				t.Fatalf("linked after: %d", n)
			}
		})
	}
}
