package app

import (
	"context"
	"encoding/json"
	"fms/internal/kernel"
	"fms/internal/platform/rest"
	"github.com/google/uuid"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestIntegration(t *testing.T) {
	a, err := New(context.Background(), devConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	s := httptest.NewServer(a.Handler())
	defer s.Close()
	for _, tc := range []struct{ path, want string }{{"/healthz", "ok"}, {"/readyz", "ready"}} {
		r, err := http.Get(s.URL + tc.path)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil || r.StatusCode != 200 || !strings.Contains(string(b), tc.want) {
			t.Fatalf("%s: %d %s %v", tc.path, r.StatusCode, b, err)
		}
	}
}

func TestUsersAndSessionIntegration(t *testing.T) {
	cfg := devConfig(t)
	if cfg.Auth.CookieSecure {
		t.Fatal("development cookie must be insecure")
	}
	a, err := New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.Mux().HandleFunc("GET /api/protected", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := kernel.ActorFrom(r.Context()); !ok {
			t.Error("missing actor")
		}
		w.WriteHeader(200)
	})
	request := func(method, path, body, cookie string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: rest.UserCookie, Value: cookie})
		}
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	w := request("GET", "/api/users", "", "")
	var list struct {
		Items []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Lastname string `json:"lastname"`
		} `json:"items"`
	}
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 2 || list.Items[0].Name != "Brenda Lizbeth" || list.Items[1].Name != "Saul Antonio" || list.Items[0].Lastname == "" {
		t.Fatalf("users: %+v", list.Items)
	}
	id := list.Items[0].ID
	w = request("POST", "/api/session", `{"user_id":"`+id+`"}`, "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	c := w.Result().Cookies()[0]
	if c.Value != id || c.Secure || !c.HttpOnly || c.Path != "/" || c.MaxAge != 31536000 || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie %+v", c)
	}
	var user struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &user); err != nil || user.ID != id {
		t.Fatalf("user %+v %v", user, err)
	}
	for _, tc := range []struct {
		method, path, body, cookie string
		status                     int
	}{{"GET", "/api/session", "", id, 200}, {"GET", "/api/session", "", "", 401}, {"GET", "/api/session", "", "bad", 401}, {"GET", "/api/session", "", uuid.NewString(), 401}, {"POST", "/api/session", `{"user_id":"` + uuid.NewString() + `"}`, "", 404}, {"POST", "/api/session", `{}`, "", 400}, {"POST", "/api/session", `{"user_id":"bad"}`, "", 400}, {"DELETE", "/api/session", "", "", 204}, {"GET", "/api/protected", "", "", 401}, {"GET", "/api/protected", "", id, 200}} {
		w = request(tc.method, tc.path, tc.body, tc.cookie)
		if w.Code != tc.status {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body)
		}
		if tc.method == "DELETE" && !strings.Contains(w.Header().Get("Set-Cookie"), "Max-Age=0") {
			t.Error(w.Header())
		}
	}
}

func TestCatalogIntegration(t *testing.T) {
	ctx := context.Background()
	a, err := New(ctx, devConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var user uuid.UUID
	if err = a.pool.QueryRow(ctx, "SELECT id FROM users ORDER BY name LIMIT 1").Scan(&user); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body string, auth bool) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if auth {
			r.AddCookie(&http.Cookie{Name: rest.UserCookie, Value: user.String()})
		}
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, contains string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %q, got %d %s", status, contains, w.Code, w.Body.String())
		}
	}
	for _, tc := range []struct{ path, table, noun string }{{"banks", "banks", "banco"}, {"services", "services", "servicio"}} {
		t.Run(tc.path, func(t *testing.T) {
			prefix := "/api/" + tc.path
			name := "Test " + uuid.NewString()
			other := "Test " + uuid.NewString()
			w := request("GET", prefix, "", false)
			check(w, 401, "")
			w = request("POST", prefix, `{"name":"  `+name+`  "}`, true)
			check(w, 201, name)
			var one struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			if err = json.Unmarshal(w.Body.Bytes(), &one); err != nil || one.Name != name {
				t.Fatal(one, err)
			}
			defer func() {
				if _, err := a.pool.Exec(ctx, "DELETE FROM "+tc.table+" WHERE id=$1", one.ID); err != nil {
					t.Error(err)
				}
			}()
			w = request("GET", prefix, "", true)
			check(w, 200, name)
			var listed struct {
				Items []struct {
					Name string `json:"name"`
				} `json:"items"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &listed); err != nil {
				t.Fatal(err)
			}
			for i := 1; i < len(listed.Items); i++ {
				if listed.Items[i-1].Name > listed.Items[i].Name {
					t.Fatal("lista fuera de orden", listed.Items)
				}
			}
			var saved string
			if err := a.pool.QueryRow(ctx, "SELECT name FROM "+tc.table+" WHERE id=$1", one.ID).Scan(&saved); err != nil || saved != name {
				t.Fatal(saved, err)
			}
			for _, body := range []string{`{"name":""}`, `{"name":"  "}`, `{}`, `{"name":null}`, `{"name":5}`, `{} {}`} {
				check(request("POST", prefix, body, true), 400, "")
			}
			check(request("POST", prefix, `{"name":" `+name+` "}`, true), 409, "Ya existe un "+tc.noun+" con ese nombre")
			w = request("POST", prefix, `{"name":"`+other+`"}`, true)
			check(w, 201, other)
			var two struct {
				ID string `json:"id"`
			}
			if err = json.Unmarshal(w.Body.Bytes(), &two); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if _, err := a.pool.Exec(ctx, "DELETE FROM "+tc.table+" WHERE id=$1", two.ID); err != nil {
					t.Error(err)
				}
			}()
			check(request("PUT", prefix+"/"+one.ID, `{"name":"`+other+`"}`, true), 409, "")
			check(request("PUT", prefix+"/"+one.ID, `{"name":"  `+name+` editado  "}`, true), 200, name+" editado")
			for _, id := range []string{"bad", uuid.NewString()} {
				check(request("PUT", prefix+"/"+id, `{"name":"ok"}`, true), 404, "")
				check(request("DELETE", prefix+"/"+id, "", true), 404, "")
			}
			check(request("DELETE", prefix+"/"+two.ID, "", true), 204, "")
		})
	}
}

func TestCatalogReferencesAndMovementTypes(t *testing.T) {
	ctx := context.Background()
	a, err := New(ctx, devConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var user uuid.UUID
	if err = a.pool.QueryRow(ctx, "SELECT id FROM users ORDER BY name LIMIT 1").Scan(&user); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: rest.UserCookie, Value: user.String()})
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, contains string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %q: %d %s", status, contains, w.Code, w.Body)
		}
	}
	bank, service, account, card, kind, am, cm := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := a.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	cleanup := func(sql string, args ...any) {
		t.Helper()
		if _, err := a.pool.Exec(ctx, sql, args...); err != nil {
			t.Error(err)
		}
	}
	exec("INSERT INTO banks(id,name) VALUES($1,$2)", bank, "Test "+bank.String())
	defer cleanup("DELETE FROM banks WHERE id=$1", bank)
	exec("INSERT INTO services(id,name) VALUES($1,$2)", service, "Test "+service.String())
	defer cleanup("DELETE FROM services WHERE id=$1", service)
	exec("INSERT INTO accounts(id,account_type,user_id,bank_id,account_number) VALUES($1,'bank',$2,$3,'test')", account, user, bank)
	defer cleanup("DELETE FROM accounts WHERE id=$1", account)
	check(request("DELETE", "/api/banks/"+bank.String(), ""), 409, "El banco está en uso")
	exec("INSERT INTO credit_cards(id,user_id,bank_id,name) VALUES($1,$2,$3,'test')", card, user, bank)
	defer cleanup("DELETE FROM credit_cards WHERE id=$1", card)
	exec("INSERT INTO movement_types(id,name,applies_to,direction) VALUES($1,$2,'account','expense')", kind, "Test "+kind.String())
	defer cleanup("DELETE FROM movement_types WHERE id=$1", kind)
	exec("INSERT INTO account_movements(id,account_id,amount,occurred_at,movement_type_id,service_id,created_by) VALUES($1,$2,1,CURRENT_DATE,$3,$4,$5)", am, account, kind, service, user)
	defer cleanup("DELETE FROM account_movements WHERE id=$1", am)
	check(request("DELETE", "/api/services/"+service.String(), ""), 409, "El servicio está en uso")
	check(request("PUT", "/api/movement-types/"+kind.String(), `{"name":"Cambio `+kind.String()+`","applies_to":"account","direction":"income"}`), 409, "El tipo ya tiene movimientos")
	check(request("PUT", "/api/movement-types/"+kind.String(), `{"name":"Cambio `+kind.String()+`","applies_to":"account","direction":"expense"}`), 200, "Cambio")
	check(request("DELETE", "/api/movement-types/"+kind.String(), ""), 409, "El tipo está en uso")
	exec("INSERT INTO credit_card_movements(id,credit_card_id,amount,occurred_at,movement_type_id,service_id,created_by) VALUES($1,$2,1,CURRENT_DATE,$3,$4,$5)", cm, card, kind, service, user)
	defer cleanup("DELETE FROM credit_card_movements WHERE id=$1", cm)
	exec("DELETE FROM account_movements WHERE id=$1", am)
	check(request("DELETE", "/api/services/"+service.String(), ""), 409, "El servicio está en uso")
	exec("DELETE FROM accounts WHERE id=$1", account)
	check(request("DELETE", "/api/banks/"+bank.String(), ""), 409, "El banco está en uso")
	w := request("GET", "/api/movement-types", "")
	check(w, 200, "is_credit_card_payment")
	var list struct {
		Items []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			AppliesTo string `json:"applies_to"`
			Direction string `json:"direction"`
			Payment   bool   `json:"is_credit_card_payment"`
		} `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	payments := 0
	for _, m := range list.Items {
		if !m.Payment {
			continue
		}
		payments++
		body := `{"name":` + strconv.Quote(m.Name) + `,"applies_to":` + strconv.Quote(m.AppliesTo) + `,"direction":` + strconv.Quote(m.Direction) + `}`
		check(request("PUT", "/api/movement-types/"+m.ID, body), 200, m.Name)
		check(request("DELETE", "/api/movement-types/"+m.ID, ""), 409, "no se puede borrar")
		check(request("PUT", "/api/movement-types/"+m.ID, `{"name":"x","applies_to":"account","direction":"income"}`), 409, "solo permite cambiar el nombre")
	}
	if payments < 2 {
		t.Fatalf("expected two payment types: %d", payments)
	}
	w = request("GET", "/api/movement-types?applies_to=account", "")
	check(w, 200, "")
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	for _, m := range list.Items {
		if m.AppliesTo != "account" {
			t.Fatal(m)
		}
	}
	check(request("GET", "/api/movement-types?applies_to=x", ""), 400, "applies_to")
	for _, tc := range []struct{ body, field string }{{`{"name":"x"}`, "applies_to"}, {`{"name":"x","applies_to":"account"}`, "direction"}, {`{"name":"x","applies_to":1,"direction":"income"}`, "applies_to"}} {
		check(request("POST", "/api/movement-types", tc.body), 400, tc.field)
	}
	name := "Test " + uuid.NewString()
	body := `{"name":` + strconv.Quote(name) + `,"applies_to":"account","direction":"income"}`
	w = request("POST", "/api/movement-types", body)
	check(w, 201, `"is_credit_card_payment":false`)
	var made struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &made); err != nil {
		t.Fatal(err)
	}
	defer cleanup("DELETE FROM movement_types WHERE id=$1", made.ID)
	check(request("POST", "/api/movement-types", body), 409, "Ya existe un tipo de movimiento")
	check(request("DELETE", "/api/movement-types/"+made.ID, ""), 204, "")
	check(request("DELETE", "/api/movement-types/"+uuid.NewString(), ""), 404, "")
}

func TestAccountsAndCardsIntegration(t *testing.T) {
	ctx := context.Background()
	a, err := New(ctx, devConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var users []uuid.UUID
	rows, err := a.pool.Query(ctx, "SELECT id FROM users ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		users = append(users, id)
	}
	rows.Close()
	if len(users) < 2 {
		t.Fatal("two users required")
	}
	bank, bank2 := uuid.New(), uuid.New()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := a.pool.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	cleanup := func(sql string, args ...any) {
		t.Helper()
		if _, e := a.pool.Exec(ctx, sql, args...); e != nil {
			t.Error(e)
		}
	}
	exec("INSERT INTO banks(id,name) VALUES($1,$2),($3,$4)", bank, "Test "+bank.String(), bank2, "Test "+bank2.String())
	defer cleanup("DELETE FROM banks WHERE id IN ($1,$2)", bank, bank2)
	request := func(method, path, body string, user uuid.UUID) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: rest.UserCookie, Value: user.String()})
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, contains string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %q: %d %s", status, contains, w.Code, w.Body)
		}
	}
	for _, tc := range []struct{ path, field, table string }{{"accounts", "account_number", "accounts"}, {"credit-cards", "name", "credit_cards"}} {
		t.Run(tc.path, func(t *testing.T) {
			prefix := "/api/" + tc.path
			body := func(b uuid.UUID, v string) string {
				return `{"bank_id":"` + b.String() + `","` + tc.field + `":"` + v + `"}`
			}
			check(request("POST", prefix, body(uuid.New(), "x"), users[0]), 400, `"field":"bank_id"`)
			check(request("POST", prefix, body(bank, "  "), users[0]), 400, `"field":"`+tc.field+`"`)
			w := request("POST", prefix, body(bank, "  prueba ñ  "), users[0])
			check(w, 201, "prueba ñ")
			var item struct {
				ID     string `json:"id"`
				UserID string `json:"user_id"`
			}
			if e := json.Unmarshal(w.Body.Bytes(), &item); e != nil || item.UserID != users[0].String() {
				t.Fatal(item, e)
			}
			defer cleanup("DELETE FROM "+tc.table+" WHERE id=$1", item.ID)
			if tc.path == "accounts" {
				check(w, 201, `"balance":"0.00"`)
				check(w, 201, `"account_type":"bank"`)
			}
			w = request("PUT", prefix+"/"+item.ID, body(bank2, "  editado  "), users[1])
			check(w, 200, "editado")
			if e := json.Unmarshal(w.Body.Bytes(), &item); e != nil || item.UserID != users[0].String() {
				t.Fatal(item, e)
			}
			w = request("POST", prefix, body(bank, "segundo"), users[1])
			check(w, 201, "segundo")
			var second struct {
				ID string `json:"id"`
			}
			if e := json.Unmarshal(w.Body.Bytes(), &second); e != nil {
				t.Fatal(e)
			}
			defer cleanup("DELETE FROM "+tc.table+" WHERE id=$1", second.ID)
			w = request("GET", prefix, "", users[0])
			check(w, 200, "editado")
			check(w, 200, "segundo")
			var ordered struct {
				Items []struct {
					UserName    *string `json:"user_name"`
					BankName    *string `json:"bank_name"`
					Name        string  `json:"name"`
					AccountType string  `json:"account_type"`
				} `json:"items"`
			}
			if e := json.Unmarshal(w.Body.Bytes(), &ordered); e != nil {
				t.Fatal(e)
			}
			for i := 1; i < len(ordered.Items); i++ {
				prev, cur := ordered.Items[i-1], ordered.Items[i]
				if prev.AccountType == "cash" {
					continue
				}
				if prev.UserName == nil || cur.UserName == nil || *prev.UserName > *cur.UserName {
					t.Fatalf("out of order: %+v", ordered.Items)
				}
				if *prev.UserName == *cur.UserName && ((tc.path == "accounts" && prev.BankName != nil && cur.BankName != nil && *prev.BankName > *cur.BankName) || (tc.path == "credit-cards" && prev.Name > cur.Name)) {
					t.Fatalf("out of order: %+v", ordered.Items)
				}
			}
			for _, id := range []string{"bad", uuid.NewString()} {
				check(request("PUT", prefix+"/"+id, body(bank, "x"), users[0]), 404, "")
				check(request("DELETE", prefix+"/"+id, "", users[0]), 404, "")
			}
			check(request("DELETE", prefix+"/"+second.ID, "", users[0]), 204, "")
			if tc.path == "accounts" {
				var cash string
				if e := a.pool.QueryRow(ctx, "SELECT id FROM accounts WHERE account_type='cash'").Scan(&cash); e != nil {
					t.Fatal(e)
				}
				var list struct {
					Items []struct {
						ID            string  `json:"id"`
						UserID        *string `json:"user_id"`
						BankID        *string `json:"bank_id"`
						AccountNumber *string `json:"account_number"`
					} `json:"items"`
				}
				if e := json.Unmarshal(w.Body.Bytes(), &list); e != nil || len(list.Items) == 0 || list.Items[0].ID != cash || list.Items[0].UserID != nil || list.Items[0].BankID != nil || list.Items[0].AccountNumber != nil {
					t.Fatal(list, e)
				}
				check(request("PUT", prefix+"/"+cash, body(bank, "x"), users[0]), 409, "La Caja física no se puede editar")
				check(request("DELETE", prefix+"/"+cash, "", users[0]), 409, "La Caja física no se puede borrar")
				m1, m2 := uuid.New(), uuid.New()
				exec("INSERT INTO account_movements(id,account_id,amount,occurred_at,description,created_by) VALUES($1,$3,100,CURRENT_DATE,'test',$4),($2,$3,-250.50,CURRENT_DATE,'test',$4)", m1, m2, item.ID, users[0])
				defer cleanup("DELETE FROM account_movements WHERE id IN ($1,$2)", m1, m2)
				check(request("GET", prefix, "", users[0]), 200, `"balance":"-150.50"`)
				check(request("DELETE", prefix+"/"+item.ID, "", users[0]), 409, "La cuenta tiene movimientos")
				exec("DELETE FROM account_movements WHERE id IN ($1,$2)", m1, m2)
				bc := uuid.New()
				exec("INSERT INTO balance_checks(id,account_id,amount,created_by) VALUES($1,$2,0,$3)", bc, item.ID, users[0])
				defer cleanup("DELETE FROM balance_checks WHERE id=$1", bc)
				check(request("DELETE", prefix+"/"+item.ID, "", users[0]), 409, "La cuenta tiene movimientos")
			} else {
				var cash, kind uuid.UUID
				if e := a.pool.QueryRow(ctx, "SELECT id FROM accounts WHERE account_type='cash'").Scan(&cash); e != nil {
					t.Fatal(e)
				}
				if e := a.pool.QueryRow(ctx, "SELECT id FROM movement_types WHERE applies_to='credit_card' LIMIT 1").Scan(&kind); e != nil {
					t.Fatal(e)
				}
				cm, am := uuid.New(), uuid.New()
				exec("INSERT INTO credit_card_movements(id,credit_card_id,amount,occurred_at,movement_type_id,created_by) VALUES($1,$2,1,CURRENT_DATE,$3,$4)", cm, item.ID, kind, users[0])
				defer cleanup("DELETE FROM credit_card_movements WHERE id=$1", cm)
				check(request("DELETE", prefix+"/"+item.ID, "", users[0]), 409, "La TDC tiene movimientos")
				exec("DELETE FROM credit_card_movements WHERE id=$1", cm)
				exec("INSERT INTO account_movements(id,account_id,credit_card_id,amount,occurred_at,description,created_by) VALUES($1,$2,$3,1,CURRENT_DATE,'test',$4)", am, cash, item.ID, users[0])
				defer cleanup("DELETE FROM account_movements WHERE id=$1", am)
				check(request("DELETE", prefix+"/"+item.ID, "", users[0]), 409, "La TDC tiene movimientos")
			}
		})
	}
}

func TestAccountMovementsIntegration(t *testing.T) {
	ctx := context.Background()
	a, e := New(ctx, devConfig(t))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	var user, cash, pay, cardPay uuid.UUID
	for _, v := range []struct {
		q    string
		dest *uuid.UUID
	}{{"SELECT id FROM users LIMIT 1", &user}, {"SELECT id FROM accounts WHERE account_type='cash'", &cash}, {"SELECT id FROM movement_types WHERE applies_to='account' AND is_credit_card_payment", &pay}, {"SELECT id FROM movement_types WHERE applies_to='credit_card' AND is_credit_card_payment", &cardPay}} {
		if e = a.pool.QueryRow(ctx, v.q).Scan(v.dest); e != nil {
			t.Fatal(e)
		}
	}
	bank, account, card, card2, regular, service := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := a.pool.Exec(ctx, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	cleanup := func(q string, args ...any) {
		t.Helper()
		if _, e := a.pool.Exec(ctx, q, args...); e != nil {
			t.Error(e)
		}
	}
	exec("INSERT INTO banks(id,name) VALUES($1,$2)", bank, "test "+bank.String())
	defer cleanup("DELETE FROM banks WHERE id=$1", bank)
	exec("INSERT INTO accounts(id,account_type,user_id,bank_id,account_number) VALUES($1,'bank',$2,$3,'test')", account, user, bank)
	defer cleanup("DELETE FROM accounts WHERE id=$1", account)
	exec("INSERT INTO credit_cards(id,user_id,bank_id,name) VALUES($1,$3,$4,'Test tarjeta'),($2,$3,$4,'Otra tarjeta')", card, card2, user, bank)
	defer cleanup("DELETE FROM credit_cards WHERE id IN ($1,$2)", card, card2)
	exec("INSERT INTO movement_types(id,name,applies_to,direction) VALUES($1,$2,'account','expense')", regular, "test "+regular.String())
	defer cleanup("DELETE FROM movement_types WHERE id=$1", regular)
	income := uuid.New()
	exec("INSERT INTO movement_types(id,name,applies_to,direction) VALUES($1,$2,'account','income')", income, "income "+income.String())
	defer cleanup("DELETE FROM movement_types WHERE id=$1", income)
	exec("INSERT INTO services(id,name) VALUES($1,$2)", service, "test "+service.String())
	defer cleanup("DELETE FROM services WHERE id=$1", service)
	defer cleanup("DELETE FROM account_movements WHERE account_id=$1", account)
	request := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: rest.UserCookie, Value: user.String()})
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, part string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), part) {
			t.Fatalf("want %d %q got %d %s", status, part, w.Code, w.Body.String())
		}
	}
	body := func(amount, day string, typ, cc, svc uuid.UUID, desc string) string {
		return `{"amount":"` + amount + `","occurred_at":"` + day + `","movement_type_id":"` + typ.String() + `","credit_card_id":` + func() string {
			if cc == uuid.Nil {
				return "null"
			}
			return `"` + cc.String() + `"`
		}() + `,"service_id":` + func() string {
			if svc == uuid.Nil {
				return "null"
			}
			return `"` + svc.String() + `"`
		}() + `,"description":"` + desc + `"}`
	}
	path := "/api/accounts/" + account.String() + "/movements"
	check(request("GET", path+"?month=2026-01", ""), 200, `"balance":"0.00","items":[]`)
	for _, month := range []string{"", "2026-13", "2026-1", "2026-01-15"} {
		check(request("GET", path+"?month="+month, ""), 400, `"field":"month"`)
	}
	check(request("GET", "/api/accounts/"+uuid.NewString()+"/movements?month=2026-01", ""), 404, "")
	check(request("POST", path, body("-10", "2026-01-15", uuid.New(), uuid.Nil, uuid.Nil, "x")), 400, `"field":"movement_type_id"`)
	check(request("POST", path, body("-10", "2026-01-15", pay, uuid.New(), uuid.Nil, "x")), 400, `"field":"credit_card_id"`)
	check(request("POST", path, body("-10", "2026-01-15", regular, uuid.Nil, uuid.New(), "x")), 400, `"field":"service_id"`)
	w := request("POST", path, body("-10.50", "2026-01-15", pay, card, service, "Pago ñ"))
	check(w, 201, `"created_by":"`+user.String()+`"`)
	var m struct{ ID, AccountID, CreatedBy string }
	if e = json.Unmarshal(w.Body.Bytes(), &m); e != nil {
		t.Fatal(e)
	}
	if m.ID == "" {
		t.Fatal(w.Body)
	}
	verify := func(amount, day string, c uuid.UUID, description string) {
		t.Helper()
		var gotAmount, gotDate, gotDesc string
		var gotCard, gotType, gotUser uuid.UUID
		e := a.pool.QueryRow(ctx, "SELECT amount::text,occurred_at::text,credit_card_id,movement_type_id,created_by,description FROM credit_card_movements WHERE account_movement_id=$1", m.ID).Scan(&gotAmount, &gotDate, &gotCard, &gotType, &gotUser, &gotDesc)
		if e != nil || gotAmount != amount || gotDate != day || gotCard != c || gotType != cardPay || gotUser != user || gotDesc != description {
			t.Fatalf("linked: %s %s %v %v %v %s %v", gotAmount, gotDate, gotCard, gotType, gotUser, gotDesc, e)
		}
	}
	verify("10.50", "2026-01-15", card, "Pago ñ")
	for _, method := range []string{"POST", "PUT"} {
		target := path
		if method == "PUT" {
			target = "/api/account-movements/" + m.ID
		}
		for _, badService := range []string{"no-es-uuid", uuid.NewString()} {
			payload := `{"amount":"-1","occurred_at":"2026-01-15","movement_type_id":"` + income.String() + `","service_id":"` + badService + `"}`
			check(request(method, target, payload), 400, `"field":"amount"`)
		}
	}
	verify("10.50", "2026-01-15", card, "Pago ñ")
	w = request("POST", path, body("-5", "2026-02-01", regular, uuid.Nil, uuid.Nil, "otro"))
	check(w, 201, "")
	w = request("GET", path+"?month=2026-01", "")
	var listed struct {
		Items []struct {
			ID         string `json:"id"`
			OccurredAt string `json:"occurred_at"`
		} `json:"items"`
		Balance string `json:"balance"`
	}
	if e = json.Unmarshal(w.Body.Bytes(), &listed); e != nil || len(listed.Items) != 1 || listed.Items[0].ID != m.ID || listed.Balance != "-15.50" {
		t.Fatalf("list: %+v %v", listed, e)
	}
	check(w, 200, `"balance":"-15.50"`)
	check(w, 200, `"credit_card_name":"Test tarjeta"`)
	check(w, 200, `"service_name":`)
	check(w, 200, `"created_by_name":`)
	first, second := uuid.New(), uuid.New()
	if first.String() > second.String() {
		first, second = second, first
	}
	exec("INSERT INTO account_movements(id,account_id,amount,occurred_at,movement_type_id,created_by) VALUES($1,$3,-1,'2026-01-31',$4,$5),($2,$3,-2,'2026-01-31',$4,$5)", second, first, account, regular, user)
	w = request("GET", path+"?month=2026-01", "")
	if e = json.Unmarshal(w.Body.Bytes(), &listed); e != nil || len(listed.Items) != 3 || listed.Items[0].ID != m.ID || listed.Items[1].ID != first.String() || listed.Items[2].ID != second.String() || listed.Balance != "-18.50" {
		t.Fatalf("ordered list: %+v %v", listed, e)
	}
	exec("INSERT INTO account_movements(id,account_id,amount,occurred_at,movement_type_id,created_by) VALUES($1,$2,-1,'2026-12-31',$3,$4)", uuid.New(), account, regular, user)
	w = request("GET", path+"?month=2026-12", "")
	if e = json.Unmarshal(w.Body.Bytes(), &listed); e != nil || len(listed.Items) != 1 || listed.Items[0].OccurredAt != "2026-12-31" {
		t.Fatalf("december: %+v %v", listed, e)
	}
	w = request("GET", path+"?month=2027-01", "")
	if e = json.Unmarshal(w.Body.Bytes(), &listed); e != nil || len(listed.Items) != 0 {
		t.Fatalf("january: %+v %v", listed, e)
	}
	w = request("PUT", "/api/account-movements/"+m.ID, body("-20", "2026-01-20", pay, card2, uuid.Nil, "Cambio"))
	check(w, 200, `"account_id":"`+account.String()+`"`)
	check(w, 200, `"created_by":"`+user.String()+`"`)
	verify("20.00", "2026-01-20", card2, "Cambio")
	check(request("PUT", "/api/account-movements/"+m.ID, body("-3", "2026-01-20", regular, uuid.Nil, uuid.Nil, "normal")), 200, "")
	var count int
	if e = a.pool.QueryRow(ctx, "SELECT count(*) FROM credit_card_movements WHERE account_movement_id=$1", m.ID).Scan(&count); e != nil || count != 0 {
		t.Fatal(count, e)
	}
	check(request("PUT", "/api/account-movements/"+m.ID, body("-4", "2026-01-21", pay, card, uuid.Nil, "nuevo")), 200, "")
	verify("4.00", "2026-01-21", card, "nuevo")
	check(request("DELETE", "/api/account-movements/"+m.ID, ""), 204, "")
	if e = a.pool.QueryRow(ctx, "SELECT count(*) FROM credit_card_movements WHERE account_movement_id=$1", m.ID).Scan(&count); e != nil || count != 0 {
		t.Fatal(count, e)
	}
	for _, id := range []string{"bad", uuid.NewString()} {
		check(request("DELETE", "/api/account-movements/"+id, ""), 404, "")
		check(request("PUT", "/api/account-movements/"+id, body("-1", "2026-01-01", regular, uuid.Nil, uuid.Nil, "x")), 404, "")
	}
	for _, amount := range []string{"1", "-1"} {
		w = request("POST", "/api/accounts/"+cash.String()+"/movements", `{"amount":"`+amount+`","occurred_at":"2026-01-01","description":"Prueba"}`)
		check(w, 201, "")
		var item struct{ ID string }
		if e = json.Unmarshal(w.Body.Bytes(), &item); e != nil {
			t.Fatal(e)
		}
		defer cleanup("DELETE FROM account_movements WHERE id=$1", item.ID)
	}
}

func TestCreditCardMovementsIntegration(t *testing.T) {
	ctx := context.Background()
	a, e := New(ctx, devConfig(t))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	var user, pay uuid.UUID
	if e = a.pool.QueryRow(ctx, "SELECT id FROM users LIMIT 1").Scan(&user); e != nil {
		t.Fatal(e)
	}
	if e = a.pool.QueryRow(ctx, "SELECT id FROM movement_types WHERE applies_to='account' AND is_credit_card_payment").Scan(&pay); e != nil {
		t.Fatal(e)
	}
	bank, account, card, charge, income, accountType, svc := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := a.pool.Exec(ctx, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	cleanup := func(q string, args ...any) {
		t.Helper()
		if _, e := a.pool.Exec(ctx, q, args...); e != nil {
			t.Error(e)
		}
	}
	exec("INSERT INTO banks(id,name) VALUES($1,$2)", bank, "test "+bank.String())
	defer cleanup("DELETE FROM banks WHERE id=$1", bank)
	exec("INSERT INTO accounts(id,account_type,user_id,bank_id,account_number) VALUES($1,'bank',$2,$3,'test')", account, user, bank)
	defer cleanup("DELETE FROM accounts WHERE id=$1", account)
	exec("INSERT INTO credit_cards(id,user_id,bank_id,name) VALUES($1,$2,$3,'Test')", card, user, bank)
	defer cleanup("DELETE FROM credit_cards WHERE id=$1", card)
	exec("INSERT INTO movement_types(id,name,applies_to,direction) VALUES($1,$2,'credit_card','expense'),($3,$4,'credit_card','income'),($5,$6,'account','expense')", charge, "charge "+charge.String(), income, "income "+income.String(), accountType, "account "+accountType.String())
	defer cleanup("DELETE FROM movement_types WHERE id IN ($1,$2,$3)", charge, income, accountType)
	exec("INSERT INTO services(id,name) VALUES($1,$2)", svc, "test "+svc.String())
	defer cleanup("DELETE FROM services WHERE id=$1", svc)
	defer cleanup("DELETE FROM account_movements WHERE account_id=$1", account)
	defer cleanup("DELETE FROM credit_card_movements WHERE credit_card_id=$1", card)
	request := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: rest.UserCookie, Value: user.String()})
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, part string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), part) {
			t.Fatalf("want %d %s, got %d %s", status, part, w.Code, w.Body.String())
		}
	}
	body := func(amount, day string, typ uuid.UUID, service string) string {
		return `{"amount":"` + amount + `","occurred_at":"` + day + `","movement_type_id":"` + typ.String() + `","service_id":` + service + `,"description":"Prueba ñ 😀"}`
	}
	path := "/api/credit-cards/" + card.String() + "/movements"
	entity := "/api/credit-card-movements/"
	check(request("GET", path+"?month=2026-02", ""), 200, `"items":[]`)
	for _, month := range []string{"", "2026-13", "2026-1", "2026-01-15"} {
		check(request("GET", path+"?month="+month, ""), 400, `"field":"month"`)
	}
	check(request("GET", "/api/credit-cards/bad/movements?month=2026-01", ""), 404, "")
	check(request("GET", "/api/credit-cards/"+uuid.NewString()+"/movements?month=2026-01", ""), 404, "")
	check(request("POST", path, body("-1", "2026-01-01", accountType, "null")), 400, `"field":"movement_type_id"`)
	check(request("POST", path, body("-1", "2026-01-01", uuid.New(), "null")), 400, `"field":"movement_type_id"`)
	check(request("POST", path, body("-1", "2026-01-01", charge, `"`+uuid.NewString()+`"`)), 400, `"field":"service_id"`)
	check(request("POST", path, body("1", "2026-01-01", charge, "null")), 400, `"field":"amount"`)
	check(request("POST", "/api/credit-cards/"+uuid.NewString()+"/movements", body("-1", "2026-01-01", charge, "null")), 404, "")
	w := request("POST", path, body("-150.50", "2026-01-31", charge, `"`+svc.String()+`"`))
	check(w, 201, `"account_movement_id":null`)
	check(w, 201, `"created_by":"`+user.String()+`"`)
	var item struct {
		ID string `json:"id"`
	}
	if e = json.Unmarshal(w.Body.Bytes(), &item); e != nil || item.ID == "" {
		t.Fatal(e, w.Body)
	}
	check(request("POST", path, body("9", "2026-02-01", income, "null")), 201, "")
	accountPath := "/api/accounts/" + account.String() + "/movements"
	w = request("POST", accountPath, `{"amount":"-10","occurred_at":"2026-01-15","movement_type_id":"`+pay.String()+`","credit_card_id":"`+card.String()+`"}`)
	check(w, 201, "")
	var accountItem struct {
		ID string `json:"id"`
	}
	if e = json.Unmarshal(w.Body.Bytes(), &accountItem); e != nil {
		t.Fatal(e)
	}
	w = request("GET", path+"?month=2026-01", "")
	check(w, 200, `"charges_total":"150.50"`)
	check(w, 200, `"payments_total":"10.00"`)
	check(w, 200, `"account_movement_id":"`+accountItem.ID+`"`)
	var list struct {
		Items []map[string]any `json:"items"`
	}
	if e = json.Unmarshal(w.Body.Bytes(), &list); e != nil || len(list.Items) != 2 || len(list.Items[0]) != 12 || list.Items[0]["occurred_at"] != "2026-01-15" || list.Items[1]["id"] != item.ID {
		t.Fatalf("list %+v %v", list, e)
	}
	linked := list.Items[0]["id"].(string)
	check(request("PUT", entity+linked, body("1", "2026-01-15", income, "null")), 409, "Este pago se corrige desde la cuenta")
	check(request("DELETE", entity+linked, ""), 409, "Este pago se corrige desde la cuenta")
	w = request("GET", path+"?month=2026-01", "")
	check(w, 200, `"payments_total":"10.00"`)
	check(request("PUT", entity+item.ID, body("2", "2026-01-30", income, "null")), 200, `"credit_card_id":"`+card.String()+`"`)
	check(request("PUT", entity+item.ID, body("-1", "2026-01-01", income, "null")), 400, `"field":"amount"`)

	for _, v := range []struct{ payload, field string }{
		{body("-1", "2026-01-01", accountType, "null"), "movement_type_id"},
		{body("-1", "2026-01-01", uuid.New(), "null"), "movement_type_id"},
		{body("-1", "2026-01-01", charge, `"`+uuid.NewString()+`"`), "service_id"},
		{body("0", "2026-01-01", charge, "null"), "amount"},
		{body("-1", "2026-02-30", charge, "null"), "occurred_at"},
	} {
		check(request("PUT", entity+item.ID, v.payload), 400, `"field":"`+v.field+`"`)
	}
	check(request("DELETE", entity+item.ID, ""), 204, "")
	check(request("DELETE", entity+item.ID, ""), 404, "")
	check(request("PUT", entity+item.ID, body("1", "2026-01-01", income, "null")), 404, "")
	check(request("GET", path+"?month=2026-03", ""), 200, `"charges_total":"0.00"`)
	for _, bad := range []struct{ payload string }{
		{body("-1", "2026-01-01", accountType, "null")},
		{body("-1", "2026-01-01", uuid.New(), "null")},
		{body("-1", "2026-01-01", charge, `"`+uuid.NewString()+`"`)},
	} {
		check(request("PUT", entity+linked, bad.payload), 409, "Este pago se corrige desde la cuenta")
	}
	first, second := uuid.New(), uuid.New()
	if first.String() > second.String() {
		first, second = second, first
	}
	exec("INSERT INTO credit_card_movements(id,credit_card_id,amount,occurred_at,movement_type_id,created_by) VALUES($1,$3,-1,'2026-12-31',$4,$5),($2,$3,-2,'2026-12-31',$4,$5)", second, first, card, charge, user)
	check(request("POST", path, body("3", "2027-01-01", income, "null")), 201, "")
	w = request("GET", path+"?month=2026-12", "")
	list.Items = nil
	if e = json.Unmarshal(w.Body.Bytes(), &list); e != nil || len(list.Items) != 2 || list.Items[0]["id"] != first.String() || list.Items[1]["id"] != second.String() {
		t.Fatalf("december order: %+v %v", list, e)
	}
	check(w, 200, `"charges_total":"3.00"`)
	w = request("GET", path+"?month=2027-01", "")
	list.Items = nil
	if e = json.Unmarshal(w.Body.Bytes(), &list); e != nil || len(list.Items) != 1 || list.Items[0]["occurred_at"] != "2027-01-01" {
		t.Fatalf("january: %+v %v", list, e)
	}
	check(request("GET", path+"?month=2026-03", ""), 200, `"payments_total":"0.00"`)

}
